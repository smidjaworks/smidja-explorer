package app

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// stallingLib is a library whose queries wait for their context while
// stall is set.
type stallingLib struct {
	*memlib.Library
	stall   atomic.Bool
	waiting atomic.Bool
}

func (l *stallingLib) QueryIDs(ctx context.Context, q c.Query) ([]c.FileID, error) {
	if l.stall.Load() {
		l.waiting.Store(true)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return l.Library.QueryIDs(ctx, q)
}

// returnsWithin fails the test when f has not returned after d.
func returnsWithin(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s did not return within %s", what, d)
	}
}

func TestStoppingTheCoreCancelsARefillAndWaitsForIt(t *testing.T) {
	ctx := context.Background()
	lib := &stallingLib{Library: memlib.New()}
	core := NewCore(lib, platform.NewFake(), platform.NewFake())
	core.Thumbs = NewThumbs(thumbs.NewMemory(), &fakeMaker{}, lib)
	core.UseBacklog(NewBacklog(lib, core.Thumbs, func() bool { return true }))
	d, err := lib.EnsureDir(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.SetLibrary(ctx, d.ID, true); err != nil {
		t.Fatal(err)
	}
	lib.stall.Store(true)
	if err := core.startRefill(ctx); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the refill is under way", lib.waiting.Load)
	returnsWithin(t, 3*time.Second, "Core.Stop", core.Stop)
	if err := core.startRefill(ctx); err != nil {
		t.Fatal(err)
	}
	returnsWithin(t, time.Second, "a refill after Stop", core.life.Wait)
}

func TestQueueingAndRefillingLeaveAnAwayLibraryFolderMarked(t *testing.T) {
	ctx := context.Background()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	root, err := bt.lib.EnsureDir(ctx, bt.root)
	if err != nil {
		t.Fatal(err)
	}
	if err := bt.lib.MarkDirsMissing(ctx, []c.DirID{root.ID}); err != nil {
		t.Fatal(err)
	}
	if err := bt.b.Queue(ctx, bt.root, nil); err != nil {
		t.Fatal(err)
	}
	if err := bt.b.Refill(ctx, []c.Dir{root}); err != nil {
		t.Fatal(err)
	}
	if d, err := bt.lib.Dir(ctx, root.ID); err != nil || !d.Missing {
		t.Errorf("the library folder after Queue and Refill: %+v, %v; want it still missing", d, err)
	}
}

func TestAClosedHubSendsNothingMore(t *testing.T) {
	ev := &events{}
	h := NewIDHub(api.EvThumbsReady, ev.add)
	h.Add(1, 2)
	h.Close()
	h.Add(3)
	time.Sleep(3 * hubEvery)
	if n := ev.count(api.EvThumbsReady); n != 0 {
		t.Errorf("%d events after Close", n)
	}
	var none *IDHub
	none.Close()
}

func TestClosingTheThumbnailsWaitsForARunAndStartsNoMore(t *testing.T) {
	core, maker, rows := thumbCoreOf(t)
	maker.hold = make(chan struct{})
	files, err := core.Lib.Files(context.Background(), []c.FileID{c.FileID(rows[0].ID)})
	if err != nil || len(files) != 1 {
		t.Fatalf("files: %v, %v", files, err)
	}
	gone, cancel := context.WithCancel(context.Background())
	cancel() // the request goes away; the run it started goes on
	if _, err := core.Thumbs.Get(gone, files[0], "a.png", c.ThumbNormal); err == nil {
		t.Fatal("a request that went away was answered")
	}
	eventually(t, "the run is with the worker", func() bool { return maker.calls.Load() == 1 })

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		core.Thumbs.Close()
	}()
	select {
	case <-closed:
		t.Fatal("Close returned while a run was with the worker")
	case <-time.After(50 * time.Millisecond):
	}
	close(maker.hold)
	returnsWithin(t, 3*time.Second, "Close", func() { <-closed })

	_, err = core.Thumbs.Get(context.Background(), files[0], "a.png", c.ThumbLarge)
	if !errors.Is(err, errThumbsClosed) || maker.calls.Load() != 1 {
		t.Errorf("after Close: %v, %d calls; want errThumbsClosed and no call", err, maker.calls.Load())
	}
}
