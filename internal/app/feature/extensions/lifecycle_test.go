package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// failingStore fails the writes and reads a test names.
type failingStore struct {
	*memlib.Library
	source, level, list bool
}

var errDisk = errors.New("the disk is full")

func (s *failingStore) SetExtensionSource(ctx context.Context, id, source string, taken bool) error {
	if s.source {
		return errDisk
	}
	return s.Library.SetExtensionSource(ctx, id, source, taken)
}

func (s *failingStore) SetExtensionLevel(ctx context.Context, id, level string) error {
	if s.level {
		return errDisk
	}
	return s.Library.SetExtensionLevel(ctx, id, level)
}

func (s *failingStore) Extensions(ctx context.Context) ([]c.Extension, error) {
	if s.list {
		return nil, errDisk
	}
	return s.Library.Extensions(ctx)
}

// The folder an extension's row names is there whatever failed at an
// update.
func TestAnUpdateNeverRemovesTheFolderInUse(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.installed(t, "0.1.0", keyA)
	_, err := r.x.ReviewFile(tctx, packageFile(t, "0.2.0", keyA))
	must(t, err)
	r.x.store = &failingStore{Library: r.lib, level: true}
	_ = r.x.Update(tctx, "versions", nil)
	if _, err := os.Stat(filepath.Join(r.view(t).Path, "extension.json")); err != nil {
		t.Errorf("the folder in use: %v", err)
	}
}

// A version unpacked in part is not offered by Go back.
func TestAPartOfAVersionIsNoVersionToGoBackTo(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.installed(t, "0.2.0", keyA)
	part := filepath.Join(filepath.Dir(r.view(t).Path), "0.1.0")
	must(t, os.MkdirAll(part, 0o755))
	must(t, os.WriteFile(filepath.Join(part, "a.txt"), []byte("a"), 0o644))
	if v := r.view(t); v.Previous != "" {
		t.Errorf("Go back offers %q", v.Previous)
	}
}

// An update a crash cut short before it was in use is not offered by Go
// back: the version it remembers is.
func TestGoBackOffersTheVersionThatWasInUse(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.installed(t, "0.2.0", keyA)
	_, err := r.x.ReviewFile(tctx, packageFile(t, "0.3.0", keyA))
	must(t, err)
	must(t, r.x.Update(tctx, "versions", nil))
	never := filepath.Join(filepath.Dir(r.view(t).Path), "0.1.0") // listed before 0.2.0
	must(t, os.MkdirAll(never, 0o755))
	raw, err := os.ReadFile(filepath.Join(r.view(t).Path, "extension.json"))
	must(t, err)
	must(t, os.WriteFile(filepath.Join(never, "extension.json"), raw, 0o644))
	if v := r.view(t); v.Previous != "0.2.0" {
		t.Errorf("Go back offers %q, want 0.2.0", v.Previous)
	}
}

// Every way an extension goes off forgets its views: here three failed
// calls, and a manifest file that changed.
func TestEverySwitchOffForgetsTheViews(t *testing.T) {
	t.Parallel()
	for name, off := range map[string]func(r *toolRig, id string){
		"failures": func(r *toolRig, id string) { r.x.switchedOff(tctx, id) },
		"a changed file": func(r *toolRig, id string) {
			m := manifest()
			m.Run, m.Version = exeRun(), "0.9.0"
			writeJSON(t, filepath.Join(r.dir, "extension.json"), m)
			_ = r.x.handshake(tctx, id)
		},
		"a changed program": func(r *toolRig, id string) {
			must(t, os.WriteFile(filepath.Join(r.dir, "extfake.exe"), []byte("v2"), 0o644))
			_ = r.action(id)
		},
	} {
		r, id := newToolRig(t, exeRun())
		ctx, cancel := context.WithCancel(tctx)
		r.x.dialogs.mu.Lock()
		r.x.dialogs.open = append(r.x.dialogs.open, &dialog{id: "d", ext: id, ctx: ctx, cancel: cancel})
		r.x.dialogs.mu.Unlock()
		off(r, id)
		e, err := r.lib.Extension(tctx, id)
		must(t, err)
		if _, kept := r.x.dialogs.get("d"); kept || e.On {
			t.Errorf("%s: view kept %v, on %v", name, kept, e.On)
		}
	}
}

// A start reads the manifest file again: one changed since it was agreed
// to is not started.
func TestAChangedManifestIsNotStarted(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	m := manifest()
	m.Run, m.Version = exeRun(), "0.9.0"
	writeJSON(t, filepath.Join(r.dir, "extension.json"), m)
	if err := r.action(id); reason(err) != api.ReasonExtensionChanged || len(r.plat.started()) != 0 {
		t.Errorf("the call: %v, %d starts", err, len(r.plat.started()))
	}
}

