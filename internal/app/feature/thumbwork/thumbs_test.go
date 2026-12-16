package thumbwork

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// take takes a turn that is sure to come.
func take(t *testing.T, q *turns) {
	t.Helper()
	if err := q.take(tctx); err != nil {
		t.Error(err)
	}
}

func TestTheNewestWaiterGetsTheNextTurn(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	case <-time.After(testkit.Patience):
		t.Fatal("a request that went away kept waiting for its turn")
	}
	q.give()
	if q.free != 1 || len(q.waiting) != 0 {
		t.Errorf("%d free, %d waiting; want the place free", q.free, len(q.waiting))
	}
}

// A preview is not kept waiting by thumbnails: with every thumbnail turn
// taken, it still goes to the worker at once.
func TestAPreviewHasItsOwnLane(t *testing.T) {
	t.Parallel()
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
	case <-time.After(testkit.Patience):
		t.Fatal("the preview waited for a thumbnail turn")
	}
}

// Thumbnails and previews together never ask the worker for more than it
// holds, so the newest-first order of the turns is the order it works in.
func TestTheLanesFitTheWorker(t *testing.T) {
	t.Parallel()
	th := NewThumbs(thumbs.NewMemory(), &fakeMaker{}, nil, platformtest.NewFake())
	if got := th.turns.free + th.previews.free; got != worker.MaxInFlight {
		t.Errorf("%d places, the worker holds %d", got, worker.MaxInFlight)
	}
	if th.previews.free < 1 || th.turns.free < 1 {
		t.Errorf("a lane without a place: %d and %d", th.turns.free, th.previews.free)
	}
}

func TestOnlyTheLastPreviewsAreKept(t *testing.T) {
	t.Parallel()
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

// Close waits for a thumbnail being made on the caller's own goroutine, as
// the backlog's Fill makes it, so none writes to the store after Close,
// whatever order the shutdown stops things in. A Fill after Close makes none.
func TestCloseWaitsForAFillOnTheCallersGoroutine(t *testing.T) {
	t.Parallel()
	maker := &fakeMaker{Hold: make(chan struct{})}
	th := NewThumbs(thumbs.NewMemory(), maker, nil, platformtest.NewFake())
	f := c.File{ID: 1, Kind: c.KindImage, Name: "a.png"}
	filled := make(chan error, 1)
	go func() { filled <- th.Fill(tctx, f, "a.png") }()
	eventually(t, "the worker is asked", func() bool { return maker.Calls.Load() == 1 })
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
	close(maker.Hold)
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

func (*keptProbes) SetVideoProbe(context.Context, c.FileID, c.VideoProbe) error { return nil }

func (*keptProbes) PutEvidence(context.Context, []c.Evidence) error { return nil }

// A request that looked in the store just before the first call stored the
// thumbnail, and joins only after that call ended, starts a call of its own
// with the probe its stale row asks for. It finds the thumbnail and the probe
// kept with it, and asks the worker no more.
func TestALateRequestAsksTheWorkerNoMore(t *testing.T) {
	t.Parallel()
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
	if n, kept := maker.Calls.Load(), probes.n.Load(); n != 1 || kept != 1 {
		t.Errorf("the worker was asked %d times and %d probes kept, want once each", n, kept)
	}
}

// A file whose thumbnail is stored but whose probe was not kept is read
// again for the probe.
func TestAStoredThumbnailWithoutAKeptProbeIsProbed(t *testing.T) {
	t.Parallel()
	maker, probes := &fakeMaker{}, &keptProbes{}
	store := thumbs.NewMemory()
	th := NewThumbs(store, maker, probes, platformtest.NewFake())
	f := c.File{ID: 1, Kind: c.KindImage, Name: "a.png"}
	key := thumbKey{f.ID, c.ThumbNormal, th.version(f)}
	must(t, store.Put(tctx, key.id, key.size, key.version, []byte("old")))
	if _, err := th.await(tctx, key, "a.png", true, true); err != nil {
		t.Fatal(err)
	}
	if n, kept := maker.Calls.Load(), probes.n.Load(); n != 1 || kept != 1 {
		t.Errorf("the worker was asked %d times and %d probes kept, want once each", n, kept)
	}
}

func (bigMaker) Thumbnail(context.Context, c.ThumbnailParams) (c.ThumbnailResult, error) {
	return c.ThumbnailResult{Data: make([]byte, bigPreview)}, nil
}

func TestClosingTheThumbnailsWaitsForARunAndStartsNoMore(t *testing.T) {
	t.Parallel()
	maker := &fakeMaker{Hold: make(chan struct{})}
	th := NewThumbs(thumbs.NewMemory(), maker, &keptProbes{}, platformtest.NewFake())
	files := []c.File{{ID: 1, Kind: c.KindImage, Name: "a.png"}}
	gone, cancel := context.WithCancel(tctx)
	cancel() // the request goes away; the run it started goes on
	if _, err := th.Get(gone, files[0], "a.png", c.ThumbNormal); err == nil {
		t.Fatal("a request that went away was answered")
	}
	eventually(t, "the run is with the worker", func() bool { return maker.Calls.Load() == 1 })

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		th.Close()
	}()
	select {
	case <-closed:
		t.Fatal("Close returned while a run was with the worker")
	case <-time.After(50 * time.Millisecond):
	}
	close(maker.Hold)
	select {
	case <-closed:
	case <-time.After(testkit.Patience):
		t.Fatal("Close did not return once the run ended")
	}

	_, err := th.Get(tctx, files[0], "a.png", c.ThumbLarge)
	if !errors.Is(err, errThumbsClosed) || maker.Calls.Load() != 1 {
		t.Errorf("after Close: %v, %d calls; want errThumbsClosed and no call", err, maker.Calls.Load())
	}
}
