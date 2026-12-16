package thumbwork

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/setting"
	"reflib/internal/conv"
	"reflib/internal/formats"
	"reflib/internal/video"

	c "reflib/internal/contracts"
)

// The videos (ADR 0082): the thumbnail of one is made from one of its
// frames, which ffmpeg writes as a stand-in, and its length and size are read
// with it. Without ffmpeg no job is made and the tile says why; the
// thumbnails made before stay. When ffmpeg comes, the videos not yet read are
// queued as any file not read is.

// The frame's maker, as an adapter is named: in the stand-in's name and in
// the version of a video's pictures. The number is that of the app's own
// recipe, not ffmpeg's: a new ffmpeg does not make them all again.
const (
	videoAdapter = "video"
	videoRecipe  = 1
)

// videoPlaces is how many videos are read at once.
const videoPlaces = 2

// VideoTool reads videos: video.Tool, or a test's fake.
type VideoTool interface {
	Probe(ctx context.Context, path string) (video.Info, error)
	Frame(ctx context.Context, path string, info video.Info, to string) error
	Moments(ctx context.Context, path string, info video.Info, side int, base string) (video.Moments, error)
	Join(ctx context.Context, m video.Moments, quality int) (string, error)
}

// errNoVideoTool says no ffmpeg is there: it may come later.
var errNoVideoTool = errors.New("no ffmpeg is there to read this video")

// videoReader holds the tool, which comes and goes while the app runs, and
// counts what reads a video with it.
type videoReader struct {
	mu    sync.Mutex
	tool  VideoTool
	using *sync.WaitGroup // of the tool; each has its own
}

// set changes the tool and returns the wait for what still reads with the
// one before.
func (v *videoReader) set(t VideoTool) (before *sync.WaitGroup) {
	v.mu.Lock()
	defer v.mu.Unlock()
	before = v.using
	v.tool, v.using = t, &sync.WaitGroup{}
	return before
}

func (v *videoReader) there() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.tool != nil
}

// use is the tool, nil for none, to read one video with; done says it was.
func (v *videoReader) use() (tool VideoTool, done func()) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.tool == nil {
		return nil, func() {}
	}
	v.using.Add(1)
	return v.tool, v.using.Done
}

// joinFrame joins the making of a video's frame, and makes it when no one
// makes it yet. Unlike an adapter it stops with the caller, whose time limit
// is ffmpeg's: another that joined it meanwhile is told so and asks again.
func (s *StandIns) joinFrame(ctx context.Context, id c.FileID, path string) (*standInEntry, error) {
	tool, done := s.videos.use()
	defer done()
	if tool == nil {
		return nil, errNoVideoTool
	}
	info, err := s.stat(ctx, path)
	if err != nil {
		return nil, standInError(err)
	}
	key := standInName(id, info, videoAdapter, videoRecipe)
	e, mine, err := s.join(key)
	if err != nil {
		return nil, err
	}
	if mine {
		s.files.HandOver(ctx, path)
		s.make(key, e, func() (StandIn, int64, error) {
			in, size, err := s.frame(ctx, tool, key, path)
			in.Size = info.Size()
			return in, size, err
		})
	}
	return e, nil
}

// frame has tool read the video at path and write its frame.
func (s *StandIns) frame(ctx context.Context, tool VideoTool, key, path string) (StandIn, int64, error) {
	info, err := tool.Probe(ctx, path)
	if err != nil {
		return StandIn{}, 0, err
	}
	to, size, err := base.MakeStandIn(s.dir, key+StandInJPEG, func(to string) error {
		return tool.Frame(ctx, path, info, to)
	})
	if err != nil {
		return StandIn{}, 0, err
	}
	probe := &c.VideoProbe{Width: info.Width, Height: info.Height, DurationMs: info.DurationMs, Format: info.Format}
	return StandIn{Path: to, Format: videoAdapter, Video: probe}, size, nil
}

