package worker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
	"reflib/internal/worker/workertest"
)

// The supervisor's model side (ADR 0047 §13) against the scripted fake:
// replay after a restart, exits counted per model and against the runtime,
// restarts on request, and the idle rule.

// model is the load_model of a fake embedder of four numbers.
func model(id string) c.LoadModelParams {
	return c.LoadModelParams{
		Model: id, Family: "siglip", Dir: `C:\models\` + id, Inputs: []c.InputKind{c.InputImage, c.InputTokens},
		ImageFile: "vision.onnx", TextFile: "text.onnx", Dim: 4,
		Preprocess: map[c.InputKind]c.Preprocess{c.InputImage: {Size: 16, Resize: "squash"}},
	}
}

// picFile is a file the fake can find.
func picFile(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte("not read"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func embedOf(id, path string) c.EmbedParams {
	return c.EmbedParams{Model: id, Input: c.InputParams{Kind: c.InputImage, Path: path}}
}

// loaded is a supervisor with the runtime and the models loaded.
func loaded(t *testing.T, models ...string) *watched {
	t.Helper()
	w := supervise(t, scripted)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack`}); err != nil {
		t.Fatal(err)
	}
	for _, id := range models {
		if err := w.LoadModel(ctx, model(id)); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

// crash ends the running worker with a thumbnail that crashes it.
func crash(t *testing.T, w *watched) {
	t.Helper()
	if _, err := w.Thumbnail(testkit.CtxWithin(t, 20*time.Second), c.ThumbnailParams{Path: fakeCrash}); !errors.Is(err, ErrStopped) {
		t.Fatalf("the crash: got %v", err)
	}
}

// lastLog is what the latest fake process of w was sent.
func lastLog(t *testing.T, w *watched) []string {
	t.Helper()
	log := workertest.Log(t, w.dir)
	if len(log) == 0 {
		t.Fatal("no fake was started")
	}
	return log[len(log)-1]
}

func TestTheRuntimeAndTheModelsAreReplayedBeforeModelWork(t *testing.T) {
	t.Parallel()
	w := loaded(t, "a", "b")
	ctx := testkit.CtxWithin(t, 20*time.Second)
	crash(t, w)
	pic := picFile(t, "one.png")
	if _, err := w.Embed(ctx, embedOf("b", pic)); err != nil {
		t.Fatalf("after the restart: %v", err)
	}
	want := []string{"hello", `load_runtime C:\pack`, "load_model a", "load_model b", "embed " + pic}
	if got := lastLog(t, w); !slices.Equal(got, want) {
		t.Errorf("the new worker was sent %q, want %q", got, want)
	}
	st := w.State()
	if st.Runtime != RuntimeLoaded || !slices.Equal(st.Models, []string{"a", "b"}) || st.Restarts != 1 {
		t.Errorf("state %+v", st)
	}
}

func TestAModelThatKeepsStoppingTheWorkerIsDisabledAlone(t *testing.T) {
	t.Parallel()
	w := loaded(t, "a", "b")
	ctx := testkit.CtxWithin(t, 20*time.Second)
	for range modelFailures {
		if _, err := w.Embed(ctx, embedOf("a", fakeCrash)); !errors.Is(err, ErrStopped) {
			t.Fatalf("the request that crashed it: %v", err)
		}
	}
	if _, err := w.Embed(ctx, embedOf("a", picFile(t, "x.png"))); !errors.Is(err, ErrModelDisabled) {
		t.Errorf("a disabled model's request: got %v", err)
	}
	if err := w.LoadModel(ctx, model("a")); !errors.Is(err, ErrModelDisabled) {
		t.Errorf("loading a disabled model: got %v", err)
	}
	if _, err := w.Embed(ctx, embedOf("b", picFile(t, "y.png"))); err != nil {
		t.Errorf("the other model: %v", err)
	}
	if _, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: "x"}); errors.Is(err, ErrStopped) {
		t.Errorf("thumbnails stopped: %v", err)
	}
	st := w.State()
	if st.State != StateReady || !slices.Equal(st.Disabled, []string{"a"}) || !slices.Equal(st.Models, []string{"b"}) {
		t.Errorf("state %+v", st)
	}
	if slices.Contains(lastLog(t, w), "load_model a") {
		t.Error("a disabled model was replayed")
	}
	w.RetryModel("a")
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Errorf("after Try again: %v", err)
	}
}

