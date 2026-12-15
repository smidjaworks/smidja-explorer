package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/models/serve"

	c "reflib/internal/contracts"
)

// The model servers (ADR 0059 §2, board 84) over the fake llama-server, a
// copy of the test binary, and the fake server in this process. No model
// and no real llama-server.

// serverCatalogue is one description model that llama-server runs;
// nothing is downloaded from it.
const serverCatalogue = `{"format": 2, "version": 1, "entries": [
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

func serverModel(t *testing.T) models.ServerModel {
	t.Helper()
	cat, err := models.Parse([]byte(serverCatalogue))
	must(t, err)
	e, ok := cat.Entry(captionerID)
	if !ok {
		t.Fatal("the test entry is not valid")
	}
	return models.ServerModel{Entry: e, Dir: t.TempDir()}
}

// appServerOf is the app's server of the model, started by its runner.
func appServerOf(t *testing.T, s *ModelServers, m models.ServerModel) *appServer {
	t.Helper()
	served, err := s.Run(m)
	must(t, err)
	a, ok := served.Server.(*appServer)
	if !ok || served.Captioner == nil {
		t.Fatalf("the runner made %+v", served)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	return a
}

func TestTheOwnersAddressIsOnThisComputerAndKept(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	s := NewModelServers(lib)
	changed := 0
	s.Changed = func() { changed++ }
	if err := s.SetAddress(tctx, "http://192.168.1.5:8080/v1"); !errors.Is(err, serve.ErrRemoteServer) {
		t.Fatalf("a remote address: %v", err)
	}
	must(t, s.SetAddress(tctx, "http://localhost:8080/v1"))
	again := NewModelServers(lib)
	must(t, again.Load(tctx))
	if again.Address() != "http://localhost:8080/v1" || changed != 1 {
		t.Errorf("kept %q, changed %d", again.Address(), changed)
	}
	served, err := again.Run(serverModel(t))
	must(t, err)
	if _, ok := served.Server.(*serve.OwnServer); !ok {
		t.Errorf("the owner's address runs on %T", served.Server)
	}
	must(t, again.SetAddress(tctx, ""))
	if again.Address() != "" {
		t.Error("the app's own is not back")
	}
}

// A change of address stops the app's servers but not the work on them:
// a server the card is short for still has the worker free it afterwards.
func TestAChangedAddressLeavesTheServersWorkRunning(t *testing.T) {
	t.Parallel()
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s := NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.Prepare
	s.CanLoad = func(int) (bool, string) { return false, reasonModelMemory }
	freed := make(chan struct{}, 4)
	s.FreeCard = func() { freed <- struct{}{} }
	t.Cleanup(func() { s.StopAll(context.Background()) })
	must(t, s.SetAddress(tctx, "http://localhost:8080/v1"))
	must(t, s.SetAddress(tctx, ""))
	a := appServerOf(t, s, serverModel(t))
	if err := a.Start(tctx); !errors.Is(err, errServerMemory) {
		t.Fatalf("too little memory: %v", err)
	}
	waitFreed(t, freed)
}

func TestTheAppsServerNeedsItsProgramAndTheMemory(t *testing.T) {
	t.Parallel()
	s := NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return filepath.Join(t.TempDir(), "llama-server.exe"), nil }
	a := appServerOf(t, s, serverModel(t))
	if err := a.Start(tctx); !errors.Is(err, errNoProgram) {
		t.Errorf("without the program: %v", err)
	}
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s = NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.Prepare
	asked := 0
	s.CanLoad = func(need int) (bool, string) { asked = need; return false, reasonGPU }
	a = appServerOf(t, s, serverModel(t))
	if err := a.Start(tctx); !errors.Is(err, errServerMemory) || asked != 4000 {
		t.Errorf("too little memory: %v, asked for %d MB", err, asked)
	}
}

// The app's server starts on loopback, and stops when the work is done
// and it was not used for serverIdle, when a hold comes, and when its
// model leaves its role (board 84).
func TestTheAppsServerStopsWhenTheWorkIsDone(t *testing.T) {
	t.Parallel()
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s := NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.Prepare
	now := time.Now()
	s.clock = func() time.Time { return now }
	a := appServerOf(t, s, serverModel(t))
	ctx, cancel := context.WithTimeout(tctx, 30*time.Second)
	defer cancel()
	must(t, a.Start(ctx))
	if a.BaseURL() == "" {
		t.Fatal("not started")
	}
	s.StopIdle()
	if a.BaseURL() == "" {
		t.Fatal("stopped while just used")
	}
	now = now.Add(serverIdle)
	s.StopIdle()
	if a.BaseURL() != "" {
		t.Error("not stopped when the work was done")
	}
	must(t, a.Start(ctx))
	must(t, s.Stop(ctx)) // the governor's hold, through HoldServer
	if a.BaseURL() != "" {
		t.Error("not stopped by the hold")
	}
}

// A server whose model left its role is stopped on a goroutine of its
// own, and the app's end waits for it (review GA-2).
func TestTheAppsEndWaitsForAServerBeingStopped(t *testing.T) {
	t.Parallel()
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s := NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.Prepare
	a := appServerOf(t, s, serverModel(t))
	ctx, cancel := context.WithTimeout(tctx, 30*time.Second)
	defer cancel()
	must(t, a.Start(ctx))
	pid := a.server().PID()
	s.Keep(models.NewRegistry(nil, nil, nil, models.Runners{}))
	s.StopAll(ctx)
	if a.BaseURL() != "" || a.server().PID() != 0 || pid == 0 {
		t.Errorf("still running after the app's end: %q, pid %d of %d", a.BaseURL(), a.server().PID(), pid)
	}
	if len(s.appServers()) != 0 {
		t.Error("the server is still kept")
	}
}

func TestTheServerServiceRefusesARemoteAddressWithACode(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	core.Servers = NewModelServers(core.Lib)
	svc := NewServerService(core)
	_, err := svc.SetServer("http://10.0.0.2:8080/v1")
	if reason(err) != api.ReasonNotLoopback || apptest.Value(err, "address") == "" {
		t.Errorf("remote: %v", err)
	}
	if _, err := svc.SetServer("not an address"); reason(err) != api.ReasonServerAddress {
		t.Errorf("not an address: %v", err)
	}
}

func TestCheckServerListsTheOwnersModels(t *testing.T) {
	t.Parallel()
	hs := httptest.NewServer(modeltest.NewFakeServer(16))
	t.Cleanup(hs.Close)
	core := newBareCore(t)
	core.Servers = NewModelServers(core.Lib)
	svc := patientServerService(core)
	st, err := svc.SetServer(hs.URL + "/v1")
	must(t, err)
	if st.Kind != api.ServerOwn {
		t.Errorf("kind %q", st.Kind)
	}
	st, err = svc.CheckServer(tctx)
	must(t, err)
	if !slices.Equal(st.Listed, []string{"fake"}) || st.Reason != "" {
		t.Errorf("listed %v, %q", st.Listed, st.Reason)
	}
	hs.Close()
	if st, _ = svc.CheckServer(tctx); st.Reason != api.ReasonNoAnswer {
		t.Errorf("a server that is gone: %q", st.Reason)
	}
}

var _ c.ModelServer = (*fakeModelServer)(nil)

// patientServerService is the service with a check that waits as long as
// the test may run: a loopback answer on a busy machine can take longer
// than the owner's five seconds (a run of the whole suite under load once
// timed out both checks of TestTheOwnersKeyIsKeptAndSent).
func patientServerService(core *Core) *ServerService {
	svc := NewServerService(core)
	svc.limit = time.Hour // t.Context() ends it first
	return svc
}

// A check of a server that does not answer in time says no answer, and
// ends at the limit, not at the server's answer.
func TestACheckThatRunsOutOfTimeSaysNoAnswer(t *testing.T) {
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
	core := newBareCore(t)
	core.Servers = NewModelServers(core.Lib)
	svc := NewServerService(core)
	svc.limit = 50 * time.Millisecond
	_, err := svc.SetServer(hs.URL + "/v1")
	must(t, err)
	st, _ := svc.CheckServer(t.Context())
	if st.Reason != api.ReasonNoAnswer || len(st.Listed) != 0 {
		t.Errorf("a server too slow: %q %v", st.Reason, st.Listed)
	}
}

// The owner's server's API key is kept in the settings, carried by its
// requests, and never sent back: the block says only that one is set.
// The check waits as long as the test may run, so a busy machine cannot
// turn either answer into a time-out; the server counts the requests it
// refused, so "no answer" without the key is its refusal, not a time-out.
func TestTheOwnersKeyIsKeptAndSent(t *testing.T) {
	t.Parallel()
	const key = "owner-key"
	var refused atomic.Int32
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			refused.Add(1)
			http.Error(w, "no key", http.StatusUnauthorized)
			return
		}
		modeltest.NewFakeServer(16).ServeHTTP(w, r)
	}))
	t.Cleanup(hs.Close)
	core := newBareCore(t)
	core.Servers = NewModelServers(core.Lib)
	svc := patientServerService(core)
	_, err := svc.SetServer(hs.URL + "/v1")
	must(t, err)
	if st, _ := svc.CheckServer(t.Context()); st.Reason != api.ReasonNoAnswer || st.KeySet || refused.Load() != 1 {
		t.Errorf("without the key: %q, key set %v, refused %d", st.Reason, st.KeySet, refused.Load())
	}
	st, err := svc.SetServerKey(" " + key + " ")
	must(t, err)
	if !st.KeySet {
		t.Error("the key is not said to be set")
	}
	if st, _ = svc.CheckServer(t.Context()); st.Reason != "" || len(st.Listed) != 1 {
		t.Errorf("with the key: %q %v", st.Reason, st.Listed)
	}
	again := NewModelServers(core.Lib)
	must(t, again.Load(tctx))
	if own, ok := again.Own(); !ok || own.APIKey() != key {
		t.Error("the key is not kept")
	}
}

// The app's server says its live state (board 84): starting and running
// with its process, port and since when; stopped and why; each change
// told (the server.changed event).
func TestTheAppsServerSaysItsState(t *testing.T) {
	t.Parallel()
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s := NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.Prepare
	var told atomic.Int32
	s.OnChange = func() { told.Add(1) }
	a := appServerOf(t, s, serverModel(t))
	if f := a.facts(); f.PID != 0 || f.Ready {
		t.Fatalf("before a start: %+v", f)
	}
	ctx, cancel := context.WithTimeout(tctx, 30*time.Second)
	defer cancel()
	must(t, a.Start(ctx))
	f := a.facts()
	if !f.Ready || f.PID == 0 || f.Since.IsZero() || !strings.HasPrefix(f.Base, "http://127.0.0.1:") {
		t.Fatalf("running: %+v", f)
	}
	must(t, s.StopNow(ctx))
	if f := a.facts(); f.PID != 0 || f.stopped != api.ServerStopByYou || f.stoppedAt.IsZero() {
		t.Errorf("stopped by the owner: %+v", f)
	}
	must(t, a.Start(ctx))
	must(t, s.Stop(ctx)) // the governor's hold
	if f := a.facts(); f.stopped != api.ServerStopHeld {
		t.Errorf("held: %q", f.stopped)
	}
	eventually(t, "each start, ready and stop told", func() bool { return told.Load() >= 6 })
}

// At an app's end that ran out of time, the servers are killed without a
// wait (the quit that hung while a batch ran).
func TestKillAllEndsTheAppsServersAtOnce(t *testing.T) {
	t.Parallel()
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s := NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.Prepare
	a := appServerOf(t, s, serverModel(t))
	ctx, cancel := context.WithTimeout(tctx, 30*time.Second)
	defer cancel()
	must(t, a.Start(ctx))
	if a.server().PID() == 0 {
		t.Fatal("not started")
	}
	began := time.Now()
	s.KillAll()
	if took := time.Since(began); took > 2*time.Second {
		t.Errorf("KillAll took %s", took)
	}
	if a.BaseURL() != "" || a.server().PID() != 0 {
		t.Errorf("still running after KillAll: %q, pid %d", a.BaseURL(), a.server().PID())
	}
}

// A server's process is the app's at once, for the governor: its use of
// the card never holds the work it does (gpu_busy).
func TestTheAppsServersProcessesAreKnownAtOnce(t *testing.T) {
	t.Parallel()
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s := NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.Prepare
	a := appServerOf(t, s, serverModel(t))
	if len(s.PIDs()) != 0 {
		t.Fatalf("processes before a start: %v", s.PIDs())
	}
	ctx, cancel := context.WithTimeout(tctx, 30*time.Second)
	defer cancel()
	must(t, a.Start(ctx))
	if pids := s.PIDs(); len(pids) != 1 || pids[0] != a.facts().PID {
		t.Errorf("processes %v, the server's %d", pids, a.facts().PID)
	}
}

// A server started only for an install check is the app's at once too,
// until the check stops it.
func TestACheckServersProcessIsKnownAtOnce(t *testing.T) {
	t.Parallel()
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s := NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.Prepare
	m := serverModel(t)
	srv, wait := s.ForCheck(m.Entry, m.Dir)
	if wait != "" {
		t.Fatalf("the check waits: %s", wait)
	}
	t.Cleanup(func() { _ = srv.Stop(context.Background()) })
	ctx, cancel := context.WithTimeout(tctx, 30*time.Second)
	defer cancel()
	must(t, srv.Start(ctx))
	k, ok := srv.(checkServer)
	if !ok {
		t.Fatalf("the check's server is %T", srv)
	}
	if pids := s.PIDs(); len(pids) != 1 || pids[0] != k.PID() || k.PID() == 0 {
		t.Errorf("processes %v, the check's server %d", pids, k.PID())
	}
	must(t, srv.Stop(ctx))
	if pids := s.PIDs(); len(pids) != 0 {
		t.Errorf("processes after the check: %v", pids)
	}
}

// A server the card has too little room for has the app's own worker free
// the card, whose idle models would otherwise hold it back for good; the
// check's server too.
func TestAServerShortOfTheCardHasTheWorkerFreeIt(t *testing.T) {
	t.Parallel()
	llama := modeltest.LlamaExe(t, modeltest.LlamaServe)
	s := NewModelServers(memlib.New())
	s.Program = func() (string, []string) { return llama.Exe, nil }
	s.Prepare = llama.Prepare
	s.CanLoad = func(int) (bool, string) { return false, reasonModelMemory }
	freed := make(chan struct{}, 4)
	s.FreeCard = func() { freed <- struct{}{} }
	t.Cleanup(func() { s.StopAll(context.Background()) })
	a := appServerOf(t, s, serverModel(t))
	if err := a.Start(tctx); !errors.Is(err, errServerMemory) {
		t.Fatalf("too little memory: %v", err)
	}
	waitFreed(t, freed)
	m := serverModel(t)
	if _, wait := s.ForCheck(m.Entry, m.Dir); wait != models.DetailWaiting+reasonModelMemory {
		t.Fatalf("the check waits with %q", wait)
	}
	waitFreed(t, freed)
}

func waitFreed(t *testing.T, freed <-chan struct{}) {
	t.Helper()
	select {
	case <-freed:
	case <-time.After(testkit.Patience):
		t.Fatal("the worker was not asked to free the card")
	}
}
