package thumbwork

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/formats"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
	"reflib/internal/video"

	c "reflib/internal/contracts"
)

// fakeVideos reads every video as one of 20 seconds, or fails with err. Its
// previews are of sizes bytes, one for each quality in turn.
type fakeVideos struct {
	err    error
	probes atomic.Int32
	joins  atomic.Int32
	sizes  []int
	dir    string
}

func (f *fakeVideos) Moments(_ context.Context, _ string, _ video.Info, _ int, base string) (video.Moments, error) {
	return video.Moments{}, errors.Join(f.err, os.WriteFile(video.PreviewFiles(base)[0], []byte("raw"), 0o600))
}

func (f *fakeVideos) Join(_ context.Context, _ video.Moments, _ int) (string, error) {
	n := int(f.joins.Add(1)) - 1
	to := filepath.Join(f.dir, "joined.webp")
	return to, os.WriteFile(to, make([]byte, f.sizes[n]), 0o600)
}

func (f *fakeVideos) Probe(context.Context, string) (video.Info, error) {
	f.probes.Add(1)
	return video.Info{Width: 1920, Height: 1080, DurationMs: 20_000, Format: "h264"}, f.err
}

func (f *fakeVideos) Frame(_ context.Context, _ string, _ video.Info, to string) error {
	return os.WriteFile(to, []byte{0xFF, 0xD8, 0xFF}, 0o600)
}

// videoWork is a library folder of film.mp4 and pose.png, with the
// thumbnails and their backlog, which is never started.
type videoWork struct {
	*Thumbwork
	lib      *memlib.Library
	maker    *fakeMaker
	root     string
	film     c.FileID
	coloured atomic.Int32
}

func newVideoWork(t *testing.T) *videoWork {
	t.Helper()
	lib, files := memlib.New(), platformtest.NewFake()
	root := t.TempDir()
	var entries []c.ScanEntry
	for name, kind := range map[string]c.MediaKind{"film.mp4": c.KindVideo, "pose.png": c.KindImage} {
		must(t, os.WriteFile(filepath.Join(root, name), []byte(name), 0o600))
		entries = append(entries, c.ScanEntry{Name: name, Kind: kind, Size: int64(len(name))})
	}
	dir, err := lib.EnsureDir(tctx, root)
	must(t, err)
	must(t, lib.SetLibrary(tctx, dir.ID, true))
	must(t, lib.UpsertScan(tctx, root, entries))
	w := &videoWork{lib: lib, maker: &fakeMaker{}, root: root}
	w.Thumbwork = NewThumbwork(apptest.NewBase(lib, files, files))
	w.Thumbs = NewThumbs(thumbs.NewMemory(), w.maker, lib, files)
	w.Thumbs.StandIns = NewStandIns(t.TempDir(), files)
	w.Thumbs.Coloured = func(context.Context, c.FileID, []byte) { w.coloured.Add(1) }
	t.Cleanup(w.Thumbs.StandIns.Close)
	t.Cleanup(w.Thumbs.Close)
	w.Backlog = NewBacklog(lib, w.Thumbs, func() bool { return true }, aRun())
	ids, err := lib.QueryIDs(tctx, c.Query{WholeLibrary: true, Kinds: []c.MediaKind{c.KindVideo}})
	must(t, err)
	w.film = ids[0]
	return w
}

// file is the film's row.
func (w *videoWork) file(t *testing.T) c.File {
	t.Helper()
	files, err := w.lib.Files(tctx, []c.FileID{w.film})
	must(t, err)
	return files[0]
}

// jobs are the thumbnail jobs of the film.
func (w *videoWork) jobs(t *testing.T) []c.Job {
	t.Helper()
	jobs, err := w.lib.JobsFor(tctx, c.JobThumbnail, []c.FileID{w.film})
	must(t, err)
	return jobs
}

func TestAVideoHasNoJobUntilThereIsFFmpeg(t *testing.T) {
	t.Parallel()
	w := newVideoWork(t)
	must(t, w.Backlog.Queue(tctx, w.root, nil))
	if n := len(w.jobs(t)); n != 0 {
		t.Fatalf("%d jobs with no ffmpeg", n)
	}
	if by, why := w.Thumbs.Drawn(w.file(t)); by != "" || why != api.UndrawnNoTool || w.Thumbs.Version(w.file(t)) != "" {
		t.Errorf("the row says %q, %q", by, why)
	}
	must(t, w.UseVideoTool(tctx, &fakeVideos{}, api.VideoSupport{Source: "path", Version: "8"}))
	if n := len(w.jobs(t)); n != 1 {
		t.Fatalf("%d jobs once there is one", n)
	}
	if _, why := w.Thumbs.Drawn(w.file(t)); why != "" || w.Thumbs.Version(w.file(t)) == "" {
		t.Errorf("the row still says %q", why)
	}
}

func TestAVideosThumbnailIsItsFrameAndItsHashStays(t *testing.T) {
	t.Parallel()
	w := newVideoWork(t)
	must(t, w.UseVideoTool(tctx, &fakeVideos{}, api.VideoSupport{Source: "path", Version: "8"}))
	if _, err := w.lib.SetMD5(tctx, w.file(t), "md5-film"); err != nil {
		t.Fatal(err)
	}
	must(t, w.Backlog.fill(tctx, w.film))
	p, _ := w.maker.Last.Load().(c.ThumbnailParams)
	if p.Probe || filepath.Ext(p.Path) != StandInJPEG {
		t.Errorf("the worker was asked %+v, want the frame and no probe", p)
	}
	f := w.file(t)
	if f.DurationMs != 20_000 || f.Width != 1920 || f.MD5 != "md5-film" || f.PHash != 0 || f.Kind != c.KindVideo || !f.Probed {
		t.Errorf("the film is %+v", f)
	}
	if n := w.coloured.Load(); n != 0 {
		t.Error("a palette was made of a frame")
	}
	// ffmpeg goes: the thumbnail made stays, and nothing new is asked.
	version := w.Thumbs.Version(f)
	must(t, w.UseVideoTool(tctx, nil, api.VideoSupport{Source: api.VideoNone}))
	if w.Thumbs.Version(f) != version || w.Thumbs.makes(f) {
		t.Error("the thumbnail went with ffmpeg, or is asked for without it")
	}
	if data, err := w.Thumbs.Get(tctx, f, filepath.Join(w.root, f.Name), c.ThumbNormal); err != nil || len(data) == 0 {
		t.Errorf("the stored thumbnail: %v", err)
	}
}