func TestAnExitWhileAModelLoadsCountsAgainstThatModel(t *testing.T) {
	t.Parallel()
	w := loaded(t)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	for range modelFailures {
		if err := w.LoadModel(ctx, model("bad-crash")); !errors.Is(err, ErrStopped) {
			t.Fatalf("the load that crashed it: %v", err)
		}
	}
	if err := w.LoadModel(ctx, model("bad-crash")); !errors.Is(err, ErrModelDisabled) {
		t.Errorf("the fourth load: got %v", err)
	}
	if err := w.LoadModel(ctx, model("good")); err != nil {
		t.Errorf("another model: %v", err)
	}
	if st := w.State(); st.State != StateReady || st.Runtime != RuntimeLoaded {
		t.Errorf("state %+v", st)
	}
}

func TestExitsDuringTheReplayDoNotGiveUpTheWorker(t *testing.T) {
	t.Parallel()
	w := loaded(t, "m-"+workertest.CrashAgain)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	crash(t, w)
	// The replay of the model crashes each time; the third disables it,
	// and the worker comes up with the runtime alone.
	waitFor(t, func() bool { return len(w.State().Disabled) == 1 })
	if _, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: "x"}); errors.Is(err, ErrStopped) {
		t.Fatalf("the worker was given up: %v", err)
	}
	waitFor(t, func() bool { return w.State().State == StateReady })
	if st := w.State(); st.Runtime != RuntimeLoaded || len(st.Models) != 0 || st.Restarts != 4 {
		t.Errorf("state %+v", st)
	}
}

func TestAWorkerThatKeepsStoppingWithTheRuntimeRunsWithoutIt(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack-` + workertest.CrashAgain}); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	crash(t, w) // then the runtime's replay crashes twice more
	waitFor(t, func() bool { return w.State().Runtime == RuntimeFailed })
	if _, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: "x"}); errors.Is(err, ErrStopped) {
		t.Fatalf("thumbnails stopped: %v", err)
	}
	if err := w.LoadModel(ctx, model("a")); !errors.Is(err, ErrRuntimeFailed) {
		t.Errorf("model work without the runtime: got %v", err)
	}
	if _, err := w.Embed(ctx, embedOf("a", "x")); !errors.Is(err, ErrRuntimeFailed) {
		t.Errorf("a model request without the runtime: got %v", err)
	}
	if st := w.State(); st.State != StateReady || len(st.Models) != 0 {
		t.Errorf("state %+v", st)
	}
	if got := lastLog(t, w); slices.ContainsFunc(got, func(s string) bool { return s != "hello" && s != "thumbnail x" }) {
		t.Errorf("the worker without the runtime was sent %q", got)
	}
}

func TestTheRuntimeLoadsAgainAfterItsRest(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack-` + workertest.CrashAgain}); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	crash(t, w)
	waitFor(t, func() bool { return w.State().Runtime == RuntimeFailed })
	w.SetPack(c.LoadRuntimeParams{Dir: `C:\pack`}) // the pack mended meanwhile
	w.mu.Lock()
	w.models.retryAt = time.Now().Add(-time.Second) // the rest is over
	w.mu.Unlock()
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatalf("after the rest: %v", err)
	}
	if st := w.State(); st.Runtime != RuntimeLoaded || !slices.Equal(st.Models, []string{"a"}) {
		t.Errorf("state %+v", st)
	}
}

