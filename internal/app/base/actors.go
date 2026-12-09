package base

import (
	"context"

	c "reflib/internal/contracts"
)

// The actors of the file log (ADR 0050 §1): a call of the UI that reaches
// the owner's files starts a new action by its caller where it arrives; a
// job starts one per pass. The fakes refuse a call that names none, so a
// test finds the caller that forgot.

// Owner is the context of an owner's action from the UI: a new action by
// by.
func (k *Base) Owner(by string) context.Context { return k.Run.Acting(context.Background(), by, "") }

// Browse is the context of what a screen reads: a new action of its own.
func (k *Base) Browse() context.Context { return k.Owner(c.ByBrowse) }

// Browsing is ctx, from the UI, naming a new action of a screen's reads.
func (k *Base) Browsing(ctx context.Context) context.Context {
	return k.Run.Acting(ctx, c.ByBrowse, "")
}

// SameActor is ctx naming the actor from names, for work that runs on a
// context of its own (the core's life) on behalf of one action.
func SameActor(ctx, from context.Context) context.Context {
	if a, ok := c.ActorOf(from); ok {
		return c.WithActor(ctx, a)
	}
	return ctx
}

// MarkStep writes the file log's line that closes the action ctx names
// with the undo step it was stored as, or turned (ADR 0050 §3).
func (k *Base) MarkStep(ctx context.Context, step c.StepID) {
	if k.StepLine == nil {
		return
	}
	if err := k.StepLine(ctx, int64(step)); err != nil {
		logger.Error("file log: the line of a step", "step", step, "err", err)
	}
}

// Saw has the file log record changes seen made outside the app (ADR
// 0050 §12), when the assembly gave it the log.
func (k *Base) Saw(ctx context.Context, seen []c.Seen) {
	if k.SeenOutside != nil && len(seen) > 0 {
		k.SeenOutside(ctx, seen)
	}
}
