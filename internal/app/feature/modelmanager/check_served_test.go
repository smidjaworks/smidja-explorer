package modelmanager

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/models/serve"
)

// A model llama-server runs is checked through the server, never the
// worker (ADR 0059 §2): a description for each known image, a vector of
// the entry's size and length one for each known phrase.
func TestAModelTheServerRunsIsCheckedThroughTheServer(t *testing.T) {
	t.Parallel()
	_, own := fakeServer(t)
	dir := t.TempDir()
	detail, err := checkServed(ctxFor(t), own, serverTestEntry(t, "test-captioner-v1"), dir, modeltest.FileImager{})
	if err != nil || detail != models.DetailUnreferenced {
		t.Fatalf("the captioner: %q, %v", detail, err)
	}
	if !models.FileExists(filepath.Join(dir, "check", "checkerboard.png")) {
		t.Error("the known images are not in the model's check folder")
	}
	emb := serverTestEntry(t, "test-text-embedder-v1")
	if detail, err := checkServed(ctxFor(t), own, emb, dir, nil); err != nil || detail != models.DetailUnreferenced {
		t.Fatalf("the text embedder: %q, %v", detail, err)
	}
	emb.Dim = 3
	if detail, err := checkServed(ctxFor(t), own, emb, dir, nil); err != nil || detail == "" || detail == models.DetailUnreferenced {
		t.Errorf("vectors of another size passed: %q, %v", detail, err)
	}
}

// servedRow installs the entry's row in the manager's store, checking.
func servedRow(t *testing.T, lib *memlib.Library, e models.CatalogueEntry) {
	t.Helper()
	manifest, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	must(t, lib.PutModel(context.Background(), c.InstalledModel{ID: e.ID, Role: e.Roles[0], Manifest: manifest, State: c.ModelChecking}))
}

// The check waits for llama-server, then runs on the server the app gives
// and stops it after; a server that does not answer fails the model.
func TestTheManagerChecksAServedModelOnItsServer(t *testing.T) {
	t.Parallel()
	m, _, lib := newTestManager(t)
	ctx := context.Background()
	e := serverTestEntry(t, "test-text-embedder-v1")
	servedRow(t, lib, e)
	must(t, m.check(ctx, e.ID))
	if row, _ := lib.Model(ctx, e.ID); row.State != c.ModelChecking || row.StateDetail != models.DetailWaitingServer {
		t.Fatalf("without a server: %s %s", row.State, row.StateDetail)
	}
	_, own := fakeServer(t)
	stops := &stopCount{}
	m.ServerFor = func(models.CatalogueEntry, string) (c.ModelServer, string) { return stoppedAfter{own, stops}, "" }
	must(t, m.check(ctx, e.ID))
	if row, _ := lib.Model(ctx, e.ID); row.State != c.ModelReady || row.StateDetail != models.DetailUnreferenced || stops.count() != 1 {
		t.Fatalf("on its server: %s %s, stopped %d times", row.State, row.StateDetail, stops.count())
	}
	down, err := serve.NewOwnServer("http://127.0.0.1:1/v1", "")
	must(t, err)
	m.ServerFor = func(models.CatalogueEntry, string) (c.ModelServer, string) { return down, "" }
	if err := m.check(ctx, e.ID); err == nil {
		t.Error("a server that does not answer passed")
	}
	if row, _ := lib.Model(ctx, e.ID); row.State != c.ModelFailed || row.StateDetail != models.DetailLoadServer {
		t.Errorf("a server that does not answer: %s %s", row.State, row.StateDetail)
	}
}

// stoppedAfter is a server whose Stop is counted.
type stoppedAfter struct {
	*patientServer
	stops *stopCount
}

func (s stoppedAfter) Stop(ctx context.Context) error { return s.stops.Stop(ctx) }

// The helpers below are serve's tests', copied when the servers moved
// (ADR 0071 §3).

