package audit

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	c "reflib/internal/contracts"
)

// ReadLevel is how reads are recorded (ADR 0050 §4).
type ReadLevel string

const (
	ReadsOff     ReadLevel = "off"     // not at all: the default
	ReadsCounted ReadLevel = "counted" // one line a minute per actor that read
	ReadsEvery   ReadLevel = "every"   // a line for every read, for finding a fault
)

// Levels is what the settings say is recorded besides the changes, which
// always are.
type Levels struct {
	Reads ReadLevel
}

// Root is a library folder: a path inside it is written relative to it,
// with its ID.
type Root struct {
	ID   int64
	Path string
}

// Options tell the decorator what it cannot know itself. Each may be nil.
type Options struct {
	// Levels is read at every read; nil records no reads.
	Levels func() Levels
	// Roots are the library folders, read at most every rootsEvery.
	Roots func() []Root
	// Own are the app's own folders, the data folder and the models folder
	// (ADR 0050 §6): what happens only inside them is not recorded. Read at
	// most every rootsEvery.
	Own func() []string
}

// rootsEvery is how long the roots and the app's folders are kept before
// they are asked for again.
const rootsEvery = 10 * time.Second

// Wrap is files with every change recorded in lg before and after it, and
// the reads as the levels say. A change whose begin line cannot be written
// is refused with contracts.ErrAuditUnwritten and does not happen.
func Wrap(files c.Files, lg *Log, opt Options) c.Files {
	return &audited{inner: files, log: lg, opt: opt}
}

// audited is the decorator Wrap makes.
type audited struct {
	inner c.Files
	log   *Log
	opt   Options

	mu      sync.Mutex
	asked   time.Time
	roots   []Root
	own     []string
	caught  bool
	unnamed map[string]bool // the ops seen without an actor, said once each in reflib.log
}

// at is the paths one call names.
type at struct {
	path     string
	paths    []string
	from, to string
	// handedOff says the call changes nothing itself: a file opened with
	// another program, a file or folder shown in the file manager. What is
	// changed there next is not the app's.
	handedOff bool
}

