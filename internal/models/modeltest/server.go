package modeltest

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// FakeServer answers as llama-server does, enough for the server runners
// (ADR 0059 §2): GET /health and /v1/models; POST /v1/chat/completions
// with an image, described as Caption describes its bytes, as the schema's
// JSON object when the request asks for one; a chat whose schema asks for
// other answers than a description (the resolver's, the matcher's) gets
// each property's first allowed value, true for a yes or no, with or
// without an image; POST /v1/embeddings, a vector of Dim numbers from
// Vector, not normalised; POST /tokenize, a token a word. An image that is
// not base64 is a 400, as is a text holding Refuse, and a chat for a
// description without an image.
type FakeServer struct {
	Dim int

	mu    sync.Mutex
	chats []map[string]any
}

// Refuse in a text or a prompt makes the fake answer 400.
const Refuse = "refuse-this"

// NewFakeServer is a fake server whose embeddings have dim numbers.
func NewFakeServer(dim int) *FakeServer { return &FakeServer{Dim: dim} }

// Chats are the chat requests answered so far, as JSON objects.
func (f *FakeServer) Chats() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.chats)
}

func (f *FakeServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method + " " + r.URL.Path {
	case "GET /health":
		writeJSON(w, map[string]string{"status": "ok"})
	case "GET /v1/models":
		writeJSON(w, map[string]any{"object": "list", "data": []map[string]string{{"id": "fake"}}})
	case "POST /v1/chat/completions":
		f.chat(w, r)
	case "POST /v1/embeddings":
		f.embed(w, r)
	case "POST /tokenize":
		var req struct{ Content string }
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			http.Error(w, "not JSON", http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"tokens": strings.Fields(req.Content)})
	default:
		http.NotFound(w, r)
	}
}

// chatRequest is the part of a chat request the fake reads.
type chatRequest struct {
	Messages []struct {
		Content []struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			ImageURL struct {
				URL string `json:"url"`
			} `json:"image_url"`
		} `json:"content"`
	} `json:"messages"`
	ResponseFormat *struct {
		Type       string `json:"type"`
		JSONSchema struct {
			Schema struct {
				Properties map[string]schemaProp `json:"properties"`
			} `json:"schema"`
		} `json:"json_schema"`
	} `json:"response_format"`
}

// schemaProp is the part of a schema's property the fake reads.
type schemaProp struct {
	Type string   `json:"type"`
	Enum []string `json:"enum"`
}

// task says the chat asks for answers other than a description.
func (req chatRequest) task() bool {
	if req.ResponseFormat == nil {
		return false
	}
	props := req.ResponseFormat.JSONSchema.Schema.Properties
	_, described := props["description"]
	return len(props) > 0 && !described
}

