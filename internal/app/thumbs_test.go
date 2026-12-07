package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// fakeMaker stands in for the worker: it draws every file but a .tif, and
// counts what it was asked for. A file with "animated" in its name is a GIF
// of six frames that play for 700 ms; no other file gives an animation.
type fakeMaker struct {
	calls atomic.Int32
	last  atomic.Value  // the last c.ThumbnailParams
	hold  chan struct{} // when set, a call waits here
	gone  atomic.Bool   // the worker has stopped
	err   error         // when set before the first call, every call fails with it
}

func (m *fakeMaker) Thumbnail(_ context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error) {
	m.calls.Add(1)
	m.last.Store(p)
	if m.hold != nil {
		<-m.hold
	}
	switch {
	case m.err != nil:
		return c.ThumbnailResult{}, m.err
	case m.gone.Load():
		return c.ThumbnailResult{}, worker.ErrStopped
	case strings.HasSuffix(p.Path, ".tif"):
		return c.ThumbnailResult{}, &c.WorkerError{Code: c.ErrDecodeFailed, Message: "not a TIFF"}
	}
	animated := strings.Contains(filepath.Base(p.Path), "animated")
	if p.Frames > 0 {
		if !animated {
			return c.ThumbnailResult{}, &c.WorkerError{Code: c.ErrUnsupported, Message: "not an animation"}
		}
		return c.ThumbnailResult{Width: 4, Height: 3, Data: []byte("animation of " + p.Path)}, nil
	}
	res := c.ThumbnailResult{Width: 4, Height: 3, Data: []byte("webp of " + p.Path), Frames: 1}
	if p.Probe {
		res.MD5, res.SourceFormat, res.Grey = "md5 of "+p.Path, "png", make([]byte, 32*32)
		if animated {
			res.SourceFormat, res.Frames, res.DurationMs = "gif", 6, 700
		}
		if strings.HasSuffix(p.Path, ".jpg") {
			res.Metadata = map[string]string{"exif.Make": "Canon", "xmp.packet": "<x:xmpmeta/>"}
		}
	}
	return res, nil
}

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
	core.Thumbs = NewThumbs(thumbs.NewMemory(), maker, core.Lib, core.Files)
	loc, err := NewNavService(core).Open(ctx, root)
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
	if n := maker.calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want once", n)
	}
	if p, _ := maker.last.Load().(c.ThumbnailParams); p.Size != DefaultThumbSettings.Size || p.Quality != DefaultThumbSettings.Quality {
		t.Errorf("asked for %+v", p)
	}
}

func TestAnOldVersionIsAnsweredButNotKept(t *testing.T) {
	h, _, rows := thumbCore(t)
	got := fetch(h, thumbURL(rows[0], "stale"))
	if got.Code != 200 || got.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("got %d %q", got.Code, got.Header().Get("Cache-Control"))
	}
}

func TestTheLargeSizeIsTwiceTheNormal(t *testing.T) {
	h, maker, rows := thumbCore(t)
	if got := fetch(h, thumbURL(rows[0], rows[0].ThumbV)+"&s=l"); got.Code != 200 {
		t.Fatalf("got %d", got.Code)
	}
	if p, _ := maker.last.Load().(c.ThumbnailParams); p.Size != 2*DefaultThumbSettings.Size {
		t.Errorf("asked for %d pixels", p.Size)
	}
}

func TestAFileTheWorkerCannotDrawIsRefusedAndNotTriedAgain(t *testing.T) {
	h, maker, rows := thumbCore(t)
	tif := rows[1]
	for range 2 {
		if got := fetch(h, thumbURL(tif, tif.ThumbV)); got.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("got %d, want 415", got.Code)
		}
	}
	if n := maker.calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want once", n)
	}
}

func TestAFileThatIsNoImageHasNoThumbnail(t *testing.T) {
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
	if maker.calls.Load() != 0 {
		t.Error("the worker was asked")
	}
}

func TestRequestsForOneThumbnailShareOneCall(t *testing.T) {
	h, maker, rows := thumbCore(t)
	maker.hold = make(chan struct{})
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = fetch(h, thumbURL(rows[0], rows[0].ThumbV)).Code
		}()
	}
	close(maker.hold)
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
	if n := maker.calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want once", n)
	}
}

// take takes a turn that is sure to come.
func take(t *testing.T, q *turns) {
	t.Helper()
	if err := q.take(tctx); err != nil {
		t.Error(err)
	}
}

func TestTheNewestWaiterGetsTheNextTurn(t *testing.T) {
	q := newTurns(1)
	take(t, q)
	got := make(chan int, 3)
	for i := range 3 {
		go func() {
			take(t, q)
			got <- i
		}()
		// Each one must be waiting before the next is started.
		for waiting := 0; waiting <= i; {
			time.Sleep(time.Millisecond)
			q.mu.Lock()
			waiting = len(q.waiting)
			q.mu.Unlock()
		}
	}
	for _, want := range []int{2, 1, 0} {
		q.give()
		if i := <-got; i != want {
			t.Fatalf("waiter %d got the turn, want %d", i, want)
		}
	}
	q.give()
	take(t, q) // the place is free again
}

