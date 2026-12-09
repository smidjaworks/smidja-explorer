package thumbwork

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"

	c "reflib/internal/contracts"
)

// When the clean-up of thumbs.db runs: the setting "Clean up thumbnails"
// (board 7) says how often. The app looks a while after the first screen is
// ready and then every few hours; a run is due when the last one is older
// than the interval, so a machine that was off catches up at its next start.

// CleanupIntervals are what the setting offers.
var CleanupIntervals = []string{api.CleanupDay, api.CleanupWeek, api.CleanupMonth}

// cleanupEvery is how long each interval is.
var cleanupEvery = job.Intervals

// The keys of the setting and of the last run.
const (
	keyCleanupEvery = "thumbCleanup"
	keyCleanupLast  = "thumbCleanupLast"
)

// cleanupFirstWait is how long after the first screen the app first looks;
// cleanupLookEvery is how often it looks again.
const (
	cleanupFirstWait = 2 * time.Minute
	cleanupLookEvery = 3 * time.Hour
)

// CleanupEveryIn is the interval the UI asks for: "" keeps the stored one,
// anything the setting does not offer is refused.
func CleanupEveryIn(asked string) (string, error) {
	if asked != "" && !slices.Contains(CleanupIntervals, asked) {
		return "", errCleanupSetting(asked)
	}
	return asked, nil
}

// StoredCleanupEvery is the stored interval, or every week.
func StoredCleanupEvery(ctx context.Context, store c.SettingsStore) (string, error) {
	offered := func(v string) bool { return slices.Contains(CleanupIntervals, v) }
	return setting.ReadOffered(ctx, store, keyCleanupEvery, offered, api.CleanupWeek)
}

// cleanupStores are the stores the clean-up reads and writes: the files
// the thumbnails are kept for, the list of what was sent, and its own
// schedule.
type cleanupStores interface {
	c.FileLookup
	c.SentLog
	c.SettingsStore
}

// Cleanup runs the sweep of thumbs.db on its schedule and when the owner
// asks. The zero value is not usable; call NewCleanup.
type Cleanup struct {
	lib   cleanupStores
	sweep sweeper
	held  func() bool
	// vectors sweep the files of vectors after thumbs.db, in the order
	// they were added.
	vectors []*vectorSweep
	// Emit sends thumbs.cleanup when a run starts and ends. nil sends nothing.
	Emit event.Emit
	// Line is the clean-up's line of the Queue. nil reports to no one.
	Line *job.JobLine

	force atomic.Bool // the owner asked for a run
	// periodic is the schedule: the job starts once the first screen is
	// ready, ends a run at its next step, and a kick has it look now.
	job.Periodic

	revs    event.Sequence // of thumbs.cleanup
	mu      sync.Mutex
	running bool
}

// NewCleanup sweeps store against lib. held says whether background work is
// held (the owner's pause, the governor, a failed write); the sweep waits
// while it is. nil holds never.
func NewCleanup(lib cleanupStores, store c.ThumbStore, held func() bool) *Cleanup {
	u := &Cleanup{lib: lib, held: held}
	u.Periodic = job.NewPeriodic(api.JobCleanup, cleanupFirstWait, cleanupLookEvery, u.look)
	u.sweep = thumbSweeper(lib, store, u.turn)
	return u
}

// turn waits while background work is held.
func (u *Cleanup) turn(ctx context.Context) error { return job.WaitWhile(ctx, u.held) }

// RunNow asks for a run whatever the schedule says.
func (u *Cleanup) RunNow() {
	u.force.Store(true)
	u.Kick()
}

// look runs the sweep when the owner asked for it or when it is due.
func (u *Cleanup) look(ctx context.Context) {
	defer u.cleanupNext(ctx)
	if !u.force.Swap(false) {
		due, err := u.due(ctx)
		if err != nil {
			logger.Error("clean-up", "err", err)
		}
		if !due {
			return
		}
	}
	u.run(ctx)
}

