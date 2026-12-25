package scans

import (
	"context"
	"errors"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// ScanEvery is the shortest time between two progress events of one walk.
const ScanEvery = 250 * time.Millisecond

// settleTime is how long a watched folder must be quiet before its changes
// are listed (ADR 0037).
const settleTime = 2 * time.Second

// Scans walks library folders in the background, one at a time, and then
// watches each, listing again what changes. The zero value is not usable;
// call NewScans.
type Scans struct {
	scan    *index.Scanner
	watcher index.Watcher
	appRun  *c.Run // names the action of each walk and of each watch in the file log
	// Emit sends the events of the walks and of what they changed. nil sends nothing.
	Emit event.Emit
	// Settle is how long a watched folder must be quiet before its changes
	// are listed.
	Settle time.Duration
	// onFound is told what a walk or a refresh listed (OnFound).
	onFound event.Hooks[listed]
	// Problems is told of each walk that found its folder missing or
	// failed. nil tells no one.
	Problems *job.Problems
	// Line is the scans' line of the Queue. nil reports to no one.
	Line *job.JobLine
	// Hides says a folder is marked NSFW and hidden in the window now: its
	// state is kept and not sent. nil hides none.
	Hides func(path string) bool

	work sync.Mutex // one walk or one refresh at a time

	mu       sync.Mutex
	waiting  []string                  // folders still to walk, in order
	status   map[string]api.ScanStatus // by path key; no entry means not walked in this run
	watches  map[string]watching       // by path key
	running  string                    // path key of the walk in progress
	again    bool                      // the folder being walked was asked for meanwhile: it is walked once more
	walked   map[string]bool           // by path key: walked once in this run, so a change it sees is not at start-up
	added    int                       // files the watches added since the line's pass began
	cancel   context.CancelFunc        // stops that walk
	busy     bool                      // the goroutine is alive
	stopped  bool
	revs     event.Sequence // of library.scan; taken before mu
	dirRevs  event.Sequence // of dirs.changed
	fileRevs event.Sequence // of files.changed
	done     sync.WaitGroup
}

func NewScans(scan *index.Scanner, watcher index.Watcher, run *c.Run) *Scans {
	return &Scans{
		scan: scan, watcher: watcher, appRun: run, Settle: settleTime,
		status: map[string]api.ScanStatus{}, watches: map[string]watching{}, walked: map[string]bool{},
	}
}

// Queue asks for a walk of each folder. A folder already waiting is not
// queued twice; one being walked is walked once more after it, since what
// changed (what the scans leave out, hidden files) may touch the folders the
// walk has passed.
func (s *Scans) Queue(paths ...string) {
	for _, path := range paths {
		hidden := s.Hides != nil && s.Hides(path) // asked before the lock
		s.revs.Send(s.emit(), api.EvLibraryScan, func(rev api.Rev) (any, bool) {
			s.mu.Lock()
			defer s.mu.Unlock()
			switch s.status[c.PathKey(path)].State {
			case api.ScanWaiting:
				return nil, false
			case api.ScanScanning:
				s.again = true
				return nil, false
			}
			s.waiting = append(s.waiting, path)
			return s.set(path, api.ScanWaiting, index.Progress{}, rev), !hidden
		})
	}
	s.mu.Lock()
	start := !s.busy && !s.stopped && len(s.waiting) > 0
	if start {
		s.busy = true
		s.done.Add(1)
	}
	s.mu.Unlock()
	if start { // after the events of the queue: the walk sends its own
		go s.run()
	}
}

// Drop forgets a folder: it leaves the queue, its walk stops, and so does
// its watch.
func (s *Scans) Drop(path string) {
	key := c.PathKey(path)
	s.mu.Lock()
	kept := s.waiting[:0]
	for _, w := range s.waiting {
		if c.PathKey(w) != key {
			kept = append(kept, w)
		}
	}
	s.waiting = kept
	if s.running == key && s.cancel != nil {
		s.cancel()
		s.again = false
	}
	delete(s.status, key)
	w, on := s.watches[key]
	delete(s.watches, key)
	s.mu.Unlock()
	if on {
		w.stop()
	}
}

// Status is how far a folder is. The zero value means it was not walked in
// this run of the app.
func (s *Scans) Status(path string) api.ScanStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status[c.PathKey(path)]
}

// Wait returns when nothing is queued or running.
func (s *Scans) Wait() { s.done.Wait() }

