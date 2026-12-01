package app

import (
	"context"
	"errors"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// The thumbnail backlog: every image in the library folders gets its normal
// thumbnail and its probe, in the background, through the job queue. What
// is on screen does not wait for it; the thumbnail route makes that at once
// (ADR 0026). The backlog stops for the owner's pause, for the governor,
// after a write to a store failed, and while the worker is away: starting,
// starting again after a crash, or failed. A worker that rests is not away:
// the backlog's next request starts it again (ADR 0040).

// backlogBatch is how many jobs one Take hands out. A Take sorts the whole
// queue, so it is not done for every file.
const backlogBatch = 16

// backlogPlaces is how many backlog jobs are with the worker at once. Of
// the thumbnails' turns (worker.MaxInFlight less the preview lane) it
// leaves some for the screen, which goes first. One job takes about 37 ms
// of the worker; five at once give about 120 a second (docs/measured-targets.md).
const backlogPlaces = 5

// backlogRetry is how long a job that failed for a passing reason waits.
const backlogRetry = time.Minute

// backlogIdle is how long background work waits before it looks again
// after a passing error, or while the governor holds heavy work.
const backlogIdle = time.Second

// progressEvery is the shortest time between two jobs.progress events.
const progressEvery = 250 * time.Millisecond

var thumbJobs = []c.JobKind{c.JobThumbnail}

// errWorkerGone says the worker stopped answering while a job was with it.
var errWorkerGone = errors.New("the worker is not running")

// errStopped says a write failed under a job, and the backlog stopped.
var errStopped = errors.New("a write failed; the backlog stopped")

// Backlog runs the thumbnail jobs. The zero value is not usable; call
// NewBacklog.
type Backlog struct {
	lib    c.Library
	thumbs *Thumbs
	ready  func() bool // whether the worker takes requests: it answers, or it rests and one wakes it
	places int         // jobs with the worker at once
	// Skip leaves out a file by its name: the excluded names. nil skips none. Set it before Start.
	Skip func(name string) bool
	// ShowHidden says whether hidden and system files get thumbnails. nil
	// says no. Set it before Start.
	ShowHidden func() bool
	// Emit sends background.state. nil sends nothing.
	Emit Emit
	// Line is the thumbnails' line of the Queue, which sends jobs.progress.
	// nil reports to no one. Set it before Start.
	Line *JobLine
	// Fault says whether an error of a store is a failed write that stops
	// the backlog: api.ReasonDiskFull, api.ReasonWriteFailed, or "" for an
	// error that may pass. nil stops for none.
	Fault func(error) string
	// Problems is told of each file whose thumbnail failed. nil tells no one.
	Problems *Problems
	// RefillDone is called once the queue is empty after a refill. nil
	// calls nothing. Set it before Start.
	RefillDone func()
	// Heavy adds the heavy work's hold and the owner's override to
	// background.state: the governor's Fill. nil adds nothing. Set it
	// before Start.
	Heavy func(*api.BackgroundState)

	wake      chan struct{}
	life      group    // the loop
	stateRevs sequence // of background.state

	mu       sync.Mutex
	paused   bool            // by the owner
	kinds    map[string]bool // paused by the owner one by one
	held     string          // by the governor: why, or empty
	stopped  string          // by a failed write: its reason, or empty
	damaged  bool            // library.db is damaged: nothing ends it but a start with a whole file
	finished int             // jobs done since the queue was last empty
	refill   bool            // the queue holds a refill after the thumbnail settings changed
}

func NewBacklog(lib c.Library, thumbs *Thumbs, ready func() bool) *Backlog {
	return &Backlog{
		lib: lib, thumbs: thumbs, ready: ready, places: backlogPlaces, Fault: WriteFault,
		wake: make(chan struct{}, 1),
	}
}

// Start starts the loop. What an earlier run left running was put back
// when library.db was opened (contracts.JobQueue.ResetRunning).
func (b *Backlog) Start() { b.life.Go(b.loop) }

// Stop ends the loop and waits for the jobs with the worker.
func (b *Backlog) Stop() { b.life.Stop() }

// Hold holds the backlog for the governor's reason, or lets it go on when
// reason is empty. The owner's pause stays as it is either way.
func (b *Backlog) Hold(reason string) {
	if swap(&b.mu, &b.held, reason) {
		b.changed()
	}
}

// TryAgain lets the backlog go on after a failed write stopped it.
func (b *Backlog) TryAgain() {
	if swap(&b.mu, &b.stopped, "") {
		log.Printf("backlog: trying the writes again")
		b.changed()
	}
}

// Damaged stops the background work for good in this run: library.db is
// damaged (board 44). Try again does not end it.
func (b *Backlog) Damaged() {
	if swap(&b.mu, &b.damaged, true) {
		log.Printf("backlog: stopped, library.db is damaged")
		b.changed()
	}
}

// swap sets *field to v under mu and reports whether that changed it.
func swap[T comparable](mu *sync.Mutex, field *T, v T) bool {
	mu.Lock()
	defer mu.Unlock()
	changed := *field != v
	*field = v
	return changed
}

// WriteFault is the reason a failed write of a store stops the backlog, or
// "" for an error that may pass.
func WriteFault(err error) string {
	switch sqlitedb.FaultOf(err) {
	case sqlitedb.DiskFull:
		return api.ReasonDiskFull
	case sqlitedb.WriteFailed:
		return api.ReasonWriteFailed
	default:
		return ""
	}
}

// stop stops the backlog when err is a failed write, and says whether it
// was one.
func (b *Backlog) stop(err error) bool {
	if b.Fault == nil || err == nil {
		return false
	}
	reason := b.Fault(err)
	if reason == "" {
		return false
	}
	if swap(&b.mu, &b.stopped, reason) {
		log.Printf("backlog: stopped, %s: %v", reason, err)
		b.changed()
	}
	return true
}

// changed reports a change of pause, hold or stop, and wakes the loop.
func (b *Backlog) changed() {
	b.sendBackground()
	b.progress(true)
	b.Kick()
}

// Kick tells the loop that there may be new jobs.
func (b *Backlog) Kick() {
	select {
	case b.wake <- struct{}{}:
	default:
	}
}

// Pause holds the backlog, or lets it go on. What is on screen is made all
// the same.
func (b *Backlog) Pause(on bool) {
	if swap(&b.mu, &b.paused, on) {
		b.changed()
	}
}

func (b *Backlog) loop(ctx context.Context) {
	for b.waitTurn(ctx) {
		batch, err := b.lib.Take(ctx, thumbJobs, backlogBatch)
		switch {
		case err != nil:
			if ctx.Err() == nil && !b.stop(err) {
				log.Printf("backlog: %v", err)
			}
			b.sleep(ctx, backlogIdle)
		case len(batch) == 0:
			b.Line.End(nil) // the pass, if one ran
			b.sleep(ctx, 0) // until a kick
		default:
			b.Line.Start(0)
			b.run(c.Acting(ctx, c.ByThumbnail, api.JobThumbnail), batch) // a batch is a pass of the job
			b.progress(false)
		}
	}
}

// waitTurn returns when the backlog may run: not paused, and the worker
// takes requests. It returns false once Stop was called. It waits for a
// kick: each change of pause, hold or stop kicks the loop, and so does each
// change of the worker's state (WorkerHost.Changed).
func (b *Backlog) waitTurn(ctx context.Context) bool {
	for {
		if ctx.Err() != nil {
			return false
		}
		if !b.thumbsHeld() && b.ready() {
			return true
		}
		if !b.sleep(ctx, 0) {
			return false
		}
	}
}

// sleep waits for a kick, for d when it is not zero, or for Stop; it
// returns false for Stop.
func (b *Backlog) sleep(ctx context.Context, d time.Duration) bool {
	var timeout <-chan time.Time
	if d > 0 {
		timer := time.NewTimer(d)
		defer timer.Stop()
		timeout = timer.C
	}
	select {
	case <-ctx.Done():
		return false
	case <-b.wake:
	case <-timeout:
	}
	return true
}

// Held says whether background work is held: by the owner's pause, by the
// governor or after a failed write.
func (b *Backlog) Held() bool { return b.isPaused() }

func (b *Backlog) isPaused() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.pausedLocked()
}

