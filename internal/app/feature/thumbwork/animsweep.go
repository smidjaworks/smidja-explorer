package thumbwork

import (
	"context"
	"errors"
	"slices"

	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// The sweep of the animations (ADR 0068). The probe says how long a GIF or
// a WebP plays, and a file read before it did has no length: its tile has
// no badge and never plays. Once, in the background, the worker reads the
// header alone of every .gif and .webp already read, no pixel decoded and
// no thumbnail made again, and the length is set. How far it came is kept
// in the settings, so a stop goes on where it was, and the files of a
// library folder that cannot be reached wait for a start that finds it.

// settingAnimSwept is the setting of how far the sweep came, an animSwept.
// The first sweep, whose setting was "animations.swept", counted the files
// of a folder that could not be reached as read: this one runs once more
// for every library.
const settingAnimSwept = "animations.swept.2"

// animSweepPage is how many files the sweep lists at a time; what it read
// is kept after each.
const animSweepPage = 200

// animSwept is how far the sweep came: every file up to After was read,
// but those of the folders in Away, and Done says After is past the last.
type animSwept struct {
	After int64 `json:"after"`
	Done  bool  `json:"done"`
	// Away are the library folders that could not be reached. A start looks
	// only whether each can be now, and then reads its files alone, so the
	// sweep is over once Done is set and Away is empty.
	Away []animAway `json:"away,omitempty"`
	// Stopped is the file the sweep last stopped at, as when the worker
	// went: one that stops it again is passed over.
	Stopped int64 `json:"stopped,omitempty"`
}

// animAway is a library folder left for later: its files after After, up to
// where the sweep is, were not read.
type animAway struct {
	Root  string `json:"root"`
	After int64  `json:"after"`
}

// waits says whether the file at path is in a folder left for later.
func (s animSwept) waits(path string) bool {
	return slices.ContainsFunc(s.Away, func(a animAway) bool { return c.Within(path, a.Root) })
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
	job.Loop // runs once, at the start: a kick does nothing

	lib    animSweepStores
	worker HeaderReader
	files  c.Files
	// appRun names the action of the sweep in the file log.
	appRun *c.Run
	held   func() bool
}

// NewAnimationSweep sweeps lib through worker. Each path handed to the
// worker is noted with files (ADR 0050). held says whether background work
// is held; the sweep waits while it is. nil holds never.
func NewAnimationSweep(
	lib animSweepStores, worker HeaderReader, files c.Files, run *c.Run, held func() bool,
) *AnimationSweep {
	s := &AnimationSweep{lib: lib, worker: worker, files: files, appRun: run, held: held}
	s.Loop = job.NewLoop(job.KindAnimSweep, s.loop)
	return s
}

// loop is the sweep, once.
func (s *AnimationSweep) loop(ctx context.Context) {
	if err := s.Run(s.appRun.Acting(ctx, c.ByThumbnail, "")); err != nil && ctx.Err() == nil {
		logger.Warn("the sweep of the animations failed; it goes on at the next start", "err", err)
	}
}

// Run reads the files left in the folders that can be reached again, then
// those not swept yet, a page at a time, and keeps how far it came after
// each. It returns at once when nothing is left.
func (s *AnimationSweep) Run(ctx context.Context) error {
	state, err := setting.Read[animSwept](ctx, s.lib, settingAnimSwept)
	if err != nil {
		return err
	}
	found, err := s.cameBack(ctx, &state)
	for err == nil && !state.Done {
		var n int
		n, state.Done, err = s.page(ctx, &state, &state.After, animPart{
			takes: func(_ int64, path string) bool { return !state.waits(path) },
			away: func(root string) error {
				state.Away = append(state.Away, animAway{Root: root, After: state.After})
				return nil
			},
		})
		found += n
		err = errors.Join(err, s.keep(ctx, state))
	}
	if found > 0 {
		logger.Info("files read before are animated", "n", found)
	}
	return err
}

// cameBack reads the files of the folders left for later that can be
// reached now; a folder that goes again stays left, from where it was.
func (s *AnimationSweep) cameBack(ctx context.Context, state *animSwept) (found int, err error) {
	for i := 0; i < len(state.Away); {
		if base.Reach(ctx, s.files, state.Away[i].Root) != "" {
			i++
			continue
		}
		n, done, err := s.folder(ctx, state, &state.Away[i])
		found += n
		if err != nil {
			return found, err
		}
		if !done {
			i++
			continue
		}
		state.Away = slices.Delete(state.Away, i, i+1)
		if err := s.keep(ctx, *state); err != nil {
			return found, err
		}
	}
	return found, nil
}

// folder reads the files left of one folder; done is false when it went
// again meanwhile.
func (s *AnimationSweep) folder(ctx context.Context, state *animSwept, a *animAway) (found int, done bool, err error) {
	part := animPart{
		takes: func(id int64, path string) bool { return id <= state.After && c.Within(path, a.Root) },
		away:  func(string) error { return errAway },
	}
	for !done && err == nil {
		var n int
		n, done, err = s.page(ctx, state, &a.After, part)
		found += n
		err = errors.Join(err, s.keep(ctx, *state))
	}
	if errors.Is(err, errAway) {
		return found, false, nil
	}
	return found, done, err
}

// keep stores how far the sweep came, also when it was just told to stop.
func (s *AnimationSweep) keep(ctx context.Context, state animSwept) error {
	return setting.Write(context.WithoutCancel(ctx), s.lib, settingAnimSwept, state)
}

// animPart is which files a page of the sweep reads: takes says whether a
// file is one, and away is told the folder of one that cannot be reached;
// its error ends the page before the file.
type animPart struct {
	takes func(id int64, path string) bool
	away  func(root string) error
}

// page reads the next files of a part after *after and moves it past each;
// it says how many are animated, and whether they were the last.
func (s *AnimationSweep) page(ctx context.Context, state *animSwept, after *int64, part animPart) (found int, last bool, err error) {
	ids, err := s.lib.ProbedByExtension(ctx, animatedFormats, c.FileID(*after), animSweepPage)
	if err != nil {
		return 0, false, err
	}
	for _, id := range ids {
		if !job.Turn(ctx, s.held) {
			return found, false, ctx.Err()
		}
		animated, err := s.one(ctx, id, part)
		if err != nil && (ctx.Err() != nil || errors.Is(err, errAway)) {
			return found, false, err
		}
		if err != nil && state.Stopped != int64(id) {
			state.Stopped = int64(id)
			return found, false, err
		}
		if err != nil {
			logger.Warn("a file stopped the sweep of the animations twice; it is passed over", "file", id, "err", err)
		}
		if animated {
			found++
		}
		*after = int64(id)
	}
	return found, len(ids) < animSweepPage, nil
}

// one sets the length of one file of the part from its header; animated
// says it has one. A file that went, that the worker cannot read, or that
// takes it too long is passed over: its probe says when it is read again.
func (s *AnimationSweep) one(ctx context.Context, id c.FileID, part animPart) (animated bool, err error) {
	path, err := s.lib.Path(ctx, id)
	if err != nil {
		return false, ignoreNoRow(err)
	}
	if !part.takes(int64(id), path) {
		return false, nil
	}
	if root, why := base.AwayRoot(ctx, s.lib, s.files, path); why != "" {
		return false, part.away(root)
	}
	s.files.HandOver(ctx, path)
	// No deadline of its own: the worker's ends the request, and with it
	// the worker, so the next file is not lost with this one.
	res, err := s.worker.Header(ctx, c.HeaderParams{Path: path})
	if apierr.FileFault(err) {
		if root, why := base.AwayRoot(ctx, s.lib, s.files, path); why != "" {
			return false, part.away(root) // its drive went while the worker read it
		}
		return false, nil
	}
	if errors.Is(err, worker.ErrHung) {
		logger.Warn("the header of an animation took too long; it is passed over", "file", id)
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
