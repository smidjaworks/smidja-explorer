package app

import (
	"context"
	"errors"
	"log"
	"sync/atomic"

	c "reflib/internal/contracts"
)

// The sweep of the animations (ADR 0068). The probe says how long a GIF or
// a WebP plays, and a file read before it did has no length: its tile has
// no badge and never plays. Once, in the background, the worker reads the
// header alone of every .gif and .webp already read, no pixel decoded and
// no thumbnail made again, and the length is set. How far it came is kept
// in the settings, so a stop goes on where it was.

// settingAnimSwept is the setting of how far the sweep came, an animSwept.
const settingAnimSwept = "animations.swept"

// animSweepPage is how many files the sweep lists at a time; what it read
// is kept after each.
const animSweepPage = 200

// animSwept is how far the sweep came: every file up to After was read,
// and Done says all were, for good.
type animSwept struct {
	After int64 `json:"after"`
	Done  bool  `json:"done"`
}

// animSweepStores are the stores the sweep reads and writes: how far it
// came, where the files are, and of the file index the two calls that are
// the sweep's own.
type animSweepStores interface {
	c.FileLookup
	c.SettingsStore
	ProbedByExtension(ctx context.Context, exts []string, after c.FileID, limit int) ([]c.FileID, error)
	SetDuration(ctx context.Context, id c.FileID, ms int64) error
}

// HeaderReader is the one worker method the sweep needs. The worker host
// is the real one; tests pass a fake.
type HeaderReader interface {
	Header(ctx context.Context, p c.HeaderParams) (c.HeaderResult, error)
}

// AnimationSweep runs the sweep once, in the background. The zero value is
// not usable; call NewAnimationSweep.
type AnimationSweep struct {
	lib    animSweepStores
	worker HeaderReader
	files  c.Files
	// appRun names the action of the sweep in the file log.
	appRun *c.Run
	held   func() bool

	life    group
	started atomic.Bool
}

// NewAnimationSweep sweeps lib through worker. Each path handed to the
// worker is noted with files (ADR 0050). held says whether background work
// is held; the sweep waits while it is. nil holds never.
func NewAnimationSweep(
	lib animSweepStores, worker HeaderReader, files c.Files, run *c.Run, held func() bool,
) *AnimationSweep {
	return &AnimationSweep{lib: lib, worker: worker, files: files, appRun: run, held: held}
}

// UseAnimationSweep has the runner run the sweep of the animations at the
// start, held with the backlog. Call it after UseBacklog.
func (k *Core) UseAnimationSweep(worker HeaderReader) {
	held := k.Runner.Hold(jobAnimSweep, false, nil)
	k.Runner.Add(NewAnimationSweep(k.Lib, worker, k.Files, k.Run, held))
}

// Kind names the job (Job).
func (*AnimationSweep) Kind() string { return jobAnimSweep }

// Kick does nothing: the sweep runs once, at the start.
func (*AnimationSweep) Kick() {}

// Start runs the sweep in the background. Only the first Start does
// anything, and none after Stop.
func (s *AnimationSweep) Start() {
	if s.started.Swap(true) {
		return
	}
	s.life.Go(func(ctx context.Context) {
		if err := s.Run(s.appRun.Acting(ctx, c.ByThumbnail, "")); err != nil && ctx.Err() == nil {
			log.Printf("the sweep of the animations: %v; it goes on at the next start", err)
		}
	})
}

// Stop ends the sweep at its next file and waits for it. It may be called
// before Start and more than once.
func (s *AnimationSweep) Stop() { s.life.Stop() }

// Halt ends a sweep running without waiting for it; Stop waits.
func (s *AnimationSweep) Halt() { s.life.Halt() }

// Run reads the files not swept yet, a page at a time, and keeps how far
// it came after each. It returns at once when the sweep was done before.
func (s *AnimationSweep) Run(ctx context.Context) error {
	state, err := readSetting[animSwept](ctx, s.lib, settingAnimSwept)
	if err != nil {
		return err
	}
	found := 0
	for !state.Done {
		n, err := s.page(ctx, &state)
		if err != nil {
			return err
		}
		found += n
		if err := writeSetting(ctx, s.lib, settingAnimSwept, state); err != nil {
			return err
		}
	}
	if found > 0 {
		log.Printf("animations: %d files read before are animated", found)
	}
	return nil
}

// page reads the next files after state and moves it past them; it says
// how many are animated.
func (s *AnimationSweep) page(ctx context.Context, state *animSwept) (found int, err error) {
	ids, err := s.lib.ProbedByExtension(ctx, animatedFormats, c.FileID(state.After), animSweepPage)
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if !turn(ctx, s.held) {
			return found, ctx.Err()
		}
		animated, err := s.one(ctx, id)
		if err != nil {
			return found, err
		}
		if animated {
			found++
		}
		state.After = int64(id)
	}
	state.Done = len(ids) < animSweepPage
	return found, nil
}

// one sets the length of one file from its header; animated says it has
// one. A file that went, or that the worker cannot read, is passed over:
// its probe says when it is read again.
func (s *AnimationSweep) one(ctx context.Context, id c.FileID) (animated bool, err error) {
	path, err := s.lib.Path(ctx, id)
	if err != nil {
		return false, ignoreNoRow(err)
	}
	s.files.HandOver(ctx, path)
	ctx, cancel := context.WithTimeout(ctx, thumbDeadline)
	defer cancel()
	res, err := s.worker.Header(ctx, c.HeaderParams{Path: path})
	if fileFault(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	ms := playedMs(res.SourceFormat, res.Frames, res.DurationMs)
	if ms == 0 {
		return false, nil
	}
	return true, ignoreNoRow(s.lib.SetDuration(ctx, id, ms))
}

// ignoreNoRow is err, or nil for a row that is not there.
func ignoreNoRow(err error) error {
	if errors.Is(err, c.ErrNoRow) {
		return nil
	}
	return err
}
