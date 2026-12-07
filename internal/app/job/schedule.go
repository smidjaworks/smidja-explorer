package job

import (
	"context"
	"time"

	"reflib/internal/api"
)

// The schedules the owner sets by an interval, the clean-up of thumbs.db's
// and the copies of library.db's: a run is due when the last one is older
// than the interval, so a machine that was off catches up at its next start.

// Intervals is how long each interval a schedule offers is.
var Intervals = map[string]time.Duration{
	api.CleanupDay:   24 * time.Hour,
	api.CleanupWeek:  7 * 24 * time.Hour,
	api.CleanupMonth: 30 * 24 * time.Hour,
}

// Due says whether a run is due: none has run, the last one is older than
// the interval, or the clock was set back to before it.
func Due(last, now time.Time, every time.Duration) bool {
	return last.IsZero() || now.Before(last) || now.Sub(last) >= every
}

// SweepRest is the pause between two steps of a sweep, which leaves the
// disk to what is on screen: a sweep runs at low priority.
const SweepRest = 20 * time.Millisecond

// WaitWhile returns once held says no, or with the context's error. It
// rests SweepRest first in any case.
func WaitWhile(ctx context.Context, held func() bool) error {
	wait := SweepRest
	for {
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		if held == nil || !held() {
			return nil
		}
		wait = Idle
	}
}
