package thumbwork

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"reflib/internal/app/setting"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

func TestOnlyAGIFOrAWebPOfTwoFramesOrMoreHasALength(t *testing.T) {
	t.Parallel()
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

func TestOnlyTheLastAnimationsAreKept(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	if state, _ := setting.Read[animSwept](tctx, lib, settingAnimSwept); !state.Done {
		t.Errorf("the sweep is not kept as done: %+v", state)
	}
	if err := sweep.Run(tctx); err != nil || len(headers.asked()) != 4 {
		t.Errorf("a second run read again: %v, %v", headers.asked(), err)
	}
}

// A sweep the worker's end stopped goes on after the last page it kept,
// at the next start.
func TestAStoppedSweepGoesOnWhereItWas(t *testing.T) {
	t.Parallel()
	lib, ids := animLib(t, "animated-1.gif", "animated-2.gif")
	gone := &fakeHeaders{err: context.DeadlineExceeded}
	if err := NewAnimationSweep(lib, gone, platformtest.NewFake(), aRun(), nil).Run(tctx); err == nil {
		t.Fatal("a sweep without a worker ended well")
	}
	if state, _ := setting.Read[animSwept](tctx, lib, settingAnimSwept); state.Done || state.After != 0 {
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
	t.Parallel()
	lib, _ := animLib(t, "animated.gif")
	headers := &fakeHeaders{}
	ctx, cancel := context.WithCancel(tctx)
	cancel()
	err := NewAnimationSweep(lib, headers, platformtest.NewFake(), aRun(), func() bool { return true }).Run(ctx)
	if err == nil || len(headers.asked()) != 0 {
		t.Errorf("a held sweep read %v and ended with %v", headers.asked(), err)
	}
}
