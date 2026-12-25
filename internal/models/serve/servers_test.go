package serve

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/loopback"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/platform"
	"reflib/internal/testkit"
)

// The server runners and the model servers (ADR 0059 §2), over the fake
// server (modeltest.FakeServer) in this process, and over the test binary
// started as a fake llama-server. No real llama-server or model is run.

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
// at its address. The owner's server waits for its health as long as the
// test may run: a loopback answer on a busy machine can take longer than
// healthLimit (TestTheServerEmbedderConforms once timed out at 10 s), and
// these tests need the answer, not the limit (TestAHealthCheckEndsAtItsLimit).
func fakeServer(t *testing.T) (*modeltest.FakeServer, *OwnServer) {
	t.Helper()
	fake := modeltest.NewFakeServer(16)
	hs := httptest.NewServer(fake)
	t.Cleanup(hs.Close)
	own, err := NewOwnServer(hs.URL+"/v1", "")
	if err != nil {
		t.Fatal(err)
	}
	own.client = loopbackClient(time.Hour) // go test's time-out ends it first
	return fake, own
}

// A health check of a server that does not answer within the client's
// limit fails at the limit, not at the server's answer.
func TestAHealthCheckEndsAtItsLimit(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select { // answers only after the check gave up
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(hs.Close)
	t.Cleanup(func() { close(release) })
	own, err := NewOwnServer(hs.URL+"/v1", "")
	testkit.Must(t, err)
	if own.client.Timeout != healthLimit {
		t.Fatalf("the owner's server waits %v for its health, want %v", own.client.Timeout, healthLimit)
	}
	own.client = loopbackClient(50 * time.Millisecond)
	if err := own.Health(t.Context()); err == nil {
		t.Error("a server too slow is healthy")
	}
}

func TestTheServerCaptionerConforms(t *testing.T) {
	t.Parallel()
	modeltest.RunCaptioner(t, func() c.Captioner {
		_, own := fakeServer(t)
		return NewServerCaptioner(serverTestEntry(t, "test-captioner-v1").ServerRunner(`C:\models\cap`), own, modeltest.FileImager{})
	})
}

func TestTheServerEmbedderConforms(t *testing.T) {
	t.Parallel()
	modeltest.RunEmbedder(t, func() c.Embedder {
		_, own := fakeServer(t)
		return NewServerEmbedder(serverTestEntry(t, "test-text-embedder-v1").ServerRunner(`C:\models\emb`), own, nil)
	})
}

func TestTheFakeCaptionerConforms(t *testing.T) {
	t.Parallel()
	info := serverTestEntry(t, "test-captioner-v1").Info("", nil)
	modeltest.RunCaptioner(t, func() c.Captioner { return modeltest.NewFakeCaptioner(info) })
}

func TestTheCaptionerSendsTheEntrysRequest(t *testing.T) {
	t.Parallel()
	fake, own := fakeServer(t)
	k := NewServerCaptioner(serverTestEntry(t, "test-captioner-v1").ServerRunner(""), own, modeltest.FileImager{})
	res, err := k.Describe(testkit.CtxWithin(t, 30*time.Second), modeltest.Inputs(t, k.Info(), false)[:1])
	if err != nil || res[0].Err != nil {
		t.Fatal(err, res[0].Err)
	}
	if res[0].Caption.Fields["subject"] == "" || strings.Contains(res[0].Caption.Text, "{") {
		t.Errorf("the schema's fields not read: %+v", res[0].Caption)
	}
	chat := fake.Chats()[0]
	format, _ := chat["response_format"].(map[string]any)
	switch {
	case chat["temperature"] != 0.0 || chat["seed"] != 42.0 || chat["max_tokens"] != 256.0:
		t.Errorf("temperature, seed, token limit: %v %v %v", chat["temperature"], chat["seed"], chat["max_tokens"])
	case chat["model"] != "test-captioner-v1" || format["type"] != "json_schema":
		t.Errorf("model %v, format %v", chat["model"], format)
	case k.Info().PromptVersion != 3 || k.Info().Producer != c.ProducerCaptioner:
		t.Errorf("info %+v", k.Info())
	}
}

func TestTheCaptionerAsksTheImageAtTheEntrysEdge(t *testing.T) {
	t.Parallel()
	_, own := fakeServer(t)
	img := &edgeImager{}
	k := NewServerCaptioner(serverTestEntry(t, "test-captioner-v1").ServerRunner(""), own, img)
	if _, err := k.Describe(testkit.CtxWithin(t, 30*time.Second), modeltest.Inputs(t, k.Info(), false)[:1]); err != nil {
		t.Fatal(err)
	}
	if img.asked.Size != 640 || img.asked.Format != "jpeg" {
		t.Errorf("asked %+v", img.asked)
	}
}

type edgeImager struct{ asked c.ThumbnailParams }

func (e *edgeImager) Thumbnail(ctx context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error) {
	e.asked = p
	return modeltest.FileImager{}.Thumbnail(ctx, p)
}

func TestAServerThatCannotBeReachedFailsTheWholeBatch(t *testing.T) {
	t.Parallel()
	hs := httptest.NewServer(http.NotFoundHandler())
	hs.Close()
	own, err := NewOwnServer(hs.URL+"/v1", "")
	if err != nil {
		t.Fatal(err)
	}
	k := NewServerCaptioner(serverTestEntry(t, "test-captioner-v1").ServerRunner(""), own, modeltest.FileImager{})
	if res, err := k.Describe(testkit.CtxWithin(t, 30*time.Second), modeltest.Inputs(t, k.Info(), false)); err == nil || res != nil {
		t.Errorf("a server not there: %d results, %v", len(res), err)
	}
}

// wellServer is a server that runs and answers its health check.
type wellServer struct{}

func (wellServer) Start(context.Context) error  { return nil }
func (wellServer) Stop(context.Context) error   { return nil }
func (wellServer) Health(context.Context) error { return nil }
func (wellServer) BaseURL() string              { return "http://127.0.0.1:1/v1" }
func (wellServer) APIKey() string               { return "" }

// answering is a client's transport without a network: a text with "slow"
// in it runs into the client's limit, one with "gone" finds the server not
// ready, any other gets a vector.
type answering struct{}

func (answering) RoundTrip(r *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(r.Body)
	rec := httptest.NewRecorder()
	switch text := string(body); {
	case strings.Contains(text, "slow"):
		return nil, context.DeadlineExceeded
	case strings.Contains(text, "gone"):
		rec.WriteHeader(http.StatusServiceUnavailable)
	default:
		vec := make([]float64, 16)
		vec[0] = 1
		_ = json.NewEncoder(rec).Encode(map[string]any{"data": []any{map[string]any{"embedding": vec}}})
	}
	return rec.Result(), nil
}

// embedOver embeds the texts over wellServer and answering.
func embedOver(t *testing.T, texts ...string) []c.EmbedResult {
	t.Helper()
	e := NewServerEmbedder(serverTestEntry(t, "test-text-embedder-v1").ServerRunner(""), wellServer{}, nil)
	e.client = &http.Client{Transport: answering{}}
	res, err := e.Embed(t.Context(), textInputs(texts...))
	testkit.Must(t, err)
	return res
}

// textInputs are inputs of these texts.
func textInputs(texts ...string) []c.Input {
	out := make([]c.Input, len(texts))
	for i, text := range texts {
		out[i] = c.Input{File: c.FileID(i + 1), View: c.View{Ref: c.ViewRef{Kind: c.ViewText}, Text: text}}
	}
	return out
}

// A request past its limit on a server that is well is the input's own:
// the others of the batch keep their answers.
func TestARequestPastItsLimitFailsAlone(t *testing.T) {
	t.Parallel()
	res := embedOver(t, "one", "slow", "three")
	var ended *BatchEnded
	if res[0].Err != nil || res[2].Err != nil || !errors.Is(res[1].Err, context.DeadlineExceeded) || errors.As(res[1].Err, &ended) {
		t.Errorf("errors %v, %v, %v; want the second's alone, past its limit", res[0].Err, res[1].Err, res[2].Err)
	}
}

// Two requests in a row past the limit are the server's fault: the batch
// ends there, and only the first is told so of itself.
func TestTwoRequestsPastTheLimitEndTheBatch(t *testing.T) {
	t.Parallel()
	res := embedOver(t, "slow one", "slow two", "three")
	var ended *BatchEnded
	if errors.As(res[0].Err, &ended) || res[0].Err == nil || !errors.As(res[1].Err, &ended) || !errors.As(res[2].Err, &ended) {
		t.Errorf("errors %v, %v, %v; want the first's own, the batch ended for the others", res[0].Err, res[1].Err, res[2].Err)
	}
}

// A server that goes away in the middle of a batch leaves the answers it
// gave; the rest are told the batch ended.
func TestAServerGoneMidBatchLeavesTheAnswersMade(t *testing.T) {
	t.Parallel()
	res := embedOver(t, "one", "gone", "three")
	var ended *BatchEnded
	if res[0].Err != nil || !errors.As(res[1].Err, &ended) || !errors.As(res[2].Err, &ended) {
		t.Errorf("errors %v, %v, %v; want the first answered, the batch ended for the others", res[0].Err, res[1].Err, res[2].Err)
	}
}

// answeringStatus is a client's transport without a network whose server
// answers every request with this status.
type answeringStatus int

func (s answeringStatus) RoundTrip(*http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	rec.WriteHeader(int(s))
	return rec.Result(), nil
}

// An answer about the server itself (the key, the model not there, too many
// requests) is the whole batch's, so no input is counted against; any other
// is the input's own.
func TestAnAnswerAboutTheServerIsTheBatchs(t *testing.T) {
	t.Parallel()
	for status, whole := range map[int]bool{401: true, 403: true, 404: true, 429: true, 503: true, 400: false, 413: false, 500: false} {
		e := NewServerEmbedder(serverTestEntry(t, "test-text-embedder-v1").ServerRunner(""), wellServer{}, nil)
		e.client = &http.Client{Transport: answeringStatus(status)}
		res, err := e.Embed(t.Context(), textInputs("one", "two"))
		var werr *c.WorkerError
		if whole && (err == nil || errors.As(err, &werr)) {
			t.Errorf("%d: %+v, %v; want the batch's error", status, res, err)
		}
		if !whole && (err != nil || !errors.As(res[0].Err, &werr) || werr.Code != c.ErrRefused || res[1].Err == nil) {
			t.Errorf("%d: %+v, %v; want each input refused", status, res, err)
		}
	}
}

func TestATextTheServerRefusesFailsAlone(t *testing.T) {
	t.Parallel()
	_, own := fakeServer(t)
	e := NewServerEmbedder(serverTestEntry(t, "test-text-embedder-v1").ServerRunner(""), own, nil)
	in := modeltest.Inputs(t, e.Info(), false)
	in[1].View.Text = modeltest.Refuse
	res, err := e.Embed(testkit.CtxWithin(t, 30*time.Second), in)
	if err != nil {
		t.Fatal(err)
	}
	if res[1].Err == nil || res[0].Err != nil || res[2].Err != nil {
		t.Errorf("errors %v %v %v", res[0].Err, res[1].Err, res[2].Err)
	}
}

func TestTheServerEmbedderCountsTokensOnTheServer(t *testing.T) {
	t.Parallel()
	_, own := fakeServer(t)
	e := NewServerEmbedder(serverTestEntry(t, "test-text-embedder-v1").ServerRunner(""), own, nil)
	e.fits = time.Hour // the server's count, never the limit's "fits"
	if !e.TextFits(testkit.CtxWithin(t, 30*time.Second), "one two three") || e.TextFits(testkit.CtxWithin(t, 30*time.Second), "one two three four five six seven eight nine") {
		t.Error("the entry's eight tokens not heeded")
	}
}

func TestTheOwnServerConforms(t *testing.T) {
	t.Parallel()
	modeltest.RunModelServer(t, func(t *testing.T) c.ModelServer {
		_, own := fakeServer(t)
		return own
	})
}

func TestTheOwnServerIsOnThisMachineOnly(t *testing.T) {
	t.Parallel()
	for _, addr := range []string{"http://localhost:8080/v1", "http://127.0.0.1:1234/v1", "http://[::1]:80/v1"} {
		if _, err := NewOwnServer(addr, ""); err != nil {
			t.Errorf("%s: %v", addr, err)
		}
	}
	for _, addr := range []string{"http://192.168.1.5:8080/v1", "https://api.example.com/v1"} {
		if _, err := NewOwnServer(addr, ""); !errors.Is(err, ErrRemoteServer) {
			t.Errorf("%s: %v, want ErrRemoteServer", addr, err)
		}
	}
	if _, err := NewOwnServer("ftp://localhost/v1", ""); err == nil {
		t.Error("an ftp address taken")
	}
}

// llama is a LlamaServer of the captioner's entry over the fake
// llama-server, and the file its arguments are written to.
func llama(t *testing.T, mode string) (*LlamaServer, string) {
	t.Helper()
	f := modeltest.LlamaExe(t, mode)
	s := NewLlamaServer(LlamaConfig{Exe: f.Exe, Entry: serverTestEntry(t, "test-captioner-v1"), Dir: `C:\models\cap`, Logs: io.Discard, Ready: 20 * time.Second, Prepare: f.Prepare, Listener: platform.New().ListenerOn})
	s.poll = 20 * time.Millisecond
	t.Cleanup(func() { _ = s.Stop(context.Background()) })
	return s, f.Args
}

func TestTheLlamaServerConforms(t *testing.T) {
	t.Parallel()
	modeltest.RunModelServer(t, func(t *testing.T) c.ModelServer {
		s, _ := llama(t, modeltest.LlamaServe)
		return s
	})
}

func TestTheLlamaServerGetsTheEntrysFilesOnALoopbackPort(t *testing.T) {
	t.Parallel()
	s, argsFile := llama(t, modeltest.LlamaServe)
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Join(strings.Split(string(b), "\n"), " ")
	for _, want := range []string{
		"--model " + filepath.Join(`C:\models\cap`, "model.gguf"), "--mmproj " + filepath.Join(`C:\models\cap`, "mmproj.gguf"),
		"--host 127.0.0.1", "--ctx-size 4096", "--n-gpu-layers 99", "--seed 42",
	} {
		if !strings.Contains(args, want) {
			t.Errorf("no %q in %q", want, args)
		}
	}
	if strings.Contains(args, "--embeddings") || !strings.HasPrefix(s.BaseURL(), "http://127.0.0.1:") {
		t.Errorf("args %q at %s", args, s.BaseURL())
	}
}

// Every server the app runs is locked down and given a new API key in its
// environment, never on its command line; a captioner does not think
// first; the GPU pack's folder comes first on its PATH (the spike of
// phase 5, sections 2 and 5).
func TestTheLlamaServerIsLockedDownWithANewKey(t *testing.T) {
	t.Parallel()
	fake := modeltest.LlamaExe(t, modeltest.LlamaServe)
	argsFile, lib := fake.Args, t.TempDir()
	s := NewLlamaServer(LlamaConfig{Exe: fake.Exe, Entry: serverTestEntry(t, "test-captioner-v1"), Dir: `C:\models\cap`, Logs: io.Discard, Libs: []string{lib}, Prepare: fake.Prepare})
	s.poll = 20 * time.Millisecond
	t.Cleanup(func() { _ = s.Stop(context.Background()) })
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(argsFile)
	args := strings.Join(strings.Split(string(b), "\n"), " ")
	for _, want := range []string{
		"--parallel 1", "--cache-ram 0", "--no-webui", "--cors-origins localhost", "--no-cors-credentials", "--reasoning off",
	} {
		if !strings.Contains(args, want) {
			t.Errorf("no %q in %q", want, args)
		}
	}
	key := s.APIKey()
	env, _ := os.ReadFile(argsFile + modeltest.EnvSuffix)
	if len(key) < 32 || strings.Contains(args, key) || !strings.Contains(string(env), "KEY=true") ||
		!strings.Contains(string(env), "PATH="+lib+string(os.PathListSeparator)) {
		t.Errorf("key %q, args %q, env %q", key, args, env)
	}
	if err := getOK(testkit.CtxWithin(t, 30*time.Second), http.DefaultClient, s.BaseURL()+"/models", ""); err == nil {
		t.Error("answered without the key")
	}
	if err := getOK(testkit.CtxWithin(t, 30*time.Second), http.DefaultClient, s.BaseURL()+"/models", key); err != nil {
		t.Errorf("with the key: %v", err)
	}
	f := s.Facts()
	if !f.Ready || f.PID == 0 || f.Since.IsZero() {
		t.Errorf("facts once ready: %+v", f)
	}
	testkit.Must(t, s.Stop(testkit.CtxWithin(t, 30*time.Second)))
	testkit.Must(t, s.Start(testkit.CtxWithin(t, 30*time.Second)))
	if again := s.APIKey(); again == key || again == "" {
		t.Error("the same key after a new start")
	}
	emb := serverTestEntry(t, "test-text-embedder-v1")
	if slices.Contains(emb.LlamaArgs("", "127.0.0.1", 1), "--reasoning") {
		t.Error("an embedder told not to think")
	}
}

func TestTheLlamaServerIsStartedOnceAgainAfterACrash(t *testing.T) {
	t.Parallel()
	s, _ := llama(t, modeltest.LlamaServe)
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); err != nil {
		t.Fatal(err)
	}
	crash(t, s)
	// Counted, not told by its ID: a process's ID is soon another's.
	testkit.Eventually(t, "a new llama-server", func() bool { return s.Ended() == 1 && s.PID() != 0 })
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); err != nil {
		t.Fatalf("after one crash: %v", err)
	}
	crash(t, s)
	testkit.Eventually(t, "the crash told", func() bool { return errors.Is(s.Health(testkit.CtxWithin(t, 30*time.Second)), ErrServerCrashed) })
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); !errors.Is(err, ErrServerCrashed) {
		t.Errorf("started after two crashes: %v", err)
	}
	if err := s.Stop(testkit.CtxWithin(t, 30*time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); err != nil {
		t.Errorf("stopped and started: %v", err)
	}
}