func (f *FakeServer) chat(w http.ResponseWriter, r *http.Request) {
	var raw map[string]any
	var req chatRequest
	body, err := io.ReadAll(r.Body)
	if err == nil {
		err = errors.Join(json.Unmarshal(body, &raw), json.Unmarshal(body, &req))
	}
	if err != nil || len(req.Messages) == 0 {
		http.Error(w, "not a chat", http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	f.chats = append(f.chats, raw)
	f.mu.Unlock()
	pic, prompt, err := imageOf(req)
	if err != nil || strings.Contains(prompt, Refuse) || (pic == nil && !req.task()) {
		http.Error(w, "no image", http.StatusBadRequest)
		return
	}
	content := chatAnswer(req, pic)
	writeJSON(w, map[string]any{"choices": []map[string]any{{
		"message": map[string]string{"role": "assistant", "content": content}, "finish_reason": "stop",
	}}})
}

// chatAnswer is the fake's answer to a chat: a task's first allowed
// values, else the description of the image, as the schema's object when
// it asks for one.
func chatAnswer(req chatRequest, pic []byte) string {
	if req.task() {
		obj := map[string]any{}
		for name, p := range req.ResponseFormat.JSONSchema.Schema.Properties {
			switch {
			case len(p.Enum) > 0:
				obj[name] = p.Enum[0]
			case p.Type == "boolean":
				obj[name] = true
			}
		}
		b, _ := json.Marshal(obj)
		return string(b)
	}
	cp := Caption(string(pic))
	if req.ResponseFormat == nil {
		return cp.Text
	}
	obj := map[string]any{"description": cp.Text}
	for k, v := range cp.Fields {
		obj[k] = v
	}
	b, _ := json.Marshal(obj)
	return string(b)
}

// imageOf is the image and the prompt of a chat request; no image, and
// no error, for a chat of text alone.
func imageOf(req chatRequest) ([]byte, string, error) {
	var prompt strings.Builder
	for _, part := range req.Messages[0].Content {
		switch part.Type {
		case "text":
			prompt.WriteString(part.Text)
		case "image_url":
			data, ok := strings.CutPrefix(part.ImageURL.URL, "data:image/jpeg;base64,")
			if !ok {
				return nil, "", errors.New("not a JPEG data address")
			}
			pic, err := base64.StdEncoding.DecodeString(data)
			return pic, prompt.String(), err
		}
	}
	return nil, prompt.String(), nil
}

func (f *FakeServer) embed(w http.ResponseWriter, r *http.Request) {
	var req struct{ Input string }
	if json.NewDecoder(r.Body).Decode(&req) != nil || strings.Contains(req.Input, Refuse) {
		http.Error(w, "not an input", http.StatusBadRequest)
		return
	}
	vec := Vector(req.Input, f.Dim)
	out := make([]float64, len(vec))
	for i, x := range vec {
		out[i] = 3 * float64(x)
	}
	writeJSON(w, map[string]any{"data": []map[string]any{{"index": 0, "embedding": out}}})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// FileImager stands in for the worker's thumbnail in a captioner's tests:
// the file's bytes as they are, ErrNotFound for a file that is not there.
type FileImager struct{}

func (FileImager) Thumbnail(_ context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error) {
	b, err := os.ReadFile(p.Path)
	if err != nil {
		return c.ThumbnailResult{}, &c.WorkerError{Code: c.ErrNotFound, Message: p.Path}
	}
	return c.ThumbnailResult{Data: b}, nil
}

// The variables that make a test binary the fake llama-server.
const (
	LlamaEnv     = "REFLIB_TEST_FAKE_LLAMA"      // the mode; set, the binary is the fake
	LlamaArgsEnv = "REFLIB_TEST_FAKE_LLAMA_ARGS" // a file its arguments are written to, one a line
)

// The fake llama-server's modes.
const (
	LlamaServe = "serve" // answers as FakeServer, after a short while loading
	LlamaDies  = "dies"  // exits with code 3 at once
	LlamaLoads = "loads" // says it loads the model for good: never healthy
)

// LlamaLoading is how long the fake says 503 to /health after it starts,
// as llama-server does while it loads the model.
const LlamaLoading = 200 * time.Millisecond

// LlamaMain runs the fake llama-server and reports true when LlamaEnv is
// set; a TestMain calls it first and returns when it does. It listens
// where --host and --port say; POST /test/exit ends it with code 3, as a
// crash. Like llama-server, it takes its API key from LLAMA_API_KEY and
// then answers 401 to any request but /health without it.
func LlamaMain() bool {
	mode := os.Getenv(LlamaEnv)
	if mode == "" {
		return false
	}
	key := os.Getenv("LLAMA_API_KEY")
	if p := os.Getenv(LlamaArgsEnv); p != "" {
		_ = os.WriteFile(p, []byte(strings.Join(os.Args[1:], "\n")), 0o600)
		env := "PATH=" + os.Getenv("PATH") + "\nKEY=" + strconv.FormatBool(key != "")
		_ = os.WriteFile(p+EnvSuffix, []byte(env), 0o600)
	}
	if mode == LlamaDies {
		os.Exit(3)
	}
	addr := net.JoinHostPort(argOf("--host"), argOf("--port"))
	start := time.Now()
	fake := NewFakeServer(16)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /test/exit", func(http.ResponseWriter, *http.Request) { os.Exit(3) })
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if key != "" && r.URL.Path != "/health" && r.Header.Get("Authorization") != "Bearer "+key {
			http.Error(w, `{"error":"Invalid API Key"}`, http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/health" && (mode == LlamaLoads || time.Since(start) < LlamaLoading) {
			http.Error(w, `{"error":"Loading model"}`, http.StatusServiceUnavailable)
			return
		}
		fake.ServeHTTP(w, r)
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	_ = srv.ListenAndServe()
	os.Exit(2)
	return true
}

// argOf is the value after name in the arguments.
func argOf(name string) string {
	i := slices.Index(os.Args, name)
	if i < 0 || i+1 >= len(os.Args) {
		return ""
	}
	return os.Args[i+1]
}

// EnvSuffix names the file beside the arguments' where the fake writes
// its PATH and whether it was given an API key, a line each.
const EnvSuffix = ".env"

// FakeLlama is the test binary set to start as the fake llama-server.
// Prepare gives a command the fake's variables, so nothing is set in the
// test's own environment and tests that start fakes may run in parallel.
type FakeLlama struct {
	Exe  string // the test binary
	Args string // the file its arguments are written to, one a line (and its environment, EnvSuffix)
	env  []string
}

// LlamaExe is the test binary as a fake llama-server in mode, writing its
// arguments to a file of the test's.
func LlamaExe(t *testing.T, mode string) FakeLlama {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	args := filepath.Join(t.TempDir(), "args.txt")
	return FakeLlama{Exe: self, Args: args, env: []string{LlamaEnv + "=" + mode, LlamaArgsEnv + "=" + args}}
}

// Prepare gives cmd the fake's variables, over what it has.
func (f FakeLlama) Prepare(cmd *exec.Cmd) {
	cmd.Env = append(cmd.Environ(), f.env...)
}

// After is a preparation that runs prev, when not nil, then the fake's:
// for a caller whose commands are prepared already.
func (f FakeLlama) After(prev func(*exec.Cmd)) func(*exec.Cmd) {
	return func(cmd *exec.Cmd) {
		if prev != nil {
			prev(cmd)
		}
		f.Prepare(cmd)
	}
}
