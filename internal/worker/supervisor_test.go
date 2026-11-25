package worker

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// watched is a supervisor of the fake worker with the states it reported.
type watched struct {
	*Supervisor
	mu     sync.Mutex
	states []State
}

func supervise(t *testing.T, mode string) *watched {
	t.Helper()
	w := &watched{}
	w.Supervisor = NewSupervisor(fake(t, mode), io.Discard, func(st State) {
		w.mu.Lock()
		w.states = append(w.states, st)
		w.mu.Unlock()
	})
	w.delay = 10 * time.Millisecond
	go w.Run()
	t.Cleanup(w.Stop)
	return w
}

func (w *watched) seen() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	names := make([]string, len(w.states))
	for i, st := range w.states {
		names[i] = st.State
	}
	return names
}

func TestAWorkerThatCrashesIsStartedAgain(t *testing.T) {
	w := supervise(t, "1")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: fakeCrash}); !errors.Is(err, ErrStopped) {
		t.Fatalf("the request that crashed it: got %v, want ErrStopped", err)
	}
	// The next request waits for the new worker and is answered by it.
	_, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: "x"})
	var werr *c.WorkerError
	if !errors.As(err, &werr) || werr.Code != c.ErrUnsupported {
		t.Fatalf("after the restart: got %v, want the new worker's answer", err)
	}
	waitFor(t, func() bool { return w.State().State == StateReady })
	if st := w.State(); st.Restarts != 1 || st.Stop != StopExited {
		t.Errorf("after the crash: %+v, want 1 restart and the stop %q", st, StopExited)
	}
	if st := w.State(); st.Version != "fake" || len(st.Formats) != 1 || st.Formats[0] != "jpeg" {
		t.Errorf("the hello is not kept: %q, %v", st.Version, st.Formats)
	}
	want := []string{StateStarting, StateReady, StateRestarting, StateReady}
	if got := w.seen(); !equal(got, want) {
		t.Errorf("states %v, want %v", got, want)
	}
}

func TestAWorkerThatKeepsExitingIsGivenUp(t *testing.T) {
	w := supervise(t, fakeDies)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: "x"}); !errors.Is(err, ErrStopped) {
		t.Fatalf("got %v, want ErrStopped once it gave up", err)
	}
	want := []string{StateStarting, StateRestarting, StateRestarting, StateFailed}
	if got := w.seen(); !equal(got, want) {
		t.Errorf("states %v, want %v", got, want)
	}
	if st := w.State(); st.Message == "" || st.Stop == "" {
		t.Errorf("the failed state does not say what ended the worker: %+v", st)
	}
}

func TestStopEndsTheWorkerAndTheWaiting(t *testing.T) {
	w := supervise(t, "1")
	waitFor(t, func() bool { return w.State().State == StateReady })
	cl, err := w.Client(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	w.Stop()
	select {
	case <-cl.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the worker still runs after Stop")
	}
	if _, err := w.Client(context.Background()); !errors.Is(err, ErrStopped) {
		t.Errorf("after Stop: got %v, want ErrStopped", err)
	}
	if got := w.State().State; got != StateReady {
		t.Errorf("a stop is not a failure, but the state is %q", got)
	}
}

func TestAWorkerThatCannotBeFoundHasFailed(t *testing.T) {
	var got []State
	s := Failed(errors.New("not found"), func(st State) { got = append(got, st) })
	if _, err := s.Thumbnail(context.Background(), c.ThumbnailParams{}); !errors.Is(err, ErrStopped) {
		t.Errorf("got %v, want ErrStopped", err)
	}
	if len(got) != 1 || got[0].State != StateFailed || got[0].Message != "not found" || got[0].Stop != StopNotFound {
		t.Errorf("reported %+v", got)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestEachWorkerStartedIsReportedBeforeUse(t *testing.T) {
	var mu sync.Mutex
	var pids []int
	s := NewSupervisor(fake(t, "1"), io.Discard, nil)
	s.delay = 10 * time.Millisecond
	s.OnStart = func(pid int) {
		mu.Lock()
		pids = append(pids, pid)
		mu.Unlock()
	}
	go s.Run()
	t.Cleanup(s.Stop)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, _ = s.Thumbnail(ctx, c.ThumbnailParams{Path: fakeCrash})
	if _, err := s.Client(ctx); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(pids) != 2 || pids[1] != s.PID() || pids[0] == pids[1] {
		t.Errorf("reported %v; the running worker is %d", pids, s.PID())
	}
}