func TestTheOwnerLetsTheRuntimeLoadAgain(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack-` + workertest.CrashAgain}); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	crash(t, w)
	waitFor(t, func() bool { return w.State().Runtime == RuntimeFailed })
	w.SetPack(c.LoadRuntimeParams{Dir: `C:\pack`})
	w.RetryRuntime()
	if st := w.State(); st.Runtime != RuntimeOff || !st.RuntimeUntil.IsZero() || st.RuntimeNext != 0 {
		t.Errorf("after RetryRuntime, before a load: %+v", st)
	}
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatalf("after RetryRuntime: %v", err)
	}
	if st := w.State(); st.Runtime != RuntimeLoaded {
		t.Errorf("state %+v", st)
	}
}

func TestAWorkerWithoutTheRuntimeSaysUntilWhen(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack-` + workertest.CrashAgain}); err != nil {
		t.Fatal(err)
	}
	if st := w.State(); !st.RuntimeUntil.IsZero() || st.RuntimeNext != 0 {
		t.Errorf("the runtime loaded says a rest: %+v", st)
	}
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	before := time.Now()
	crash(t, w)
	waitFor(t, func() bool { return w.State().Runtime == RuntimeFailed })
	st := w.State()
	if until := st.RuntimeUntil.Sub(before); until < runtimeRest-time.Minute || until > runtimeRest+time.Minute {
		t.Errorf("the rest ends in %v, want about %v", until, runtimeRest)
	}
	if st.RuntimeNext != 2*runtimeRest {
		t.Errorf("the next rest %v, want %v", st.RuntimeNext, 2*runtimeRest)
	}
}

func TestTheRuntimesRestDoublesToItsLimit(t *testing.T) {
	t.Parallel()
	m := newModelState()
	now := time.Now()
	giveUp := func() {
		for range giveUpAfter {
			m.runtimeExited(now)
		}
	}
	rests := []time.Duration{runtimeRest, 2 * runtimeRest, 4 * runtimeRest}
	for _, rest := range rests {
		giveUp()
		if err := m.refuse("", now.Add(rest-time.Second)); !errors.Is(err, ErrRuntimeFailed) {
			t.Fatalf("within a rest of %v: %v", rest, err)
		}
		if until, next := m.resting(); !until.Equal(now.Add(rest)) || next != min(2*rest, runtimeRestMax) {
			t.Fatalf("resting %v, %v during a rest of %v", until, next, rest)
		}
		now = now.Add(rest)
		if err := m.refuse("", now); err != nil || m.failed {
			t.Fatalf("after a rest of %v: %v", rest, err)
		}
	}
	for range 10 {
		giveUp()
		now = m.retryAt
	}
	if m.rest != runtimeRestMax {
		t.Errorf("rest %v, want %v", m.rest, runtimeRestMax)
	}
}

func TestARestartWithoutTheRuntimeIsNotCounted(t *testing.T) {
	t.Parallel()
	w := loaded(t, "a")
	ctx := testkit.CtxWithin(t, 20*time.Second)
	for range giveUpAfter + 1 {
		if err := w.RestartWithoutRuntime(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: "x"}); errors.Is(err, ErrStopped) {
			t.Fatalf("thumbnails after the restart: %v", err)
		}
	}
	st := w.State()
	if st.State != StateReady || st.Restarts != 0 || st.Runtime != RuntimeOff || len(st.Models) != 0 {
		t.Errorf("state %+v", st)
	}
	if n := len(workertest.Log(t, w.dir)); n != giveUpAfter+2 { // a process's ID is soon another's: the log counts them
		t.Errorf("%d workers started, want the first and one per restart", n)
	}
	if got := lastLog(t, w); !slices.Equal(got, []string{"hello", "thumbnail x"}) {
		t.Errorf("the freed worker was sent %q", got)
	}
	// The next load brings the runtime back first.
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	if got := lastLog(t, w); !slices.Equal(got[2:], []string{`load_runtime C:\pack`, "load_model a"}) {
		t.Errorf("the load after the restart sent %q", got)
	}
}

func TestARestartWithoutTheRuntimeWaitsForTheModelRequestsInFlight(t *testing.T) {
	t.Parallel()
	w := loaded(t, "a")
	ctx := testkit.CtxWithin(t, 20*time.Second)
	go func() { _, _ = w.Embed(ctx, embedOf("a", fakeHang)) }()
	waitFor(t, func() bool { return slices.Contains(lastLog(t, w), "embed "+fakeHang) })
	pid := w.PID()
	short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if err := w.RestartWithoutRuntime(short); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want it to wait for the request", err)
	}
	if w.PID() != pid {
		t.Error("the worker was restarted with a request in flight")
	}
	if _, err := w.Embed(ctx, embedOf("a", picFile(t, "z.png"))); err != nil {
		t.Errorf("model work after the wait gave up: %v", err)
	}
}

