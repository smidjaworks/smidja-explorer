package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/platform/program"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// servedRig is the scheduler's rig with its description model on a server
// of the app's own: the fake llama-server in mode, or none for "".
func servedRig(t *testing.T, mode string) (*modelRig, *events) {
	t.Helper()
	r, sent := newModelRig(t, 1), &events{}
	r.core.Emit = sent.Add
	s := NewModelServers(r.lib)
	exe := filepath.Join(t.TempDir(), program.File("llama-server"))
	if mode != "" {
		llama := modeltest.LlamaExe(t, mode)
		exe, s.Prepare = llama.Exe, llama.Prepare
	}
	s.Program = func() (string, []string) { return exe, nil }
	m := serverModel(t)
	r.roles = NewModelRoles(r.lib, func(c.InstalledModel) (models.Installed, error) {
		return models.Installed{Entry: models.Entry{Info: captionerInfo()}, Server: &m}, nil
	}, models.Runners{Server: s.Run})
	r.core.Models = r.roles
	r.core.UseServers(r.roles, s)
	t.Cleanup(func() { s.StopAll(context.Background()) })
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	return r, sent
}

// served is the description model on its server as the settings show it.
func (r *modelRig) served(t *testing.T) api.ServedModel {
	t.Helper()
	st, err := NewServerService(r.core).Server()
	must(t, err)
	if len(st.Models) != 1 || st.Models[0].Model != captionerID || st.Models[0].Role != string(c.RoleCaptionerImage) {
		t.Fatalf("the models on a server: %+v", st.Models)
	}
	return st.Models[0]
}

// startServed starts the model's server, as its next batch does.
func (r *modelRig) startServed(t *testing.T) error {
	t.Helper()
	for _, role := range r.roles.Registry().Roles() {
		if role.Server != nil {
			return role.Server.Start(testkit.CtxWithin(t, 30*time.Second))
		}
	}
	t.Fatal("no model on a server")
	return nil
}

// The block of the model's server follows it: stopped with what it needs,
// running with where and since when, and stopped again with why; each
// change is sent, its revision rising.
func TestTheModelsServerIsShownAsItRuns(t *testing.T) {
	t.Parallel()
	r, sent := servedRig(t, modeltest.LlamaServe)
	if m := r.served(t); m.State != api.ServerStopped || m.NeedMB != 4000 || m.MemoryMB != -1 || m.PID != 0 || m.Stopped != "" {
		t.Errorf("before it starts: %+v", m)
	}
	must(t, r.startServed(t))
	if m := r.served(t); m.State != api.ServerRunning || m.Address == "" || m.PID == 0 || m.SinceMs == 0 || m.MemoryMB != -1 {
		t.Errorf("running, its memory not known: %+v", m)
	}
	sentState := func(state string) {
		t.Helper()
		testkit.Eventually(t, "the block sent "+state, func() bool {
			st, ok := sent.Last(api.EvServerChanged).(api.ServerStatus)
			return ok && len(st.Models) == 1 && st.Models[0].State == state
		})
	}
	sentState(api.ServerRunning)
	st, err := NewServerService(r.core).StopServer()
	must(t, err)
	if m := st.Models[0]; m.State != api.ServerStopped || m.Stopped != api.ServerStopByYou || m.StoppedMs == 0 || m.PID != 0 || m.Address != "" {
		t.Errorf("stopped by the owner: %+v", m)
	}
	sentState(api.ServerStopped)
	var last api.Rev
	for _, e := range sent.All(api.EvServerChanged) {
		if st, ok := e.(api.ServerStatus); !ok || st.Rev.Rev <= last.Rev {
			t.Errorf("sent %+v after revision %d", e, last.Rev)
		} else {
			last = st.Rev
		}
	}
}

// A server that ended twice stays down and says so, until Start again: its
// two ends are forgotten, and the descriptions that waited for it go on.
func TestAServerThatEndedTwiceStartsAgainWhenAsked(t *testing.T) {
	t.Parallel()
	r, _ := servedRig(t, modeltest.LlamaDies)
	if r.startServed(t) == nil {
		t.Fatal("a server that dies was started")
	}
	if m := r.served(t); m.State != api.ServerFailed || m.Reason != api.ReasonEndedTwice || m.Restarts != 2 {
		t.Errorf("after its two ends: %+v", m)
	}
	r.describe.setWait(captionerID, api.ReasonEndedTwice)
	drainWake(r.describe)
	must(t, NewServerService(r.core).StartServerAgain())
	if m := r.served(t); m.State != api.ServerStopped || m.Reason != "" {
		t.Errorf("asked to start again: %+v", m)
	}
	if why := r.describe.waitOf(captionerID); why != "" {
		t.Errorf("the descriptions still wait: %s", why)
	}
	select {
	case <-r.describe.Wake:
	default:
		t.Error("the descriptions were not looked at again")
	}
}

// A model on the owner's own server shows its address while it answers,
// and nothing the app cannot know of a server it does not run.
func TestAModelOnTheOwnersServerShowsItsAddressAlone(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	r.core.Servers = NewModelServers(r.lib)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	want := api.ServedModel{Model: captionerID, Role: string(c.RoleCaptionerImage), State: api.ServerStopped, MemoryMB: -1}
	if got := r.served(t); got != want {
		t.Errorf("not answering: %+v", got)
	}
	must(t, r.server.Start(tctx))
	want.State, want.Address = api.ServerRunning, "127.0.0.1:1"
	if got := r.served(t); got != want {
		t.Errorf("answering: %+v", got)
	}
}

// Without the servers made there is none to start again.
func TestWithoutServersNoneIsStartedAgain(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	core.Emit = func(name string, _ any) { t.Errorf("%s sent", name) }
	core.sendServer()
	if NewServerService(core).StartServerAgain() == nil {
		t.Error("started again with no servers")
	}
}