// A request that goes away while it waits for a turn, as a viewer that
// moved on, stops waiting and leaves the queue; the place goes to no one.
func TestAWaiterThatGoesAwayLeavesTheQueue(t *testing.T) {
	q := newTurns(1)
	take(t, q)
	ctx, cancel := context.WithCancel(tctx)
	done := make(chan error, 1)
	go func() { done <- q.take(ctx) }()
	eventually(t, "the request waits", func() bool {
		q.mu.Lock()
		defer q.mu.Unlock()
		return len(q.waiting) == 1
	})
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("take gave %v, want the context's error", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a request that went away kept waiting for its turn")
	}
	q.give()
	if q.free != 1 || len(q.waiting) != 0 {
		t.Errorf("%d free, %d waiting; want the place free", q.free, len(q.waiting))
	}
}

func TestWithoutThumbnailsTheRouteAnswersNotFound(t *testing.T) {
	core, _, root := newCore(t)
	loc, _ := NewNavService(core).Open(tctx, root)
	res, _ := NewLibraryService(core).Query(tctx, api.Filter{Dirs: []int64{loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
	h := core.Routes(http.NotFoundHandler())
	if got := fetch(h, api.RouteThumb+strconv.FormatInt(res.IDs[0], 10)); got.Code != 404 {
		t.Errorf("got %d, want 404", got.Code)
	}
}

func TestAPreviewIsALargeJPEGMadeOnceAndThenComesFromTheCache(t *testing.T) {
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
	if n := maker.calls.Load(); n != 1 {
		t.Errorf("the worker was asked %d times, want 1: a preview is kept", n)
	}
	p, _ := maker.last.Load().(c.ThumbnailParams)
	if p.Size != PreviewSize || p.Quality != PreviewQuality || p.Format != "jpeg" {
		t.Errorf("asked for %+v", p)
	}
}

func TestChangedThumbnailSettingsKeepThePreview(t *testing.T) {
	core, maker, rows := thumbCoreOf(t)
	h := core.Routes(http.NotFoundHandler())
	url := api.RoutePreview + strconv.FormatInt(rows[0].ID, 10)
	fetch(h, url)
	core.Thumbs.SetSettings(ThumbSettings{Size: 512, Quality: 90})
	if got := fetch(h, url); got.Code != 200 || maker.calls.Load() != 1 {
		t.Errorf("got %d after %d calls: a preview does not depend on the thumbnail settings", got.Code, maker.calls.Load())
	}
}

// A preview is not kept waiting by thumbnails: with every thumbnail turn
// taken, it still goes to the worker at once.
func TestAPreviewHasItsOwnLane(t *testing.T) {
	maker := &fakeMaker{}
	th := NewThumbs(thumbs.NewMemory(), maker, nil, platformtest.NewFake())
	for range worker.MaxInFlight - previewPlaces {
		take(t, th.turns) // a scrolling grid and the backlog hold them
	}
	done := make(chan error, 1)
	go func() {
		_, err := th.Preview(tctx, c.File{ID: 1, Kind: c.KindImage, Name: "a.png"}, "a.png")
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the preview waited for a thumbnail turn")
	}
}

// Thumbnails and previews together never ask the worker for more than it
// holds, so the newest-first order of the turns is the order it works in.
func TestTheLanesFitTheWorker(t *testing.T) {
	th := NewThumbs(thumbs.NewMemory(), &fakeMaker{}, nil, platformtest.NewFake())
	if got := th.turns.free + th.previews.free; got != worker.MaxInFlight {
		t.Errorf("%d places, the worker holds %d", got, worker.MaxInFlight)
	}
	if th.previews.free < 1 || th.turns.free < 1 {
		t.Errorf("a lane without a place: %d and %d", th.turns.free, th.previews.free)
	}
}

func TestOnlyTheLastPreviewsAreKept(t *testing.T) {
	store := thumbs.NewMemory()
	th := NewThumbs(store, &bigMaker{}, nil, platformtest.NewFake())
	th.PreviewCap = 4 * bigPreview
	n := 7
	for id := range c.FileID(n) {
		if _, err := th.Preview(tctx, c.File{ID: id + 1, Kind: c.KindImage, Name: "a.png"}, "a.png"); err != nil {
			t.Fatal(err)
		}
	}
	version := c.ThumbVersion(c.File{}, PreviewSize, PreviewQuality)
	for id := c.FileID(1); id <= c.FileID(n); id++ {
		_, ok, _ := store.GetPreview(tctx, id, version)
		if want := id > c.FileID(n-4); ok != want {
			t.Errorf("preview %d kept: %v, want %v; the cap holds the last four", id, ok, want)
		}
	}
}

// bigPreview is the size of a preview of bigMaker.
const bigPreview = 1000

// bigMaker makes previews of bigPreview bytes.
type bigMaker struct{}

func (bigMaker) Thumbnail(context.Context, c.ThumbnailParams) (c.ThumbnailResult, error) {
	return c.ThumbnailResult{Data: make([]byte, bigPreview)}, nil
}

func TestNoPreviewOfAFileTheWorkerCannotDrawOrThatIsNoImage(t *testing.T) {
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

func (refusingProbes) PutEvidence(context.Context, []c.Evidence) error { return nil }

// A thumbnail that was made and stored is shown even when the probe made
// with it could not be kept: the probe is the backlog's to try again.
func TestAThumbnailIsShownWhenOnlyItsProbeWasNotKept(t *testing.T) {
	core, _, rows := thumbCoreOf(t)
	core.Thumbs.Probes = refusingProbes{}
	png := rows[0]
	got := fetch(core.Routes(http.NotFoundHandler()), thumbURL(png, png.ThumbV))
	if got.Code != http.StatusOK || !strings.HasPrefix(got.Body.String(), "webp of ") {
		t.Errorf("got %d %q, want the thumbnail", got.Code, got.Body.String())
	}
}

// Close waits for a thumbnail being made on the caller's own goroutine, as
// the backlog's Fill makes it, so none writes to the store after Close,
// whatever order the shutdown stops things in. A Fill after Close makes none.
func TestCloseWaitsForAFillOnTheCallersGoroutine(t *testing.T) {
	maker := &fakeMaker{hold: make(chan struct{})}
	th := NewThumbs(thumbs.NewMemory(), maker, nil, platformtest.NewFake())
	f := c.File{ID: 1, Kind: c.KindImage, Name: "a.png"}
	filled := make(chan error, 1)
	go func() { filled <- th.Fill(tctx, f, "a.png") }()
	eventually(t, "the worker is asked", func() bool { return maker.calls.Load() == 1 })
	closed := make(chan struct{})
	go func() {
		th.Close()
		close(closed)
	}()
	select {
	case <-closed:
		t.Fatal("Close returned while a fill was with the worker")
	case <-time.After(50 * time.Millisecond):
	}
	close(maker.hold)
	<-closed
	<-filled
	if err := th.Fill(tctx, c.File{ID: 2, Kind: c.KindImage, Name: "b.png"}, "b.png"); !errors.Is(err, errThumbsClosed) {
		t.Errorf("a fill after Close gave %v, want errThumbsClosed", err)
	}
}

// keptProbes keeps every probe and counts them.
type keptProbes struct{ n atomic.Int32 }

func (p *keptProbes) SetProbe(context.Context, c.FileID, c.ProbeInfo) error {
	p.n.Add(1)
	return nil
}

func (*keptProbes) PutEvidence(context.Context, []c.Evidence) error { return nil }

// A request that looked in the store just before the first call stored the
// thumbnail, and joins only after that call ended, starts a call of its own
// with the probe its stale row asks for. It finds the thumbnail and the probe
// kept with it, and asks the worker no more.
func TestALateRequestAsksTheWorkerNoMore(t *testing.T) {
	maker, probes := &fakeMaker{}, &keptProbes{}
	th := NewThumbs(thumbs.NewMemory(), maker, probes, platformtest.NewFake())
	f := c.File{ID: 1, Kind: c.KindImage, Name: "a.png"}
	if _, err := th.Get(tctx, f, "a.png", c.ThumbNormal); err != nil {
		t.Fatal(err)
	}
	key := thumbKey{f.ID, c.ThumbNormal, th.version(f)}
	data, err := th.await(tctx, key, "a.png", th.probes(f, c.ThumbNormal), true)
	if err != nil || !strings.HasPrefix(string(data), "webp of ") {
		t.Fatalf("got %q, %v", data, err)
	}
	if n, kept := maker.calls.Load(), probes.n.Load(); n != 1 || kept != 1 {
		t.Errorf("the worker was asked %d times and %d probes kept, want once each", n, kept)
	}
}

// A file whose thumbnail is stored but whose probe was not kept is read
// again for the probe.
func TestAStoredThumbnailWithoutAKeptProbeIsProbed(t *testing.T) {
	maker, probes := &fakeMaker{}, &keptProbes{}
	store := thumbs.NewMemory()
	th := NewThumbs(store, maker, probes, platformtest.NewFake())
	f := c.File{ID: 1, Kind: c.KindImage, Name: "a.png"}
	key := thumbKey{f.ID, c.ThumbNormal, th.version(f)}
	must(t, store.Put(tctx, key.id, key.size, key.version, []byte("old")))
	if _, err := th.await(tctx, key, "a.png", true, true); err != nil {
		t.Fatal(err)
	}
	if n, kept := maker.calls.Load(), probes.n.Load(); n != 1 || kept != 1 {
		t.Errorf("the worker was asked %d times and %d probes kept, want once each", n, kept)
	}
}
