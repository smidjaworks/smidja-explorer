package app

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/app/job"
	"reflib/internal/library/memlib"
	"reflib/internal/models/modeltest"
	"reflib/internal/thumbs"
	"reflib/internal/worker"
	"reflib/internal/worker/workertest"

	c "reflib/internal/contracts"
)

func TestMain(m *testing.M) {
	if workertest.Main() || modeltest.LlamaMain() {
		return
	}
	job.LineSettle = job.SettleTimes{} // the settling's own tests set it on their board
	os.Exit(m.Run())
}

// runFake has h start the fake f in place of the worker, its command
// prepared as h's own are first.
func runFake(h *WorkerHost, f workertest.Fake) {
	h.Locate = func() (string, error) { return f.Exe, nil }
	h.Prepare = f.After(h.Prepare)
}

// noWorker is a Locate that finds no worker.
func noWorker() (string, error) { return "", errors.New("no worker in the test") }

// wakeTest is the test folder with a backlog on a worker host that runs
// the scripted fake worker and lets it rest after a short idle.
type wakeTest struct {
	host *WorkerHost
	fake workertest.Fake
	b    *thumbwork.Backlog
	bt   *backlogTest
}

// newWakeTest wires the host and the backlog as the shell does, and starts
// both.
func newWakeTest(t *testing.T, idle time.Duration) *wakeTest {
	t.Helper()
	core, plat, root := newCore(t)
	lib, ok := core.Lib.(*memlib.Library)
	if !ok {
		t.Fatal("the test core is not on memlib")
	}
	fake := workertest.Exe(t, workertest.ModeScripted)
	host := NewWorkerHost(nil, io.Discard)
	runFake(host, fake)
	host.IdleAfter = idle
	core.Thumbs = thumbwork.NewThumbs(thumbs.NewMemory(), host, lib, core.Files)
	b := thumbwork.NewBacklog(lib, core.Thumbs, host.Available, aRun())
	host.Changed = b.Kick
	core.UseBacklog(b)
	core.Scans.Settle = 10 * time.Millisecond
	t.Cleanup(core.Scans.Stop)
	host.Start()
	t.Cleanup(func() { host.Stop(worker.CloseGrace) })
	bt := &backlogTest{core: core, b: b, lib: lib, plat: plat, root: root}
	bt.start(t)
	return &wakeTest{host: host, fake: fake, b: b, bt: bt}
}

func (w *wakeTest) state() string { return w.host.State().State }

// sent says whether a fake was sent a request naming name.
func (w *wakeTest) sent(t *testing.T, name string) bool {
	t.Helper()
	for _, process := range workertest.Log(t, w.fake.Dir) {
		if slices.ContainsFunc(process, func(line string) bool { return strings.Contains(line, name) }) {
			return true
		}
	}
	return false
}

// waitState waits for the worker to report want, for longer than
// eventually: the fake worker is a process of its own.
func (w *wakeTest) waitState(t *testing.T, want string) {
	t.Helper()
	apptest.EventuallyWithin(t, 10*time.Second, "the worker "+want, func() bool { return w.state() == want })
}

func TestANewFileAfterTheWorkerRestedGetsItsThumbnail(t *testing.T) {
	t.Parallel()
	w := newWakeTest(t, 100*time.Millisecond)
	w.bt.addLibrary(t)
	apptest.EventuallyWithin(t, 10*time.Second, "the first thumbnails", func() bool { return w.bt.idle(t) })
	w.waitState(t, worker.StateResting)

	if err := os.WriteFile(filepath.Join(w.bt.root, "copied.png"), []byte("a copy"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !w.bt.plat.Change(w.bt.root, c.FolderChange{Dir: w.bt.root}) {
		t.Fatal("no watch of the library folder")
	}
	apptest.EventuallyWithin(t, 10*time.Second, "the copied file's thumbnail", func() bool {
		f, ok := w.bt.files(t)["copied.png"]
		return ok && f.Probed && w.bt.idle(t)
	})
	if got := w.bt.counts(t); got.Failed != 0 {
		t.Errorf("jobs %+v, want none failed", got)
	}
	// With the queue empty, nothing keeps the worker awake.
	w.waitState(t, worker.StateResting)
}

func TestARestingWorkerIsNotWokenWithoutWork(t *testing.T) {
	t.Parallel()
	w := newWakeTest(t, 50*time.Millisecond)
	w.waitState(t, worker.StateResting)
	w.b.Kick()
	time.Sleep(200 * time.Millisecond)
	if got := w.state(); got != worker.StateResting {
		t.Errorf("the worker is %q with no work, want it resting", got)
	}
}

func TestTheHostTellsEachChangeOfTheWorker(t *testing.T) {
	t.Parallel()
	h := NewWorkerHost(nil, io.Discard)
	told := 0
	h.Changed = func() { told++ }
	for _, st := range []string{worker.StateRestarting, worker.StateReady, worker.StateResting} {
		h.report(worker.State{State: st})
	}
	if told != 3 {
		t.Errorf("told %d changes, want 3", told)
	}
	if h.Available() {
		t.Error("a host with no worker started says one takes requests")
	}
}

// The app's end halts the backlog while the worker is deep in a thumbnail:
// the thumbnail ends with the backlog's context, not the thumbnails' own,
// so the stop does not wait out the thumbnail's deadline, and the job goes
// back as it was (the quit that took long while a batch ran).
func TestAHaltedBacklogDoesNotWaitForTheThumbnailInHand(t *testing.T) {
	t.Parallel()
	w := newWakeTest(t, time.Minute)
	for _, name := range []string{"a.png", "b.tif", "sub/c.jpg"} { // only the busy file is left to draw
		if err := os.Remove(filepath.Join(w.bt.root, filepath.FromSlash(name))); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(w.bt.root, workertest.Busy+".png"), []byte("never answered"), 0o644); err != nil {
		t.Fatal(err)
	}
	w.bt.addLibrary(t)
	apptest.EventuallyWithin(t, 10*time.Second, "the thumbnail with the worker", func() bool { return w.bt.counts(t).Running == 1 })
	apptest.EventuallyWithin(t, 10*time.Second, "the request reached the fake", func() bool { return w.sent(t, workertest.Busy) })
	began := time.Now()
	w.b.Halt()
	w.b.Stop()
	if took := time.Since(began); took > 2*time.Second {
		t.Errorf("the backlog took %s to stop with a thumbnail in hand", took)
	}
	if n := w.bt.counts(t); n.Running != 0 || n.Pending != 1 || n.Failed != 0 {
		t.Errorf("the job after the halt: %+v", n)
	}
}
