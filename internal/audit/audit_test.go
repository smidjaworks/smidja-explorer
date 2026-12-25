package audit

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/platform"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
)

// ctx names an actor: the fake refuses a call without one.
var ctx = c.WithActor(context.Background(), c.Actor{By: "test", Action: "a1-1"})

// line is a record as read back.
type line struct {
	T      int64          `json:"t"`
	Seq    int64          `json:"seq"`
	Phase  string         `json:"phase"`
	Op     string         `json:"op"`
	Area   string         `json:"area"`
	Root   int64          `json:"root"`
	Path   string         `json:"path"`
	Paths  []string       `json:"paths"`
	From   string         `json:"from"`
	To     string         `json:"to"`
	Size   int64          `json:"size"`
	By     string         `json:"by"`
	Action string         `json:"action"`
	Counts map[string]int `json:"counts"`
	Bytes  int64          `json:"bytes"`
	Step   int64          `json:"step"`
	Job    string         `json:"job"`
	Result string         `json:"result"`
	Err    string         `json:"err"`
	Ms     *int64         `json:"ms"`
}

// clock is a time a test moves by hand.
type clock struct {
	mu sync.Mutex
	at time.Time
}

func (k *clock) now() time.Time { k.mu.Lock(); defer k.mu.Unlock(); return k.at }
func (k *clock) add(d time.Duration) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.at = k.at.Add(d)
}

// rig is a FakeFiles under the audit, with a library folder at root (ID 3).
type rig struct {
	fake   *platformtest.FakeFiles
	files  c.Files
	log    *Log
	dir    string // the logs folder
	root   string
	levels Levels
	clock  *clock
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{fake: platformtest.NewFakeFiles(), dir: filepath.Join(t.TempDir(), "logs"), clock: &clock{at: time.Unix(1764583320, 0)}}
	r.root = filepath.Join(t.TempDir(), "Pictures")
	r.fake.AddRoot(r.root)
	r.log = NewLog(r.dir)
	r.log.now = r.clock.now
	r.files = Wrap(r.fake, r.log, Options{
		Levels: func() Levels { return r.levels },
		Roots:  func() []Root { return []Root{{ID: 3, Path: r.root}} },
		Own:    func() []string { return []string{filepath.Join(r.root, "app-data")} },
	})
	t.Cleanup(func() { _ = r.log.Close() })
	return r
}

func (r *rig) at(rel string) string { return filepath.Join(r.root, rel) }

// put writes a file through the wrapped files.
func (r *rig) put(t *testing.T, rel, text string) {
	t.Helper()
	n, err := r.files.CreateNew(ctx, r.at(rel))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(n, text)
	if err := n.Commit(); err != nil {
		t.Fatal(err)
	}
}

// lines reads every line of every log file, oldest first.
func lines(t *testing.T, dir string) []line {
	t.Helper()
	var out []line
	for i := Keep - 1; i >= 0; i-- {
		f, err := os.Open(filepath.Join(dir, nameOf(i)))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, linesOf(t, f)...)
		f.Close()
	}
	return out
}

func linesOf(t *testing.T, f io.Reader) []line {
	t.Helper()
	var out []line
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var l line
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatalf("not a JSON line: %q: %v", sc.Text(), err)
		}
		out = append(out, l)
	}
	return out
}

// ofOp is the lines of one op.
func ofOp(all []line, op string) []line {
	var out []line
	for _, l := range all {
		if l.Op == op {
			out = append(out, l)
		}
	}
	return out
}