// all is every path of a.
func (a at) all() []string {
	out := append([]string(nil), a.paths...)
	for _, p := range []string{a.path, a.from, a.to} {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// folders are the roots and the app's own folders, asked for again when
// they are older than rootsEvery.
func (w *audited) folders() ([]Root, []string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.caught && w.log.now().Sub(w.asked) < rootsEvery {
		return w.roots, w.own
	}
	w.roots, w.own = nil, nil
	if w.opt.Roots != nil {
		w.roots = w.opt.Roots()
	}
	if w.opt.Own != nil {
		w.own = w.opt.Own()
	}
	w.asked, w.caught = w.log.now(), true
	return w.roots, w.own
}

// recordOf is the record of a call by the actor of ctx, or nil when every
// path it names is inside the app's own folders.
func (w *audited) recordOf(ctx context.Context, op string, a at) *record {
	roots, own := w.folders()
	if ownOnly(a.all(), own, roots) {
		return nil
	}
	actor := w.actorOf(ctx, op)
	r := &record{Op: op, Area: AreaOwner, By: actor.By, Action: actor.Action, Job: actor.Job}
	root, ok := rootOf(a.all(), roots)
	rel := func(p string) string { return p }
	if ok {
		r.Root, r.rootPath = root.ID, root.Path
		rel = func(p string) string { return relative(root.Path, p) }
	}
	r.Path, r.From, r.To = rel(a.path), rel(a.from), rel(a.to)
	for _, p := range a.paths {
		r.Paths = append(r.Paths, rel(p))
	}
	return r
}

// ownOnly says whether every path is the app's own: inside one of its
// own folders, and not inside a library folder that lies within that
// folder. Where a library folder and the data or models folder overlap,
// the innermost decides: the owner's pictures in a library folder inside
// the data folder are logged; the data folder inside a library folder
// stays the app's own.
func ownOnly(paths []string, own []string, roots []Root) bool {
	if len(paths) == 0 {
		return false
	}
	for _, p := range paths {
		if deepest(p, own) <= deepestRoot(p, roots) {
			return false
		}
	}
	return true
}

// deepest is the length of the longest folder that holds p; 0 for none.
func deepest(p string, folders []string) int {
	n := 0
	for _, f := range folders {
		if f != "" && c.Within(p, f) {
			n = max(n, len(f))
		}
	}
	return n
}

// deepestRoot is deepest over the library folders.
func deepestRoot(p string, roots []Root) int {
	n := 0
	for _, r := range roots {
		if r.Path != "" && c.Within(p, r.Path) {
			n = max(n, len(r.Path))
		}
	}
	return n
}

// rootOf is the innermost library folder that holds every path.
func rootOf(paths []string, roots []Root) (Root, bool) {
	var best Root
	found := false
	for _, r := range roots {
		if len(paths) > 0 && everyWithin(paths, r.Path) && (!found || len(r.Path) > len(best.Path)) {
			best, found = r, true
		}
	}
	return best, found
}

func everyWithin(paths []string, root string) bool {
	for _, p := range paths {
		if !c.Within(p, root) {
			return false
		}
	}
	return true
}

// relative is p from root; p itself when it cannot be said.
func relative(root, p string) string {
	if p == "" {
		return ""
	}
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return p
	}
	return rel
}

// change runs do between a begin line and an end line. A begin that
// cannot be written refuses the change; an end that cannot is logged.
// sync flushes the log to disk at once, for the trash and restore. The
// paths are noted as changed by the app, unless a only hands them off.
func (w *audited) change(ctx context.Context, op string, a at, sync bool, do func() (int64, error)) error {
	r := w.recordOf(ctx, op, a)
	if r == nil {
		_, err := do()
		return err
	}
	w.changing(a)
	begin := *r
	begin.Phase = phaseBegin
	if err := w.log.put(&begin, sync); err != nil {
		logger.Warn("refused", "op", op, "err", err)
		return fmt.Errorf("%s: %w (%w)", op, c.ErrAuditUnwritten, err)
	}
	start := time.Now()
	size, err := do()
	w.changing(a) // a long copy: its own from its end too
	end := *r
	end.Phase, end.Size, end.Begin = phaseEnd, size, begin.Seq
	end.Result, end.Err = outcome(err)
	ms := time.Since(start).Milliseconds()
	end.Ms = &ms
	if lerr := w.log.put(&end, sync); lerr != nil {
		logger.Error("write the end", "op", op, "err", lerr)
	}
	return err
}

// changing notes the paths of a call as changed by the app now, so a
// listing that finds the change does not take it for another program's.
func (w *audited) changing(a at) {
	if !a.handedOff {
		w.log.own.touch(a.all(), w.log.now())
	}
}

// read runs do and records it as the levels say.
func (w *audited) read(ctx context.Context, op string, a at, do func() (int64, error)) error {
	level := w.level()
	if level != ReadsEvery && level != ReadsCounted {
		_, err := do()
		return err
	}
	r := w.recordOf(ctx, op, a)
	if r == nil {
		_, err := do()
		return err
	}
	start := time.Now()
	size, err := do()
	if level == ReadsCounted {
		actor, _ := c.ActorOf(ctx)
		var opened int64
		if op == "open" {
			opened = size
		}
		w.log.count(actor, op, opened)
		return err
	}
	r.Phase, r.Size = phaseRead, size
	r.Result, r.Err = outcome(err)
	ms := time.Since(start).Milliseconds()
	r.Ms = &ms
	if lerr := w.log.put(r, false); lerr != nil {
		logger.Error("write a line", "op", op, "err", lerr)
	}
	return err
}

// level is the read level the settings say now.
func (w *audited) level() ReadLevel {
	if w.opt.Levels == nil {
		return ReadsOff
	}
	return w.opt.Levels().Reads
}

// put writes one record under the lock.
func (l *Log) put(r *record, sync bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.write(r, sync)
}

// actorOf is the actor ctx names. A call that names none is recorded as
// unknown, and said once per op in reflib.log, so the caller is found.
func (w *audited) actorOf(ctx context.Context, op string) c.Actor {
	a, ok := c.ActorOf(ctx)
	if ok {
		return a
	}
	w.mu.Lock()
	first := !w.unnamed[op]
	if w.unnamed == nil {
		w.unnamed = map[string]bool{}
	}
	w.unnamed[op] = true
	w.mu.Unlock()
	if first {
		logger.Warn("a change without an actor", "op", op)
	}
	return a
}
