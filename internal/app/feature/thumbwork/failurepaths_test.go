package thumbwork

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"reflib/internal/index"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// takeOne takes one thumbnail job of the test folder and runs it.
func (bt *backlogRig) takeOne(t *testing.T) (c.Job, error) {
	t.Helper()
	jobs, err := bt.lib.Take(tctx, thumbJobs, 1)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("take: %v, %v", jobs, err)
	}
	return jobs[0], bt.b.one(tctx, jobs[0])
}

// job is the job with id as the queue has it now.
func (bt *backlogRig) job(t *testing.T, id c.JobID) c.Job {
	t.Helper()
	jobs, err := bt.lib.Jobs(tctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range jobs {
		if j.ID == id {
			return j
		}
	}
	t.Fatalf("job %d is gone", id)
	return c.Job{}
}

func TestEachAnswerOfTheWorkerEndsAThumbnailJobInAStatedState(t *testing.T) {
	t.Parallel()
	werr := func(code string) error { return &c.WorkerError{Code: code, Message: code} }
	cases := []struct {
		err      error
		state    c.JobState
		attempts int
		reason   string
	}{
		// The file itself: refused for good, with the worker's code.
		{werr(c.ErrDecodeFailed), c.JobFailed, 0, c.ErrDecodeFailed},
		{werr(c.ErrUnsupported), c.JobFailed, 0, c.ErrUnsupported},
		{werr(c.ErrNoPreview), c.JobFailed, 0, c.ErrNoPreview},
		{werr(c.ErrNotFound), c.JobFailed, 0, c.ErrNotFound},
		// What may pass: tried again later, an attempt counted; the third
		// fails it (libtest's jobs tests).
		{werr(c.ErrOutOfMemory), c.JobPending, 1, c.ErrOutOfMemory},
		{werr(c.ErrInternal), c.JobPending, 1, c.ErrInternal},
		{errors.New("a broken pipe"), c.JobPending, 1, c.JobErrOther},
		// The worker killed for taking too long over this file.
		{worker.ErrHung, c.JobPending, 1, c.JobErrTimeout},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprint(tc.err), func(t *testing.T) {
			bt := newBacklogRig(t)
			bt.maker.Err = tc.err
			j, err := bt.takeOne(t)
			if err != nil && !errors.Is(err, errWorkerGone) {
				t.Fatal(err)
			}
			got := bt.job(t, j.ID)
			if got.State != tc.state || got.Attempts != tc.attempts || got.LastError != tc.reason {
				t.Errorf("the job: %+v, want %s after %d attempts with %q", got, tc.state, tc.attempts, tc.reason)
			}
		})
	}
}

func TestAWorkerThatStopsUnderAJobLeavesItForTheCrashCount(t *testing.T) {
	t.Parallel()
	bt := newBacklogRig(t)
	bt.maker.Err = worker.ErrStopped
	j, err := bt.takeOne(t)
	if !errors.Is(err, errWorkerGone) {
		t.Fatalf("one: %v, want errWorkerGone", err)
	}
	// Still running: Backlog.run hands it to RequeueAfterCrash, which
	// counts it against the file only when it was alone with the worker.
	if got := bt.job(t, j.ID); got.State != c.JobRunning || got.Attempts != 0 {
		t.Errorf("the job: %+v", got)
	}
}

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
	t.Parallel()
	bt := newBacklogRig(t)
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
	if n := bt.maker.Calls.Load(); n != 0 {
		t.Errorf("the worker was asked %d times", n)
	}
}

// A file whose folder cannot be reached is not refused for good: once its
// drive is back, the thumbnail is asked for again.
func TestAFileOnAnUnpluggedDriveIsNotRefused(t *testing.T) {
	t.Parallel()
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

// backlogRig is the test folder in the library, its thumbnail jobs queued
// and the backlog not started: a.png, b.tif and sub/c.jpg are images,
// notes.txt is not.
type backlogRig struct {
	b     *Backlog
	maker *fakeMaker
	lib   *memlib.Library
	root  string
}

func newBacklogRig(t *testing.T) *backlogRig {
	t.Helper()
	ctx := tctx
	root := t.TempDir()
	for name, body := range map[string]string{"a.png": "png-bytes", "b.tif": "t", "notes.txt": "n", "sub/c.jpg": "c"} {
		p := filepath.Join(root, filepath.FromSlash(name))
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, []byte(body), 0o644))
	}
	lib, plat := memlib.New(), platformtest.NewFake()
	d, err := lib.EnsureDir(ctx, root)
	must(t, err)
	must(t, lib.SetLibrary(ctx, d.ID, true))
	_, err = (&index.Scanner{Store: lib, Files: plat}).ScanTree(ctx, root, nil)
	must(t, err)
	maker := &fakeMaker{}
	th := NewThumbs(thumbs.NewMemory(), maker, lib, plat)
	b := NewBacklog(lib, th, func() bool { return !maker.Gone.Load() }, aRun())
	must(t, b.Queue(ctx, root, nil))
	return &backlogRig{b: b, maker: maker, lib: lib, root: root}
}

func (bt *backlogRig) counts(t *testing.T) c.JobCounts {
	t.Helper()
	n, err := bt.lib.CountJobs(tctx, c.JobThumbnail)
	must(t, err)
	return n
}
