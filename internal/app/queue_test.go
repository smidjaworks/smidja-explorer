package app

import (
	"errors"
	"io"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/worker"
)

func TestTheQueueListsWhatFailedAndPutsItBack(t *testing.T) {
	t.Parallel()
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
	if f.Name != "b.tif" || f.Kind != "thumbnail" || f.Code == "" || f.Dir == 0 ||
		filepath.Clean(f.DirPath) != filepath.Clean(bt.root) {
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
		last, _ := bt.ev.Last(api.EvJobsProgress).(api.JobsProgress)
		_, ok := lineIn(last.Jobs, api.JobThumbnail)
		return ok
	})
}

func TestTheWorkerStateCountsTheOwnersRestarts(t *testing.T) {
	t.Parallel()
	h := NewWorkerHost(nil, nil)
	h.Locate = noWorker
	h.Start()
	defer h.Stop(worker.CloseGrace)
	if st := h.State(); st.State != worker.StateFailed || st.Stop != worker.StopNotFound {
		t.Fatalf("with no worker to find: %+v", st)
	}
	h.Restart()
	h.Restart()
	if st := h.State(); st.Restarts != 2 || st.Lowered {
		t.Errorf("after two restarts by the owner: %+v", st)
	}
}

// Each worker started is bound to the app, so it dies with it; a failure
// to bind is only logged.
func TestEachWorkerStartedIsBoundToTheApp(t *testing.T) {
	t.Parallel()
	h := NewWorkerHost(nil, io.Discard)
	var bound []int
	h.Bind = func(pid int) error { bound = append(bound, pid); return errors.New("refused") }
	h.started(41)
	h.started(42)
	if !slices.Equal(bound, []int{41, 42}) {
		t.Errorf("bound %v", bound)
	}
}

// The models the worker gave up on reach the UI with its state (board 110),
// as a list that is never nil.
func TestTheWorkerStateNamesTheModelsGivenUp(t *testing.T) {
	t.Parallel()
	h := NewWorkerHost(nil, io.Discard)
	st := h.toState(worker.State{State: worker.StateReady, Disabled: []string{"pixai-tagger"}}, api.Rev{Rev: 3})
	if !slices.Equal(st.Disabled, []string{"pixai-tagger"}) || st.Rev.Rev != 3 {
		t.Errorf("given up on one: %+v", st)
	}
	if st := h.toState(worker.State{State: worker.StateReady}, api.Rev{}); st.Disabled == nil {
		t.Error("none given up on: Disabled is nil, want empty")
	}
	if st := h.State(); st.Disabled == nil {
		t.Error("before the worker: Disabled is nil, want empty")
	}
}

// The model work's rest reaches the UI as when it ends, in Unix
// milliseconds, and the next rest's length; zero while there is none
// (board 184).
func TestTheWorkerStateSaysUntilWhenModelWorkRests(t *testing.T) {
	t.Parallel()
	h := NewWorkerHost(nil, io.Discard)
	until := time.UnixMilli(1_800_000_000_000)
	st := h.toState(worker.State{
		State: worker.StateReady, Runtime: worker.RuntimeFailed,
		RuntimeUntil: until, RuntimeNext: 30 * time.Minute,
	}, api.Rev{})
	if st.RuntimeUntilMs != until.UnixMilli() || st.RuntimeNextMs != (30*time.Minute).Milliseconds() {
		t.Errorf("resting: %+v", st)
	}
	if st := h.toState(worker.State{State: worker.StateReady, Runtime: worker.RuntimeLoaded}, api.Rev{}); st.RuntimeUntilMs != 0 || st.RuntimeNextMs != 0 {
		t.Errorf("not resting: %+v", st)
	}
}

// lineIn is the first line of a kind among the lines.
func lineIn(lines []api.JobStatus, kind string) (api.JobStatus, bool) {
	for _, st := range lines {
		if st.Kind == kind {
			return st, true
		}
	}
	return api.JobStatus{}, false
}
