package extensions

import (
	"errors"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"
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

// A stop returns before the tool has ended; the quit waits for it.
func TestAStopReturnsAndTheQuitWaits(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, dockerRun())
	r.plat.Outputs[`C:\docker\docker.exe image inspect `+dockerRun().Image] = "[]" // the image is there
	must(t, r.action(id))
	r.plat.mu.Lock()
	r.plat.stopTakes = time.Second
	r.plat.mu.Unlock()
	start := time.Now()
	must(t, r.x.Switch(tctx, id, false))
	if took := time.Since(start); took >= time.Second {
		t.Errorf("the switch-off took %v", took)
	}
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
	apptest.EventuallyWithin(t, slow, "the exit noted", func() bool { return !r.x.toolRunning(id) })
	var n int
	r.x.with(id, func(h *held) { n = len(h.failures) })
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
