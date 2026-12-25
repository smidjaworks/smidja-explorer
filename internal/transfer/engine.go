package transfer

import (
	"context"
	"errors"
	"iter"
	"path/filepath"
	"slices"
	"sync"
	"time"

	c "reflib/internal/contracts"
)

var (
	ErrUnknown     = errors.New("no such transfer")
	ErrNotAsking   = errors.New("the transfer is not asking")
	ErrReplaceOff  = errors.New("replacing needs deleting switched on")
	ErrBadChoice   = errors.New("not a choice")
	errNothingLeft = errors.New("nothing failed")
)

// keepEnded is how many ended transfers are kept, for Retry and the list.
const keepEnded = 8

// emitEvery is the least time between two progress events of a transfer.
const emitEvery = 100 * time.Millisecond

// Engine runs the transfers one after another. Create it with New.
type Engine struct {
	disk    c.Files
	appRun  *c.Run // gives a transfer its action when the request names none
	lib     Library
	changed func(State) // told of every change, at most every emitEvery
	// holdAgain is how often a held transfer asks again: holdEvery, less
	// in a test.
	holdAgain time.Duration
	// sending is held from a state's snapshot to the end of its changed
	// call, so the states leave in the order they were made.
	sending sync.Mutex

	mu   sync.Mutex
	next int64
	jobs []*job
	wake chan struct{}
	stop context.CancelFunc
	done chan struct{}
}

// job is a transfer and what its run needs.
type job struct {
	State
	answers chan Choice // the owner's answer while Asking
	cancel  chan struct{}
	ended   chan struct{} // closed once it ended and the library was told
	once    sync.Once
	all     Choice // the answer for every clash after, once "do the same" was ticked
	clashes int    // counted when planned
	asked   int
	// asking is the Seq of the clash that waits for its answer, 0 when none
	// does: an answer is taken once, and only for the clash it was given
	// for. Guarded by e.mu.
	asking  int
	emitted time.Time
	below   []string        // the folders below Dest the run made or put files in, parents first
	seen    map[string]bool // below, by c.PathKey
	made    map[string]bool // the source folders whose folder at the destination was made, by c.PathKey
	done    []Done          // what it copied, moved and made, in order
	// taken are the folders a move took file by file, parents first, those
	// of the request included. Guarded by e.mu.
	taken []Taken
}

// went is how many files and whole folders it copied or moved.
func (j *job) went() int {
	n := 0
	for _, d := range j.done {
		if d.From != "" {
			n++
		}
	}
	return n
}

// New starts the engine's goroutine; Close ends it.
func New(disk c.Files, run *c.Run, lib Library, changed func(State)) *Engine {
	ctx, stop := context.WithCancel(context.Background())
	e := &Engine{disk: disk, appRun: run, lib: lib, changed: changed, holdAgain: holdEvery, wake: make(chan struct{}, 1), stop: stop, done: make(chan struct{})}
	go e.loop(ctx)
	return e
}

// Close stops the transfer that runs, leaving what it finished, and ends
// the engine.
func (e *Engine) Close() {
	e.mu.Lock()
	for _, j := range e.jobs {
		j.stopIt()
	}
	e.mu.Unlock()
	e.stop()
	<-e.done
}

// Start queues a transfer and returns its ID.
func (e *Engine) Start(r Request) int64 {
	e.mu.Lock()
	e.next++
	j := &job{
		State:   State{ID: e.next, Request: r, Phase: Waiting, Started: time.Now()},
		taken:   slices.Clone(r.Taken),
		answers: make(chan Choice, 1), cancel: make(chan struct{}), ended: make(chan struct{}),
	}
	e.jobs = append(e.jobs, j)
	s := j.snapshot()
	e.mu.Unlock()
	e.changed(s)
	select {
	case e.wake <- struct{}{}:
	default:
	}
	return s.ID
}

