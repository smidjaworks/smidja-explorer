package app

import (
	"context"
	"io"
	"testing"

	"reflib/internal/worker"
	"reflib/internal/worker/workertest"

	c "reflib/internal/contracts"
)

// The owner's "Start again" lets the model runtime load again after the
// worker kept stopping with it, without waiting for its rest.
func TestStartAgainLetsTheRuntimeLoadAgain(t *testing.T) {
	t.Setenv("REFLIB_WORKER", workertest.Exe(t, workertest.ModeScripted))
	h := NewWorkerHost(nil, io.Discard)
	h.Start()
	t.Cleanup(func() { h.Stop(worker.CloseGrace) })
	ctx := context.Background()
	super := h.Supervisor()
	if _, err := super.LoadRuntime(ctx, c.LoadRuntimeParams{Dir: `C:\pack-` + workertest.CrashAgain}); err != nil {
		t.Fatal(err)
	}
	m := c.LoadModelParams{
		Model: "a", Family: "siglip", Dir: `C:\models\a`, Inputs: []c.InputKind{c.InputImage},
		ImageFile: "vision.onnx", Dim: 4,
		Preprocess: map[c.InputKind]c.Preprocess{c.InputImage: {Size: 16, Resize: "squash"}},
	}
	if err := super.LoadModel(ctx, m); err != nil {
		t.Fatal(err)
	}
	_, _ = super.Thumbnail(ctx, c.ThumbnailParams{Path: workertest.Crash})
	eventually(t, "the worker runs without the runtime", func() bool { return h.State().Runtime == worker.RuntimeFailed })
	if err := super.LoadModel(ctx, m); err == nil {
		t.Fatal("a model loaded while the runtime rests")
	}
	super.SetPack(c.LoadRuntimeParams{Dir: `C:\pack`})
	h.Restart()
	if err := super.LoadModel(ctx, m); err != nil {
		t.Fatalf("after Start again: %v", err)
	}
	if st := h.State(); st.Runtime != worker.RuntimeLoaded || st.State != worker.StateReady {
		t.Errorf("state %+v", st)
	}
}