// testCatalogue holds the test-only entries of a captioner and a text
// embedder that llama-server runs; nothing is downloaded from them.
const testCatalogue = `{"format": 2, "version": 1, "entries": [
 {"id": "test-captioner-v1", "kind": "model", "name": "Test captioner", "roles": ["captioner:image"],
  "about": "A test model.", "homepage": "https://huggingface.co/test/test", "manual": "Nothing is downloaded from it.",
  "runs_in": "llama-server", "file_kinds": ["image"], "inputs": ["image"], "trust": 0.6,
  "files": [
   {"name": "model.gguf", "url": "https://huggingface.co/test/test/resolve/0/model.gguf", "size": 10, "sha256": "` + zeros + `"},
   {"name": "mmproj.gguf", "url": "https://huggingface.co/test/test/resolve/0/mmproj.gguf", "size": 10, "sha256": "` + zeros + `"}],
  "licences": [{"part": "model", "spdx": "Apache-2.0", "summary": "models.licence.apache2", "card_url": "https://huggingface.co/test/test", "licence_url": "https://www.apache.org/licenses/LICENSE-2.0",
   "source": "test", "text": "licences/Apache-2.0.txt", "embedded": "Apache-2.0", "sha256": "` + zeros + `"}],
  "load": {}, "vocabulary": {}, "check": {}, "verified": "published",
  "server": {"model": "model.gguf", "mmproj": "mmproj.gguf", "context": 4096, "gpu_layers": 99,
   "prompt": "Describe the picture.", "prompt_version": 3, "image_edge": 640, "max_tokens": 256, "seed": 42,
   "schema": {"type": "object", "properties": {"description": {"type": "string"}, "subject": {"type": "string"}, "people": {"type": "string"}},
    "required": ["description"]}}},
 {"id": "test-text-embedder-v1", "kind": "model", "name": "Test text embedder", "roles": ["embedder:text"],
  "about": "A test model.", "homepage": "https://huggingface.co/test/test", "manual": "Nothing is downloaded from it.",
  "runs_in": "llama-server", "file_kinds": ["image"], "inputs": ["text"], "dim": 16, "text_length": 8, "trust": 1,
  "files": [{"name": "embed.gguf", "url": "https://huggingface.co/test/test/resolve/0/embed.gguf", "size": 10, "sha256": "` + zeros + `"}],
  "licences": [{"part": "model", "spdx": "Apache-2.0", "summary": "models.licence.apache2", "card_url": "https://huggingface.co/test/test", "licence_url": "https://www.apache.org/licenses/LICENSE-2.0",
   "source": "test", "text": "licences/Apache-2.0.txt", "embedded": "Apache-2.0", "sha256": "` + zeros + `"}],
  "load": {}, "vocabulary": {}, "check": {}, "verified": "published",
  "server": {"model": "embed.gguf", "context": 512, "gpu_layers": 99, "pooling": "mean"}}
]}`

const zeros = "0000000000000000000000000000000000000000000000000000000000000000"

func serverTestEntry(t *testing.T, id string) models.CatalogueEntry {
	t.Helper()
	cat, err := models.Parse([]byte(testCatalogue))
	if err != nil {
		t.Fatal(err)
	}
	e, ok := cat.Entry(id)
	if !ok {
		t.Fatalf("%s is not valid", id)
	}
	return e
}

// fakeServer is the fake server in this process, and the owner's server
// at its address, its health waited for as long as the test may run.
func fakeServer(t *testing.T) (*modeltest.FakeServer, *patientServer) {
	t.Helper()
	fake := modeltest.NewFakeServer(16)
	hs := httptest.NewServer(fake)
	t.Cleanup(hs.Close)
	own, err := serve.NewOwnServer(hs.URL+"/v1", "")
	if err != nil {
		t.Fatal(err)
	}
	return fake, &patientServer{OwnServer: own}
}

// patientServer is the owner's server whose health is asked without the
// app's limit of 10 s (serve's healthLimit): a loopback answer on a busy
// machine took longer, and these tests check the answers, not the limit
// (serve's own fakeServer does the same). go test's time-out ends it.
type patientServer struct{ *serve.OwnServer }

func (s *patientServer) Start(ctx context.Context) error { return s.Health(ctx) }

func (s *patientServer) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.BaseURL()+"/models", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("health: %s", resp.Status)
	}
	return nil
}

type stopCount struct {
	c.ModelServer
	mu    sync.Mutex
	stops int
}

func (s *stopCount) Stop(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stops++
	return nil
}

func (s *stopCount) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stops
}

func ctxFor(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}
