package app

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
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
	g.Halt()
	g.wg.Wait()
}

// Halt cancels the context and starts nothing more, without waiting: the
// app's end halts every part at once, so their work winds down together,
// then waits for each in order with Stop. It may be called more than once.
func (g *group) Halt() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopped = true
	g.init()
	g.cancel()
}

// periodic is a job that runs a task on a schedule until Stop: first
// after first, then every after each run ends, and at once at each kick.
// A job embeds it and is a Job by it; the zero value is not usable, call
// newPeriodic.
type periodic struct {
	kind         string
	first, every time.Duration
	run          func(ctx context.Context)
	wake         chan struct{}
	g            group
	started      atomic.Bool
}

func newPeriodic(kind string, first, every time.Duration, run func(ctx context.Context)) periodic {
	return periodic{kind: kind, first: first, every: every, run: run, wake: make(chan struct{}, 1)}
}

// Kind names the job (Job).
func (p *periodic) Kind() string { return p.kind }

// Start begins the schedule. Only the first Start does anything, and none
// after Stop.
func (p *periodic) Start() {
	if p.started.Swap(true) {
		return
	}
	p.g.Go(func(ctx context.Context) { repeat(ctx, p.first, p.every, p.wake, p.run) })
}

// Kick has the task run now, whatever the schedule says. It never blocks.
func (p *periodic) Kick() { kick(p.wake) }

// Stop cancels the context run gets and waits for a run under way. It may
// be called before Start and more than once.
func (p *periodic) Stop() { p.g.Stop() }

// Halt cancels the context run gets, without waiting.
func (p *periodic) Halt() { p.g.Halt() }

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

// jobLoop is the loop of a background job: its kind, its life, and the
// wake that kicks tell it by. A kick while the loop works waits for it;
// more kicks meanwhile are one. A job embeds it and is a Job by it; the
// zero value is not usable, call newLoop. (Not named loop: the jobs' loop
// methods are.)
type jobLoop struct {
	kind string
	run  func(ctx context.Context)
	wake chan struct{}
	life group
	// started says Start ran: a second one starts no second loop.
	started atomic.Bool
}

// newLoop is the loop of the job of a kind, which Start runs as run.
func newLoop(kind string, run func(ctx context.Context)) jobLoop {
	return jobLoop{kind: kind, run: run, wake: make(chan struct{}, 1)}
}

// Kind names the job (Job).
func (l *jobLoop) Kind() string { return l.kind }

// Start runs the loop on a goroutine of its own. Only the first Start does
// anything, and none after Stop.
func (l *jobLoop) Start() {
	if !l.started.Swap(true) {
		l.start(l.run)
	}
}

// Kick wakes the loop. It never blocks.
func (l *jobLoop) Kick() { kick(l.wake) }

// Stop ends the loop and waits for it. It may be called before Start and
// more than once.
func (l *jobLoop) Stop() { l.life.Stop() }

// Halt ends the loop's context without waiting; Stop waits for it.
func (l *jobLoop) Halt() { l.life.Halt() }

// start runs run as the loop, on a goroutine of its own, none after Stop.
func (l *jobLoop) start(run func(ctx context.Context)) { l.life.Go(run) }

// woke is what ended a wait.
type woke int

const (
	wokeStop woke = iota // ctx ended
	wokeKick
	wokeTime // the time ran out
)

// await waits for d, a kick or ctx to end; d <= 0 waits for a kick alone.
func (l *jobLoop) await(ctx context.Context, d time.Duration) woke {
	var timeout <-chan time.Time
	if d > 0 {
		timer := time.NewTimer(d)
		defer timer.Stop()
		timeout = timer.C
	}
	select {
	case <-ctx.Done():
		return wokeStop
	case <-l.wake:
		return wokeKick
	case <-timeout:
		return wokeTime
	}
}

// wait is await reporting false once ctx ended.
func (l *jobLoop) wait(ctx context.Context, d time.Duration) bool { return l.await(ctx, d) != wokeStop }

// kicked says whether a kick waits, and leaves it waiting.
func (l *jobLoop) kicked() bool {
	select {
	case <-l.wake:
		l.Kick()
		return true
	default:
		return false
	}
}

// kick sends a wake unless one waits already. It never blocks.
func kick(wake chan<- struct{}) {
	select {
	case wake <- struct{}{}:
	default:
	}
}

// heavyHeld says why heavy work is held now, or "": the owner's pause or a
// light hold (held; nil holds never), then the governor's heavy class (nil
// holds never).
func heavyHeld(held func() bool, g c.Governor) string {
	if held != nil && held() {
		return api.ReasonUserPause
	}
	if g == nil {
		return ""
	}
	if a, why := g.Allow(c.WorkHeavy); a == c.AllowPaused {
		return why
	}
	return ""
}

// throttle says when something reported often is due again: at most once
// every every, unless forced. The zero value is due at once; set last to
// wait a whole every first. It is safe for concurrent use.
type throttle struct {
	Every time.Duration
	mu    sync.Mutex
	Last  time.Time
}

// Due reports whether it is time, and if so starts the next wait.
func (t *throttle) Due(force bool) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if !force && now.Sub(t.Last) < t.Every {
		return false
	}
	t.Last = now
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

// Send makes the event with the next revision and sends it through emit.
// build reports false to Send nothing, and the revision is then not used.
// A nil emit sends nothing. build must not call last.
func (s *sequence) Send(emit Emit, name string, build func(rev api.Rev) (any, bool)) {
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

// Last is the revision of the Last event sent: what a call that reads the
// same state returns with it.
func (s *sequence) Last() api.Rev {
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

// endsWith is ctx ended also when other ends; stop releases it.
func endsWith(ctx, other context.Context) (context.Context, func()) {
	both, cancel := context.WithCancel(ctx)
	unhook := context.AfterFunc(other, cancel)
	return both, func() {
		unhook()
		cancel()
	}
}