func TestALlamaServerThatDiesAtOnceIsLeftDown(t *testing.T) {
	t.Parallel()
	s, _ := llama(t, modeltest.LlamaDies)
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); !errors.Is(err, ErrServerCrashed) {
		t.Errorf("a server that dies: %v", err)
	}
}

// onPorts gives the server's launches these ports in their order, then free ones.
func onPorts(s *LlamaServer, ports ...int) {
	s.freePort = func() (int, error) {
		if len(ports) == 0 {
			return loopback.FreePort()
		}
		p := ports[0]
		ports = ports[1:]
		return p, nil
	}
}

// takenPort is a port another program took after it was found free: it
// answers every request with 200, /health too.
func takenPort(t *testing.T) int {
	t.Helper()
	hs := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(hs.Close)
	return hs.Listener.Addr().(*net.TCPAddr).Port
}

// Another program that answers on the port is never taken for the
// server: the test above once failed so, the port gone to another test's.
func TestAnotherProgramsAnswerIsNotTheLlamaServers(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	s, _ := llama(t, modeltest.LlamaDies)
	onPorts(s, takenPort(t), takenPort(t))
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); !errors.Is(err, ErrServerCrashed) {
		t.Errorf("another program taken for the server: %v", err)
	}
}

// A server that could not take its port is started again on another, and
// that one is the one said to be ready.
func TestALlamaServerWhosePortWasTakenGetsAnother(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	s, _ := llama(t, modeltest.LlamaServe)
	taken := takenPort(t)
	onPorts(s, taken)
	testkit.Must(t, s.Start(testkit.CtxWithin(t, 30*time.Second)))
	f := s.Facts()
	if strings.HasSuffix(f.Base, ":"+strconv.Itoa(taken)) || !f.Ready || f.Ended != 1 {
		t.Errorf("facts %+v with port %d taken", f, taken)
	}
}

