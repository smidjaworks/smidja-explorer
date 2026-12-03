package app

import (
	"context"
	"log"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The purge (ADR 0024): the row of a file the owner deleted in the app is
// kept, hidden, for purgeAfter, so that a file put back from the recycle
// bin finds its tags and note again; then the row goes with everything
// stored for it and its thumbnails. Only rows go; nothing on disk is
// touched. A missing row is never purged: the owner removes it by hand.
const (
	purgeAfter = 30 * 24 * time.Hour
	purgeEvery = 24 * time.Hour
	purgeFirst = 2 * time.Minute // after the start, and after the pruner's first pass
)

// Purge removes the rows deleted in the app more than purgeAfter before
// now, and their thumbnails, and the steps of undo older than c.UndoAge or
// past c.UndoKeep (ADR 0046 §3). It returns how many rows went.
func (k *Core) Purge(ctx context.Context, now time.Time) (int, error) {
	removed, err := k.Lib.PurgeDeleted(ctx, now.Add(-purgeAfter))
	if err != nil {
		return 0, err
	}
	k.dropStored(ctx, removed)
	steps, err := k.Lib.DropSteps(ctx, now.Add(-c.UndoAge), c.UndoKeep)
	if err != nil {
		return len(removed), err
	}
	if steps > 0 {
		log.Printf("purge: %d steps of undo older than %d days dropped", steps, int(c.UndoAge.Hours()/24))
		k.undo.send()
	}
	return len(removed), nil
}

// Purger runs Purge purgeFirst after the start and then every purgeEvery,
// in the background, until Stop. The zero value is not usable; call
// NewPurger.
type Purger struct {
	core *Core
	now  func() time.Time // the clock; tests replace it
	runs periodic
}

func NewPurger(core *Core) *Purger { return &Purger{core: core, now: time.Now} }

// Start begins the schedule, once.
func (p *Purger) Start() { p.runs.Start(purgeFirst, purgeEvery, nil, p.run) }

// Stop ends the schedule and waits for a pass under way.
func (p *Purger) Stop() { p.runs.Stop() }

// Halt ends a pass running without waiting for it; Stop waits.
func (p *Purger) Halt() { p.runs.Halt() }

// run purges once and says what went.
func (p *Purger) run(ctx context.Context) {
	line := p.core.Jobs.Line(api.JobPrune, "")
	line.Start(0)
	n, err := p.core.Purge(ctx, p.now())
	line.Add(n)
	line.End(err)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("purge: %v", err)
		}
		return
	}
	log.Printf("purge: %d files deleted more than %d days ago removed from the library", n, int(purgeAfter.Hours()/24))
}