func TestEveryChangeWritesBeginThenEnd(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.put(t, "a.png", "aaaa")
	testkit.Must(t, r.files.MakeDir(ctx, r.at("cats")))
	testkit.Must(t, r.files.Rename(ctx, r.at("a.png"), r.at("b.png")))
	testkit.Must(t, r.files.CopyFile(ctx, r.at("b.png"), r.at(`cats\c.png`), nil))
	testkit.Must(t, r.files.MoveFile(ctx, r.at("b.png"), r.at(`cats\b.png`), nil))
	testkit.Must(t, r.files.MakeDir(ctx, r.at("empty")))
	testkit.Must(t, r.files.RemoveEmptyDir(ctx, r.at("empty")))
	testkit.Must(t, r.files.Trash(ctx, []string{r.at(`cats\c.png`)}))
	testkit.Must(t, r.files.Restore(ctx, r.at(`cats\c.png`), time.Time{}))
	testkit.Must(t, r.files.OpenWithSystem(ctx, r.at(`cats\c.png`)))
	testkit.Must(t, r.files.Reveal(ctx, r.at("cats")))
	n, err := r.files.CreateNew(ctx, r.at("dropped.png"))
	testkit.Must(t, err)
	n.Abandon()

	all := lines(t, r.dir)
	if all[0].Op != "root" || all[0].Root != 3 || all[0].Path != r.root || all[0].Seq != 1 {
		t.Fatalf("the first line is not the root's: %+v", all[0])
	}
	if roots := ofOp(all, "root"); len(roots) != 1 {
		t.Errorf("%d root lines in one file", len(roots))
	}
	for _, op := range []string{"create", "commit", "mkdir", "rename", "copy", "move", "rmdir", "trash", "restore", "open-with", "reveal", "abandon"} {
		checkPairs(t, op, ofOp(all, op))
	}
	for i, l := range all {
		if l.Seq != int64(i+1) {
			t.Fatalf("line %d has seq %d", i+1, l.Seq)
		}
	}
	mv := ofOp(all, "move")[1]
	if mv.From != "b.png" || mv.To != `cats\b.png` || mv.Root != 3 || mv.Size != 4 || mv.By != "test" {
		t.Errorf("the move's end: %+v", mv)
	}
	if tr := ofOp(all, "trash")[0]; len(tr.Paths) != 1 || tr.Paths[0] != `cats\c.png` {
		t.Errorf("the trash's paths: %+v", tr)
	}
}

// checkPairs checks that each begin of op is followed by its end, ok.
func checkPairs(t *testing.T, op string, ls []line) {
	t.Helper()
	if len(ls) == 0 || len(ls)%2 != 0 {
		t.Errorf("%s: %d lines", op, len(ls))
		return
	}
	for i := 0; i < len(ls); i += 2 {
		b, e := ls[i], ls[i+1]
		if b.Phase != "begin" || e.Phase != "end" || e.Result != "ok" || e.Ms == nil || b.Seq >= e.Seq || b.Area != "owner" {
			t.Errorf("%s: begin %+v, end %+v", op, b, e)
		}
	}
}

func TestARefusedChangeHasItsCode(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.put(t, "a.png", "a")
	r.put(t, "b.png", "b")
	if err := r.files.Rename(ctx, r.at("a.png"), r.at("b.png")); !errors.Is(err, c.ErrNameTaken) {
		t.Fatalf("rename onto a taken name: %v", err)
	}
	end := ofOp(lines(t, r.dir), "rename")[1]
	if end.Result != "refused" || end.Err != "name_taken" {
		t.Errorf("the end: %+v", end)
	}
}

func TestARenameIntoAnotherFolderIsAMove(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newRig(t)
	r.put(t, "a.png", "a")
	testkit.Must(t, r.files.MakeDir(ctx, r.at("cats")))
	testkit.Must(t, r.files.Rename(ctx, r.at("a.png"), r.at("b.png")))
	testkit.Must(t, r.files.Rename(ctx, r.at("b.png"), r.at(`cats\b.png`)))
	all := lines(t, r.dir)
	if rn := ofOp(all, "rename"); len(rn) != 2 || rn[1].From != "a.png" || rn[1].To != "b.png" {
		t.Errorf("the rename in its folder: %+v", rn)
	}
	if mv := ofOp(all, "move"); len(mv) != 2 || mv[1].From != "b.png" || mv[1].To != `cats\b.png` || mv[1].Result != "ok" {
		t.Errorf("the rename into another folder: %+v", mv)
	}
}

func TestTheActorIsWritten(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	ac := c.WithActor(ctx, c.Actor{By: "ui.rename", Action: "a1-7", Job: "transfer"})
	testkit.Must(t, r.files.MakeDir(ac, r.at("x")))
	for _, l := range ofOp(lines(t, r.dir), "mkdir") {
		if l.By != "ui.rename" || l.Action != "a1-7" {
			t.Errorf("the actor: %+v", l)
		}
	}
}