func TestAStoppedLlamaServerIsNotHealthy(t *testing.T) {
	t.Parallel()
	s, _ := llama(t, modeltest.LlamaServe)
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := s.Stop(testkit.CtxWithin(t, 30*time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := s.Health(testkit.CtxWithin(t, 30*time.Second)); !errors.Is(err, ErrServerStopped) || s.BaseURL() != "" || s.PID() != 0 {
		t.Errorf("stopped: %v at %q", err, s.BaseURL())
	}
}

func TestTheCaptionerStartsTheLlamaServer(t *testing.T) {
	t.Parallel()
	s, _ := llama(t, modeltest.LlamaServe)
	k := NewServerCaptioner(serverTestEntry(t, "test-captioner-v1").ServerRunner(""), s, modeltest.FileImager{})
	res, err := k.Describe(testkit.CtxWithin(t, 30*time.Second), modeltest.Inputs(t, k.Info(), false))
	if err != nil {
		t.Fatal(err)
	}
	if res[0].Caption.Text == "" || s.PID() == 0 {
		t.Errorf("no description: %+v", res[0])
	}
}

func crash(t *testing.T, s *LlamaServer) {
	t.Helper()
	base := strings.TrimSuffix(s.BaseURL(), "/v1")
	resp, err := http.Post(base+"/test/exit", "text/plain", nil)
	if err == nil {
		resp.Body.Close()
	}
}

// holder is a governor of one listener.
type holder struct {
	fn func(c.WorkClass, c.Allowance, string)
}

func (h *holder) OnChange(fn func(c.WorkClass, c.Allowance, string)) { h.fn = fn }

// stopCount is a model server that counts its stops.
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

// The stops run in a bubble (testing/synctest): Wait sees every one the
// holds started end.
func TestHeavyWorkHeldStopsTheServer(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		h, srv := &holder{}, &stopCount{}
		HoldServer(h, srv, nil)
		h.fn(c.WorkLight, c.AllowPaused, "")
		h.fn(c.WorkHeavy, c.AllowReduced, "")
		h.fn(c.WorkHeavy, c.AllowRun, "")
		synctest.Wait()
		if n := srv.count(); n != 0 {
			t.Fatalf("stopped %d times without a hold of heavy work", n)
		}
		h.fn(c.WorkHeavy, c.AllowPaused, "gpu_busy")
		synctest.Wait()
		if n := srv.count(); n != 1 {
			t.Errorf("stopped %d times after the hold, want once", n)
		}
	})
}

