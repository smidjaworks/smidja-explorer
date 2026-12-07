package platformtest

import (
	"context"
	"errors"
	"fmt"

	"reflib/internal/contracts"
)

// ErrNoActor refuses a call of the fakes whose context names no actor, so a
// test finds the caller that does not say who it is (ADR 0050 §12).
var ErrNoActor = errors.New("the context names no actor")

// named is ErrNoActor, with the call, when ctx names no actor.
func named(ctx context.Context, op, path string) error {
	if _, ok := contracts.ActorOf(ctx); !ok {
		return fmt.Errorf("%s %s: %w", op, path, ErrNoActor)
	}
	return nil
}

// mustName stops the test at a call that returns no error but named no
// actor: a hand-over.
func mustName(err error) {
	if errors.Is(err, ErrNoActor) {
		panic(err)
	}
}