// pausedLocked is isPaused; the caller holds mu.
func (b *Backlog) pausedLocked() bool {
	return b.paused || b.held != "" || b.stopped != "" || b.damaged
}

// run hands a batch to the worker, places jobs at a time. A pause, a stop
// or a worker that went away ends it early: the jobs not started go back
// as they were, and those that were with a worker that went away are
// treated as a crash (contracts.JobQueue.RequeueAfterCrash).
func (b *Backlog) run(ctx context.Context, batch []c.Job) {
	todo := make(chan c.Job, len(batch))
	for _, j := range batch {
		todo <- j
	}
	var lost atomic.Bool
	var wg sync.WaitGroup
	for range min(b.places, len(batch)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.work(ctx, todo, &lost)
		}()
	}
	wg.Wait()
	close(todo)
	b.putBack(todo, lost.Load())
}

// work runs the jobs of a batch one after another until there are none,
// or until it should stop; a job not started stays in todo.
func (b *Backlog) work(ctx context.Context, todo chan c.Job, lost *atomic.Bool) {
	for {
		var j c.Job
		select {
		case j = <-todo:
		default:
			return
		}
		if ctx.Err() != nil || b.thumbsHeld() || lost.Load() {
			todo <- j // there is room: it was just taken out
			return
		}
		switch err := b.one(ctx, j); {
		case errors.Is(err, errWorkerGone):
			lost.Store(true)
			return
		case errors.Is(err, errStopped):
			todo <- j // put back, to run again after Try again
			return
		}
	}
}

// putBack returns the jobs that were not started, then answers a worker
// that went away.
func (b *Backlog) putBack(todo <-chan c.Job, lost bool) {
	ctx := context.Background() // Stop may have cancelled the loop's
	var left []c.JobID
	for j := range todo {
		left = append(left, j.ID)
	}
	if err := b.lib.Release(ctx, left); err != nil {
		log.Printf("backlog: %v", err)
	}
	if lost {
		if err := b.lib.RequeueAfterCrash(ctx, thumbJobs); err != nil {
			log.Printf("backlog: %v", err)
		}
	}
}
