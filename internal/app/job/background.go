package job

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Group runs goroutines under one context until Stop, which cancels it and
// waits for them. The zero value is ready; a Group stopped once starts
// nothing more.
type Group struct {
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	stopped bool
	wg      sync.WaitGroup
}

// init makes the context on first use. The caller holds mu.
func (g *Group) init() {
	if g.ctx == nil {
		g.ctx, g.cancel = context.WithCancel(context.Background())
	}
}

// enter counts one more piece of work, which must call wg.Done, and gives
// it the group's context; ok is false after Stop, and nothing is counted.
func (g *Group) enter() (ctx context.Context, ok bool) {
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
func (g *Group) Go(f func(ctx context.Context)) bool {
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
func (g *Group) Do(f func(ctx context.Context)) bool {
	ctx, ok := g.enter()
	if ok {
		defer g.wg.Done()
		f(ctx)
	}
	return ok
}

// Wait returns once every goroutine started so far has returned.
func (g *Group) Wait() { g.wg.Wait() }

// Stop cancels the context and waits for the goroutines. It may be called
// more than once, and before anything ran.
func (g *Group) Stop() {
	g.Halt()
	g.wg.Wait()
}

// Halt cancels the context and starts nothing more, without waiting: the
// app's end halts every part at once, so their work winds down together,
// then waits for each in order with Stop. It may be called more than once.
func (g *Group) Halt() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopped = true
	g.init()
	g.cancel()
}

// Ending says Halt or Stop was called: the app closes, so what only tidies up
// after the work may be left.
func (g *Group) Ending() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.stopped
}

// Periodic is a job that runs a task on a schedule until Stop: first
// after first, then every after each run ends, and at once at each kick.
// A job embeds it and is a Job by it; the zero value is not usable, call
// NewPeriodic.
type Periodic struct {
	kind         string
	First, Every time.Duration
	run          func(ctx context.Context)
	wake         chan struct{}
	g            Group
	started      atomic.Bool
}

func NewPeriodic(kind string, first, every time.Duration, run func(ctx context.Context)) Periodic {
	return Periodic{kind: kind, First: first, Every: every, run: run, wake: make(chan struct{}, 1)}
}

// Kind names the job (Job).
func (p *Periodic) Kind() string { return p.kind }

// Start begins the schedule. Only the first Start does anything, and none
// after Stop.
func (p *Periodic) Start() {
	if p.started.Swap(true) {
		return
	}
	p.g.Go(func(ctx context.Context) { repeat(ctx, p.First, p.Every, p.wake, p.run) })
}

// Kick has the task run now, whatever the schedule says. It never blocks.
func (p *Periodic) Kick() { kick(p.wake) }

// Stop cancels the context run gets and waits for a run under way. It may
// be called before Start and more than once.
func (p *Periodic) Stop() { p.g.Stop() }

// Halt cancels the context run gets, without waiting.
func (p *Periodic) Halt() { p.g.Halt() }

// repeat is the loop of Periodic.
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

// Loop is the loop of a background job: its kind, its life, and the
// wake that kicks tell it by. A kick while the loop works waits for it;
// more kicks meanwhile are one. A job embeds it and is a Job by it; the
// zero value is not usable, call NewLoop.
type Loop struct {
	kind string
	run  func(ctx context.Context)
	Wake chan struct{}
	life Group
	// started says Start ran: a second one starts no second loop.
	started atomic.Bool
}

// NewLoop is the loop of the job of a kind, which Start runs as run.
func NewLoop(kind string, run func(ctx context.Context)) Loop {
	return Loop{kind: kind, run: run, Wake: make(chan struct{}, 1)}
}

// Kind names the job (Job).
func (l *Loop) Kind() string { return l.kind }

// Start runs the loop on a goroutine of its own. Only the first Start does
// anything, and none after Stop.
func (l *Loop) Start() {
	if !l.started.Swap(true) {
		l.start(l.run)
	}
}

// Kick wakes the loop. It never blocks.
func (l *Loop) Kick() { kick(l.Wake) }

// Stop ends the loop and waits for it. It may be called before Start and
// more than once.
func (l *Loop) Stop() { l.life.Stop() }

// Halt ends the loop's context without waiting; Stop waits for it.
func (l *Loop) Halt() { l.life.Halt() }

// start runs run as the loop, on a goroutine of its own, none after Stop.
func (l *Loop) start(run func(ctx context.Context)) { l.life.Go(run) }

// Woke is what ended a wait.
type Woke int

const (
	WokeStop Woke = iota // ctx ended
	WokeKick
	WokeTime // the time ran out
)

// Await waits for d, a kick or ctx to end; d <= 0 waits for a kick alone.
func (l *Loop) Await(ctx context.Context, d time.Duration) Woke {
	var timeout <-chan time.Time
	if d > 0 {
		timer := time.NewTimer(d)
		defer timer.Stop()
		timeout = timer.C
	}
	select {
	case <-ctx.Done():
		return WokeStop
	case <-l.Wake:
		return WokeKick
	case <-timeout:
		return WokeTime
	}
}

// Wait is Await reporting false once ctx ended.
func (l *Loop) Wait(ctx context.Context, d time.Duration) bool { return l.Await(ctx, d) != WokeStop }

// Kicked says whether a kick waits, and leaves it waiting.
func (l *Loop) Kicked() bool {
	select {
	case <-l.Wake:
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

// HeavyHeld says why heavy work is held now, or "": the owner's pause or a
// light hold (held; nil holds never), then the governor's heavy class (nil
// holds never).
func HeavyHeld(held func() bool, g c.Governor) string {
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

// Turn waits while held says the work is held, nil holding never; false
// once ctx ends. The light background jobs (sources, merge) take a Turn
// before each chunk.
func Turn(ctx context.Context, held func() bool) bool {
	for held != nil && held() {
		if !Sleep(ctx, Idle) {
			return false
		}
	}
	return ctx.Err() == nil
}

// Sleep waits for d or for ctx to end; false when it ended.
func Sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// EndsWith is ctx ended also when other ends; stop releases it.
func EndsWith(ctx, other context.Context) (context.Context, func()) {
	both, cancel := context.WithCancel(ctx)
	unhook := context.AfterFunc(other, cancel)
	return both, func() {
		unhook()
		cancel()
	}
}
