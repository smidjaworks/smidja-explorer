package transfer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
)

// fakeLib records what the library was told.
type fakeLib struct {
	mu       sync.Mutex
	replace  bool
	moved    [][2]string
	dirs     [][2]string
	held     []string
	resumed  []string
	replaced []string
	landed   []string
	below    []string
	tidied   []string
	bin      string
	refuse   map[string]bool // names the recycle bin refuses
	refused  func()          // called as it refuses one; nil does nothing
	landErrs []error         // ctx.Err() as each Landed was called
	finished []Done
	arrived  []Done
	parts    map[string][]string // what Parts says, by the leads' keys
	holdFor  int                 // how many times Held says the work waits
	made     []dirMade
	copies   [][2]string // what CopyStayed was told
	ended    []endedCall
	// followErrs are ctx.Err() as each call that follows a change of the
	// disk was made.
	followErrs []error
}

// dirMade is what DirMade was told, and endedCall what Ended was.
type dirMade struct {
	from, to string
	made     bool
}

type endedCall struct {
	r      Request
	done   int
	failed bool
}

func (l *fakeLib) DirMade(ctx context.Context, from, to string, made bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.followErrs = append(l.followErrs, ctx.Err())
	l.made = append(l.made, dirMade{from, to, made})
}

func (l *fakeLib) CopyStayed(_ context.Context, from, to string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.copies = append(l.copies, [2]string{from, to})
}

func (l *fakeLib) Parts(context.Context, []string) map[string][]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.parts
}

func (l *fakeLib) Arrived(_ context.Context, _ Request, d Done) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.arrived = append(l.arrived, d)
}

func (l *fakeLib) Held(Request) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.holdFor > 0 {
		l.holdFor--
		return "game"
	}
	return ""
}

func (l *fakeLib) FileMoved(ctx context.Context, from, to string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.followErrs = append(l.followErrs, ctx.Err())
	l.moved = append(l.moved, [2]string{from, to})
	return nil
}

func (l *fakeLib) DirMoved(ctx context.Context, from, to string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.followErrs = append(l.followErrs, ctx.Err())
	l.dirs = append(l.dirs, [2]string{from, to})
	return nil
}

func (l *fakeLib) Hold(path string) func(string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.held = append(l.held, path)
	return func(now string) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.resumed = append(l.resumed, now)
	}
}

func (l *fakeLib) MayReplace(context.Context) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.replace
}

// Replace takes the file away as the recycle bin would.
func (l *fakeLib) Replace(ctx context.Context, path string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.followErrs = append(l.followErrs, ctx.Err())
	if l.refuse[filepath.Base(path)] {
		if l.refused != nil {
			l.refused()
		}
		return errors.New("the recycle bin refuses it")
	}
	l.replaced = append(l.replaced, path)
	return os.Rename(path, filepath.Join(l.bin, filepath.Base(path)))
}

func (l *fakeLib) Landed(ctx context.Context, dest string, below []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.landErrs = append(l.landErrs, ctx.Err())
	l.landed = append(l.landed, dest)
	l.below = append(l.below, below...)
}

func (l *fakeLib) Finished(_ context.Context, _ int64, _ Request, done []Done) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.finished = append(l.finished, done...)
}

func (l *fakeLib) Ended(r Request, done int, failed bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ended = append(l.ended, endedCall{r, done, failed})
}

func (l *fakeLib) Tidied(ctx context.Context, removed []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.followErrs = append(l.followErrs, ctx.Err())
	l.tidied = append(l.tidied, removed...)
}

type rig struct {
	t    *testing.T
	root string
	src  string
	dest string
	disk *platformtest.Fake
	lib  *fakeLib
	e    *Engine

	mu   sync.Mutex
	sent []State // every state the engine told, in order
}

func newRig(t *testing.T) *rig {
	root := t.TempDir()
	r := &rig{
		t: t, root: root, src: filepath.Join(root, "src"), dest: filepath.Join(root, "dest"),
		disk: platformtest.NewFake(), lib: &fakeLib{bin: filepath.Join(root, "bin")},
	}
	for _, d := range []string{r.src, r.dest, r.lib.bin} {
		testkit.Must(t, os.MkdirAll(d, 0o755))
	}
	r.e = New(r.disk, c.NewRun(time.Now()), r.lib, func(s State) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.sent = append(r.sent, s)
	})
	t.Cleanup(r.e.Close)
	return r
}

func (r *rig) put(path, text string) string {
	r.t.Helper()
	testkit.Must(r.t, os.MkdirAll(filepath.Dir(path), 0o755))
	testkit.Must(r.t, os.WriteFile(path, []byte(text), 0o600))
	return path
}

func (r *rig) read(path string) string {
	r.t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(b)
}