func TestAServerEntryIsValidatedWhole(t *testing.T) {
	t.Parallel()
	good := serverTestEntry(t, "test-captioner-v1")
	breaks := map[string]func(e *models.CatalogueEntry){
		"no projector":         func(e *models.CatalogueEntry) { e.Server.MMProj = "" },
		"a model not its file": func(e *models.CatalogueEntry) { e.Server.Model = "other.gguf" },
		"no prompt version":    func(e *models.CatalogueEntry) { e.Server.PromptVersion = 0 },
		"no image edge":        func(e *models.CatalogueEntry) { e.Server.ImageEdge = 0 },
		"no token limit":       func(e *models.CatalogueEntry) { e.Server.MaxTokens = 0 },
		"no context":           func(e *models.CatalogueEntry) { e.Server.Context = 0 },
		"a schema without text": func(e *models.CatalogueEntry) {
			e.Server.Schema = []byte(`{"type":"object","properties":{"subject":{}}}`)
		},
		"a role it cannot take":  func(e *models.CatalogueEntry) { e.Roles = []c.ModelRole{c.RoleTaggerImage} },
		"no server part":         func(e *models.CatalogueEntry) { e.Server = nil },
		"a server in the worker": func(e *models.CatalogueEntry) { e.RunsIn = "worker" },
	}
	if err := good.Valid(); err != nil {
		t.Fatal(err)
	}
	for name, breakIt := range breaks {
		e := good
		spec := *good.Server
		e.Server = &spec
		breakIt(&e)
		if e.Valid() == nil {
			t.Errorf("%s: valid", name)
		}
	}
	if !good.Supported() {
		t.Error("a server's model whole is not offered")
	}
}

