package worker

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
	"reflib/internal/worker/workertest"
)

// watched is a supervisor of the fake worker with the states it reported
// and the folder its fakes log into.
type watched struct {
	*Supervisor
	dir    string
	mu     sync.Mutex
	states []State
}

func supervise(t *testing.T, mode string) *watched {
	t.Helper()
	return watch(t, mode, 0)
}

// resting is a supervisor of the fake worker that rests after idle.
func resting(t *testing.T, idle time.Duration) *watched {
	t.Helper()
	return watch(t, scripted, idle)
}

// watch runs a supervisor of the fake in mode, resting after idle when
// it is not 0.
func watch(t *testing.T, mode string, idle time.Duration) *watched {
	t.Helper()
	return watchAs(t, mode, func(w *watched) { w.IdleAfter = idle })
}

// watchAs is watch with what set changes before it runs.
func watchAs(t *testing.T, mode string, set func(*watched)) *watched {
	t.Helper()
	f := fake(t, mode)
	w := &watched{dir: f.Dir}
	w.Supervisor = NewSupervisor(f.Exe, io.Discard, func(st State) {
		w.mu.Lock()
		w.states = append(w.states, st)
		w.mu.Unlock()
	})
	w.Prepare = f.Prepare
	w.delay = 10 * time.Millisecond
	set(w)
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
	t.Parallel()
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
	t.Parallel()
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

// The last guard of the protocol's contract: a worker whose hello reports
// another version is never used. It is closed, started again as an exit
// is, and given up with the stop "protocol".
func TestAWorkerOfAnotherProtocolVersionIsRefused(t *testing.T) {
	t.Parallel()
	w := supervise(t, workertest.ModeProtocol)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: "x"}); !errors.Is(err, ErrStopped) {
		t.Fatalf("got %v, want ErrStopped: no request reaches a worker of another version", err)
	}
	st := w.State()
	if st.State != StateFailed || st.Stop != StopProtocol || st.Message != ErrProtocol.Error() {
		t.Errorf("state %+v, want failed with the stop %q", st, StopProtocol)
	}
	if got := w.seen(); slices.Contains(got, StateReady) {
		t.Errorf("states %v: the worker was made ready", got)
	}
	for _, sent := range workertest.Log(t, w.dir) {
		if len(sent) != 1 || !strings.HasPrefix(sent[0], c.MethodHello) {
			t.Errorf("a worker of another version was sent %v, want hello alone", sent)
		}
	}
}

func TestStopEndsTheWorkerAndTheWaiting(t *testing.T) {
	t.Parallel()
	w := supervise(t, "1")
	waitFor(t, func() bool { return w.State().State == StateReady })
	cl, err := w.Client(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	w.Stop()
	select {
	case <-cl.Done():
	case <-time.After(testkit.Patience):
		t.Fatal("the worker still runs after Stop")
	}
	if _, err := w.Client(context.Background()); !errors.Is(err, ErrStopped) {
		t.Errorf("after Stop: got %v, want ErrStopped", err)
	}
	if got := w.State().State; got != StateReady {
		t.Errorf("a stop is not a failure, but the state is %q", got)
	}
}

// At the app's end a worker deep in a model call, which would finish it
// before it reads the end of its input, is killed after the grace.
func TestStopWithinKillsABusyWorkerAfterTheGrace(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	waitFor(t, func() bool { return w.State().State == StateReady })
	cl, err := w.Client(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	asked := make(chan error, 1)
	go func() {
		_, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: workertest.Busy})
		asked <- err
	}()
	waitFor(t, func() bool { return slices.Contains(lastLog(t, w), "thumbnail "+workertest.Busy) })
	cancel() // the job that asked stopped first
	if err := <-asked; !errors.Is(err, context.Canceled) {
		t.Fatalf("the busy request: got %v, want its context's end", err)
	}
	began := time.Now()
	w.StopWithin(200 * time.Millisecond)
	if took := time.Since(began); took < 200*time.Millisecond || took > 3*time.Second {
		t.Errorf("StopWithin took %s with a grace of 200ms", took)
	}
	select {
	case <-cl.Done():
	default:
		t.Fatal("the busy worker still runs after StopWithin")
	}
}

func TestAWorkerThatCannotBeFoundHasFailed(t *testing.T) {
	t.Parallel()
	var got []State
	s := Failed(errors.New("not found"), func(st State) { got = append(got, st) })
	if _, err := s.Thumbnail(context.Background(), c.ThumbnailParams{}); !errors.Is(err, ErrStopped) {
		t.Errorf("got %v, want ErrStopped", err)
	}
	if len(got) != 1 || got[0].State != StateFailed || got[0].Message != "not found" || got[0].Stop != StopNotFound {
		t.Errorf("reported %+v", got)
	}
}

func TestAnIdleWorkerExitsAndTheNextRequestStartsIt(t *testing.T) {
	t.Parallel()
	w := resting(t, 100*time.Millisecond)
	waitFor(t, func() bool { return w.State().State == StateReady })
	waitFor(t, func() bool { return w.State().State == StateResting })
	if w.PID() != 0 {
		t.Fatal("a resting supervisor still hands out a worker")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: "x"})
	var werr *c.WorkerError
	if !errors.As(err, &werr) || werr.Code != c.ErrUnsupported {
		t.Fatalf("the request after rest: got %v, want the new worker's answer", err)
	}
	if st := w.State(); st.Restarts != 0 || st.Stop != "" {
		t.Errorf("a rest counted as a stop: %+v", st)
	}
	if n := len(workertest.Log(t, w.dir)); n != 2 { // a process's ID is soon another's: the log counts them
		t.Errorf("%d workers started, want the one that rested and a new one", n)
	}
	want := []string{StateStarting, StateReady, StateResting, StateStarting, StateReady}
	if got := w.seen(); !equal(got, want) {
		t.Errorf("states %v, want %v", got, want)
	}
}

func TestAWorkerAnsweringARequestDoesNotRest(t *testing.T) {
	t.Parallel()
	w := resting(t, 50*time.Millisecond)
	waitFor(t, func() bool { return w.State().State == StateReady })
	cl, err := w.hold(context.Background(), lane{})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if got := w.State().State; got != StateReady || cl.ended() {
		t.Fatalf("a held worker rested: %q", got)
	}
	w.letGo(lane{})
	waitFor(t, func() bool { return w.State().State == StateResting })
}

func TestStopWhileRestingEndsRun(t *testing.T) {
	t.Parallel()
	w := resting(t, 20*time.Millisecond)
	waitFor(t, func() bool { return w.State().State == StateResting })
	w.Stop()
	if _, err := w.Client(context.Background()); !errors.Is(err, ErrStopped) {
		t.Errorf("after Stop: got %v, want ErrStopped", err)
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
	t.Parallel()
	var mu sync.Mutex
	var pids []int
	f := fake(t, scripted)
	s := NewSupervisor(f.Exe, io.Discard, nil)
	s.Prepare = f.Prepare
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
	if len(pids) != 2 || pids[1] != s.PID() || len(workertest.Log(t, f.Dir)) != 2 {
		t.Errorf("reported %v; the running worker is %d", pids, s.PID())
	}
}
