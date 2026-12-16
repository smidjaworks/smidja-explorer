package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"

	c "reflib/internal/contracts"
)

// thumbCore is the test folder opened, with thumbnails on. rows holds
// a.png, b.tif and notes.txt, in that order.
func thumbCore(t *testing.T) (http.Handler, *fakeMaker, []api.FileRow) {
	t.Helper()
	core, maker, rows := thumbCoreOf(t)
	return core.Routes(http.NotFoundHandler()), maker, rows
}

// thumbCoreOf is thumbCore with the core itself.
func thumbCoreOf(t *testing.T) (*Core, *fakeMaker, []api.FileRow) {
	t.Helper()
	ctx := tctx
	core, _, root := newCore(t)
	maker := &fakeMaker{}
	memThumbs(core, maker)
	loc, err := browse.NewNavService(core.Browser).Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	lib := NewLibraryService(core)
	res, err := lib.Query(ctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := lib.Rows(res.IDs)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows: %v, %v", rows, err)
	}
	return core, maker, rows
}

func thumbURL(r api.FileRow, version string) string {
	return api.RouteThumb + strconv.FormatInt(r.ID, 10) + "?v=" + version
}

func fetch(h http.Handler, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	return rec
}

func TestAThumbnailIsMadeOnceAndThenComesFromTheStore(t *testing.T) {
	t.Parallel()
	h, maker, rows := thumbCore(t)
	png := rows[0]
	if png.ThumbV == "" {
		t.Fatal("an image row carries no thumbnail version")
	}
	for range 2 {
		got := fetch(h, thumbURL(png, png.ThumbV))
		if got.Code != 200 || !strings.HasPrefix(got.Body.String(), "webp of ") || got.Header().Get("Content-Type") != "image/webp" {
			t.Fatalf("thumb: %d %q %v", got.Code, got.Body.String(), got.Header())
		}
		if !strings.Contains(got.Header().Get("Cache-Control"), "immutable") {
			t.Errorf("the current version may be kept by the webview: %q", got.Header().Get("Cache-Control"))
		}
	}
	if n := maker.Calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want once", n)
	}
	if p, _ := maker.Last.Load().(c.ThumbnailParams); p.Size != thumbwork.DefaultThumbSettings.Size || p.Quality != thumbwork.DefaultThumbSettings.Quality {
		t.Errorf("asked for %+v", p)
	}
}

func TestAnOldVersionIsAnsweredButNotKept(t *testing.T) {
	t.Parallel()
	h, _, rows := thumbCore(t)
	got := fetch(h, thumbURL(rows[0], "stale"))
	if got.Code != 200 || got.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("got %d %q", got.Code, got.Header().Get("Cache-Control"))
	}
}

func TestTheLargeSizeIsTwiceTheNormal(t *testing.T) {
	t.Parallel()
	h, maker, rows := thumbCore(t)
	if got := fetch(h, thumbURL(rows[0], rows[0].ThumbV)+"&s=l"); got.Code != 200 {
		t.Fatalf("got %d", got.Code)
	}
	if p, _ := maker.Last.Load().(c.ThumbnailParams); p.Size != 2*thumbwork.DefaultThumbSettings.Size {
		t.Errorf("asked for %d pixels", p.Size)
	}
}

func TestAFileTheWorkerCannotDrawIsRefusedAndNotTriedAgain(t *testing.T) {
	t.Parallel()
	h, maker, rows := thumbCore(t)
	tif := rows[1]
	for range 2 {
		if got := fetch(h, thumbURL(tif, tif.ThumbV)); got.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("got %d, want 415", got.Code)
		}
	}
	if n := maker.Calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want once", n)
	}
}

func TestAFileThatIsNoImageHasNoThumbnail(t *testing.T) {
	t.Parallel()
	h, maker, rows := thumbCore(t)
	text := rows[2]
	if text.ThumbV != "" {
		t.Errorf("a text file carries a thumbnail version: %q", text.ThumbV)
	}
	if got := fetch(h, thumbURL(text, "x")); got.Code != 404 {
		t.Errorf("got %d, want 404", got.Code)
	}
	if got := fetch(h, api.RouteThumb+"999999"); got.Code != 404 {
		t.Errorf("an unknown file: got %d, want 404", got.Code)
	}
	if maker.Calls.Load() != 0 {
		t.Error("the worker was asked")
	}
}

