package app

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// scanEvery is the shortest time between two progress events of one walk.
const scanEvery = 250 * time.Millisecond

// settleTime is how long a watched folder must be quiet before its changes
// are listed (ADR 0037).
const settleTime = 2 * time.Second

// Scans walks library folders in the background, one at a time, and then
// watches each, listing again what changes. The zero value is not usable;
// call NewScans.
type Scans struct {
	scan    *index.Scanner
	watcher index.Watcher
	// Emit sends the events of the walks and of what they changed. nil sends nothing.
	Emit Emit
	// Settle is how long a watched folder must be quiet before its changes
	// are listed.
	Settle time.Duration
	// Found is told what a walk or a refresh listed: the root with
	// everything below it (dirs nil), or those folders. nil tells no one.
	Found func(ctx context.Context, root string, dirs []c.DirID)
	// Problems is told of each walk that found its folder missing or
	// failed. nil tells no one.
	Problems *Problems
	// Line is the scans' line of the Queue. nil reports to no one.
	Line *JobLine

	work sync.Mutex // one walk or one refresh at a time

	mu       sync.Mutex
	waiting  []string                  // folders still to walk, in order
	status   map[string]api.ScanStatus // by path key; no entry means not walked in this run
	watches  map[string]watching       // by path key
	running  string                    // path key of the walk in progress
	added    int                       // files the watches added since the line's pass began
	cancel   context.CancelFunc        // stops that walk
	busy     bool                      // the goroutine is alive
	stopped  bool
	rev      int64    // of library.scan
	dirRevs  sequence // of dirs.changed
	fileRevs sequence // of files.changed
	done     sync.WaitGroup
}

func NewScans(scan *index.Scanner, watcher index.Watcher) *Scans {
	return &Scans{
		scan: scan, watcher: watcher, Settle: settleTime,
		status: map[string]api.ScanStatus{}, watches: map[string]watching{},
	}
}

// Queue asks for a walk of each folder. A folder already waiting or being
// walked is not queued twice.
func (s *Scans) Queue(paths ...string) {
	s.mu.Lock()
	var events []api.ScanStatus
	for _, path := range paths {
		key := c.PathKey(path)
		if st := s.status[key].State; st == api.ScanWaiting || st == api.ScanScanning {
			continue
		}
		s.waiting = append(s.waiting, path)
		events = append(events, s.set(path, api.ScanWaiting, index.Progress{}))
	}
	start := !s.busy && !s.stopped && len(s.waiting) > 0
	if start {
		s.busy = true
		s.done.Add(1)
	}
	s.mu.Unlock()
	s.send(events...) // before the walk starts, which sends its own
	if start {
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

// set records a folder's state and returns the event that says so. The
// caller holds the lock.
func (s *Scans) set(path, state string, p index.Progress) api.ScanStatus {
	s.rev++
	st := api.ScanStatus{Rev: api.Rev{Rev: s.rev}, Path: path, State: state, Folders: p.Folders, Files: p.Files}
	s.status[c.PathKey(path)] = st
	return st
}

func (s *Scans) send(events ...api.ScanStatus) {
	if s.Emit == nil {
		return
	}
	for _, e := range events {
		s.Emit(api.EvLibraryScan, e)
	}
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
	ctx, s.cancel = context.WithCancel(c.Acting(context.Background(), c.ByScan, api.JobScan)) // a walk is a pass of the job
	s.running = c.PathKey(path)
	return path, ctx, true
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
		s.cancel()
		s.running, s.cancel = "", nil
		s.mu.Unlock()
	}
}

// walk scans one folder with everything below it, keeps its status, and
// watches it once it has been walked.
func (s *Scans) walk(ctx context.Context, path string) {
	s.progress(path, api.ScanScanning, index.Progress{})
	sent := throttle{every: scanEvery, last: time.Now()}
	s.lineStarts(path)
	s.work.Lock()
	p, err := s.scan.ScanTree(ctx, path, func(p index.Progress) {
		if sent.due(false) {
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
		s.changed(nil, true)
		s.found(ctx, path, nil)
		s.arm(path, p)
	case errors.Is(err, context.Canceled):
		// Dropped or stopped: there is nothing to say about it.
	case errors.Is(err, index.ErrRootUnreadable):
		s.Problems.Add(api.ProblemScan, api.ScanMissing, path)
		s.progress(path, api.ScanMissing, p)
	default:
		log.Printf("scan of %s: %v", path, err)
		s.Problems.Add(api.ProblemScan, api.ScanFailed, path)
		s.progress(path, api.ScanFailed, p)
	}
}

func (s *Scans) found(ctx context.Context, root string, dirs []c.DirID) {
	if s.Found != nil {
		s.Found(ctx, root, dirs)
	}
}

// progress records and sends a state, unless the folder was dropped meanwhile.
func (s *Scans) progress(path, state string, p index.Progress) {
	s.mu.Lock()
	if _, known := s.status[c.PathKey(path)]; !known {
		s.mu.Unlock()
		return
	}
	event := s.set(path, state, p)
	s.mu.Unlock()
	s.send(event)
}
