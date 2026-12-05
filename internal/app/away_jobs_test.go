package app

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// notFoundMaker answers every thumbnail as the worker does for a file that
// is not there.
type notFoundMaker struct{ calls atomic.Int32 }

func (m *notFoundMaker) Thumbnail(context.Context, c.ThumbnailParams) (c.ThumbnailResult, error) {
	m.calls.Add(1)
	return c.ThumbnailResult{}, &c.WorkerError{Code: c.ErrNotFound, Message: "no such file"}
}

// The jobs of a library folder that cannot be reached wait for it: none
// fails for good, and the worker is not asked.
func TestThumbnailJobsOfAnUnpluggedDriveWait(t *testing.T) {
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	ctx := tctx
	if err := os.Rename(bt.root, bt.root+"-away"); err != nil { // the drive is unplugged
		t.Fatal(err)
	}
	jobs, err := bt.lib.Take(ctx, []c.JobKind{c.JobThumbnail}, 10)
	if err != nil || len(jobs) != 3 {
		t.Fatalf("jobs: %v, %v", jobs, err)
	}
	for _, j := range jobs {
		if err := bt.b.one(ctx, j); err != nil {
			t.Fatal(err)
		}
	}
	if n := bt.counts(t); n.Failed != 0 || n.Pending != 3 {
		t.Errorf("after the jobs ran: %+v, want all 3 waiting", n)
	}
	// However long the drive is away, the wait costs no attempt.
	for _, j := range jobs {
		if got := bt.job(t, j.ID); got.Attempts != 0 || got.LastError != c.JobErrAway {
			t.Errorf("a job waiting for its drive: %+v", got)
		}
	}
	if n := bt.maker.calls.Load(); n != 0 {
		t.Errorf("the worker was asked %d times", n)
	}
}

// A file whose folder cannot be reached is not refused for good: once its
// drive is back, the thumbnail is asked for again.
func TestAFileOnAnUnpluggedDriveIsNotRefused(t *testing.T) {
	m := &notFoundMaker{}
	th := NewThumbs(thumbs.NewMemory(), m, nil, platformtest.NewFake())
	ctx := tctx
	here := filepath.Join(t.TempDir(), "gone.png")
	away := filepath.Join(t.TempDir(), "unplugged", "a.png")
	for _, path := range []string{here, away} {
		f := c.File{ID: 1, Name: filepath.Base(path), Kind: c.KindImage, Size: 1}
		if path == away {
			f.ID = 2
		}
		for range 2 {
			if err := th.Fill(ctx, f, path); err == nil {
				t.Fatalf("%s: no error", path)
			}
		}
	}
	if n := m.calls.Load(); n != 3 {
		t.Errorf("the worker was asked %d times, want once for the gone file and twice for the unplugged one", n)
	}
}