func TestLoadingAModelTwiceSendsItOnce(t *testing.T) {
	t.Parallel()
	w := loaded(t, "a")
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	changed := model("a")
	changed.MaxBatch = 1
	if err := w.LoadModel(ctx, changed); err != nil {
		t.Fatal(err)
	}
	want := []string{"hello", `load_runtime C:\pack`, "load_model a", "unload_model a", "load_model a"}
	if got := lastLog(t, w); !slices.Equal(got, want) {
		t.Errorf("sent %q, want %q", got, want)
	}
	if err := w.UnloadModel(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	crash(t, w)
	if _, err := w.Embed(ctx, embedOf("a", picFile(t, "p.png"))); !isCode(err, c.ErrModelNotReady) {
		t.Errorf("an unloaded model was replayed: %v", err)
	}
}

func TestAModelNeedsTheRuntimeFirst(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	if err := w.LoadModel(testkit.CtxWithin(t, 20*time.Second), model("a")); !isCode(err, c.ErrNoRuntime) {
		t.Errorf("got %v, want runtime_missing", err)
	}
}

// At the app's start no LoadRuntime comes: the first model loads the pack
// installed, checked first, and keeps it for the replay.
func TestAModelLoadsThePackInstalledWhenNoRuntimeCameFirst(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	var checked atomic.Int32
	w.SetPackCheck(func(context.Context, c.LoadRuntimeParams) error { checked.Add(1); return nil })
	w.SetPackSource(func() (c.LoadRuntimeParams, bool) { return c.LoadRuntimeParams{Dir: `C:\installed`}, true })
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	if got, want := lastLog(t, w), []string{"hello", `load_runtime C:\installed`, "load_model a"}; !slices.Equal(got, want) {
		t.Errorf("sent %q, want %q", got, want)
	}
	if checked.Load() != 1 || w.State().Runtime != RuntimeLoaded {
		t.Errorf("the pack checked %d times, state %+v", checked.Load(), w.State())
	}
	crash(t, w)
	if _, err := w.Embed(ctx, embedOf("a", picFile(t, "one.png"))); err != nil {
		t.Fatalf("after the restart: %v", err)
	}
	if got := lastLog(t, w); !slices.Contains(got, `load_runtime C:\installed`) {
		t.Errorf("the pack was not replayed: %q", got)
	}
}

// With no pack installed, a model still needs the runtime first.
func TestAModelWithNoPackInstalledNeedsTheRuntime(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	w.SetPackSource(func() (c.LoadRuntimeParams, bool) { return c.LoadRuntimeParams{}, false })
	if err := w.LoadModel(testkit.CtxWithin(t, 20*time.Second), model("a")); !isCode(err, c.ErrNoRuntime) {
		t.Errorf("got %v, want runtime_missing", err)
	}
}

func TestAWorkerHoldingModelsDoesNotRest(t *testing.T) {
	t.Parallel()
	const idle = 50 * time.Millisecond
	var looks atomic.Int32 // how often the supervisor looked whether it is idle
	w := watchAs(t, scripted, func(w *watched) {
		w.IdleAfter = idle
		w.newTimer = func(d time.Duration) *time.Timer {
			looks.Add(1)
			return time.NewTimer(d)
		}
	})
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack`}); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	before, since := looks.Load(), time.Now()
	time.Sleep(6 * idle)
	if got := w.State().State; got != StateReady {
		t.Fatalf("a worker holding a model went %q", got)
	}
	// Once each idle time, and the one or two under way at either end.
	if n, most := looks.Load()-before, int32(time.Since(since)/idle)+2; n > most {
		t.Errorf("the supervisor looked %d times whether an idle worker may rest, want %d at most", n, most)
	}
	if err := w.UnloadModel(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return w.State().State == StateResting })
	if w.State().Runtime != RuntimeOff {
		t.Error("a rested worker is to load the runtime again")
	}
}

// letsModelsGo is a supervisor that lets models go after idle without work
// for them, and rests after rest (0 for never).
func letsModelsGo(t *testing.T, idle, rest time.Duration) *watched {
	t.Helper()
	return watchAs(t, scripted, func(w *watched) { w.ModelsIdleAfter, w.IdleAfter = idle, rest })
}

// Models with no work for ModelsIdleAfter are no longer kept: the worker
// rests, and the next work loads the runtime and the model again.
func TestAWorkerWhoseModelsAreIdleRests(t *testing.T) {
	t.Parallel()
	w := letsModelsGo(t, 50*time.Millisecond, 50*time.Millisecond)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack`}); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return w.State().State == StateResting })
	if st := w.State(); len(st.Models) != 0 || st.Runtime != RuntimeOff || st.Restarts != 0 {
		t.Errorf("at rest: %+v, want no model, no runtime and no restart counted", st)
	}
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatalf("the next work: %v", err)
	}
	if got, want := lastLog(t, w), []string{"hello", `load_runtime C:\pack`, "load_model a"}; !slices.Equal(got, want) {
		t.Errorf("sent %q, want %q", got, want)
	}
}