func TestTheServerResolverConforms(t *testing.T) {
	t.Parallel()
	modeltest.RunResolver(t, func() c.LeftoverResolver {
		_, own := fakeServer(t)
		return NewServerResolver(serverTestEntry(t, "test-captioner-v1").ServerRunner(""), own)
	})
}

func TestTheServerMatcherConforms(t *testing.T) {
	t.Parallel()
	modeltest.RunMatcher(t, func() c.Matcher {
		_, own := fakeServer(t)
		return NewServerMatcher(serverTestEntry(t, "test-captioner-v1").ServerRunner(""), own, modeltest.FileImager{})
	})
}

func TestTheFakeResolverAndMatcherConform(t *testing.T) {
	t.Parallel()
	info := serverTestEntry(t, "test-captioner-v1").Info("", nil)
	modeltest.RunResolver(t, func() c.LeftoverResolver {
		r := modeltest.NewFakeResolver(info)
		r.Fail[modeltest.Refuse] = &c.WorkerError{Code: c.ErrRefused, Message: "refused"}
		return resolverInfo{r}
	})
	modeltest.RunMatcher(t, func() c.Matcher { return matcherInfo{modeltest.NewFakeMatcher(info)} })
}

// resolverInfo and matcherInfo give a fake the producer of its task.
type resolverInfo struct{ *modeltest.FakeResolver }