func TestRequestsForOneThumbnailShareOneCall(t *testing.T) {
	t.Parallel()
	h, maker, rows := thumbCore(t)
	maker.Hold = make(chan struct{})
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = fetch(h, thumbURL(rows[0], rows[0].ThumbV)).Code
		}()
	}
	close(maker.Hold)
	wg.Wait()
	for _, code := range codes {
		if code != 200 {
			t.Errorf("got %d", code)
		}
	}
	// A request that arrives after the first call has stored the thumbnail
	// finds it in the store. One that looked in the store just before, and
	// joins after the call ended, starts a call of its own, which finds the
	// thumbnail and its kept probe there (TestALateRequestAsksTheWorkerNoMore).
	// The count is one either way.
	if n := maker.Calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want once", n)
	}
}

func TestWithoutThumbnailsTheRouteAnswersNotFound(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	loc, _ := browse.NewNavService(core.Browser).Open(tctx, root)
	res, _ := NewLibraryService(core).Query(tctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
	h := core.Routes(http.NotFoundHandler())
	if got := fetch(h, api.RouteThumb+strconv.FormatInt(res.IDs[0], 10)); got.Code != 404 {
		t.Errorf("got %d, want 404", got.Code)
	}
}

func TestAPreviewIsALargeJPEGMadeOnceAndThenComesFromTheCache(t *testing.T) {
	t.Parallel()
	h, maker, rows := thumbCore(t)
	url := api.RoutePreview + strconv.FormatInt(rows[0].ID, 10) + "?v=" + rows[0].ThumbV
	for range 2 {
		got := fetch(h, url)
		if got.Code != 200 || got.Header().Get("Content-Type") != "image/jpeg" {
			t.Fatalf("got %d %s", got.Code, got.Header().Get("Content-Type"))
		}
		if cc := got.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
			t.Errorf("Cache-Control %q: the current version may be kept", cc)
		}
	}
	if n := maker.Calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want 1: a preview is kept", n)
	}
	p, _ := maker.Last.Load().(c.ThumbnailParams)
	if p.Size != thumbwork.PreviewSize || p.Quality != thumbwork.PreviewQuality || p.Format != "jpeg" {
		t.Errorf("asked for %+v", p)
	}
}

func TestChangedThumbnailSettingsKeepThePreview(t *testing.T) {
	t.Parallel()
	core, maker, rows := thumbCoreOf(t)
	h := core.Routes(http.NotFoundHandler())
	url := api.RoutePreview + strconv.FormatInt(rows[0].ID, 10)
	fetch(h, url)
	core.Thumbs.SetSettings(thumbwork.ThumbSettings{Size: 512, Quality: 90})
	if got := fetch(h, url); got.Code != 200 || maker.Calls.Load() != 1 {
		t.Errorf("got %d after %d calls: a preview does not depend on the thumbnail settings", got.Code, maker.Calls.Load())
	}
}

func TestNoPreviewOfAFileTheWorkerCannotDrawOrThatIsNoImage(t *testing.T) {
	t.Parallel()
	h, _, rows := thumbCore(t)
	if got := fetch(h, api.RoutePreview+strconv.FormatInt(rows[1].ID, 10)); got.Code != 415 {
		t.Errorf("a broken image: got %d, want 415", got.Code)
	}
	if got := fetch(h, api.RoutePreview+strconv.FormatInt(rows[2].ID, 10)); got.Code != 404 {
		t.Errorf("a text file: got %d, want 404", got.Code)
	}
}

// refusingProbes cannot keep a probe.
type refusingProbes struct{}

func (refusingProbes) SetProbe(context.Context, c.FileID, c.ProbeInfo) error {
	return errors.New("the probe cannot be kept")
}

func (refusingProbes) SetVideoProbe(context.Context, c.FileID, c.VideoProbe) error { return nil }

func (refusingProbes) PutEvidence(context.Context, []c.Evidence) error { return nil }

// A thumbnail that was made and stored is shown even when the probe made
// with it could not be kept: the probe is the backlog's to try again.
func TestAThumbnailIsShownWhenOnlyItsProbeWasNotKept(t *testing.T) {
	t.Parallel()
	core, _, rows := thumbCoreOf(t)
	core.Thumbs.Probes = refusingProbes{}
	png := rows[0]
	got := fetch(core.Routes(http.NotFoundHandler()), thumbURL(png, png.ThumbV))
	if got.Code != http.StatusOK || !strings.HasPrefix(got.Body.String(), "webp of ") {
		t.Errorf("got %d %q, want the thumbnail", got.Code, got.Body.String())
	}
}
