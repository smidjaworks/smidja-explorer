package index

import (
	"context"

	c "reflib/internal/contracts"
)

// bg names an actor: the fakes refuse a call without one (ADR 0050 §12).
var bg = c.WithActor(context.Background(), c.Actor{By: "test", Action: "a1-1"})
