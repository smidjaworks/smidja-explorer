package app

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// animCore is the test folder with two GIFs added, opened with thumbnails
// on and every thumbnail made, so every file was read. It gives the rows of
// animated.gif and still.gif.
func animCore(t *testing.T) (core *Core, maker *fakeMaker, animated, still api.FileRow) {
	t.Helper()
	core, _, root := newCore(t)
	for _, name := range []string{"animated.gif", "still.gif"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	maker = &fakeMaker{}
	core.Thumbs = NewThumbs(thumbs.NewMemory(), maker, core.Lib, core.Files)
	loc, err := NewNavService(core).Open(tctx, root)
	if err != nil {
		t.Fatal(err)
	}
	lib, h := NewLibraryService(core), core.Routes(http.NotFoundHandler())
	rows := func() []api.FileRow {
		res, err := lib.Query(tctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
		if err != nil {
			t.Fatal(err)
		}
		rows, err := lib.Rows(res.IDs)
		if err != nil || len(rows) != 5 {
			t.Fatalf("rows: %v, %v", rows, err)
		}
		return rows
	}
	for _, r := range rows() {
		fetch(h, thumbURL(r, r.ThumbV))
	}
	read := rows() // a.png, animated.gif, b.tif, notes.txt, still.gif
	maker.calls.Store(0)
	return core, maker, read[1], read[4]
}

func animURL(r api.FileRow) string {
	return api.RouteAnim + strconv.FormatInt(r.ID, 10) + "?v=" + r.ThumbV
}

func TestTheProbeSaysWhichFilesAreAnimated(t *testing.T) {
	_, _, animated, still := animCore(t)
	if animated.AnimMs != 700 {
		t.Errorf("animated.gif plays for %d ms, want 700", animated.AnimMs)
	}
	if still.AnimMs != 0 {
		t.Errorf("still.gif, one frame, plays for %d ms", still.AnimMs)
	}
}

func TestOnlyAGIFOrAWebPOfTwoFramesOrMoreHasALength(t *testing.T) {
	cases := []struct {
		format string
		frames int
		ms     int64
		want   int64
	}{
		{"gif", 6, 700, 700},
		{"webp", 2, 200, 200},
		{"gif", 1, 0, 0},
		{"gif", 0, 0, 0}, // a worker that does not say
		{"gif", 2, 0, 1}, // frames that play have a length
		{"tiff", 4, 400, 0},
		{"avif", 12, 480, 0},
	}
	for _, k := range cases {
		res := c.ThumbnailResult{SourceFormat: k.format, Frames: k.frames, DurationMs: k.ms}
		if got := probeInfo(res).DurationMs; got != k.want {
			t.Errorf("%s, %d frames, %d ms: kept %d, want %d", k.format, k.frames, k.ms, got, k.want)
		}
	}
}

func TestAnAnimationIsMadeOnceAndThenComesFromTheCache(t *testing.T) {
	core, maker, animated, _ := animCore(t)
	h := core.Routes(http.NotFoundHandler())
	for range 2 {
		got := fetch(h, animURL(animated))
		if got.Code != 200 || got.Header().Get("Content-Type") != "image/webp" || !strings.HasPrefix(got.Body.String(), "animation of ") {
			t.Fatalf("got %d %s %q", got.Code, got.Header().Get("Content-Type"), got.Body.String())
		}
		if cc := got.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
			t.Errorf("Cache-Control %q: the current version may be kept", cc)
		}
	}
	if n := maker.calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want 1: an animation is kept", n)
	}
	p, _ := maker.last.Load().(c.ThumbnailParams)
	set := DefaultThumbSettings
	if p.Frames != AnimationFrames || p.MaxMs != AnimationMs || p.Size != set.Size || p.Quality != set.Quality || p.Probe || p.Format != "" {
		t.Errorf("asked for %+v", p)
	}
	if got := fetch(h, api.RouteAnim+strconv.FormatInt(animated.ID, 10)+"?v=old"); got.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("an old version may not be kept: %q", got.Header().Get("Cache-Control"))
	}
}

