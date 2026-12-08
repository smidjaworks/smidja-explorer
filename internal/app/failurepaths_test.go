package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// The failure paths of phase 4c (docs/failure-paths.md): each ends in a
// stated state.

// failingProbes is the library with PutEvidence failing while fail is set.
type failingProbes struct {
	thumbwork.ProbeStore
	fail bool
}

func (p *failingProbes) PutEvidence(ctx context.Context, e []c.Evidence) error {
	if p.fail {
		return errors.New("disk full")
	}
	return p.ProbeStore.PutEvidence(ctx, e)
}

func TestAFileWhoseMetadataWasNotKeptIsReadAgain(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