// The preview of a video on its tile (ADR 0082 §3): a short silent animation
// of no more than previewMax bytes. The version is that of what it shows.
const (
	previewMax          = 2 << 20
	videoPreviewVersion = "-p1"
)

// errPreviewTooLarge is a preview over previewMax at the lowest quality.
var errPreviewTooLarge = errors.New("the preview is too large")

// videoPreview has ffmpeg make the preview of the video f at path, within a
// square of side pixels. ErrNoThumb is a video that has none.
func (t *Thumbs) videoPreview(ctx context.Context, f c.File, path string, side int) ([]byte, error) {
	tool, done := t.StandIns.videos.use()
	defer done()
	if tool == nil {
		return nil, errNoVideoTool
	}
	ctx, cancel := context.WithTimeout(ctx, thumbDeadline)
	defer cancel()
	data, err := t.StandIns.preview(ctx, tool, f.ID, path, side)
	if errors.Is(err, errPreviewTooLarge) {
		return nil, fmt.Errorf("%w: %w", ErrNoThumb, err)
	}
	if err != nil {
		return nil, thumbError(err)
	}
	return data, nil
}

// preview makes a preview among the stand-ins and leaves nothing there. One
// is made at a time (previewPlaces), so no other writes the same names.
func (s *StandIns) preview(ctx context.Context, tool VideoTool, id c.FileID, path string, side int) ([]byte, error) {
	on, err := s.stat(ctx, path)
	if err != nil {
		return nil, standInError(err)
	}
	s.files.HandOver(ctx, path)
	info, err := tool.Probe(ctx, path)
	if err != nil {
		return nil, err
	}
	at, err := base.StandInPlace(s.dir, standInName(id, on, videoAdapter, videoRecipe))
	if err != nil {
		return nil, err
	}
	defer func() {
		for _, f := range video.PreviewFiles(at) {
			base.DropStandIn(f)
		}
	}()
	return joined(ctx, tool, path, info, side, at)
}

// joined is the preview made beside at: at the first quality whose file is
// small enough.
func joined(ctx context.Context, tool VideoTool, path string, info video.Info, side int, at string) ([]byte, error) {
	parts, err := tool.Moments(ctx, path, info, side, at)
	if err != nil {
		return nil, err
	}
	for _, quality := range video.Qualities {
		file, err := tool.Join(ctx, parts, quality)
		if err != nil {
			return nil, err
		}
		data, fits, err := base.ReadStandIn(file, previewMax)
		if err != nil || fits {
			return data, err
		}
	}
	return nil, errPreviewTooLarge
}

// isVideo says f is a video the app makes the thumbnail of.
func isVideo(f c.File) bool { return f.Kind == c.KindVideo && formats.App().Framed(f.Name) }

// readsVideos says ffmpeg is there.
func (t *Thumbs) readsVideos() bool { return t.StandIns != nil && t.StandIns.videos.there() }

// makes says whether a thumbnail of f can be made now: it has a version, and
// a video has its ffmpeg.
func (t *Thumbs) makes(f c.File) bool {
	return t.Version(f) != "" && (!isVideo(f) || t.readsVideos())
}

// unframed is why the video f has no thumbnail (api.UndrawnNoTool, ...), ""
// when it has one, or may have one soon.
func (t *Thumbs) unframed(f c.File) string {
	if !f.Probed && !t.readsVideos() {
		return api.UndrawnNoTool
	}
	t.mu.Lock()
	err := t.refused[thumbKey{f.ID, c.ThumbNormal, t.versionOf(f, t.set)}]
	t.mu.Unlock()
	if err == nil {
		return ""
	}
	return base.Unframed(failReason(err))
}

