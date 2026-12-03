package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// The failure paths of phase 4c (docs/failure-paths.md): each ends in a
// stated state.

// takeOne takes one thumbnail job of the test folder and runs it.
func (bt *backlogTest) takeOne(t *testing.T) (c.Job, error) {
	t.Helper()
	jobs, err := bt.lib.Take(tctx, thumbJobs, 1)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("take: %v, %v", jobs, err)
	}
	return jobs[0], bt.b.one(tctx, jobs[0])
}

// job is the job with id as the queue has it now.
func (bt *backlogTest) job(t *testing.T, id c.JobID) c.Job {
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
			bt := newBacklogTest(t)
			bt.addLibrary(t)
			bt.maker.err = tc.err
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
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	bt.maker.err = worker.ErrStopped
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

// failingProbes is the library with PutEvidence failing while fail is set.
type failingProbes struct {
	ProbeStore
	fail bool
}

func (p *failingProbes) PutEvidence(ctx context.Context, e []c.Evidence) error {
	if p.fail {
		return errors.New("disk full")
	}
	return p.ProbeStore.PutEvidence(ctx, e)
}

func TestAFileWhoseMetadataWasNotKeptIsReadAgain(t *testing.T) {
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	probes := &failingProbes{ProbeStore: bt.lib, fail: true}
	bt.core.Thumbs.Probes = probes
	path := filepath.Join(bt.root, "sub", "c.jpg")
	if err := bt.core.Thumbs.Fill(tctx, bt.files(t)["c.jpg"], path); err == nil {
		t.Fatal("the fill did not say the metadata was not kept")
	}
	if f := bt.files(t)["c.jpg"]; f.Probed {
		t.Fatalf("c.jpg is marked read without its metadata: %+v", f)
	}
	probes.fail = false
	if err := bt.core.Thumbs.Fill(tctx, bt.files(t)["c.jpg"], path); err != nil {
		t.Fatal(err)
	}
	files := bt.files(t)
	if !files["c.jpg"].Probed {
		t.Fatalf("c.jpg was not read again: %+v", files["c.jpg"])
	}
	bt.checkMetadata(t, files)
}

// A model's file the worker does not find waits while its library folder
// cannot be reached, counting no attempt; one that is gone from a folder
// that is there fails for good.
func TestAModelsJobOfAnUnpluggedDriveWaits(t *testing.T) {
	r := newModelRig(t, 2)
	ctx := tctx
	must(t, r.lib.Ensure(ctx, []c.Job{
		{File: r.files[0], Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: wdID},
		{File: r.files[1], Kind: c.JobDescribe, Producer: c.ProducerTagger, Model: wdID},
	}, false))
	jobs, err := r.lib.Take(ctx, describeJobs, 2)
	if err != nil || len(jobs) != 2 {
		t.Fatalf("take: %v, %v", jobs, err)
	}
	notFound := &c.WorkerError{Code: c.ErrNotFound, Message: "no such file"}
	r.describe.failed(ctx, jobs[0], notFound)
	d, err := r.lib.Dir(ctx, r.dir)
	must(t, err)
	must(t, os.Rename(d.Path, d.Path+"-away"))
	t.Cleanup(func() { _ = os.Rename(d.Path+"-away", d.Path) })
	r.describe.failed(ctx, jobs[1], notFound)

	all, err := r.lib.Jobs(ctx)
	must(t, err)
	for _, j := range all {
		gone := j.ID == jobs[0].ID
		if gone && (j.State != c.JobFailed || j.LastError != c.ErrNotFound) {
			t.Errorf("the job of a file gone: %+v", j)
		}
		if !gone && (j.State != c.JobPending || j.Attempts != 0 || j.LastError != c.JobErrAway) {
			t.Errorf("the job of a file on a drive that is away: %+v", j)
		}
	}
}

func TestTheReasonOfAModelsJobSaysTheWorkerStopped(t *testing.T) {
	for err, want := range map[error]string{
		worker.ErrStopped:                      c.JobErrCrashed,
		worker.ErrHung:                         c.JobErrTimeout,
		&c.WorkerError{Code: c.ErrOutOfMemory}: c.ErrOutOfMemory,
		errors.New("other"):                    c.JobErrOther,
	} {
		if got := retryReason(err); got != want {
			t.Errorf("retryReason(%v) = %q, want %q", err, got, want)
		}
	}
}