func (r resolverInfo) Info() c.ModelInfo {
	info := r.FakeResolver.Info()
	info.Producer = c.ProducerResolver
	return info
}

type matcherInfo struct{ *modeltest.FakeMatcher }

func (m matcherInfo) Info() c.ModelInfo {
	info := m.FakeMatcher.Info()
	info.Producer = c.ProducerMatcher
	return info
}

// The resolver's request offers each leftover's candidates and none, and
// nothing else (ADR 0012 step 3); the matcher's a yes or no per tag.
func TestTheTasksAskWithAConstrainedSchema(t *testing.T) {
	t.Parallel()
	fake, own := fakeServer(t)
	entry := serverTestEntry(t, "test-captioner-v1").ServerRunner("")
	res, err := NewServerResolver(entry, own).Resolve(testkit.CtxWithin(t, 30*time.Second), modeltest.ResolveInputs(false))
	if err != nil || res[0].Answers[0].Tag != 7 || res[1].Answers[0].Tag != 0 {
		t.Fatalf("resolved: %+v, %v", res, err)
	}
	if n := len(fake.Chats()); n != 2 {
		t.Errorf("%d chats; the file without candidates is not asked", n)
	}
	enum := schemaOf(t, fake.Chats()[0])["1"]["enum"]
	if want := []any{"rim light", "backlighting", "none"}; !reflect.DeepEqual(enum, want) {
		t.Errorf("the enum %v, want %v", enum, want)
	}
	if !strings.Contains(promptOf(fake.Chats()[1]), "A fox lit from behind.") {
		t.Error("the description is not given as context")
	}
	m := NewServerMatcher(entry, own, modeltest.FileImager{})
	in := []c.MatchInput{{Input: modeltest.Inputs(t, m.Info(), false)[0], Tags: modeltest.CheckTags}}
	got, err := m.Match(testkit.CtxWithin(t, 30*time.Second), in)
	if err != nil || got[0].Err != nil || len(got[0].Applies) != 2 {
		t.Fatalf("matched: %+v, %v", got, err)
	}
	if typ := schemaOf(t, fake.Chats()[2])["2"]["type"]; typ != "boolean" {
		t.Errorf("the matcher's schema: %v", typ)
	}
}