// wait waits until the transfer's state passes the test.
// told waits until the engine has told a state of the transfer that ok
// takes, however briefly it lasted: a state a poll of States could miss.
func (r *rig) told(id int64, ok func(State) bool) State {
	r.t.Helper()
	deadline := time.Now().Add(testkit.Patience)
	for time.Now().Before(deadline) {
		r.mu.Lock()
		for _, s := range r.sent {
			if s.ID == id && ok(s) {
				r.mu.Unlock()
				return s
			}
		}
		r.mu.Unlock()
		time.Sleep(5 * time.Millisecond)
	}
	r.t.Fatalf("transfer %d was never told so: %+v", id, r.e.States())
	return State{}
}

func (r *rig) wait(id int64, ok func(State) bool) State {
	r.t.Helper()
	deadline := time.Now().Add(testkit.Patience)
	for time.Now().Before(deadline) {
		for _, s := range r.e.States() {
			if s.ID == id && ok(s) {
				return s
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.t.Fatalf("transfer %d did not get there: %+v", id, r.e.States())
	return State{}
}

// seq is the number of the clash the transfer asks about; 0 when none.
func (r *rig) seq(id int64) int {
	for _, s := range r.e.States() {
		if s.ID == id && s.Clash != nil {
			return s.Clash.Seq
		}
	}
	return 0
}

func ended(s State) bool  { return s.Phase == Finished || s.Phase == Cancelled }
func asking(s State) bool { return s.Phase == Asking }

func names(t *testing.T, dir string) string {
	t.Helper()
	var out []string
	testkit.Must(t, filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && p != dir {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return err
	}))
	sort.Strings(out)
	return strings.Join(out, " ")
}

func TestCopyFilesAndAFolder(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	r.put(filepath.Join(r.src, "set", "b.png"), "bb")
	r.put(filepath.Join(r.src, "set", "deep", "c.png"), "ccc")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a, filepath.Join(r.src, "set")}, Dest: r.dest})
	s := r.wait(id, ended)
	if s.Phase != Finished || s.Done != 3 || s.Files != 3 || s.Bytes != 6 || s.BytesDone != 6 || len(s.Failed) != 0 {
		t.Fatalf("after the copy: %+v", s)
	}
	if got := names(t, r.dest); got != "a.png set set/b.png set/deep set/deep/c.png" {
		t.Errorf("dest holds %s", got)
	}
	if got := names(t, r.src); got != "a.png set set/b.png set/deep set/deep/c.png" {
		t.Errorf("a copy changed the source: %s", got)
	}
	set := filepath.Join(r.dest, "set")
	if want := []string{set, filepath.Join(set, "deep")}; len(r.lib.landed) != 1 || r.lib.landed[0] != r.dest || !slices.Equal(r.lib.below, want) {
		t.Errorf("landed: %v, below it %v; want %v", r.lib.landed, r.lib.below, want)
	}
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	want := []Done{
		{From: a, To: filepath.Join(r.dest, "a.png")},
		{To: set, Dir: true},
		{From: filepath.Join(r.src, "set", "b.png"), To: filepath.Join(set, "b.png")},
		{To: filepath.Join(set, "deep"), Dir: true},
		{From: filepath.Join(r.src, "set", "deep", "c.png"), To: filepath.Join(set, "deep", "c.png")},
	}
	if !slices.Equal(r.lib.finished, want) {
		t.Errorf("finished with %+v, want %+v: the step of undo", r.lib.finished, want)
	}
}

func TestACopyIntoItsOwnFolderTakesAFreeName(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.dest, "a.png"), "a")
	set := filepath.Join(r.dest, "set.v2")
	r.put(filepath.Join(set, "b.png"), "b")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a, set}, Dest: r.dest})
	s := r.wait(id, ended)
	if s.Done != 2 || s.Skipped != 0 {
		t.Fatalf("after the copy: %+v", s)
	}
	if got := names(t, r.dest); got != "a (2).png a.png set.v2 set.v2 (2) set.v2 (2)/b.png set.v2/b.png" {
		t.Errorf("dest holds %s", got)
	}
}

func TestAClashAsksAndKeepBothForAll(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "new a")
	b := r.put(filepath.Join(r.src, "b.png"), "new b")
	r.put(filepath.Join(r.dest, "a.png"), "old a")
	r.put(filepath.Join(r.dest, "b.png"), "old b")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a, b}, Dest: r.dest})
	s := r.wait(id, asking)
	if s.Clash == nil || s.Clash.Name != "a.png" || s.Clash.KeepName != "a (2).png" || s.ClashesLeft != 1 ||
		s.Clash.Here.Size != 5 || s.Clash.Arriving.Size != 5 {
		t.Fatalf("the question: %+v %+v", s, s.Clash)
	}
	testkit.Must(t, r.e.Answer(context.Background(), id, r.seq(id), KeepBoth, true))
	s = r.wait(id, ended)
	if s.Done != 2 || r.read(filepath.Join(r.dest, "a.png")) != "old a" || r.read(filepath.Join(r.dest, "b (2).png")) != "new b" {
		t.Fatalf("after keep both: %+v, %s", s, names(t, r.dest))
	}
}