func TestChangedThumbnailSettingsMakeTheAnimationAgain(t *testing.T) {
	core, maker, animated, _ := animCore(t)
	h := core.Routes(http.NotFoundHandler())
	fetch(h, animURL(animated))
	core.Thumbs.SetSettings(ThumbSettings{Size: 512, Quality: 90})
	if got := fetch(h, animURL(animated)); got.Code != 200 || maker.calls.Load() != 2 {
		t.Errorf("got %d after %d calls: an animation is of the thumbnail's size and quality", got.Code, maker.calls.Load())
	}
	if p, _ := maker.last.Load().(c.ThumbnailParams); p.Size != 512 || p.Quality != 90 {
		t.Errorf("asked for %+v", p)
	}
}

func TestNoAnimationOfAFileThatIsNotAnimated(t *testing.T) {
	core, maker, _, still := animCore(t)
	h := core.Routes(http.NotFoundHandler())
	if got := fetch(h, animURL(still)); got.Code != 404 {
		t.Errorf("a still: got %d, want 404", got.Code)
	}
	if got := fetch(h, api.RouteAnim+"9999"); got.Code != 404 {
		t.Errorf("no such file: got %d, want 404", got.Code)
	}
	if n := maker.calls.Load(); n != 0 {
		t.Errorf("the worker was asked %d times for files that are not animated", n)
	}
}

// A file the library holds as animated and the worker refuses (it changed
// on disk, or passes a limit): the tile keeps its still.
func TestAnAnimationTheWorkerRefusesIsNoPicture(t *testing.T) {
	core, maker, _, still := animCore(t)
	if err := core.Lib.SetDuration(tctx, c.FileID(still.ID), 500); err != nil {
		t.Fatal(err)
	}
	h := core.Routes(http.NotFoundHandler())
	if got := fetch(h, animURL(still)); got.Code != 415 {
		t.Errorf("got %d, want 415", got.Code)
	}
	maker.gone.Store(true)
	if got := fetch(h, animURL(still)); got.Code != 503 {
		t.Errorf("without a worker: got %d, want 503", got.Code)
	}
}

func TestOnlyTheLastAnimationsAreKept(t *testing.T) {
	store := thumbs.NewMemory()
	th := NewThumbs(store, &bigMaker{}, nil, platformtest.NewFake())
	th.AnimationCap = 4 * bigPreview
	n := 7
	file := func(id c.FileID) c.File {
		return c.File{ID: id, ScanEntry: c.ScanEntry{Kind: c.KindImage, Name: "a.gif"}, ProbeInfo: c.ProbeInfo{DurationMs: 500}}
	}
	for id := c.FileID(1); id <= c.FileID(n); id++ {
		if _, err := th.Animation(tctx, file(id), "a.gif"); err != nil {
			t.Fatal(err)
		}
	}
	version := th.version(file(1)) + animationVersion
	for id := c.FileID(1); id <= c.FileID(n); id++ {
		_, ok, _ := store.GetAnimation(tctx, id, version)
		if want := id > c.FileID(n-4); ok != want {
			t.Errorf("animation %d kept: %v, want %v; the cap holds the last four", id, ok, want)
		}
	}
	if _, ok, _ := store.GetPreview(tctx, c.FileID(n), version); ok {
		t.Error("an animation was kept among the previews")
	}
}

// fakeHeaders stands in for the worker's header method: a file with
// "animated" in its name is a GIF of six frames that play for 700 ms,
// "broken" cannot be read, and any other has one frame.
type fakeHeaders struct {
	mu    sync.Mutex
	paths []string
	err   error // when set, every call fails with it
}

func (h *fakeHeaders) Header(_ context.Context, p c.HeaderParams) (c.HeaderResult, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.paths = append(h.paths, filepath.Base(p.Path))
	name := filepath.Base(p.Path)
	switch {
	case h.err != nil:
		return c.HeaderResult{}, h.err
	case strings.Contains(name, "broken"):
		return c.HeaderResult{}, &c.WorkerError{Code: c.ErrDecodeFailed, Message: "cut short"}
	case strings.Contains(name, "animated"):
		return c.HeaderResult{Width: 4, Height: 3, SourceFormat: "gif", Frames: 6, DurationMs: 700}, nil
	}
	return c.HeaderResult{Width: 4, Height: 3, SourceFormat: "gif", Frames: 1}, nil
}

func (h *fakeHeaders) asked() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.paths...)
}

