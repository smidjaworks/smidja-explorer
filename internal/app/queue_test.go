package app

import (
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/worker"
)

func TestTheQueueListsWhatFailedAndPutsItBack(t *testing.T) {
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	bt.start(t)
	eventually(t, "the queue is worked through", func() bool { return bt.idle(t) })

	jobs := NewJobService(bt.core)
	failed, err := jobs.Failures("", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(failed) != 1 {
		t.Fatalf("failures: %+v, want the .tif", failed)
	}
	f := failed[0]
	if f.Name != "b.tif" || f.Kind != "thumbnail" || f.Code == "" || f.DirID == 0 ||
		filepath.Clean(f.Dir) != filepath.Clean(bt.root) {
		t.Errorf("the row: %+v", f)
	}

	if err := jobs.Pause(""); err != nil { // so the job waits where it can be seen
		t.Fatal(err)
	}
	if err := jobs.RetryFailed(""); err != nil {
		t.Fatal(err)
	}
	if n := bt.counts(t); n.Failed != 0 || n.Pending != 1 {
		t.Errorf("after Retry all: %+v, want the .tif back in the queue", n)
	}
	if err := jobs.Resume(""); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the .tif is tried again and fails again", func() bool {
		return bt.idle(t) && bt.counts(t).Failed == 1
	})
	eventually(t, "jobs.progress after Retry all", func() bool {
		last, _ := bt.ev.last(api.EvJobsProgress).(api.JobsProgress)
		_, ok := lineIn(last.Jobs, api.JobThumbnail)
		return ok
	})
}

func TestTheWorkerStateCountsTheOwnersRestarts(t *testing.T) {
	t.Setenv("REFLIB_WORKER", "")
	h := NewWorkerHost(nil, nil)
	h.Start()
	defer h.Stop()
	if st := h.State(); st.State != worker.StateFailed || st.Stop != worker.StopNotFound {
		t.Skipf("a worker was found: %+v", st)
	}
	h.Restart()
	h.Restart()
	if st := h.State(); st.Restarts != 2 || st.Lowered {
		t.Errorf("after two restarts by the owner: %+v", st)
	}
}