// AwaitUndoing waits for the transfers that undo or do again a step, so the
// step before it finds the files where it left them; ctx or the engine's
// end ends the wait.
func (e *Engine) AwaitUndoing(ctx context.Context) error {
	e.mu.Lock()
	var waits []chan struct{}
	for _, j := range e.jobs {
		if j.Undoing {
			waits = append(waits, j.ended)
		}
	}
	e.mu.Unlock()
	for _, ended := range waits {
		select {
		case <-ended:
		case <-e.done:
			return c.ErrCancelled
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

// States are the transfers waiting, running and lately ended.
func (e *Engine) States() []State {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]State, 0, len(e.jobs))
	for _, j := range e.jobs {
		out = append(out, j.snapshot())
	}
	return out
}

// Answer goes on after the clash numbered seq (Clash.Seq). all applies it
// to every clash after. A second answer to the same clash, or one to a
// clash that was already answered, is ErrNotAsking: it never reaches the
// clash after it.
func (e *Engine) Answer(ctx context.Context, id int64, seq int, choice Choice, all bool) error {
	if choice != Skip && choice != KeepBoth && choice != Replace {
		return ErrBadChoice
	}
	if choice == Replace && !e.lib.MayReplace(ctx) {
		return ErrReplaceOff
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	j := e.find(id)
	if j == nil {
		return ErrUnknown
	}
	if j.Phase != Asking || j.asking == 0 || j.asking != seq {
		return ErrNotAsking
	}
	j.asking = 0
	if all {
		j.all = choice
	}
	select {
	case j.answers <- choice:
	default:
	}
	return nil
}

// Cancel stops a transfer: one waiting never starts, one running stops
// after the part of a file it is at, which is then not left behind.
func (e *Engine) Cancel(id int64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	j := e.find(id)
	if j == nil {
		return ErrUnknown
	}
	j.stopIt()
	return nil
}

// Retry starts again with what failed in an ended transfer. Folders that
// could not be made are made only for files to go into.
func (e *Engine) Retry(id int64) (int64, error) {
	e.mu.Lock()
	j := e.find(id)
	if j == nil {
		e.mu.Unlock()
		return 0, ErrUnknown
	}
	r := Request{Op: j.Op, Dest: j.Dest}
	r.Kind, r.Args, r.Of, r.Actor.By, r.Ahead = j.Kind, j.Args, j.Of, j.Actor.By, j.Ahead
	r.Undoing, r.Step, r.Back, r.Again = j.Undoing, j.Step, j.Back, true
	failed, taken := slices.Clone(j.Failed), slices.Clone(j.taken)
	e.mu.Unlock()
	planRetry(&r, failed) // thousands may have failed: the lock is not held for it
	r.Taken = takenAbove(taken, r.Sources)
	if len(r.Sources) == 0 {
		return 0, errNothingLeft
	}
	return e.Start(r), nil
}

// planRetry has r try again what failed: each file or folder
// to where it was to go. One below a folder that failed too goes with it. A
// folder that was to be made for the files is made first again, never taken
// as a source.
func planRetry(r *Request, failed []Failure) {
	sources := map[string]bool{}
	for _, f := range failed {
		if !f.Make && f.Code != CodeIntoItself {
			sources[c.PathKey(f.Path)] = true
		}
	}
	for _, f := range failed {
		if f.Make {
			r.Dirs = append(r.Dirs, f.To)
			continue
		}
		if f.Code == CodeIntoItself || belowOne(f.Path, sources) {
			continue
		}
		r.Sources = append(r.Sources, f.Path)
		r.To = append(r.To, f.To)
	}
}

// foldersAbove are the keys (c.PathKey) of the folders above the path, the
// nearest first.
func foldersAbove(path string) iter.Seq[string] {
	return func(yield func(string) bool) {
		at := c.PathKey(path)
		for up := filepath.Dir(at); up != at; at, up = up, filepath.Dir(up) {
			if !yield(up) {
				return
			}
		}
	}
}

// takenAbove are the folders of taken that a source is or lies in, each once.
func takenAbove(taken []Taken, sources []string) []Taken {
	wanted := map[string]bool{} // the sources and every folder above one
	for _, src := range sources {
		wanted[c.PathKey(src)] = true
		for up := range foldersAbove(src) {
			if wanted[up] {
				break // and those above it
			}
			wanted[up] = true
		}
	}
	var out []Taken
	for _, d := range taken {
		if key := c.PathKey(d.From); wanted[key] {
			delete(wanted, key)
			out = append(out, d)
		}
	}
	return out
}

// belowOne says whether the path lies below one of the folders, by their keys.
func belowOne(path string, folders map[string]bool) bool {
	for up := range foldersAbove(path) {
		if folders[up] {
			return true
		}
	}
	return false
}

func (e *Engine) find(id int64) *job {
	for _, j := range e.jobs {
		if j.ID == id {
			return j
		}
	}
	return nil
}

func (j *job) stopIt() { j.once.Do(func() { close(j.cancel) }) }

func (j *job) stopped() bool {
	select {
	case <-j.cancel:
		return true
	default:
		return false
	}
}

// snapshot is a copy the caller may keep. The caller holds e.mu.
func (j *job) snapshot() State {
	s := j.State
	s.Sources = slices.Clone(s.Sources)
	s.To = slices.Clone(s.To)
	s.Failed = slices.Clone(s.Failed)
	if s.Clash != nil {
		cl := *s.Clash
		s.Clash = &cl
	}
	return s
}

// update changes a job's state and tells the UI: at once for a new phase,
// otherwise at most every emitEvery. The states are sent in the order they
// were made, whichever goroutine made them; changed is not called under
// e.mu, so it may take its time without holding up the engine's calls.
func (e *Engine) update(j *job, change func(s *State)) {
	e.sending.Lock()
	defer e.sending.Unlock()
	e.mu.Lock()
	was, held := j.Phase, j.Held
	change(&j.State)
	now := time.Now()
	send := j.Phase != was || j.Held != held || now.Sub(j.emitted) >= emitEvery
	var s State
	if send {
		j.emitted = now
		s = j.snapshot()
	}
	e.mu.Unlock()
	if send {
		e.changed(s)
	}
}

// loop runs the waiting transfers in turn.
func (e *Engine) loop(ctx context.Context) {
	defer close(e.done)
	for {
		if j := e.nextWaiting(); j != nil {
			e.run(ctx, j)
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-e.wake:
		}
	}
}

// nextWaiting takes the first waiting transfer, and forgets the oldest
// ended ones.
func (e *Engine) nextWaiting() *job {
	e.mu.Lock()
	defer e.mu.Unlock()
	ended := 0
	for i := len(e.jobs) - 1; i >= 0; i-- {
		if p := e.jobs[i].Phase; p == Finished || p == Cancelled {
			if ended++; ended > keepEnded {
				e.jobs = slices.Delete(e.jobs, i, i+1)
			}
		}
	}
	for _, j := range e.jobs {
		if j.Phase == Waiting {
			return j
		}
	}
	return nil
}
