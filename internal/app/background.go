package app

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
)

// group runs goroutines under one context until Stop, which cancels it and
// waits for them. The zero value is ready; a group stopped once starts
// nothing more.
type group struct {
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	stopped bool
	wg      sync.WaitGroup
}

// init makes the context on first use. The caller holds mu.
func (g *group) init() {
	if g.ctx == nil {
		g.ctx, g.cancel = context.WithCancel(context.Background())
	}
}

// enter counts one more piece of work, which must call wg.Done, and gives
// it the group's context; ok is false after Stop, and nothing is counted.
func (g *group) enter() (ctx context.Context, ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.stopped {
		return nil, false
	}
	g.init()
	g.wg.Add(1)
	return g.ctx, true
}

// Go runs f on a goroutine of its own, under the group's context. It runs
// nothing after Stop and then returns false.
func (g *group) Go(f func(ctx context.Context)) bool {
	ctx, ok := g.enter()
	if ok {
		go func() {
			defer g.wg.Done()
			f(ctx)
		}()
	}
	return ok
}

// Do runs f on the caller's goroutine, under the group's context and
// counted among its work, so Stop waits for it as for the goroutines. It
// runs nothing after Stop and then returns false.
func (g *group) Do(f func(ctx context.Context)) bool {
	ctx, ok := g.enter()
	if ok {
		defer g.wg.Done()
		f(ctx)
	}
	return ok
}

// Wait returns once every goroutine started so far has returned.
func (g *group) Wait() { g.wg.Wait() }

// Stop cancels the context and waits for the goroutines. It may be called
// more than once, and before anything ran.
func (g *group) Stop() {
	g.mu.Lock()
	g.stopped = true
	g.init()
	g.cancel()
	g.mu.Unlock()
	g.wg.Wait()
}

// periodic runs a task in the background on a schedule until Stop. The
// zero value is ready.
type periodic struct {
	g       group
	started atomic.Bool
}

// Start runs run first after first, then every after each run ends, and at
// once at each wake (nil wakes never). Only the first Start does anything,
// and none after Stop.
func (p *periodic) Start(first, every time.Duration, wake <-chan struct{}, run func(ctx context.Context)) {
	if p.started.Swap(true) {
		return
	}
	p.g.Go(func(ctx context.Context) { repeat(ctx, first, every, wake, run) })
}

// Stop cancels the context run gets and waits for a run under way. It may
// be called before Start and more than once.
func (p *periodic) Stop() { p.g.Stop() }

// repeat is the loop of periodic.
func repeat(ctx context.Context, first, every time.Duration, wake <-chan struct{}, run func(ctx context.Context)) {
	timer := time.NewTimer(first)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-wake:
			timer.Stop()
		case <-timer.C:
		}
		run(ctx)
		timer.Reset(every)
	}
}

// throttle says when something reported often is due again: at most once
// every every, unless forced. The zero value is due at once; set last to
// wait a whole every first. It is safe for concurrent use.
type throttle struct {
	every time.Duration
	mu    sync.Mutex
	last  time.Time
}

// due reports whether it is time, and if so starts the next wait.
func (t *throttle) due(force bool) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if !force && now.Sub(t.last) < t.every {
		return false
	}
	t.last = now
	return true
}

// sequence numbers the events of one name. Each event is made and sent
// under one lock, with the next revision: an event read from older state
// never carries a later revision than one read after it, and the events
// leave in the order of their revisions. The UI keeps the event with the
// highest revision (ADR 0019), so it is never left showing an older state.
// The zero value is ready.
type sequence struct {
	mu  sync.Mutex
	rev int64
}

// send makes the event with the next revision and sends it through emit.
// build reports false to send nothing, and the revision is then not used.
// A nil emit sends nothing. build must not call last.
func (s *sequence) send(emit Emit, name string, build func(rev api.Rev) (any, bool)) {
	if emit == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	event, ok := build(api.Rev{Rev: s.rev + 1})
	if !ok {
		return
	}
	s.rev++
	emit(name, event)
}

// last is the revision of the last event sent: what a call that reads the
// same state returns with it.
func (s *sequence) last() api.Rev {
	s.mu.Lock()
	defer s.mu.Unlock()
	return api.Rev{Rev: s.rev}
}

// turn waits while held says the work is held, nil holding never; false
// once ctx ends. The light background jobs (sources, merge) take a turn
// before each chunk.
func turn(ctx context.Context, held func() bool) bool {
	for held != nil && held() {
		if !sleep(ctx, backlogIdle) {
			return false
		}
	}
	return ctx.Err() == nil
}

// sleep waits for d or for ctx to end; false when it ended.
func sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
