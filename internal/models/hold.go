package models

import (
	"context"
	"time"

	c "reflib/internal/contracts"
)

// The governor holds a model server like the taggers (ADR 0008): when heavy
// work becomes held, the server the app runs is stopped, which frees the
// card; nothing starts it again but the next batch, whose Start does. The
// owner's server is left alone, as its Stop does nothing.

// Holder is the part of the governor a server is held by: c.Governor.
type Holder interface {
	OnChange(fn func(c.WorkClass, c.Allowance, string))
}

var _ Holder = c.Governor(nil)

// stopLimit is how long a held server's Stop may take.
const stopLimit = 30 * time.Second

// HoldServer stops srv whenever heavy work becomes held. onErr, when not
// nil, is told a Stop that failed.
func HoldServer(g Holder, srv c.ModelServer, onErr func(error)) {
	g.OnChange(func(class c.WorkClass, a c.Allowance, _ string) {
		if class != c.WorkHeavy || a != c.AllowPaused {
			return
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), stopLimit)
			defer cancel()
			if err := srv.Stop(ctx); err != nil && onErr != nil {
				onErr(err)
			}
		}()
	})
}