// due says whether the last run is older than the interval.
func (u *Cleanup) due(ctx context.Context) (bool, error) {
	every, err := StoredCleanupEvery(ctx, u.lib)
	if err != nil {
		return false, err
	}
	last, err := setting.Read[CleanupRun](ctx, u.lib, keyCleanupLast)
	if err != nil {
		return false, err
	}
	return job.Due(last.At, time.Now(), cleanupEvery[every]), nil
}

// run sweeps thumbs.db, then vectors.db, once.
func (u *Cleanup) run(ctx context.Context) {
	u.setRunning(true)
	defer u.setRunning(false)
	u.Line.Start(0)
	u.sweepThumbs(ctx)
	u.sweepVectors(ctx)
	u.pruneSent(ctx)
	u.Line.End(ctx.Err())
}

// pruneSent drops the sent list's rows older than api.SentDays (ADR 0028).
func (u *Cleanup) pruneSent(ctx context.Context) {
	n, err := u.lib.PruneSent(ctx, time.Now().AddDate(0, 0, -api.SentDays))
	switch {
	case err != nil && ctx.Err() == nil:
		logger.Error("clean-up of the sent list", "err", err)
	case n > 0:
		logger.Info("clean-up dropped old rows of the sent list", "n", n, "days", api.SentDays)
	}
}

// sweepThumbs sweeps thumbs.db once and records the run.
func (u *Cleanup) sweepThumbs(ctx context.Context) {
	logger.Info("clean-up sweeping thumbs.db")
	run, err := u.sweep.run(ctx)
	if err != nil {
		if ctx.Err() == nil {
			logger.Error("clean-up", "err", err)
		}
		return
	}
	if err := setting.Write(ctx, u.lib, keyCleanupLast, run); err != nil {
		logger.Error("clean-up record the run", "err", err)
	}
	logger.Info("clean-up deleted thumbnails", "files", run.Files, "freedKB", run.Bytes>>10)
	u.Line.Add(run.Files)
}

func (u *Cleanup) setRunning(on bool) {
	u.mu.Lock()
	u.running = on
	u.mu.Unlock()
	u.revs.Send(u.Emit, api.EvThumbsCleanup, func(rev api.Rev) (any, bool) {
		st, err := u.status(context.Background(), rev)
		if err != nil {
			logger.Error("clean-up", "err", err)
		}
		return st, err == nil
	})
}

// Status is whether a run is going on and what the last one did.
func (u *Cleanup) Status(ctx context.Context) (api.ThumbCleanup, error) {
	return u.status(ctx, u.revs.Last())
}

// status is Status with its revision.
func (u *Cleanup) status(ctx context.Context, rev api.Rev) (api.ThumbCleanup, error) {
	last, err := setting.Read[CleanupRun](ctx, u.lib, keyCleanupLast)
	u.mu.Lock()
	defer u.mu.Unlock()
	st := api.ThumbCleanup{Rev: rev, Running: u.running, LastMs: base.Ms(last.At), Files: last.Files, Bytes: last.Bytes}
	return st, err
}

// PutCleanupEvery stores the interval; "" keeps the stored one. A shorter
// interval takes effect at the next look.
func (k *Thumbwork) PutCleanupEvery(ctx context.Context, every string) error {
	if every == "" {
		return nil
	}
	return k.Put(ctx, keyCleanupEvery, every)
}

func errCleanupSetting(every string) error {
	return apierr.New(api.APIInvalid, api.ReasonCleanupSetting, "The settings do not offer this interval for the thumbnail clean-up",
		map[string]string{"every": every})
}

// cleanupNext says when the clean-up is next due, from its interval and
// its last run.
func (u *Cleanup) cleanupNext(ctx context.Context) {
	every, err := StoredCleanupEvery(ctx, u.lib)
	if err != nil {
		return
	}
	last, err := setting.Read[CleanupRun](ctx, u.lib, keyCleanupLast)
	if err != nil {
		return
	}
	next := int64(0)
	if !last.At.IsZero() {
		next = last.At.Add(cleanupEvery[every]).UnixMilli()
	}
	u.Line.Set(func(st *api.JobStatus) { st.NextMs = next })
}