func TestTheAppsOwnFoldersAreNotRecorded(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newRig(t)
	r.fake.AddRoot(r.at("app-data"))
	testkit.Must(t, r.files.MakeDir(ctx, r.at(`app-data\models`)))
	testkit.Must(t, r.files.MakeDir(ctx, r.at("owners")))
	if got := ofOp(lines(t, r.dir), "mkdir"); len(got) != 2 || got[0].Path != "owners" {
		t.Errorf("only the owner's folder is recorded: %+v", got)
	}
}

func TestALibraryFolderInsideTheDataFolderIsRecorded(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newRig(t)
	inner := r.at(`app-data\pictures`)
	r.files = Wrap(r.fake, r.log, Options{
		Roots: func() []Root { return []Root{{ID: 3, Path: r.root}, {ID: 4, Path: inner}} },
		Own:   func() []string { return []string{r.at("app-data")} },
	})
	r.fake.AddRoot(r.at("app-data"))
	testkit.Must(t, r.files.MakeDir(ctx, r.at(`app-data\models`)))
	testkit.Must(t, r.files.MakeDir(ctx, inner))
	testkit.Must(t, r.files.MakeDir(ctx, filepath.Join(inner, "sketches")))
	got := ofOp(lines(t, r.dir), "mkdir")
	if len(got) != 4 || got[0].Root != 4 || got[0].Path != "." || got[2].Path != "sketches" { // models: the app's own
		t.Errorf("only the owner's folder inside the data folder is recorded: %+v", got)
	}
}

func TestAPathOutsideEveryRootIsFull(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	other := filepath.Join(filepath.Dir(r.root), "Other")
	r.fake.AddRoot(other)
	testkit.Must(t, r.files.MakeDir(ctx, filepath.Join(other, "x")))
	l := ofOp(lines(t, r.dir), "mkdir")[0]
	if l.Root != 0 || l.Path != filepath.Join(other, "x") {
		t.Errorf("a path outside the library: %+v", l)
	}
}

// unwritable points the log at a folder that cannot be made.
func unwritable(t *testing.T, r *rig) {
	t.Helper()
	blocker := filepath.Join(t.TempDir(), "a-file")
	testkit.Must(t, os.WriteFile(blocker, []byte("x"), 0o644))
	r.log.mu.Lock()
	defer r.log.mu.Unlock()
	r.log.drop()
	r.log.dir = filepath.Join(blocker, "logs")
}

func TestAnUnwritableLogRefusesEveryChange(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.put(t, "a.png", "a")
	n, err := r.files.CreateNew(ctx, r.at("late.png"))
	testkit.Must(t, err)
	unwritable(t, r)
	before := len(r.fake.Calls())
	for name, err := range map[string]error{
		"mkdir":           r.files.MakeDir(ctx, r.at("x")),
		"rename":          r.files.Rename(ctx, r.at("a.png"), r.at("b.png")),
		"copy":            r.files.CopyFile(ctx, r.at("a.png"), r.at("c.png"), nil),
		"move":            r.files.MoveFile(ctx, r.at("a.png"), r.at("c.png"), nil),
		"trash":           r.files.Trash(ctx, []string{r.at("a.png")}),
		"restore":         r.files.Restore(ctx, r.at("a.png"), time.Time{}),
		"restore of many": r.files.RestoreAll(ctx, []c.Binned{{Path: r.at("a.png")}})[0],
		"rmdir":           r.files.RemoveEmptyDir(ctx, r.at("x")),
		"open":            r.files.OpenWithSystem(ctx, r.at("a.png")),
		"reveal":          r.files.Reveal(ctx, r.at("a.png")),
		"commit":          n.Commit(),
	} {
		if !errors.Is(err, c.ErrAuditUnwritten) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := r.files.CreateNew(ctx, r.at("new.png")); !errors.Is(err, c.ErrAuditUnwritten) {
		t.Errorf("create: %v", err)
	}
	for _, call := range r.fake.Calls()[before:] {
		if call.Op != "abandon" {
			t.Errorf("the files were reached: %+v", call)
		}
	}
	entries, err := r.fake.List(ctx, r.root)
	if err != nil || len(entries) != 1 || entries[0].Name != "a.png" {
		t.Errorf("the files changed: %+v %v", entries, err)
	}
}

func TestAnUnwritableLogLeavesTheDiskAlone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	blocker := filepath.Join(dir, "a-file")
	testkit.Must(t, os.WriteFile(blocker, []byte("x"), 0o644))
	files := Wrap(platform.NewFiles(), NewLog(filepath.Join(blocker, "logs")), Options{})
	a := filepath.Join(dir, "a.png")
	testkit.Must(t, os.WriteFile(a, []byte("a"), 0o644))
	if err := files.Rename(ctx, a, filepath.Join(dir, "b.png")); !errors.Is(err, c.ErrAuditUnwritten) {
		t.Fatalf("rename: %v", err)
	}
	if err := files.MakeDir(ctx, filepath.Join(dir, "new")); !errors.Is(err, c.ErrAuditUnwritten) {
		t.Fatalf("mkdir: %v", err)
	}
	if _, err := os.Stat(a); err != nil {
		t.Errorf("the file moved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "new")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the folder was made: %v", err)
	}
}

