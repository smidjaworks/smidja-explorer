package app

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"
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
	core.Thumbs = thumbwork.NewThumbs(thumbs.NewMemory(), maker, core.Lib, core.Files)
	loc, err := browse.NewNavService(core.Browser).Open(tctx, root)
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
	maker.Calls.Store(0)
	return core, maker, read[1], read[4]
}

func animURL(r api.FileRow) string {
	return api.RouteAnim + strconv.FormatInt(r.ID, 10) + "?v=" + r.ThumbV
}

func TestTheProbeSaysWhichFilesAreAnimated(t *testing.T) {
	t.Parallel()
	_, _, animated, still := animCore(t)
	if animated.AnimMs != 700 {
		t.Errorf("animated.gif plays for %d ms, want 700", animated.AnimMs)
	}
	if still.AnimMs != 0 {
		t.Errorf("still.gif, one frame, plays for %d ms", still.AnimMs)
	}
}

func TestAnAnimationIsMadeOnceAndThenComesFromTheCache(t *testing.T) {
	t.Parallel()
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
	if n := maker.Calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want 1: an animation is kept", n)
	}
	p, _ := maker.Last.Load().(c.ThumbnailParams)
	set := thumbwork.DefaultThumbSettings
	if p.Frames != thumbwork.AnimationFrames || p.MaxMs != thumbwork.AnimationMs || p.Size != set.Size || p.Quality != set.Quality || p.Probe || p.Format != "" {
		t.Errorf("asked for %+v", p)
	}
	if got := fetch(h, api.RouteAnim+strconv.FormatInt(animated.ID, 10)+"?v=old"); got.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("an old version may not be kept: %q", got.Header().Get("Cache-Control"))
	}
}

func TestChangedThumbnailSettingsMakeTheAnimationAgain(t *testing.T) {
	t.Parallel()
	core, maker, animated, _ := animCore(t)
	h := core.Routes(http.NotFoundHandler())
	fetch(h, animURL(animated))
	core.Thumbs.SetSettings(thumbwork.ThumbSettings{Size: 512, Quality: 90})
	if got := fetch(h, animURL(animated)); got.Code != 200 || maker.Calls.Load() != 2 {
		t.Errorf("got %d after %d calls: an animation is of the thumbnail's size and quality", got.Code, maker.Calls.Load())
	}
	if p, _ := maker.Last.Load().(c.ThumbnailParams); p.Size != 512 || p.Quality != 90 {
		t.Errorf("asked for %+v", p)
	}
}

func TestNoAnimationOfAFileThatIsNotAnimated(t *testing.T) {
	t.Parallel()
	core, maker, _, still := animCore(t)
	h := core.Routes(http.NotFoundHandler())
	if got := fetch(h, animURL(still)); got.Code != 404 {
		t.Errorf("a still: got %d, want 404", got.Code)
	}
	if got := fetch(h, api.RouteAnim+"9999"); got.Code != 404 {
		t.Errorf("no such file: got %d, want 404", got.Code)
	}
	if n := maker.Calls.Load(); n != 0 {
		t.Errorf("the worker was asked %d times for files that are not animated", n)
	}
}

// A file the library holds as animated and the worker refuses (it changed
// on disk, or passes a limit): the tile keeps its still.
func TestAnAnimationTheWorkerRefusesIsNoPicture(t *testing.T) {
	t.Parallel()
	core, maker, _, still := animCore(t)
	if err := core.Lib.SetDuration(tctx, c.FileID(still.ID), 500); err != nil {
		t.Fatal(err)
	}
	h := core.Routes(http.NotFoundHandler())
	if got := fetch(h, animURL(still)); got.Code != 415 {
		t.Errorf("got %d, want 415", got.Code)
	}
	maker.Gone.Store(true)
	if got := fetch(h, animURL(still)); got.Code != 503 {
		t.Errorf("without a worker: got %d, want 503", got.Code)
	}
}