// A check of the runtime cut short says nothing of the runtime.
func TestACancelledCheckIsNotAMissingRuntime(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, dockerRun())
	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	run, _ := runOf(e)
	ctx, cancel := context.WithCancel(tctx)
	cancel()
	r.plat.Outputs = nil // what a run ended by its context answers: nothing
	if _, err := r.x.consented(ctx, e, run); !errors.Is(err, context.Canceled) {
		t.Errorf("the check: %v", err)
	}
	if v := r.x.View(tctx, e); v.Reach == api.ExtensionNeedsRuntime || v.Run.Status != "ready" {
		t.Errorf("reach %q, status %q", v.Reach, v.Run.Status)
	}
}

// A tool in docker that ends by itself has its container stopped too.
func TestALostDockerToolsContainerIsStopped(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, dockerRun())
	r.plat.Outputs[`C:\docker\docker.exe image inspect `+dockerRun().Image] = "[]"
	must(t, r.action(id))
	r.plat.started()[0].Exit(errors.New("the client died"))
	apptest.EventuallyWithin(t, callTime, "docker stop", func() bool { return r.dockerStopped(0) })
}

// A failed read of the extensions leaves those that listen listening.
func TestAFailedReadKeepsTheListeners(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, _, _ := r.listened(t, 20*time.Millisecond)
	tell := func(ref c.FileID) {
		r.x.Tell(tctx, []Change{{Event: extensions.EventFilesAdded, Ref: ref, Path: `C:\lib\a.png`}})
	}
	tell(1)
	waitEvents(t, f, 1)
	store := &failingStore{Library: r.lib, list: true}
	r.x.store = store
	r.x.ev.stale()
	tell(2)
	if got := waitEvents(t, f, 2); got[1].Seq != 2 {
		t.Errorf("sent %+v", got[1])
	}
}

// What an extension answers while it is removed is not kept after it.
func TestNothingIsKeptOfAnExtensionRemoved(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim)
	r.fake.Script(extensions.HookSourceFind, exttest.Script{Delay: 300 * time.Millisecond})
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: r.id, Command: "find", Files: []int64{int64(r.files[0])}})
	must(t, err)
	apptest.EventuallyWithin(t, callTime, "the call", func() bool { return len(findRequests(r)) > 0 })
	must(t, r.x.Remove(tctx, r.id, true))
	if ran := r.ranOf(t, run); ran.State != api.ExtensionRunCancelled {
		t.Errorf("ran %+v", ran)
	}
	got, err := r.lib.ExtensionResultsFor(tctx, r.files)
	must(t, err)
	if len(got) != 0 {
		t.Errorf("kept %v", got)
	}
}

// A source's extension is never added without its source.
func TestAnInstallFromASourceKeepsItsSource(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.x.store = &failingStore{Library: r.lib, source: true}
	e, err := r.x.AddListed(tctx, packageFile(t, "0.1.0", keyA), "own", "signed")
	must(t, err)
	if e.Source != "own" || e.Level != "signed" {
		t.Errorf("source %q, level %q", e.Source, e.Level)
	}
}

// A tool whose manifest needs a program that is not there is not
// started, and says which.
func TestAToolWithoutItsProgramsIsNotStarted(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	var m extensions.Manifest
	must(t, json.Unmarshal(e.Manifest, &m))
	m.Needs = &extensions.Needs{Programs: []string{"ffmpeg"}}
	writeJSON(t, filepath.Join(r.dir, "extension.json"), m)
	agree(t, r.x, id, nil)
	if err := r.action(id); reason(err) != api.ReasonExtensionStart || len(r.plat.started()) != 0 {
		t.Errorf("the call: %v, %d starts", err, len(r.plat.started()))
	}
	e, err = r.lib.Extension(tctx, id)
	must(t, err)
	if v := r.x.View(tctx, e); v.Reach != api.ExtensionUnavailable || len(v.Needs) != 1 || v.Needs[0].What != "ffmpeg" {
		t.Errorf("reach %q, needs %+v", v.Reach, v.Needs)
	}
	r.plat.Found["ffmpeg"] = c.FoundProgram{Path: `C:\bin\ffmpeg.exe`}
	must(t, r.action(id))
}

// An error of the app's own about one file passes the file over; the
// tool is not taken as not reachable.
func TestAnErrorOfTheAppsOwnPassesTheFileOver(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	s := &findState{}
	if wait, again := r.x.find.times.waitAfter(&s.unreachable, &fileError{errDisk}); again || s.unreachable != 0 || wait != r.x.find.times.retry {
		t.Errorf("wait %v, again %v, unreachable %d", wait, again, s.unreachable)
	}
}

// A call that comes while a version is swapped waits, then starts the
// version swapped in, by the row as it is then.
func TestACallDuringASwapStartsTheNewVersion(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	release := r.x.holdTool(e)
	errs := make(chan error, 1)
	go func() { errs <- r.action(id) }()
	time.Sleep(50 * time.Millisecond)
	if n := len(r.plat.started()); n != 0 {
		t.Fatalf("%d starts during the swap", n)
	}
	must(t, r.x.store.SetExtensionOn(tctx, id, false))
	release()
	if err := <-errs; reason(err) != api.ReasonExtensionOff || len(r.plat.started()) != 0 {
		t.Errorf("the call by a row since changed: %v, %d starts", err, len(r.plat.started()))
	}
}
