package shell

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"reflib/internal/app"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/testkit"
	"reflib/internal/worker"
	"reflib/internal/worker/workertest"

	c "reflib/internal/contracts"
)

// The app's end with the worker deep in a call and llama-server running,
// over the fake worker and the fake llama-server: copies of this test
// binary.

func TestMain(m *testing.M) {
	if workertest.Main() || modeltest.LlamaMain() {
		return
	}
	workerGrace = 200 * time.Millisecond // once, before any test runs: the wait is the same, shorter
	os.Exit(m.Run())
}

// testCaptioner is one description model that llama-server runs; nothing
// is downloaded from it.
const testCaptioner = `{"format": 2, "version": 1, "entries": [
 {"id": "test-captioner-v1", "kind": "model", "name": "Test captioner", "roles": ["captioner:image"],
  "about": "A test model.", "homepage": "https://huggingface.co/test/test", "manual": "Nothing is downloaded from it.",
  "runs_in": "llama-server", "file_kinds": ["image"], "inputs": ["image"], "trust": 0.6, "vram_mb": 4000,
  "files": [
   {"name": "model.gguf", "url": "https://huggingface.co/test/test/resolve/0/model.gguf", "size": 10, "sha256": "` + zeroSum + `"},
   {"name": "mmproj.gguf", "url": "https://huggingface.co/test/test/resolve/0/mmproj.gguf", "size": 10, "sha256": "` + zeroSum + `"}],
  "licences": [{"part": "model", "spdx": "Apache-2.0", "summary": "models.licence.apache2", "card_url": "https://huggingface.co/test/test", "licence_url": "https://www.apache.org/licenses/LICENSE-2.0",
   "source": "test", "text": "licences/Apache-2.0.txt", "embedded": "Apache-2.0", "sha256": "` + zeroSum + `"}],
  "load": {}, "vocabulary": {}, "check": {}, "verified": "published",
  "server": {"model": "model.gguf", "mmproj": "mmproj.gguf", "context": 4096, "gpu_layers": 99,
   "prompt": "Describe the picture.", "prompt_version": 3, "image_edge": 640, "max_tokens": 256, "seed": 42,
   "schema": {"type": "object", "properties": {"description": {"type": "string"}}, "required": ["description"]}}}
]}`

const zeroSum = "0000000000000000000000000000000000000000000000000000000000000000"

// The worker, deep in a call its job gave up on, and llama-server stop
// together: the end takes the worker's grace and its kill, not the sum of
// both stops, and neither process is left.
func TestTheWorkerAndTheModelServersStopTogether(t *testing.T) {
	t.Parallel()
	sh := &shell{host: busyWorker(t)}
	sh.servers = runningServer(t)
	began := time.Now()
	sh.stopChildren()
	if took := time.Since(began); took < workerGrace || took > workerGrace+3*time.Second {
		t.Errorf("the worker and the servers took %s to stop, with a grace of %s", took, workerGrace)
	}
	if pids := sh.servers.PIDs(); len(pids) != 0 {
		t.Errorf("a model server still runs: %v", pids)
	}
	if pid := sh.host.Supervisor().PID(); pid != 0 {
		t.Errorf("the worker %d still runs", pid)
	}
}

// busyWorker is the fake worker with a request in flight that it never
// answers and goes on with after its input ends, as a model call does;
// the job that asked has stopped waiting.
func busyWorker(t *testing.T) *app.WorkerHost {
	t.Helper()
	fake := workertest.Exe(t, workertest.ModeScripted)
	host := app.NewWorkerHost(nil, io.Discard)
	host.Locate = func() (string, error) { return fake.Exe, nil }
	host.Prepare = fake.After(host.Prepare) // a preparation the host has runs first
	host.Start()
	t.Cleanup(func() { host.Stop(0) })
	testkit.EventuallyWithin(t, 10*time.Second, "the fake worker started", func() bool { return host.Supervisor().State().State == worker.StateReady })
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := host.Supervisor().Thumbnail(ctx, c.ThumbnailParams{Path: workertest.Busy}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("the busy request: %v", err)
	}
	return host
}

// runningServer is the app's model servers with the fake llama-server
// started.
func runningServer(t *testing.T) *app.ModelServers {
	t.Helper()
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s := app.NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.After(s.Prepare)
	t.Cleanup(s.KillAll)
	cat, err := models.Parse([]byte(testCaptioner))
	if err != nil {
		t.Fatal(err)
	}
	e, ok := cat.Entry("test-captioner-v1")
	if !ok {
		t.Fatal("the test entry is not valid")
	}
	served, err := s.Run(models.ServerModel{Entry: e, Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := served.Server.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if len(s.PIDs()) == 0 {
		t.Fatal("llama-server did not start")
	}
	return s
}