func TestReadsAreOffByDefault(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.put(t, "a.png", "a")
	_, _ = r.files.List(ctx, r.root)
	_, _ = r.files.Stat(ctx, r.at("a.png"))
	r.files.HandOver(ctx, r.at("a.png"))
	for _, l := range lines(t, r.dir) {
		if l.Phase == "read" || l.Op == "reads" {
			t.Errorf("a read was written: %+v", l)
		}
	}
}

func TestEveryReadWritesALine(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.levels = Levels{Reads: ReadsEvery}
	r.put(t, "a.png", "abc")
	_, _ = r.files.List(ctx, r.root)
	f, err := r.files.Open(ctx, r.at("a.png"))
	testkit.Must(t, err)
	f.Close()
	_, _ = r.files.Stat(ctx, r.at("gone.png"))
	all := lines(t, r.dir)
	if l := ofOp(all, "list"); len(l) != 1 || l[0].Phase != "read" || l[0].Size != 1 || l[0].Path != "." {
		t.Errorf("the list: %+v", l)
	}
	if l := ofOp(all, "open"); len(l) != 1 || l[0].Size != 3 {
		t.Errorf("the open: %+v", l)
	}
	if l := ofOp(all, "stat"); len(l) != 1 || l[0].Result != "failed" || l[0].Err != "not_found" {
		t.Errorf("the stat: %+v", l)
	}
}

func TestCountedReadsWriteALineAMinutePerActor(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.levels = Levels{Reads: ReadsCounted}
	r.put(t, "a.png", "abcd")
	scan := c.WithActor(ctx, c.Actor{By: "job.scan", Action: "s1"})
	for range 3 {
		_, _ = r.files.List(scan, r.root)
	}
	f, err := r.files.Open(scan, r.at("a.png"))
	testkit.Must(t, err)
	f.Close()
	_, _ = r.files.Stat(context.Background(), r.at("a.png")) // no actor: counted as unknown
	if got := ofOp(lines(t, r.dir), "reads"); len(got) != 0 {
		t.Fatalf("counted reads written before a minute: %+v", got)
	}
	r.clock.add(time.Minute)
	_, _ = r.files.List(scan, r.root)
	got := ofOp(lines(t, r.dir), "reads")
	if len(got) != 2 {
		t.Fatalf("one line per actor: %+v", got)
	}
	for _, l := range got {
		switch l.By {
		case "job.scan":
			if l.Counts["list"] != 4 || l.Counts["open"] != 1 || l.Bytes != 4 || l.Action != "" {
				t.Errorf("the scan's reads: %+v", l)
			}
		case c.ActorUnknown:
			if l.Counts["stat"] != 1 {
				t.Errorf("the unknown actor's reads: %+v", l)
			}
		}
	}
}

func TestCountedReadsAreWrittenAtClose(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.levels = Levels{Reads: ReadsCounted}
	r.fake.AddRoot(r.at("x"))
	_, _ = r.files.List(ctx, r.root)
	testkit.Must(t, r.log.Close())
	if got := ofOp(lines(t, r.dir), "reads"); len(got) != 1 || got[0].Counts["list"] != 1 {
		t.Errorf("at close: %+v", got)
	}
}

