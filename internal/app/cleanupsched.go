package app

import (
	"context"
	"log"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// When the clean-up of thumbs.db runs: the setting "Clean up thumbnails"
// (board 7) says how often. The app looks a while after the first screen is
// ready and then every few hours; a run is due when the last one is older
// than the interval, so a machine that was off catches up at its next start.

// CleanupIntervals are what the setting offers.
var CleanupIntervals = []string{api.CleanupDay, api.CleanupWeek, api.CleanupMonth}

// cleanupEvery is how long each interval is.
var cleanupEvery = map[string]time.Duration{
	api.CleanupDay:   24 * time.Hour,
	api.CleanupWeek:  7 * 24 * time.Hour,
	api.CleanupMonth: 30 * 24 * time.Hour,
}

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

// cleanupDue says whether a run is due: none has run, the last one is older
// than the interval, or the clock was set back to before it.
func cleanupDue(last, now time.Time, every time.Duration) bool {
	return last.IsZero() || now.Before(last) || now.Sub(last) >= every
}

// cleanupEveryIn is the interval the UI asks for: "" keeps the stored one,
// anything the setting does not offer is refused.
func cleanupEveryIn(asked string) (string, error) {
	if asked != "" && !slices.Contains(CleanupIntervals, asked) {
		return "", errCleanupSetting(asked)
	}
	return asked, nil
}

// storedCleanupEvery is the stored interval, or every week.
func storedCleanupEvery(ctx context.Context, store c.SettingsStore) (string, error) {
	every, err := readSetting[string](ctx, store, keyCleanupEvery)
	if err != nil || !slices.Contains(CleanupIntervals, every) {
		return api.CleanupWeek, err
	}
	return every, nil
}

// Cleanup runs the sweep of thumbs.db on its schedule and when the owner
// asks. The zero value is not usable; call NewCleanup.
type Cleanup struct {
	lib   c.Library
	sweep sweeper
	// Emit sends thumbs.cleanup when a run starts and ends. nil sends nothing.
	Emit Emit

	force atomic.Bool // the owner asked for a run
	wake  chan struct{}
	quit  chan struct{}
	done  chan struct{}
	once  sync.Once

	mu      sync.Mutex
	started bool
	running bool
	rev     int64
}

// NewCleanup sweeps store against lib. held says whether background work is
// held (the owner's pause, the governor, a failed write); the sweep waits
// while it is. nil holds never.
func NewCleanup(lib c.Library, store c.ThumbStore, held func() bool) *Cleanup {
	u := &Cleanup{lib: lib, wake: make(chan struct{}, 1), quit: make(chan struct{}), done: make(chan struct{})}
	u.sweep = sweeper{
		lib: lib, store: store, now: time.Now,
		turn: func(ctx context.Context) error { return waitWhile(ctx, held) },
	}
	return u
}

// Start begins the schedule. Call it once the first screen is ready.
func (u *Cleanup) Start() {
	u.mu.Lock()
	defer u.mu.Unlock()
	select {
	case <-u.quit:
		return
	default:
	}
	if !u.started {
		u.started = true
		go u.loop()
	}
}

// Stop ends a run at its next step and waits for it.
func (u *Cleanup) Stop() {
	u.once.Do(func() { close(u.quit) })
	u.mu.Lock()
	started := u.started
	u.mu.Unlock()
	if started {
		<-u.done
	}
}

// RunNow asks for a run whatever the schedule says.
func (u *Cleanup) RunNow() {
	u.force.Store(true)
	select {
	case u.wake <- struct{}{}:
	default:
	}
}

func (u *Cleanup) loop() {
	defer close(u.done)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-u.quit
		cancel()
	}()
	for wait := cleanupFirstWait; ; wait = cleanupLookEvery {
		timer := time.NewTimer(wait)
		select {
		case <-u.quit:
			timer.Stop()
			return
		case <-u.wake:
			timer.Stop()
		case <-timer.C:
		}
		u.look(ctx)
	}
}

// look runs the sweep when the owner asked for it or when it is due.
func (u *Cleanup) look(ctx context.Context) {
	if !u.force.Swap(false) {
		due, err := u.due(ctx)
		if err != nil {
			log.Printf("clean-up: %v", err)
		}
		if !due {
			return
		}
	}
	u.run(ctx)
}

// due says whether the last run is older than the interval.
func (u *Cleanup) due(ctx context.Context) (bool, error) {
	every, err := storedCleanupEvery(ctx, u.lib)
	if err != nil {
		return false, err
	}
	last, err := readSetting[CleanupRun](ctx, u.lib, keyCleanupLast)
	if err != nil {
		return false, err
	}
	return cleanupDue(last.At, time.Now(), cleanupEvery[every]), nil
}

// run sweeps once and records the run.
func (u *Cleanup) run(ctx context.Context) {
	u.setRunning(true)
	defer u.setRunning(false)
	log.Printf("clean-up: sweeping thumbs.db")
	run, err := u.sweep.run(ctx)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("clean-up: %v", err)
		}
		return
	}
	if err := writeSetting(ctx, u.lib, keyCleanupLast, run); err != nil {
		log.Printf("clean-up: record the run: %v", err)
	}
	log.Printf("clean-up: thumbnails of %d files deleted, %d KB freed", run.Files, run.Bytes>>10)
}

func (u *Cleanup) setRunning(on bool) {
	u.mu.Lock()
	u.running = on
	u.rev++
	u.mu.Unlock()
	if u.Emit == nil {
		return
	}
	st, err := u.Status(context.Background())
	if err != nil {
		log.Printf("clean-up: %v", err)
		return
	}
	u.Emit(api.EvThumbsCleanup, st)
}

// Status is whether a run is going on and what the last one did.
func (u *Cleanup) Status(ctx context.Context) (api.ThumbCleanup, error) {
	last, err := readSetting[CleanupRun](ctx, u.lib, keyCleanupLast)
	u.mu.Lock()
	defer u.mu.Unlock()
	st := api.ThumbCleanup{Rev: api.Rev{Rev: u.rev}, Running: u.running, LastMs: ms(last.At), Files: last.Files, Bytes: last.Bytes}
	return st, err
}

// putCleanupEvery stores the interval; "" keeps the stored one. A shorter
// interval takes effect at the next look.
func (k *Core) putCleanupEvery(ctx context.Context, every string) error {
	if every == "" {
		return nil
	}
	if err := writeSetting(ctx, k.Lib, keyCleanupEvery, every); err != nil {
		return storeError(err, errNotBuilt())
	}
	return nil
}

// ThumbCleanup is the clean-up of thumbs.db: whether it runs and what the
// last run did.
func (s *SettingsService) ThumbCleanup() (api.ThumbCleanup, error) {
	if s.core.Cleanup == nil {
		return api.ThumbCleanup{}, nil
	}
	st, err := s.core.Cleanup.Status(context.Background())
	if err != nil {
		return st, storeError(err, errNotBuilt())
	}
	return st, nil
}

// CleanUpThumbs runs the clean-up now, in the background; thumbs.cleanup
// says when it starts and ends.
func (s *SettingsService) CleanUpThumbs() error {
	if s.core.Cleanup == nil {
		return errNotBuilt()
	}
	s.core.Cleanup.RunNow()
	return nil
}
