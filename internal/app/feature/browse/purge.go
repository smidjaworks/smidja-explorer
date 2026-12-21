package browse

import (
	"context"
	"time"

	"reflib/internal/app/job"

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
func (k *Browser) Purge(ctx context.Context, now time.Time) (int, error) {
	removed, err := k.Lib.PurgeDeleted(ctx, now.Add(-purgeAfter))
	if err != nil {
		return 0, err
	}
	k.ForgetStored(ctx, removed)
	steps, err := k.Lib.DropSteps(ctx, now.Add(-c.UndoAge), c.UndoKeep)
	if err != nil {
		return len(removed), err
	}
	if steps > 0 {
		logger.Info("old undo steps dropped", "n", steps, "days", int(c.UndoAge.Hours()/24))
		k.Undo.Send()
	}
	return len(removed), nil
}

// Purger runs Purge purgeFirst after the start and then every purgeEvery,
// in the background, until Stop. The zero value is not usable; call
// NewPurger.
type Purger struct {
	purge func(ctx context.Context, now time.Time) (int, error)
	line  *job.JobLine
	now   func() time.Time // the clock; tests replace it
	// periodic is the schedule.
	job.Periodic
}

// NewPurger makes the job of purge (Browser.Purge), which says what it does
// on line, the pruner's own.
func NewPurger(purge func(ctx context.Context, now time.Time) (int, error), line *job.JobLine) *Purger {
	p := &Purger{purge: purge, line: line, now: time.Now}
	p.Periodic = job.NewPeriodic(job.KindPurge, purgeFirst, purgeEvery, p.run)
	return p
}

// run purges once and says what went: on the line, unless a prune's pass is
// under way there, and in the log.
func (p *Purger) run(ctx context.Context) {
	n, err := onLine(p.line, func() (int, error) { return p.purge(ctx, p.now()) })
	if err != nil {
		if ctx.Err() == nil {
			logger.Error("purge failed", "err", err)
		}
		return
	}
	logger.Info("files deleted long ago removed from the library", "n", n, "days", int(purgeAfter.Hours()/24))
}