func TestTheLogRotatesKeepingTen(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.log.limit = 400
	// Each folder turns the files over once or twice, by how long the path of
	// the test's folder is: as many as pass Keep, and no more renames than that.
	for i := 0; i < 40 && r.log.rotations <= Keep; i++ {
		testkit.Must(t, r.files.MakeDir(ctx, r.at("d"+strings.Repeat("x", i%7)+string(rune('a'+i%26))+string(rune('a'+i/26)))))
	}
	if r.log.rotations <= Keep {
		t.Fatalf("%d rotations, want more than %d", r.log.rotations, Keep)
	}
	for i := range Keep {
		st, err := os.Stat(filepath.Join(r.dir, nameOf(i)))
		if err != nil || st.Size() > 400 {
			t.Fatalf("%s: %v %v", nameOf(i), st, err)
		}
	}
	if _, err := os.Stat(filepath.Join(r.dir, nameOf(Keep))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an eleventh file: %v", err)
	}
	all := lines(t, r.dir)
	for i := 1; i < len(all); i++ {
		if all[i].Seq != all[i-1].Seq+1 {
			t.Fatalf("a gap at %d: %d after %d", i, all[i].Seq, all[i-1].Seq)
		}
	}
	for i := range Keep {
		f, _ := os.Open(filepath.Join(r.dir, nameOf(i)))
		first := linesOf(t, f)
		f.Close()
		if i < Keep-1 && (len(first) == 0 || first[0].Op != "root") {
			t.Errorf("%s does not start with the root's line", nameOf(i))
		}
	}
}

func TestSeqCarriesOverARestart(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	testkit.Must(t, r.files.MakeDir(ctx, r.at("a")))
	testkit.Must(t, r.log.Close())
	again := NewLog(r.dir)
	files := Wrap(r.fake, again, Options{})
	testkit.Must(t, files.MakeDir(ctx, r.at("b")))
	testkit.Must(t, again.Close())
	all := lines(t, r.dir)
	last := all[len(all)-1]
	if last.Seq != all[len(all)-2].Seq+1 || last.Seq != 5 {
		t.Errorf("seq after a restart: %+v", all)
	}
}

// opOf names the op each method of contracts.Files is recorded under.
var opOf = map[string]string{
	"List": "list", "Stat": "stat", "Walk": "walk", "Open": "open", "ReadOrigin": "origin", "Watch": "watch",
	"HandOver": "hand-over", "MakeDir": "mkdir", "Rename": "rename", "CopyFile": "copy", "MoveFile": "move",
	"RemoveEmptyDir": "rmdir", "Trash": "trash", "Restore": "restore", "RestoreAll": "restore", "CreateNew": "create", "ReplaceOwn": "replace",
	"OpenWithSystem": "open-with", "Reveal": "reveal", "Icon": "icon",
}

// Every method of contracts.Files writes a line: a new one cannot skip the
// log.
func TestEveryMethodOfFilesIsRecorded(t *testing.T) {
	t.Parallel()
	iface := reflect.TypeFor[c.Files]()
	for i := range iface.NumMethod() {
		m := iface.Method(i)
		op, known := opOf[m.Name]
		if !known {
			t.Errorf("%s: not recorded by the decorator (add it, and its op here)", m.Name)
			continue
		}
		r := newRig(t)
		r.levels = Levels{Reads: ReadsEvery}
		reflect.ValueOf(r.files).MethodByName(m.Name).Call(argsFor(t, m.Type, r.at("a.png")))
		if len(ofOp(lines(t, r.dir), op)) == 0 {
			t.Errorf("%s: no %q line", m.Name, op)
		}
	}
}

// argsFor makes arguments of the types a method takes.
func argsFor(t *testing.T, fn reflect.Type, path string) []reflect.Value {
	t.Helper()
	ctxType := reflect.TypeFor[context.Context]()
	var args []reflect.Value
	for i := range fn.NumIn() {
		in := fn.In(i)
		switch {
		case in == ctxType:
			args = append(args, reflect.ValueOf(ctx))
		case in.Kind() == reflect.String:
			args = append(args, reflect.ValueOf(path))
		case in.Kind() == reflect.Slice && in.Elem().Kind() == reflect.String:
			args = append(args, reflect.ValueOf([]string{path}))
		case in.Kind() == reflect.Func:
			args = append(args, reflect.MakeFunc(in, func([]reflect.Value) []reflect.Value {
				var out []reflect.Value
				for j := range in.NumOut() {
					out = append(out, reflect.Zero(in.Out(j)))
				}
				return out
			}))
		default:
			args = append(args, reflect.Zero(in))
		}
	}
	return args
}

