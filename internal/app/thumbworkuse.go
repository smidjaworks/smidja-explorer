package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/video"

	c "reflib/internal/contracts"
)

// The thumbnails' ties to the rest of the app (ADR 0069 step 24): the
// wiring of the thumbnails, their backlog and the work beside them, and
// the Settings service's calls of them.

// StartThumbWork wires the thumbnails and their backlog, in the order the
// app starts them: the thumbnails over store, made by the worker host; the
// core's events when emit is set (the measuring tool has none); the
// backlog, kicked when the worker changes, sending through the core's
// events; and what the scans find handed to it. Nothing runs yet: the
// backlog starts with Start.
func (k *Core) StartThumbWork(store c.ThumbStore, host *WorkerHost, files c.Files, emit Emit) *thumbwork.Backlog {
	k.Thumbs = thumbwork.NewThumbs(store, host, k.Lib, files)
	k.Thumbs.StandIns = thumbwork.NewStandIns(k.ScratchDir(), files)
	if k.Palettes != nil { // made first: UsePalettes hands them on when made after
		k.Thumbs.Coloured = k.Palettes.Made
	}
	if k.Layouts != nil { // the same for UseLayouts
		k.Thumbs.Greyed = k.Layouts.Made
	}
	if emit != nil {
		k.UseEvents(emit)
	}
	b := thumbwork.NewBacklog(k.Lib, k.Thumbs, host.Available, k.Run)
	host.Changed = b.Kick
	k.UseBacklog(b)
	return b
}

// VideoSupport is the ffmpeg the videos are read with now.
func (s *SettingsService) VideoSupport() (api.VideoSupport, error) {
	return s.core.VideoSupport(), nil
}

// LookForVideoTool finds ffmpeg, the app's own in VideoDir or the one on
// this computer, in the background, and has the videos read by it (ADR
// 0082). Call it at the start, once the jobs run, and when the app's own
// came, went or moved. The first look then goes on with a refill of the
// thumbnails an earlier run was cut off listing, the videos among them.
func (k *Core) LookForVideoTool() {
	k.Life.Go(func(ctx context.Context) {
		k.lookForVideoTool(ctx)
		k.GoOnWithRefill(ctx)
	})
}

// lookForVideoTool is one look for ffmpeg.
func (k *Core) lookForVideoTool(ctx context.Context) {
	k.videoLook.Lock()
	defer k.videoLook.Unlock()
	own := ""
	if k.VideoDir != nil {
		own = k.VideoDir(ctx)
	}
	tool, err := video.Find(ctx, k.Plat, own)
	if err != nil {
		logger.Info("videos get no thumbnails", "err", err)
		err = k.UseVideoTool(ctx, nil, api.VideoSupport{Source: api.VideoNone})
	} else {
		err = k.UseVideoTool(ctx, tool, api.VideoSupport{Source: string(tool.Source), Version: tool.Release()})
	}
	if err != nil && ctx.Err() == nil {
		logger.Error("have the videos read", "err", err)
	}
}

// StopVideos has no video read until ffmpeg is looked for again, so the
// app's own can be moved or removed.
func (k *Core) StopVideos(ctx context.Context) error {
	k.videoLook.Lock() // a look under way runs its programs
	defer k.videoLook.Unlock()
	return k.LetVideoToolGo(ctx)
}

// UseAnimationSweep has the runner run the sweep of the animations at the
// start, held with the backlog. Call it after UseBacklog.
func (k *Core) UseAnimationSweep(worker thumbwork.HeaderReader) {
	held := k.Runner.Hold(jobAnimSweep, false, nil)
	k.Runner.Add(thumbwork.NewAnimationSweep(k.Lib, worker, k.Files, k.Run, held))
}

// UseCleanup hands the core the clean-up and the emitter.
func (k *Core) UseCleanup(u *thumbwork.Cleanup) {
	k.Cleanup = u
	u.Emit = k.Send
	u.Line = k.Jobs.Line(api.JobCleanup, "")
	k.Runner.Add(u)
}

// UseHasher has the files the probe never reads hashed in the background:
// held with the backlog, kicked by what the scans find, and each file
// hashed handled as one the worker read first (probed): matched against
// the missing ones, its sources read again when its name carries an MD5.
// Its hold is the backlog's, made before or after.
func (k *Core) UseHasher(h *thumbwork.Hasher) {
	h.Probing = func() bool { return k.Thumbs != nil } // as it is at each pass: made before or after
	k.Runner.Add(h)
	h.Hashed = k.Origins.Probed
	k.Scans.OnFound(func(context.Context, string, []c.DirID) { h.Kick() })
}

// ThumbCleanup is the clean-up of thumbs.db: whether it runs and what the
// last run did.
func (s *SettingsService) ThumbCleanup() (api.ThumbCleanup, error) {
	if s.core.Cleanup == nil {
		return api.ThumbCleanup{}, nil
	}
	st, err := s.core.Cleanup.Status(context.Background())
	return st, storeError(err, errNotBuilt())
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

// SaveTileSize stores the one size of the tiles, which comes back in
// Settings.TileSize. It has a call of its own like the folds, since the
// slider and Ctrl+ and Ctrl- change it often; a size the grids do not offer
// is refused.
func (s *SettingsService) SaveTileSize(px int) error {
	return s.core.SaveTileSize(context.Background(), px)
}