// animLib is a library with files read before the probe told their
// length: by name, each one's ID.
func animLib(t *testing.T, names ...string) (*memlib.Library, map[string]c.FileID) {
	t.Helper()
	lib := memlib.New()
	dir := filepath.Join(t.TempDir(), "lib")
	entries := make([]c.ScanEntry, len(names))
	for i, name := range names {
		entries[i] = c.ScanEntry{Name: name, Kind: c.KindImage, Size: int64(i + 1)}
	}
	if err := lib.UpsertScan(tctx, dir, entries); err != nil {
		t.Fatal(err)
	}
	d, err := lib.DirByPath(tctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}})
	if err != nil {
		t.Fatal(err)
	}
	files, err := lib.Files(tctx, ids)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]c.FileID{}
	for _, f := range files {
		byName[f.Name] = f.ID
		if !strings.Contains(f.Name, "unread") {
			if err := lib.SetProbe(tctx, f.ID, c.ProbeInfo{Width: 4, Height: 3, MD5: "m", Format: "gif"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	return lib, byName
}

func durationOf(t *testing.T, lib *memlib.Library, id c.FileID) int64 {
	t.Helper()
	files, err := lib.Files(tctx, []c.FileID{id})
	if err != nil || len(files) != 1 {
		t.Fatalf("file %d: %v, %v", id, files, err)
	}
	return files[0].DurationMs
}

func TestTheSweepSetsTheLengthOfTheAnimationsReadBefore(t *testing.T) {
	lib, ids := animLib(t, "animated.gif", "animated.webp", "still.gif", "broken.gif", "photo.png", "animated-unread.gif")
	headers := &fakeHeaders{}
	sweep := NewAnimationSweep(lib, headers, platformtest.NewFake(), aRun(), nil)
	if err := sweep.Run(tctx); err != nil {
		t.Fatal(err)
	}
	want := map[string]int64{"animated.gif": 700, "animated.webp": 700, "still.gif": 0, "broken.gif": 0, "photo.png": 0, "animated-unread.gif": 0}
	for name, ms := range want {
		if got := durationOf(t, lib, ids[name]); got != ms {
			t.Errorf("%s plays for %d ms, want %d", name, got, ms)
		}
	}
	// Only the GIFs and WebPs already read were asked for, by their header.
	if got := headers.asked(); len(got) != 4 {
		t.Errorf("the worker read the headers of %v, want the four .gif and .webp already read", got)
	}
	if state, _ := readSetting[animSwept](tctx, lib, settingAnimSwept); !state.Done {
		t.Errorf("the sweep is not kept as done: %+v", state)
	}
	if err := sweep.Run(tctx); err != nil || len(headers.asked()) != 4 {
		t.Errorf("a second run read again: %v, %v", headers.asked(), err)
	}
}

// A sweep the worker's end stopped goes on after the last page it kept,
// at the next start.
func TestAStoppedSweepGoesOnWhereItWas(t *testing.T) {
	lib, ids := animLib(t, "animated-1.gif", "animated-2.gif")
	gone := &fakeHeaders{err: context.DeadlineExceeded}
	if err := NewAnimationSweep(lib, gone, platformtest.NewFake(), aRun(), nil).Run(tctx); err == nil {
		t.Fatal("a sweep without a worker ended well")
	}
	if state, _ := readSetting[animSwept](tctx, lib, settingAnimSwept); state.Done || state.After != 0 {
		t.Fatalf("nothing was read, and the sweep is kept at %+v", state)
	}
	if err := NewAnimationSweep(lib, &fakeHeaders{}, platformtest.NewFake(), aRun(), nil).Run(tctx); err != nil {
		t.Fatal(err)
	}
	for name, id := range ids {
		if got := durationOf(t, lib, id); got != 700 {
			t.Errorf("%s plays for %d ms after the second run, want 700", name, got)
		}
	}
}

func TestAHeldSweepWaits(t *testing.T) {
	lib, _ := animLib(t, "animated.gif")
	headers := &fakeHeaders{}
	ctx, cancel := context.WithCancel(tctx)
	cancel()
	err := NewAnimationSweep(lib, headers, platformtest.NewFake(), aRun(), func() bool { return true }).Run(ctx)
	if err == nil || len(headers.asked()) != 0 {
		t.Errorf("a held sweep read %v and ended with %v", headers.asked(), err)
	}
}
