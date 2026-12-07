package job

import (
	"context"
	"fmt"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/event"
)

// RunState is a job that runs once at a time with a state the UI follows
// by one event: an export or import, the folder import's look, the
// comparison of the taggers.
type RunState[T any, P interface {
	*T
	SetRev(rev api.Rev)
}] struct {
	event.Published[T, P]
	Run OneRun
}

// RunStart is how a run of a runState begins and ends.
type RunStart[T any] struct {
	Reset func(v *T) // makes the state of the new run
	Begun func(v T)  // is told the state as reset, before it is sent; nil tells no one
	Work  func(ctx context.Context) error
	// Ended records how the run Ended, stopped when its context Ended
	// first, and ends the run (Run.End).
	Ended func(err error, stopped bool)
}

// errAppStopping ends a run the app no longer starts.
var errAppStopping = fmt.Errorf("the app is stopping: %w", context.Canceled)

// Start begins a run from base unless one runs, and then says false: it
// resets the state, sends it, and does the work on a goroutine of life.
// A run life no longer starts ends at once, stopped.
func (r *RunState[T, P]) Start(base context.Context, life *Group, s RunStart[T]) bool {
	ctx, ok := r.Run.begin(base)
	if !ok {
		return false
	}
	v := r.Update(s.Reset)
	if s.Begun != nil {
		s.Begun(v)
	}
	r.Send(true)
	if !r.Run.in(ctx, life, func(ctx context.Context) { s.Ended(s.Work(ctx), ctx.Err() != nil) }) {
		s.Ended(errAppStopping, true)
	}
	return true
}

// OneRun is a job that runs once at a time: the cancel of the run under
// way. The zero value is ready.
type OneRun struct {
	mu     sync.Mutex
	cancel context.CancelFunc
}

// begin makes the context of a new run from base; ok is false, and
// nothing begins, while a run is under way.
func (r *OneRun) begin(base context.Context) (ctx context.Context, ok bool) {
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
func (r *OneRun) in(ctx context.Context, life *Group, f func(ctx context.Context)) bool {
	cancel := r.cancelOf()
	return life.Go(func(l context.Context) {
		defer context.AfterFunc(l, cancel)()
		f(ctx)
	})
}

// End says the run ended, and ends its context.
func (r *OneRun) End() {
	if cancel := r.take(); cancel != nil {
		cancel()
	}
}

// Running says whether a run is under way.
func (r *OneRun) Running() bool { return r.cancelOf() != nil }

// Stop cancels the run under way, if one is; it ends when it sees so.
func (r *OneRun) Stop() {
	if cancel := r.cancelOf(); cancel != nil {
		cancel()
	}
}

func (r *OneRun) cancelOf() context.CancelFunc {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cancel
}

func (r *OneRun) take() context.CancelFunc {
	r.mu.Lock()
	defer r.mu.Unlock()
	cancel := r.cancel
	r.cancel = nil
	return cancel
}
