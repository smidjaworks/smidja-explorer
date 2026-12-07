package app

import (
	"context"
	"fmt"
	"sync"

	"reflib/internal/api"
)

// runState is a job that runs once at a time with a state the UI follows
// by one event: an export or import, the folder import's look, the
// comparison of the taggers.
type runState[T any, P interface {
	*T
	SetRev(rev api.Rev)
}] struct {
	published[T, P]
	run oneRun
}

// runStart is how a run of a runState begins and ends.
type runStart[T any] struct {
	reset func(v *T) // makes the state of the new run
	begun func(v T)  // is told the state as reset, before it is sent; nil tells no one
	work  func(ctx context.Context) error
	// ended records how the run ended, stopped when its context ended
	// first, and ends the run (run.end).
	ended func(err error, stopped bool)
}

// errAppStopping ends a run the app no longer starts.
var errAppStopping = fmt.Errorf("the app is stopping: %w", context.Canceled)

// start begins a run from base unless one runs, and then says false: it
// resets the state, sends it, and does the work on a goroutine of life.
// A run life no longer starts ends at once, stopped.
func (r *runState[T, P]) start(base context.Context, life *group, s runStart[T]) bool {
	ctx, ok := r.run.begin(base)
	if !ok {
		return false
	}
	v := r.Update(s.reset)
	if s.begun != nil {
		s.begun(v)
	}
	r.Send(true)
	if !r.run.in(ctx, life, func(ctx context.Context) { s.ended(s.work(ctx), ctx.Err() != nil) }) {
		s.ended(errAppStopping, true)
	}
	return true
}

// oneRun is a job that runs once at a time: the cancel of the run under
// way. The zero value is ready.
type oneRun struct {
	mu     sync.Mutex
	cancel context.CancelFunc
}

// begin makes the context of a new run from base; ok is false, and
// nothing begins, while a run is under way.
func (r *oneRun) begin(base context.Context) (ctx context.Context, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		return nil, false
	}
	ctx, r.cancel = context.WithCancel(base)
	return ctx, true
}

// in runs f with ctx, the run's, on a goroutine of life, ctx ending too
// when life does. It runs nothing after life stopped and then returns
// false; the caller ends the run.
func (r *oneRun) in(ctx context.Context, life *group, f func(ctx context.Context)) bool {
	cancel := r.cancelOf()
	return life.Go(func(l context.Context) {
		defer context.AfterFunc(l, cancel)()
		f(ctx)
	})
}

// end says the run ended, and ends its context.
func (r *oneRun) end() {
	if cancel := r.take(); cancel != nil {
		cancel()
	}
}

// running says whether a run is under way.
func (r *oneRun) running() bool { return r.cancelOf() != nil }

// stop cancels the run under way, if one is; it ends when it sees so.
func (r *oneRun) stop() {
	if cancel := r.cancelOf(); cancel != nil {
		cancel()
	}
}

func (r *oneRun) cancelOf() context.CancelFunc {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cancel
}

func (r *oneRun) take() context.CancelFunc {
	r.mu.Lock()
	defer r.mu.Unlock()
	cancel := r.cancel
	r.cancel = nil
	return cancel
}