// schemaOf is the properties of a chat's schema.
func schemaOf(t *testing.T, chat map[string]any) map[string]map[string]any {
	t.Helper()
	b, _ := json.Marshal(chat["response_format"])
	var rf struct {
		JSONSchema struct {
			Schema struct {
				Properties map[string]map[string]any `json:"properties"`
			} `json:"schema"`
		} `json:"json_schema"`
	}
	if err := json.Unmarshal(b, &rf); err != nil {
		t.Fatal(err)
	}
	return rf.JSONSchema.Schema.Properties
}

// promptOf is the text of a chat.
func promptOf(chat map[string]any) string {
	b, _ := json.Marshal(chat["messages"])
	return string(b)
}

// An answer outside the candidates, or cut, fails its file alone.
func TestATasksAnswerThatDoesNotReadFailsItsFile(t *testing.T) {
	t.Parallel()
	for content, code := range map[string]string{`{"1":"portrait"}`: c.ErrUnreadable, `{"1":`: c.ErrUnreadable, "cut": c.ErrCut} {
		hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			finish := "stop"
			if content == "cut" {
				finish = "length"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]string{"content": content}, "finish_reason": finish}}})
		}))
		own, err := NewOwnServer(hs.URL+"/v1", "")
		if err != nil {
			t.Fatal(err)
		}
		own.client = loopbackClient(time.Hour) // as fakeServer's: the answer is tested, not the health's limit
		r := NewServerResolver(serverTestEntry(t, "test-captioner-v1").ServerRunner(""), own)
		res, err := r.Resolve(testkit.CtxWithin(t, 30*time.Second), modeltest.ResolveInputs(false)[:1])
		var w *c.WorkerError
		if err != nil || !errors.As(res[0].Err, &w) || w.Code != code {
			t.Errorf("%s: %+v, %v; want %s", content, res, err, code)
		}
		hs.Close()
	}
}

