package governor

import (
	"context"
	"sync"

	"reflib/internal/app/job"
)

// cardFreeing frees the card beside the governor's looks: at most one
// freeing at a time. A hold that comes while one runs has it run once more
// after, for a model may have loaded in between; a resume ends one that
// still waits for the batch in flight, which leaves the models loaded, and
// drops one not begun. One that got further frees the card, and the next
// batch loads its model again. The zero value is ready.
type cardFreeing struct {
	life job.Group // its goroutine

	mu      sync.Mutex
	wanted  bool               // the card is to be freed, once more when a freeing runs
	running bool               // the goroutine runs
	cancel  context.CancelFunc // ends the freeing under way; nil for none
}

// begin has free run on the goroutine and returns at once; nothing runs
// after the life ended.
func (f *cardFreeing) begin(free func(context.Context)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.wanted = true
	if !f.running {
		f.running = f.life.Go(func(life context.Context) { f.loop(life, free) })
	}
}

// end ends the freeing under way and drops the one wanted, without waiting.
func (f *cardFreeing) end() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.wanted = false
	if f.cancel != nil {
		f.cancel()
	}
}

// loop frees the card as long as it is wanted.
func (f *cardFreeing) loop(life context.Context, free func(context.Context)) {
	for {
		ctx, cancel, ok := f.next(life)
		if !ok {
			return
		}
		free(ctx)
		cancel()
	}
}

// next takes the freeing wanted; ok is false when there is none or life
// ended, and the goroutine is then done.
func (f *cardFreeing) next(life context.Context) (ctx context.Context, cancel context.CancelFunc, ok bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancel = nil
	if !f.wanted || life.Err() != nil {
		f.running = false
		return nil, nil, false
	}
	f.wanted = false
	ctx, f.cancel = context.WithCancel(life)
	return ctx, f.cancel, true
}