// The runtime alone, its models unloaded, goes as they do.
func TestAnIdleRuntimeWithoutModelsIsLetGo(t *testing.T) {
	t.Parallel()
	w := letsModelsGo(t, 50*time.Millisecond, 0)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack`}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return len(workertest.Log(t, w.dir)) == 2 && w.State().State == StateReady })
	if st := w.State(); st.Restarts != 0 || st.Runtime != RuntimeOff {
		t.Errorf("after the runtime was let go: %+v", st)
	}
}

// Idle models free the card also while the worker has other work, but not
// while one of them has a request.
func TestIdleModelsAreLetGoOfAWorkerThatGoesOn(t *testing.T) {
	t.Parallel()
	w := letsModelsGo(t, 50*time.Millisecond, 0)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	work := lane{forModels: true}
	if _, err := w.hold(ctx, work); err != nil {
		t.Fatal(err)
	}
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack`}); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if st := w.State(); !slices.Equal(st.Models, []string{"a"}) {
		t.Fatalf("a model at work was let go: %+v", st)
	}
	w.letGo(work)
	waitFor(t, func() bool { return len(workertest.Log(t, w.dir)) == 2 && w.State().State == StateReady })
	if got := lastLog(t, w); !slices.Equal(got, []string{"hello"}) {
		t.Errorf("the worker started again was sent %q, want a hello alone", got)
	}
	if st := w.State(); st.Restarts != 0 || st.Runtime != RuntimeOff || len(st.Models) != 0 {
		t.Errorf("after the models were let go: %+v", st)
	}
}

// givenUp runs a load and ends its caller's context once the worker has
// been sent sent, before the slow answer comes.
func givenUp(t *testing.T, w *watched, sent string, load func(context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithCancel(testkit.CtxWithin(t, 20*time.Second))
	defer cancel()
	ended := make(chan error, 1)
	go func() { ended <- load(ctx) }()
	waitFor(t, func() bool { return slices.Contains(lastLog(t, w), sent) })
	cancel()
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Fatalf("%s given up: got %v, want its context's end", sent, err)
	}
}

// A load whose caller gave up is finished by the worker: the supervisor
// knows of it, so an unload is sent and the memory comes back.
func TestALoadGivenUpIsKnownAndUnloaded(t *testing.T) {
	t.Parallel()
	w := loaded(t)
	id := workertest.Slow + "-model"
	givenUp(t, w, "load_model "+id, func(ctx context.Context) error { return w.LoadModel(ctx, model(id)) })
	if err := w.UnloadModel(testkit.CtxWithin(t, 20*time.Second), id); err != nil {
		t.Fatal(err)
	}
	if got := lastLog(t, w); !slices.Contains(got, "unload_model "+id) {
		t.Errorf("sent %q, want the model unloaded", got)
	}
	if st := w.State(); len(st.Models) != 0 {
		t.Errorf("models %q after the unload", st.Models)
	}
}