func TestADamagedVideoFailsOnceAndIsTriedAgainWithAnotherFFmpeg(t *testing.T) {
	t.Parallel()
	w := newVideoWork(t)
	bad := &fakeVideos{err: &c.WorkerError{Code: c.ErrDecodeFailed, Message: "damaged"}}
	must(t, w.UseVideoTool(tctx, bad, api.VideoSupport{Source: "path", Version: "8"}))
	must(t, w.Backlog.one(tctx, w.jobs(t)[0]))
	if j := w.jobs(t); len(j) != 1 || j[0].State != c.JobFailed || j[0].LastError != c.ErrDecodeFailed {
		t.Fatalf("the job is %+v", j)
	}
	if _, why := w.Thumbs.Drawn(w.file(t)); why != api.UndrawnUnreadable {
		t.Errorf("the row says %q", why)
	}
	_, err := w.Thumbs.Get(tctx, w.file(t), filepath.Join(w.root, "film.mp4"), c.ThumbNormal)
	if err == nil || bad.probes.Load() != 1 {
		t.Errorf("a refused video was read %d times, %v", bad.probes.Load(), err)
	}
	must(t, w.UseVideoTool(tctx, bad, api.VideoSupport{Source: "path", Version: "8"})) // the same one, at the next start
	if j := w.jobs(t); j[0].State != c.JobFailed {
		t.Errorf("the same ffmpeg tries again: %+v", j)
	}
	must(t, w.UseVideoTool(tctx, &fakeVideos{}, api.VideoSupport{Source: "pack", Version: "8.1"}))
	if j := w.jobs(t); j[0].State != c.JobPending {
		t.Errorf("another ffmpeg does not: %+v", j)
	}
	must(t, w.Backlog.fill(tctx, w.film))
	if !w.file(t).Probed {
		t.Error("the video was not read")
	}
}

// The models, the palettes and the look-alikes list by Drawn.
func TestAVideoIsFramedAndNotDrawn(t *testing.T) {
	t.Parallel()
	r := formats.App()
	for _, name := range []string{"a.mp4", "a.TS", "a.mkv"} {
		if !r.Framed(name) || r.Draws(name) {
			t.Errorf("%s: framed %v, drawn %v", name, r.Framed(name), r.Draws(name))
		}
	}
	if r.Framed("a.gif") || r.Framed("a.mp3") {
		t.Error("what is no video is framed")
	}
}

// The preview is made once, at the lower quality when the first is too large,
// and nothing of the making stays.
func TestAVideosPreviewIsMadeOnceAndSmallEnough(t *testing.T) {
	t.Parallel()
	for name, v := range map[string]struct {
		sizes []int
		want  int
		joins int32
	}{
		"small":          {[]int{100}, 100, 1},
		"small at lower": {[]int{previewMax + 1, 200}, 200, 2},
		"too large":      {[]int{previewMax + 1, previewMax + 1}, 0, 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newVideoWork(t)
			tool := &fakeVideos{sizes: v.sizes, dir: t.TempDir()}
			must(t, w.UseVideoTool(tctx, tool, api.VideoSupport{Source: "path"}))
			f, path := w.file(t), filepath.Join(w.root, "film.mp4")
			if _, err := w.Thumbs.Animation(tctx, f, path); !errors.Is(err, ErrNoThumb) {
				t.Fatalf("a video not read yet: %v", err)
			}
			f.Width, f.Height, f.DurationMs = 640, 360, 20_000
			data, err := w.Thumbs.Animation(tctx, f, path)
			if len(data) != v.want || (v.want == 0) != errors.Is(err, ErrNoThumb) {
				t.Fatalf("%d bytes, %v; want %d", len(data), err, v.want)
			}
			if v.want > 0 {
				_, err = w.Thumbs.Animation(tctx, f, path)
				must(t, err)
			}
			if n := tool.joins.Load(); n != v.joins {
				t.Errorf("joined %d times, want %d", n, v.joins)
			}
			left, err := os.ReadDir(w.Thumbs.StandIns.dir)
			must(t, err)
			if len(left) != 0 {
				t.Errorf("left behind: %v", left)
			}
		})
	}
}

// The app's own ffmpeg is removed only once nothing reads a video with it.
func TestTheToolIsLetGoOnceItsVideosAreRead(t *testing.T) {
	t.Parallel()
	var v videoReader
	if tool, done := v.use(); tool != nil {
		t.Fatal("a tool where none was set")
	} else {
		done()
	}
	v.set(&fakeVideos{})
	_, done := v.use()
	before := v.set(nil)
	if v.there() {
		t.Error("the tool is still given out")
	}
	ended := make(chan struct{})
	go func() { before.Wait(); close(ended) }()
	select {
	case <-ended:
		t.Fatal("let go while a video is read")
	case <-time.After(20 * time.Millisecond):
	}
	done()
	<-ended
}