func TestReplaceNeedsTheSwitchAndGoesThroughTheLibrary(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "new")
	r.put(filepath.Join(r.dest, "a.png"), "old")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest})
	r.wait(id, asking)
	if err := r.e.Answer(context.Background(), id, r.seq(id), Replace, false); !errors.Is(err, ErrReplaceOff) {
		t.Fatalf("replace with deleting off: %v", err)
	}
	r.lib.mu.Lock()
	r.lib.replace = true
	r.lib.mu.Unlock()
	testkit.Must(t, r.e.Answer(context.Background(), id, r.seq(id), Replace, false))
	s := r.wait(id, ended)
	if s.Done != 1 || r.read(filepath.Join(r.dest, "a.png")) != "new" {
		t.Fatalf("after replace: %+v", s)
	}
	if len(r.lib.replaced) != 1 || r.read(filepath.Join(r.lib.bin, "a.png")) != "old" {
		t.Errorf("the old file did not go through Replace: %v", r.lib.replaced)
	}
}

// The file there is the arriving file itself, by another path (a hard link
// here; a junction or another spelling in use): Replace would send the
// source to the recycle bin, so it is refused.
func TestReplaceRefusesTheFileItself(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "mine")
	if err := os.Link(a, filepath.Join(r.dest, "a.png")); err != nil {
		t.Skipf("no hard links here: %v", err)
	}
	r.lib.mu.Lock()
	r.lib.replace = true
	r.lib.mu.Unlock()
	id := r.e.Start(Request{Op: Move, Sources: []string{a}, Dest: r.dest})
	r.wait(id, asking)
	testkit.Must(t, r.e.Answer(context.Background(), id, r.seq(id), Replace, false))
	s := r.wait(id, ended)
	if s.Done != 0 || len(s.Failed) != 1 || s.Failed[0].Code != CodeSameFile || r.read(a) != "mine" {
		t.Fatalf("after replace onto itself: %+v", s)
	}
	if len(r.lib.replaced) != 0 {
		t.Errorf("the file went to Replace: %v", r.lib.replaced)
	}
}

func TestSkipLeavesTheFileThere(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "new")
	r.put(filepath.Join(r.dest, "a.png"), "old")
	id := r.e.Start(Request{Op: Move, Sources: []string{a}, Dest: r.dest})
	r.wait(id, asking)
	testkit.Must(t, r.e.Answer(context.Background(), id, r.seq(id), Skip, false))
	s := r.wait(id, ended)
	if s.Skipped != 1 || s.Done != 0 || r.read(filepath.Join(r.dest, "a.png")) != "old" || r.read(a) != "new" {
		t.Fatalf("after skip: %+v", s)
	}
}

func TestMoveAFolderByOneRename(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set := filepath.Join(r.src, "set")
	r.put(filepath.Join(set, "b.png"), "b")
	r.put(filepath.Join(set, "deep", "c.png"), "c")
	id := r.e.Start(Request{Op: Move, Sources: []string{set}, Dest: r.dest})
	s := r.wait(id, ended)
	to := filepath.Join(r.dest, "set")
	if s.Done != 2 || names(t, r.dest) != "set set/b.png set/deep set/deep/c.png" || exists(set) {
		t.Fatalf("after the move: %+v, %s", s, names(t, r.dest))
	}
	if len(r.lib.dirs) != 1 || r.lib.dirs[0] != [2]string{set, to} || len(r.lib.moved) != 0 {
		t.Errorf("the library was told %v and %v", r.lib.dirs, r.lib.moved)
	}
	if len(r.lib.held) != 1 || r.lib.held[0] != set || len(r.lib.resumed) != 1 || r.lib.resumed[0] != to {
		t.Errorf("watches held %v, resumed %v", r.lib.held, r.lib.resumed)
	}
}

func TestMoveIntoAFolderOfTheSameNameMerges(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set := filepath.Join(r.src, "set")
	b := r.put(filepath.Join(set, "b.png"), "b")
	r.put(filepath.Join(set, "deep", "c.png"), "c")
	r.put(filepath.Join(r.dest, "set", "old.png"), "old")
	id := r.e.Start(Request{Op: Move, Sources: []string{set}, Dest: r.dest})
	s := r.wait(id, ended)
	if s.Done != 2 || names(t, r.dest) != "set set/b.png set/deep set/deep/c.png set/old.png" {
		t.Fatalf("after the move: %+v, %s", s, names(t, r.dest))
	}
	if exists(set) {
		t.Errorf("the emptied folder stayed: %s", names(t, set))
	}
	if len(r.lib.moved) != 2 || r.lib.moved[0][0] != b {
		t.Errorf("the library was told %v", r.lib.moved)
	}
	if want := []string{filepath.Join(set, "deep"), set}; !slices.Equal(r.lib.tidied, want) {
		t.Errorf("the library was told of the removed folders %v, want %v", r.lib.tidied, want)
	}
}

