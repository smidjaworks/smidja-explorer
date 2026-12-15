package extensions

import (
	"context"
	"sync"
	"sync/atomic"

	"reflib/internal/app/job"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The extensions' background lines, of whichever hook point: a manager
// starts and stops one line an extension as the extensions change (a line
// whose plan is the same goes on undisturbed), and wakes them when files
// may have become due. What a line does is its own (backgroundline.go,
// previewline.go).

// lines are the background lines of one hook point, by extension, and what
// wakes their manager: wake to look at the extensions again, due to wake
// the lines. Make one with newLines.
type lines struct {
	what string // for the log
	// wanted are the extensions whose line should run now, by ID; run is
	// one's line, until ctx ends, wake having it look for files at once.
	wanted func(ctx context.Context) (map[string]linePlan, error)
	run    func(ctx context.Context, p linePlan, wake <-chan struct{})

	life  job.Group // the manager and the lines; its stop ends them all
	start sync.Once
	wake  chan struct{}
	due   chan struct{}
	held  atomic.Pointer[func() bool]
	// looked is told of each look at the extensions after a kick, with the
	// lines it started: the tests wait on it, not on a time. nil is told
	// nothing. Set before the job starts.
	looked func(started int)
	// running are the lines by extension ID; only the manager touches it.
	running map[string]*lineRun
}

// lineRun is one extension's line running.
type lineRun struct {
	key    string // what it was started for (linePlan.key)
	cancel context.CancelFunc
	done   chan struct{}
	wake   chan struct{}
}

// linePlan is an extension whose line should run, as it runs.
type linePlan struct {
	e   c.Extension
	m   extensions.Manifest
	key string // what of it the line goes by: a change starts its line again
}

// newLines are the lines of what, none running yet.
func newLines(what string, wanted func(context.Context) (map[string]linePlan, error), run func(context.Context, linePlan, <-chan struct{})) lines {
	return lines{what: what, wanted: wanted, run: run, wake: make(chan struct{}, 1), due: make(chan struct{}, 1)}
}

// useHold has the lines held while held says so.
func (l *lines) useHold(held func() bool) { l.held.Store(&held) }

// isHeld says whether the lines are held now.
func (l *lines) isHeld() bool {
	held := l.held.Load()
	return held != nil && *held != nil && (*held)()
}

// begin starts the manager, once.
func (l *lines) begin() { l.start.Do(func() { l.life.Go(l.manage) }) }

// manage starts and stops the lines as the extensions change, until ctx
// ends.
func (l *lines) manage(ctx context.Context) {
	l.running = map[string]*lineRun{}
	l.reconcile(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-l.wake:
			started := l.reconcile(ctx)
			if l.looked != nil {
				l.looked(started)
			}
		case <-l.due:
			for _, f := range l.running {
				wakeUp(f.wake)
			}
		}
	}
}

// reconcile stops the lines no longer wanted or wanted otherwise and
// starts those missing; the others go on as they were. It returns how many
// it started.
func (l *lines) reconcile(ctx context.Context) (started int) {
	want, err := l.wanted(ctx)
	if err != nil {
		if ctx.Err() == nil {
			logger.Error("read the extensions' background lines", "lines", l.what, "err", err)
		}
		return 0
	}
	for id, f := range l.running {
		if p, ok := want[id]; !ok || p.key != f.key {
			f.cancel()
			<-f.done
			delete(l.running, id)
		}
	}
	for id, p := range want {
		if _, ok := l.running[id]; !ok {
			l.startLine(ctx, p)
			started++
		}
	}
	return started
}

// startLine starts the line of p under ctx.
func (l *lines) startLine(ctx context.Context, p linePlan) {
	lctx, cancel := context.WithCancel(ctx)
	f := &lineRun{key: p.key, cancel: cancel, done: make(chan struct{}), wake: make(chan struct{}, 1)}
	if !l.life.Go(func(context.Context) {
		defer close(f.done)
		l.run(lctx, p, f.wake)
	}) {
		cancel()
		return
	}
	l.running[p.e.ID] = f
}

// wakeUp sends a wake on w unless one waits. It never blocks.
func wakeUp(w chan struct{}) {
	select {
	case w <- struct{}{}:
	default:
	}
}