// Stop ends the walk in progress and every watch, starts nothing more, and
// waits for them.
func (s *Scans) Stop() {
	s.mu.Lock()
	s.stopped = true
	if s.cancel != nil {
		s.cancel()
	}
	all := s.watches
	s.watches = map[string]watching{}
	s.mu.Unlock()
	for _, w := range all {
		w.stop()
	}
	s.done.Wait()
}

// set records a folder's state and returns the event that says so, with
// the revision the sequence gave it. The caller holds the lock.
func (s *Scans) set(path, state string, p index.Progress, rev api.Rev) api.ScanStatus {
	st := api.ScanStatus{Rev: rev, Path: path, State: state, Folders: p.Folders, Files: p.Files}
	s.status[c.PathKey(path)] = st
	return st
}

// emit is where library.scan goes: Emit, or nowhere. The state is kept
// either way, so a sequence that sends nothing still records it.
func (s *Scans) emit() event.Emit {
	if s.Emit != nil {
		return s.Emit
	}
	return func(string, any) {}
}

// next takes the first waiting folder, or reports that there is none.
func (s *Scans) next() (path string, ctx context.Context, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || len(s.waiting) == 0 {
		s.busy = false
		s.watchingLocked()
		return "", nil, false
	}
	path, s.waiting = s.waiting[0], s.waiting[1:]
	ctx, s.cancel = context.WithCancel(s.appRun.Acting(context.Background(), c.ByScan, api.JobScan)) // a walk is a pass of the job
	s.running = c.PathKey(path)
	how := c.SeenAtStart
	if s.walked[s.running] {
		how = c.SeenByAgain
	}
	s.walked[s.running] = true
	return path, c.SeeingBy(ctx, how), true
}

func (s *Scans) run() {
	defer s.done.Done()
	for {
		path, ctx, ok := s.next()
		if !ok {
			return
		}
		s.walk(ctx, path)
		s.mu.Lock()
		again := s.again && !s.stopped
		s.cancel()
		s.running, s.cancel, s.again = "", nil, false
		s.mu.Unlock()
		if again {
			s.Queue(path)
		}
	}
}

// walk scans one folder with everything below it, keeps its status, and
// watches it once it has been walked.
func (s *Scans) walk(ctx context.Context, path string) {
	s.progress(path, api.ScanScanning, index.Progress{})
	sent := event.Throttle{Every: ScanEvery, Last: time.Now()}
	s.lineStarts(path)
	s.work.Lock()
	p, err := s.scan.ScanTree(ctx, path, func(p index.Progress) {
		if sent.Due(false) {
			s.progress(path, api.ScanScanning, p)
			s.lineFound(p)
		}
	})
	s.work.Unlock()
	s.lineFound(p)
	s.Line.End(err)
	switch {
	case err == nil:
		s.progress(path, api.ScanReady, p)
		s.Changed(nil, true)
		s.found(ctx, path, nil)
		s.arm(path, p)
	case errors.Is(err, context.Canceled):
		// Dropped or stopped: there is nothing to say about it.
	case errors.Is(err, index.ErrRootUnreadable):
		s.Problems.Add(api.ProblemScan, api.ScanMissing, path)
		s.progress(path, api.ScanMissing, p)
	default:
		logger.Error("scan failed", "path", path, "err", err)
		s.Problems.Add(api.ProblemScan, api.ScanFailed, path)
		s.progress(path, api.ScanFailed, p)
	}
}

func (s *Scans) found(ctx context.Context, root string, dirs []c.DirID) {
	s.onFound.Call(listed{Ctx: ctx, Root: root, Dirs: dirs})
}

// OnFound has f told what each walk or refresh listed: the root with
// everything below it (dirs nil), or those folders; ctx is the walk's.
// Every f added is told, in the order they were added.
func (s *Scans) OnFound(f func(ctx context.Context, root string, dirs []c.DirID)) {
	s.onFound.Add(func(l listed) { f(l.Ctx, l.Root, l.Dirs) })
}

// progress records and sends a state, unless the folder was dropped meanwhile.
func (s *Scans) progress(path, state string, p index.Progress) {
	hidden := s.Hides != nil && s.Hides(path)
	s.revs.Send(s.emit(), api.EvLibraryScan, func(rev api.Rev) (any, bool) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, known := s.status[c.PathKey(path)]; !known {
			return nil, false
		}
		return s.set(path, state, p, rev), !hidden
	})
}

// listed is what a walk or a refresh listed: the root with everything
// below it (Dirs nil), or those folders. Ctx is the walk's, which ends
// when the folder is dropped or the app stops.
type listed struct {
	Ctx  context.Context
	Root string
	Dirs []c.DirID
}