func TestARuntimeWhoseLoadWasGivenUpIsKnown(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	ready := testkit.CtxWithin(t, 20*time.Second)
	if _, err := w.Client(ready); err != nil { // a fake has started: its log is there
		t.Fatal(err)
	}
	dir := workertest.Slow + "-pack"
	givenUp(t, w, "load_runtime "+dir, func(ctx context.Context) error {
		_, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: dir})
		return err
	})
	waitFor(t, func() bool { return w.State().Runtime == RuntimeLoaded })
}

func isCode(err error, code string) bool {
	var werr *c.WorkerError
	return errors.As(err, &werr) && werr.Code == code
}

func TestABrokenPackIsNotLoaded(t *testing.T) {
	t.Parallel()
	w := supervise(t, scripted)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	missing := errors.New("cudnn_graph64_9.dll is missing")
	w.SetPackCheck(func(context.Context, c.LoadRuntimeParams) error { return missing })
	if _, err := w.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack`}); !errors.Is(err, ErrPackBroken) || !errors.Is(err, missing) {
		t.Fatalf("got %v, want the pack refused", err)
	}
	if _, err := w.Thumbnail(ctx, c.ThumbnailParams{Path: "x"}); errors.Is(err, ErrStopped) {
		t.Fatal(err)
	}
	if got := lastLog(t, w); slices.ContainsFunc(got, func(s string) bool { return s != "hello" && s != "thumbnail x" }) {
		t.Errorf("a broken pack was sent: %q", got)
	}
}

func TestAnExitWhileLoadingWithABrokenPackCountsAgainstNoModel(t *testing.T) {
	t.Parallel()
	w := loaded(t)
	ctx := testkit.CtxWithin(t, 20*time.Second)
	var broken sync.Mutex
	bad := false
	w.SetPackCheck(func(context.Context, c.LoadRuntimeParams) error {
		broken.Lock()
		defer broken.Unlock()
		if bad {
			return errors.New("a file changed")
		}
		return nil
	})
	broken.Lock()
	bad = true
	broken.Unlock()
	if err := w.LoadModel(ctx, model("bad-crash")); !errors.Is(err, ErrStopped) {
		t.Fatalf("the load that crashed it: %v", err)
	}
	for range modelFailures {
		if err := w.LoadModel(ctx, model("bad-crash")); !errors.Is(err, ErrPackBroken) {
			t.Fatalf("a load with the pack broken: got %v", err)
		}
	}
	broken.Lock()
	bad = false
	broken.Unlock()
	if err := w.LoadModel(ctx, model("good")); err != nil {
		t.Errorf("with the pack whole again: %v", err)
	}
	if st := w.State(); len(st.Disabled) != 0 || st.Runtime != RuntimeLoaded {
		t.Errorf("state %+v", st)
	}
}

func TestAMovedPackIsLoadedFromItsNewFolder(t *testing.T) {
	t.Parallel()
	w := loaded(t, "a")
	ctx := testkit.CtxWithin(t, 20*time.Second)
	if err := w.RestartWithoutRuntime(ctx); err != nil {
		t.Fatal(err)
	}
	w.SetPack(c.LoadRuntimeParams{Dir: `D:\pack`})
	if err := w.LoadModel(ctx, model("a")); err != nil {
		t.Fatal(err)
	}
	if got := lastLog(t, w); !slices.Contains(got, `load_runtime D:\pack`) {
		t.Errorf("sent %q", got)
	}
}

func TestALoadOrAnUnloadIsReportedWithTheModels(t *testing.T) {
	t.Parallel()
	w := loaded(t, "a", "b")
	last := func() []string {
		w.mu.Lock()
		defer w.mu.Unlock()
		return w.states[len(w.states)-1].Models
	}
	if got := last(); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("after the loads: %q", got)
	}
	if err := w.UnloadModel(testkit.CtxWithin(t, 20*time.Second), "a"); err != nil {
		t.Fatal(err)
	}
	if got := last(); !slices.Equal(got, []string{"b"}) {
		t.Errorf("after the unload: %q", got)
	}
}