// The step line closes an action with its undo step, under its actor, and
// a change without an actor is written as unknown.
func TestTheStepLineAndTheUnknownActor(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	ac := c.WithActor(context.Background(), c.Actor{By: "ui.rename", Action: "a1-9"})
	testkit.Must(t, r.files.MakeDir(ac, r.at("x")))
	testkit.Must(t, r.log.Step(ac, 42))
	_ = r.files.MakeDir(context.Background(), r.at("y"))
	all := lines(t, r.dir)
	st := ofOp(all, "step")
	if len(st) != 1 || st[0].Step != 42 || st[0].By != "ui.rename" || st[0].Action != "a1-9" {
		t.Errorf("the step line: %+v", st)
	}
	if mk := ofOp(all, "mkdir"); len(mk) != 4 || mk[2].By != c.ActorUnknown || mk[2].Action != "" {
		t.Errorf("a change without an actor: %+v", mk)
	}
}

// The reads of one caller are counted together, whatever action each
// call was: a screen makes one of each.
func TestCountedReadsAreByCaller(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.levels = Levels{Reads: ReadsCounted}
	for i := range 3 {
		_, _ = r.files.List(c.WithActor(context.Background(), c.Actor{By: "ui.browse", Action: fmt.Sprint("a1-", i)}), r.root)
	}
	testkit.Must(t, r.log.Close())
	if got := ofOp(lines(t, r.dir), "reads"); len(got) != 1 || got[0].Counts["list"] != 3 || got[0].By != "ui.browse" {
		t.Errorf("one tally for the caller: %+v", got)
	}
}

func TestTheLogSaysWhenItCannotBeWrittenAndWhenItCanAgain(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	var told []bool
	r.log.OnState(func(writable bool) { told = append(told, writable) })
	r.put(t, "a.png", "a")
	if len(told) != 0 {
		t.Fatalf("told while it was writable: %v", told)
	}
	dir := r.log.dir
	unwritable(t, r)
	_ = r.files.MakeDir(ctx, r.at("x"))
	_ = r.files.MakeDir(ctx, r.at("y"))
	if got := r.log.Info(); got.Writable {
		t.Errorf("info: %+v", got)
	}
	r.log.mu.Lock()
	r.log.dir = dir
	r.log.mu.Unlock()
	testkit.Must(t, r.files.MakeDir(ctx, r.at("z")))
	if fmt.Sprint(told) != "[false true]" {
		t.Errorf("told %v, want once unwritable and once writable", told)
	}
}

func TestInfoSaysThePathTheSizeAndTheOlderFiles(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if got := r.log.Info(); got.Exists || got.Older != 0 || got.Path != filepath.Join(r.dir, FileName) || !got.Writable {
		t.Errorf("before the first line: %+v", got)
	}
	r.put(t, "a.png", "a")
	testkit.Must(t, os.WriteFile(filepath.Join(r.dir, nameOf(1)), []byte("{}\n"), 0o644))
	testkit.Must(t, os.WriteFile(filepath.Join(r.dir, nameOf(2)), []byte("{}\n"), 0o644))
	got := r.log.Info()
	if !got.Exists || got.Size == 0 || got.Older != 2 || got.Dir != r.dir {
		t.Errorf("info: %+v", got)
	}
}

// Taking many files out of the bin is one change with every path, as the
// trip there is; each file still has its own answer.
func TestRestoreAllIsOneChange(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.put(t, "a.png", "a")
	r.put(t, "b.png", "b")
	testkit.Must(t, r.files.Trash(ctx, []string{r.at("a.png"), r.at("b.png")}))
	errs := r.files.RestoreAll(ctx, []c.Binned{{Path: r.at("a.png")}, {Path: r.at("never.png")}, {Path: r.at("b.png")}})
	if len(errs) != 3 || errs[0] != nil || !errors.Is(errs[1], c.ErrNotInBin) || errs[2] != nil {
		t.Errorf("the answers: %v", errs)
	}
	got := ofOp(lines(t, r.dir), "restore")
	if len(got) != 2 || got[0].Phase != "begin" || len(got[0].Paths) != 3 || got[1].Err == "" {
		t.Errorf("the lines: %+v", got)
	}
}
