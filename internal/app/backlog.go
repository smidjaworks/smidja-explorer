package app

import (
	"context"
	"errors"
	"log"
	"sync"
	"sync/atomic"
	"time"

	c "reflib/internal/contracts"
)

// The thumbnail backlog: every image in the library folders gets its normal
// thumbnail and its probe, in the background, through the job queue. What
// is on screen does not wait for it; the thumbnail route makes that at once
// (ADR 0026). The backlog stops for the owner's pause, and while the worker
// is not answering.

// backlogBatch is how many jobs one Take hands out. A Take sorts the whole
// queue, so it is not done for every file.
const backlogBatch = 16

// backlogRetry is how long a job that failed for a passing reason waits.
const backlogRetry = time.Minute

// backlogIdle is how often a backlog that waits for the worker looks again.
const backlogIdle = time.Second

// progressEvery is the shortest time between two jobs.progress events.
const progressEvery = 250 * time.Millisecond

var thumbJobs = []c.JobKind{c.JobThumbnail}

// errWorkerGone says the worker stopped answering while a job was with it.
var errWorkerGone = errors.New("the worker is not running")

// Backlog runs the thumbnail jobs. The zero value is not usable; call
// NewBacklog.
type Backlog struct {
	lib    c.Library
	thumbs *Thumbs
	ready  func() bool // whether the worker answers
	places int         // jobs with the worker at once
	// Emit sends jobs.progress and background.state. nil sends nothing.
	Emit Emit

	wake chan struct{}
	quit chan struct{}
	done chan struct{}
	once sync.Once

	mu       sync.Mutex
	paused   bool   // by the owner
	held     string // by the governor: why, or empty
	finished int    // jobs done since the queue was last empty
	rev      int64  // of jobs.progress
	bgRev    int64  // of background.state
	sent     time.Time
}

func NewBacklog(lib c.Library, thumbs *Thumbs, ready func() bool) *Backlog {
	return &Backlog{
		lib: lib, thumbs: thumbs, ready: ready, places: 2,
		wake: make(chan struct{}, 1), quit: make(chan struct{}), done: make(chan struct{}),
	}
}

// Start puts back what an earlier run left running and starts the loop.
func (b *Backlog) Start(ctx context.Context) {
	if err := b.lib.ResetRunning(ctx); err != nil {
		log.Printf("backlog: %v", err)
	}
	go b.loop()
}

// Stop ends the loop and waits for the jobs with the worker.
func (b *Backlog) Stop() {
	b.once.Do(func() { close(b.quit) })
	<-b.done
}

// Hold holds the backlog for the governor's reason, or lets it go on when
// reason is empty. The owner's pause stays as it is either way.
func (b *Backlog) Hold(reason string) {
	b.mu.Lock()
	changed := b.held != reason
	b.held = reason
	b.mu.Unlock()
	if changed {
		b.sendBackground()
		b.progress(true)
		b.Kick()
	}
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
	b.mu.Lock()
	changed := b.paused != on
	b.paused = on
	b.mu.Unlock()
	if changed {
		b.sendBackground()
		b.progress(true)
		b.Kick()
	}
}

func (b *Backlog) loop() {
	defer close(b.done)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-b.quit
		cancel()
	}()
	for b.waitTurn() {
		batch, err := b.lib.Take(ctx, thumbJobs, backlogBatch)
		switch {
		case err != nil:
			if ctx.Err() == nil {
				log.Printf("backlog: %v", err)
			}
			b.sleep(backlogIdle)
		case len(batch) == 0:
			b.progress(true)
			b.sleep(0) // until a kick
		default:
			b.run(ctx, batch)
			b.progress(false)
		}
	}
}

// waitTurn returns when the backlog may run: not paused, and the worker
// answers. It returns false once Stop was called.
func (b *Backlog) waitTurn() bool {
	for {
		select {
		case <-b.quit:
			return false
		default:
		}
		if !b.isPaused() && b.ready() {
			return true
		}
		if !b.sleep(backlogIdle) {
			return false
		}
	}
}

// sleep waits for a kick, for d when it is not zero, or for Stop; it
// returns false for Stop.
func (b *Backlog) sleep(d time.Duration) bool {
	var timeout <-chan time.Time
	if d > 0 {
		timer := time.NewTimer(d)
		defer timer.Stop()
		timeout = timer.C
	}
	select {
	case <-b.quit:
		return false
	case <-b.wake:
	case <-timeout:
	}
	return true
}

func (b *Backlog) isPaused() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.paused || b.held != ""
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
		if ctx.Err() != nil || b.isPaused() || lost.Load() {
			todo <- j // there is room: it was just taken out
			return
		}
		if errors.Is(b.one(ctx, j), errWorkerGone) {
			lost.Store(true)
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