func TestAMoveLeavesAFolderThatStillHoldsAFile(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set := filepath.Join(r.src, "set")
	r.put(filepath.Join(set, "b.png"), "b")
	r.put(filepath.Join(set, "held.png"), "h")
	r.put(filepath.Join(r.dest, "set", "x.png"), "x")
	r.disk.FailCopy = map[string]error{"held.png": c.ErrInUse}
	id := r.e.Start(Request{Op: Move, Sources: []string{set}, Dest: r.dest})
	s := r.wait(id, ended)
	if s.Done != 1 || len(s.Failed) != 1 || s.Failed[0].Code != CodeInUse {
		t.Fatalf("after the move: %+v", s)
	}
	if got := names(t, set); got != "held.png" {
		t.Errorf("the source folder holds %q, want the held file", got)
	}
}

func TestIntoItselfFails(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set := filepath.Join(r.src, "set")
	r.put(filepath.Join(set, "b.png"), "b")
	id := r.e.Start(Request{Op: Move, Sources: []string{set}, Dest: filepath.Join(set)})
	s := r.wait(id, ended)
	if len(s.Failed) != 1 || s.Failed[0].Code != CodeIntoItself || s.Done != 0 {
		t.Fatalf("into itself: %+v", s)
	}
	id = r.e.Start(Request{Op: Copy, Sources: []string{r.src}, Dest: set})
	s = r.wait(id, ended)
	if len(s.Failed) != 1 || s.Failed[0].Code != CodeIntoItself {
		t.Fatalf("into a folder below it: %+v", s)
	}
}

func TestFailuresAreListedAndTriedAgain(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	held := r.put(filepath.Join(r.src, "held.png"), "h")
	r.disk.FailCopy = map[string]error{"held.png": c.ErrInUse}
	id := r.e.Start(Request{Op: Copy, Sources: []string{a, held}, Dest: r.dest, Of: "the first"})
	s := r.wait(id, ended)
	if s.Done != 1 || len(s.Failed) != 1 || s.Failed[0] != (Failure{Path: held, To: filepath.Join(r.dest, "held.png"), Code: CodeInUse}) || s.FilesDone != 2 {
		t.Fatalf("after the copy: %+v", s)
	}
	r.disk.FailCopy = nil
	again, err := r.e.Retry(id)
	testkit.Must(t, err)
	s = r.wait(again, ended)
	if s.Done != 1 || len(s.Sources) != 1 || s.Of != "the first" || r.read(filepath.Join(r.dest, "held.png")) != "h" {
		t.Fatalf("after trying again: %+v", s)
	}
}

func TestCancelWhileAskingStops(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "new")
	b := r.put(filepath.Join(r.src, "b.png"), "b")
	r.put(filepath.Join(r.dest, "a.png"), "old")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a, b}, Dest: r.dest})
	r.wait(id, asking)
	testkit.Must(t, r.e.Cancel(id))
	s := r.wait(id, ended)
	if s.Phase != Cancelled || exists(filepath.Join(r.dest, "b.png")) {
		t.Fatalf("after cancel: %+v, %s", s, names(t, r.dest))
	}
	if err := r.e.Answer(context.Background(), id, r.seq(id), Skip, false); !errors.Is(err, ErrNotAsking) {
		t.Errorf("an answer after the end: %v", err)
	}
}

// exists reports whether something is at path.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// Every call of a run names one actor: the request's, or a new action of
// the transfer job (ADR 0050).
func TestARunNamesItsActor(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	r.wait(r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest}), ended)
	undo := c.Actor{By: c.ByUndo, Action: "a1-5"}
	r.wait(r.e.Start(Request{Op: Move, Sources: []string{filepath.Join(r.dest, "a.png")}, To: []string{filepath.Join(r.src, "b.png")}, Actor: undo}), ended)
	actions := map[string]string{}
	for _, call := range r.disk.Calls {
		if !call.Named || call.Actor.Job != "transfer" {
			t.Fatalf("a call without the transfer's actor: %+v", call)
		}
		actions[call.Actor.Action] = call.Actor.By
	}
	if len(actions) != 2 || actions["a1-5"] != c.ByUndo {
		t.Errorf("the actions: %v", actions)
	}
}
