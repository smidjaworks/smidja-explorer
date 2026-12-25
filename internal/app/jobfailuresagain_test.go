package app

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	"reflib/internal/api"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// refusingMaker refuses every file and says how often each was read.
type refusingMaker struct {
	mu    sync.Mutex
	reads map[string]int
}

func (m *refusingMaker) Thumbnail(_ context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reads[filepath.Base(p.Path)]++
	return c.ThumbnailResult{}, &c.WorkerError{Code: c.ErrDecodeFailed}
}

func (m *refusingMaker) of(name string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reads[name]
}

// A thumbnail tried again is read again: what the worker refused in this
// run is remembered only until the owner asks (Try again).
func TestThumbnailsTriedAgainAreReadAgain(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	maker := &refusingMaker{reads: map[string]int{}}
	bt.core.Thumbs.Maker = maker
	bt.addLibrary(t)
	files := bt.files(t)
	failEvery(t, bt, nil) // the 3 thumbnails queued by the walk
	jobs := NewJobService(bt.core)
	fill := func() {
		t.Helper()
		for _, name := range []string{"a.png", "c.jpg"} {
			f := files[name]
			if bt.core.Thumbs.Fill(tctx, f, filepath.Join(bt.root, name)) == nil {
				t.Fatalf("%s was not refused", name)
			}
		}
	}
	want := func(when string, a, b int) {
		t.Helper()
		fill()
		if maker.of("a.png") != a || maker.of("c.jpg") != b {
			t.Errorf("%s: a.png read %d times and c.jpg %d, want %d and %d", when, maker.of("a.png"), maker.of("c.jpg"), a, b)
		}
	}
	fill()
	want("asked again", 1, 1)
	testkit.Must(t, jobs.RetryFiles([]api.RetryFile{{File: int64(files["a.png"].ID), Kind: "thumbnail"}}))
	want("after a.png was picked", 2, 1)
	testkit.Must(t, jobs.RetryFailed("describe:pixai"))
	want("after a model's were tried again", 2, 1)
	testkit.Must(t, jobs.RetryFailed(""))
	want("after all were tried again", 3, 2)
	_, err := jobs.RetrySetAside()
	testkit.Must(t, err)
	want("after those set aside were put back", 4, 3)
}
