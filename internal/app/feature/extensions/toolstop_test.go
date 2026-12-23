package extensions

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"
	"reflib/internal/library/memlib"
)

// dockerStopped says whether docker stop ran for the i-th job's container.
func (r *toolRig) dockerStopped(i int) bool {
	name := r.plat.started()[i].Start.Args[3]
	r.plat.mu.Lock()
	defer r.plat.mu.Unlock()
	return slices.ContainsFunc(r.plat.ran, func(a []string) bool { return len(a) > 1 && a[1] == "stop" && a[len(a)-1] == name })
}

// A stop while the tool is starting ends what started, its container too,
// and the call waiting for it is refused as off.
func TestAStopDuringTheStartEndsWhatStarted(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, dockerRun())
	r.plat.Outputs[`C:\docker\docker.exe image inspect `+dockerRun().Image] = "[]" // the image is there
	r.plat.listenAfter = slow
	errs := make(chan error, 1)
	go func() { errs <- r.action(id) }()
	apptest.EventuallyWithin(t, slow, "started", func() bool { return len(r.plat.started()) == 1 })
	r.x.tools.Stop(id)
	if err := <-errs; reason(err) != api.ReasonExtensionOff {
		t.Errorf("the call: %v", err)
	}
	apptest.EventuallyWithin(t, slow, "the job stopped", r.plat.started()[0].Stopped)
	if !r.dockerStopped(0) || r.x.toolRunning(id) {
		t.Errorf("docker stopped %v, running %v", r.dockerStopped(0), r.x.toolRunning(id))
	}
}

// A stop returns before the tool has ended; the quit waits for it. docker
// stop is held until the switch-off returned, so a switch-off that waited
// for it would never return: no clock decides.
func TestAStopReturnsAndTheQuitWaits(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, dockerRun())
	r.plat.Outputs[`C:\docker\docker.exe image inspect `+dockerRun().Image] = "[]" // the image is there
	must(t, r.action(id))
	hold := make(chan struct{})
	r.plat.mu.Lock()
	r.plat.stopHold = hold
	r.plat.mu.Unlock()
	switched := make(chan error, 1)
	go func() { switched <- r.x.Switch(tctx, id, false) }()
	select {
	case err := <-switched:
		must(t, err)
	case <-time.After(slow):
		close(hold)
		t.Fatal("the switch-off waited for the tool to end")
	}
	close(hold)
	r.x.tools.StopAll()
	if !r.plat.started()[0].Stopped() {
		t.Error("the quit did not wait for the tool to end")
	}
}

// A tool that exits during a call is one failure, not two.
func TestACrashDuringACallCountsOnce(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	must(t, r.action(id))
	r.plat.fake(0).Script(extensions.HookAction, exttest.Script{Delay: slow})
	errs := make(chan error, 1)
	go func() { errs <- r.action(id) }()
	apptest.EventuallyWithin(t, slow, "the call made", func() bool { return len(r.plat.fake(0).Requests()) >= 3 })
	r.plat.started()[0].Exit(errors.New("crashed"))
	if f := call.AsFailure(<-errs); f == nil || f.Kind != call.KindDropped {
		t.Fatalf("the call: %v", f)
	}
	var n int
	apptest.EventuallyWithin(t, slow, "the exit noted", func() bool {
		noted := false
		r.x.with(id, func(h *held) { noted, n = h.failure == failureExited, len(h.failures) })
		return noted
	})
	if n != 1 {
		t.Errorf("%d failures for one crash", n)
	}
}

// Something answering on the port after the tool exited is not the tool.
func TestAnAnswerAfterTheToolExitedIsNotIt(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	r.plat.squat = true
	if err := r.action(id); reason(err) != api.ReasonExtensionStart {
		t.Errorf("the call: %v", err)
	}
	if r.x.toolRunning(id) {
		t.Error("another program's port kept as the tool")
	}
}

// An idle watch that wakes after its tool was stopped and another started
// leaves the newer one running.
func TestAnIdleWatchStopsOnlyItsOwnTool(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	tools := r.x.UseTools()
	newer := &tool{id: "a"}
	tools.mu.Lock()
	tools.running["a"] = newer
	tools.mu.Unlock()
	if tools.stopIf(&tool{id: "a"}) {
		t.Error("an older tool's watch stopped the newer")
	}
	if address, ok := tools.Running("a"); !ok || tools.running["a"] != newer {
		t.Errorf("running %q %v", address, ok)
	}
	tools.mu.Lock()
	delete(tools.running, "a")
	tools.mu.Unlock()
}

// A dropped call of a tool that still runs returns at once; it counts as
// a failure once the tool is seen not to exit.
func TestADroppedCallDoesNotWaitForTheExit(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	r.x.tools.Minute = time.Minute // not stopped as idle meanwhile
	must(t, r.action(id))
	r.plat.fake(0).Script(extensions.HookAction, exttest.Script{Crash: true})
	start := time.Now()
	if f := call.AsFailure(r.action(id)); f == nil || f.Kind != call.KindDropped {
		t.Fatalf("the call: %v", f)
	}
	if took := time.Since(start); took >= exitNoticed {
		t.Errorf("the call took %v", took)
	}
	apptest.EventuallyWithin(t, slow, "the failure counted", func() bool {
		var n int
		r.x.with(id, func(h *held) { n = len(h.failures) })
		return n == 1
	})
}

// strictStore refuses a write under a context that ended, as SQLite does
// and the store in memory does not.
type strictStore struct{ *memlib.Library }

func (s strictStore) SetExtensionOn(ctx context.Context, id string, on bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.Library.SetExtensionOn(ctx, id, on)
}

// Three exits during the start switch the extension off in its row too:
// the stop that comes with it ends the start's context, never the write.
func TestThreeExitsDuringTheStartSwitchAToolOff(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	r.x.store = strictStore{r.lib}
	r.plat.mu.Lock()
	r.plat.squat = true
	r.plat.mu.Unlock()
	for range failuresAllowed {
		if err := r.action(id); err == nil {
			t.Fatal("a call of a tool that exited went well")
		}
	}
	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	if v := r.x.View(tctx, e); e.On || v.Off != api.ExtensionOffFailures {
		t.Errorf("on %v, off %q", e.On, v.Off)
	}
}
