package app

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"reflib/internal/api"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// errFull stands for a store's write that found the drive full.
var errFull = errors.New("database or disk is full")

// fullStore is a thumbnail store whose writes fail while full is set.
type fullStore struct {
	c.ThumbStore
	full atomic.Bool
}

func (s *fullStore) Put(ctx context.Context, id c.FileID, size c.ThumbSize, version string, data []byte) error {
	if s.full.Load() {
		return errFull
	}
	return s.ThumbStore.Put(ctx, id, size, version, data)
}

func TestAFullDriveStopsTheBacklogUntilTryAgain(t *testing.T) {
	bt := newBacklogTest(t)
	store := &fullStore{ThumbStore: bt.core.Thumbs.Store}
	store.full.Store(true)
	bt.core.Thumbs.Store = store
	bt.b.Fault = func(err error) string {
		if errors.Is(err, errFull) {
			return api.ReasonDiskFull
		}
		return ""
	}
	bt.addLibrary(t)
	bt.start(t)
	jobs := NewJobService(bt.core)
	eventually(t, "the backlog stops", func() bool {
		bg, _ := jobs.Background()
		return bg.Reason == api.ReasonDiskFull && bg.Light == "paused"
	})
	if bg, ok := bt.ev.last(api.EvBackgroundState).(api.BackgroundState); !ok || bg.Reason != api.ReasonDiskFull {
		t.Errorf("background.state sent %+v, want the full drive", bt.ev.last(api.EvBackgroundState))
	}
	eventually(t, "the job it stopped on goes back", func() bool { n := bt.counts(t); return n.Running == 0 && n.Pending > 0 })
	if err := jobs.Pause(""); err != nil {
		t.Fatal(err)
	}
	if bg, _ := jobs.Background(); bg.Reason != api.ReasonDiskFull {
		t.Errorf("the owner's pause hid the full drive: %+v", bg)
	}
	if err := jobs.Resume(""); err != nil {
		t.Fatal(err)
	}

	store.full.Store(false)
	if err := jobs.TryAgain(); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the queue is worked through", func() bool { return bt.idle(t) })
	if bg, _ := jobs.Background(); bg.Reason != "" || bg.Light != "run" {
		t.Errorf("after Try again: %+v", bg)
	}
}

func TestAnErrorThatMayPassDoesNotStopTheBacklog(t *testing.T) {
	if got := WriteFault(errors.New("busy")); got != "" {
		t.Errorf("WriteFault = %q, want none", got)
	}
	bt := newBacklogTest(t)
	bt.b.TryAgain() // nothing to try again: no event, no change
	if bt.ev.count(api.EvBackgroundState) != 0 {
		t.Error("Try again without a stop sent background.state")
	}
}

// A Restart that comes after the shutdown stopped the worker starts none:
// it would run on with nothing to stop it.
func TestNoWorkerStartsAfterStop(t *testing.T) {
	t.Setenv("REFLIB_WORKER", "")
	ev := &events{}
	h := NewWorkerHost(ev.add, nil)
	h.Start()
	if st := h.State(); st.State != worker.StateFailed {
		h.Stop(worker.CloseGrace)
		t.Skipf("a worker was found: %+v", st)
	}
	h.Stop(worker.CloseGrace)
	before := ev.count(api.EvWorkerState)
	h.Restart()
	if ev.count(api.EvWorkerState) != before {
		t.Error("Restart after Stop started a worker")
	}
}

func TestRestartGivesAFailedWorkerAFreshStart(t *testing.T) {
	t.Setenv("REFLIB_WORKER", "") // no worker in the test folder: Start fails at once
	ev := &events{}
	h := NewWorkerHost(ev.add, nil)
	h.Start()
	defer h.Stop(worker.CloseGrace)
	if st := h.State(); st.State != worker.StateFailed {
		t.Skipf("a worker was found: %+v", st)
	}
	before := ev.count(api.EvWorkerState)
	core := &Core{RestartWorker: h.Restart}
	if err := NewJobService(core).RestartWorker(); err != nil {
		t.Fatal(err)
	}
	if ev.count(api.EvWorkerState) <= before {
		t.Error("Restart started no new worker")
	}
	if err := NewJobService(&Core{}).RestartWorker(); err == nil {
		t.Error("RestartWorker with no worker host did not fail")
	}
}