// setVideoTool changes what reads the videos, nil for nothing, and forgets
// those refused in this run: another tool may read them. It returns the wait
// for what still reads with the one before, nil for none.
func (t *Thumbs) setVideoTool(tool VideoTool) *sync.WaitGroup {
	if t.StandIns == nil {
		return nil
	}
	before := t.StandIns.videos.set(tool)
	t.mu.Lock()
	defer t.mu.Unlock()
	for key := range t.refused {
		if strings.HasSuffix(key.version, videoVersion) {
			delete(t.refused, key)
		}
	}
	return before
}

// keyVideoTool is the setting of the ffmpeg that last had the failed videos
// tried again.
const keyVideoTool = "video.tool"

// videoState is the ffmpeg in use, as the settings show it.
type videoState struct {
	mu   sync.Mutex
	now  api.VideoSupport
	revs event.Sequence
}

// VideoSupport is the ffmpeg the videos are read with now.
func (k *Thumbwork) VideoSupport() api.VideoSupport {
	k.video.mu.Lock()
	defer k.video.mu.Unlock()
	now := k.video.now
	if now.Source == "" {
		now.Source = api.VideoLooking
	}
	now.Rev = k.video.revs.Last()
	return now
}

// LetVideoToolGo has no video read until the next UseVideoTool, and waits for
// those being read: the tool's files can then be moved or removed.
func (k *Thumbwork) LetVideoToolGo(ctx context.Context) error {
	if k.Thumbs == nil {
		return nil
	}
	before := k.Thumbs.setVideoTool(nil)
	if before == nil {
		return nil
	}
	ended := make(chan struct{})
	go func() {
		before.Wait()
		close(ended)
	}()
	select {
	case <-ended:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// UseVideoTool has the videos read by tool, nil for none; now is what it is,
// which the settings are told. The rows shown are read again, as a video may
// have a picture now. The videos that failed are tried again once with each
// tool, and those of the library folders not read yet are queued.
func (k *Thumbwork) UseVideoTool(ctx context.Context, tool VideoTool, now api.VideoSupport) error {
	if k.Thumbs == nil {
		return nil
	}
	k.Thumbs.setVideoTool(tool)
	k.video.mu.Lock()
	k.video.now = now
	k.video.mu.Unlock()
	k.video.revs.Send(k.Send, api.EvVideoSupport, func(rev api.Rev) (any, bool) {
		now.Rev = rev
		return now, true
	})
	if k.VideosChanged != nil {
		k.VideosChanged()
	}
	if tool == nil || k.Backlog == nil {
		return nil
	}
	name := now.Source + " " + now.Version
	logger.Info("videos are read", "ffmpeg", name)
	if err := k.retryVideos(ctx, name); err != nil {
		return err
	}
	dirs, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		if err := k.Backlog.Queue(ctx, d.Path, nil); err != nil {
			return fmt.Errorf("queue the videos of a library folder: %w", err)
		}
	}
	return nil
}

// retryVideos puts the failed thumbnails of videos back in the queue, once
// for each tool.
func (k *Thumbwork) retryVideos(ctx context.Context, name string) error {
	last, err := setting.Read[string](ctx, k.Lib, keyVideoTool)
	if err != nil || last == name {
		return err
	}
	failed, err := k.Lib.FailedJobs(ctx, c.JobThumbnail, -1)
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		ids, err := k.Lib.QueryIDs(ctx, c.Query{
			WholeLibrary: true, Only: conv.Map(failed, func(j c.Job) c.FileID { return j.File }),
			Kinds: []c.MediaKind{c.KindVideo}, ShowHidden: true, Nsfw: c.NsfwAll,
		})
		if err != nil {
			return err
		}
		jobs, err := k.Backlog.jobsFor(ctx, ids, c.PriorityBacklog)
		if err != nil {
			return err
		}
		if err := k.Lib.Ensure(ctx, jobs, true); err != nil {
			return err
		}
	}
	return setting.Write(ctx, k.Lib, keyVideoTool, name)
}

// videoVersion is what the recipe adds to the version of a video's pictures.
var videoVersion = "-" + videoAdapter + strconv.Itoa(videoRecipe)