// A server not healthy in its time to get ready is ended, not left to
// hold the card, and the next Start launches a new one (review MW-4).
func TestALlamaServerNeverReadyIsEnded(t *testing.T) {
	t.Parallel()
	s, _ := llama(t, modeltest.LlamaLoads)
	s.cfg.Ready = 300 * time.Millisecond
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); !errors.Is(err, ErrServerStopped) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("a server never ready: %v", err)
	}
	if s.PID() != 0 || s.BaseURL() != "" || s.Failed() != nil {
		t.Errorf("left running: pid %d at %q, %v", s.PID(), s.BaseURL(), s.Failed())
	}
	if s.Ended() != 0 {
		t.Errorf("counted as gone by itself: %d", s.Ended())
	}
}

// The server is bound to the app once it starts, so it dies with it.
func TestTheLlamaServerIsBoundToTheApp(t *testing.T) {
	t.Parallel()
	s, _ := llama(t, modeltest.LlamaServe)
	var bound []int
	s.cfg.Bind = func(pid int) error { bound = append(bound, pid); return nil }
	if err := s.Start(testkit.CtxWithin(t, 30*time.Second)); err != nil {
		t.Fatal(err)
	}
	if len(bound) != 1 || bound[0] != s.PID() {
		t.Errorf("bound %v, the server is %d", bound, s.PID())
	}
}

// An entry's roles are checked: a model with none, or with one the app
// does not know, and a runtime with other roles are refused, so Download
// never reads a role that is not there (review MW-1).
func TestAnEntrysRolesAreValidated(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	cat, err := models.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	var model, runtime models.CatalogueEntry
	for _, e := range cat.Entries {
		switch {
		case e.Kind == models.KindRuntime:
			runtime = e
		case model.ID == "":
			model = e
		}
	}
	if model.Valid() != nil || runtime.Valid() != nil {
		t.Fatalf("the built-in entries: %v, %v", model.Valid(), runtime.Valid())
	}
	for name, roles := range map[string][]c.ModelRole{"none": nil, "unknown": {"painter:image"}, "runtime": {c.RoleRuntime}} {
		e := model
		e.Roles = roles
		if e.Valid() == nil {
			t.Errorf("a model with roles %s: valid", name)
		}
	}
	runtime.Roles = []c.ModelRole{c.RoleTaggerImage}
	if runtime.Valid() == nil {
		t.Error("a runtime with a tagger's role: valid")
	}
}

// llama-server counts tokens at its root, whatever path the API's address
// has (review MW-16).
func TestTokensAreCountedAtTheServersRoot(t *testing.T) {
	t.Parallel()
	for base, want := range map[string]string{
		"http://127.0.0.1:8080/v1": "http://127.0.0.1:8080", "http://localhost:9000/api/openai": "http://localhost:9000", "": "",
	} {
		if got := serverRoot(base); got != want {
			t.Errorf("%q: %q, want %q", base, got, want)
		}
	}
}
