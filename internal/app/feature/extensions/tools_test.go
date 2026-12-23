package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/datafiles"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// toolPlat is the fake platform whose jobs serve exttest's fake as
// cmd/extfake does when the app starts it: on SMIDJA_PORT, taking
// SMIDJA_KEY. It records each start, its fake and each short run.
type toolPlat struct {
	*platformtest.Fake

	mu    sync.Mutex
	jobs  []*platformtest.FakeJob
	fakes []*exttest.Fake
	ran   [][]string
	// listenAfter is waited before a job listens; squat ends each job at
	// once while its port still answers, as another program's would.
	listenAfter time.Duration
	squat       bool
	stopHold    chan struct{} // docker stop ends once it is closed; nil at once
	closers     []func()
	// missing finds no program; finds counts the looks for one.
	missing bool
	finds   int
}

func (p *toolPlat) FindProgram(name, at string) (c.FoundProgram, error) {
	p.mu.Lock()
	p.finds++
	missing := p.missing
	p.mu.Unlock()
	if missing {
		return c.FoundProgram{}, c.ErrProgramNotFound
	}
	return p.Fake.FindProgram(name, at)
}

// looks is how many times a program was looked for.
func (p *toolPlat) looks() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.finds
}

func (p *toolPlat) StartInJob(s c.JobStart) (c.JobProcess, error) {
	proc, err := p.Fake.StartInJob(s)
	if err != nil {
		return nil, err
	}
	job, _ := proc.(*platformtest.FakeJob)
	p.mu.Lock()
	p.jobs = append(p.jobs, job)
	p.mu.Unlock()
	env := map[string]string{}
	for _, kv := range s.Env {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	f := exttest.New()
	f.SetManifest(manifest())
	f.SetKey(env["SMIDJA_KEY"])
	srv := &http.Server{Handler: f, ReadHeaderTimeout: slow}
	p.mu.Lock()
	p.fakes = append(p.fakes, f)
	after, squat := p.listenAfter, p.squat
	p.closers = append(p.closers, func() { _ = srv.Close() })
	p.mu.Unlock()
	listen := func() error {
		ln, err := net.Listen("tcp", "127.0.0.1:"+env["SMIDJA_PORT"])
		if err == nil {
			go func() { _ = srv.Serve(ln) }()
		}
		return err
	}
	if after > 0 {
		time.AfterFunc(after, func() { _ = listen() })
	} else if err := listen(); err != nil {
		return nil, err
	}
	if squat {
		job.Exit(errors.New("the port was taken"))
		return proc, nil
	}
	go func() { <-proc.Done(); _ = srv.Close() }()
	return proc, nil
}

// fake is the fake the i-th job serves.
func (p *toolPlat) fake(i int) *exttest.Fake {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.fakes[i]
}

// closeAll closes every server the jobs started.
func (p *toolPlat) closeAll() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range p.closers {
		c()
	}
}

func (p *toolPlat) ProgramOutput(ctx context.Context, path string, args ...string) (string, error) {
	p.mu.Lock()
	p.ran = append(p.ran, append([]string{path}, args...))
	hold := p.stopHold
	p.mu.Unlock()
	if len(args) > 0 && args[0] == "stop" && hold != nil {
		<-hold
	}
	return p.Fake.ProgramOutput(ctx, path, args...)
}

// started are the jobs started so far.
func (p *toolPlat) started() []*platformtest.FakeJob {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.jobs)
}

// toolRig is the extensions starting tools on toolPlat, with a folder
// whose manifest has run.
type toolRig struct {
	x    *Extensions
	lib  *memlib.Library
	plat *toolPlat
	dir  string
	data string
}

// newToolRig adds the folder of a tool with run, agrees to it and
// switches it on. run's entry or image is found by the fake.
func newToolRig(t *testing.T, run *extensions.Run) (*toolRig, string) {
	t.Helper()
	lib := memlib.New()
	plat := &toolPlat{Fake: platformtest.NewFake()}
	dir, data := t.TempDir(), t.TempDir()
	b := apptest.NewBase(lib, plat, plat)
	b.DataDir, b.Version, b.Emit = data, "0.1.0", (&apptest.Events{}).Add
	x := NewExtensions(b, lib)
	x.Log = &memLog{}
	x.Timeouts = map[string]time.Duration{extensions.Handshake: slow, extensions.HookAction: slow}
	tools := x.UseTools()
	tools.Minute = 100 * time.Millisecond
	t.Cleanup(plat.closeAll)
	t.Cleanup(x.Job().Stop)
	plat.Found = map[string]c.FoundProgram{
		filepath.Join(dir, "extfake.exe"): {Path: filepath.Join(dir, "extfake.exe")},
		"docker":                          {Path: `C:\docker\docker.exe`},
		"py":                              {Path: `C:\python\py.exe`},
	}
	plat.Outputs = map[string]string{
		`C:\docker\docker.exe version --format {{.Client.Version}}|{{.Server.Version}}`: "27.3.1|27.3.1",
		`C:\python\py.exe -3 --version`: "Python 3.12.1",
	}
	must(t, os.WriteFile(filepath.Join(dir, "extfake.exe"), []byte("v1"), 0o644))
	must(t, os.MkdirAll(filepath.Join(dir, "dial"), 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "dial", "index.html"), []byte("<p>dial</p>"), 0o644))
	m := manifest()
	m.Run = run
	writeJSON(t, filepath.Join(dir, "extension.json"), m)
	r := &toolRig{x: x, lib: lib, plat: plat, dir: dir, data: data}
	e, err := x.AddFolder(tctx, dir)
	must(t, err)
	agree(t, x, e.ID, nil)
	must(t, x.Switch(tctx, e.ID, true))
	return r, e.ID
}

// exeRun is the run of cmd/extfake as the tool's own program.
func exeRun() *extensions.Run {
	return &extensions.Run{Runtime: "exe", Entry: &extensions.Entry{Path: "extfake.exe"}, Args: []string{"-listen", "127.0.0.1:{port}"}, IdleAfterMinutes: 1}
}

// action makes one action call to id.
func (r *toolRig) action(id string) error {
	in := call.Call[map[string]any]{Hook: extensions.HookAction, Data: map[string]any{"place": "panel", "view": "v1", "action": "a1", "refs": []int64{1}}}
	_, err := Do[map[string]any, json.RawMessage](tctx, r.x, id, in, 1)
	return err
}

// A tool with run is started by its first call, ready when its handshake
// answers, on a loopback port with its key in the environment, its
// command the one agreed; idle, it is stopped.
func TestAToolIsStartedWhenNeededAndStoppedWhenIdle(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	if len(r.plat.started()) != 0 {
		t.Fatal("started before a call needed it")
	}
	e, _ := r.lib.Extension(tctx, id)
	if !strings.HasSuffix(e.Command, `extfake.exe -listen 127.0.0.1:{port}`) {
		t.Errorf("agreed command %q", e.Command)
	}
	must(t, r.action(id))
	jobs := r.plat.started()
	if len(jobs) != 1 {
		t.Fatalf("%d starts", len(jobs))
	}
	s := jobs[0].Start
	address, running := r.x.tools.Running(id)
	if !running || !strings.Contains(address, strings.TrimPrefix(s.Args[1], "127.0.0.1")) ||
		!slices.Contains(s.Env, "SMIDJA_KEY="+e.CallKey) || s.MemoryBytes != toolMemory || s.Processes != toolProcesses {
		t.Errorf("started %+v at %q", s, address)
	}
	if v := r.x.View(tctx, e); !v.Run.Running || v.Run.Status != "ready" || v.Run.Command != e.Command {
		t.Errorf("run %+v", v.Run)
	}
	must(t, r.action(id)) // the same tool
	if len(r.plat.started()) != 1 {
		t.Errorf("started again while running")
	}
	apptest.EventuallyWithin(t, slow, "stopped when idle", jobs[0].Stopped)
	apptest.EventuallyWithin(t, slow, "not running", func() bool { return !r.x.toolRunning(id) })
}

// A tool that exits by itself is started again by the next call; three
// exits within a minute switch the extension off, with the notice.
func TestThreeExitsSwitchAToolOff(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	for i := range 3 {
		must(t, r.action(id))
		job := r.plat.started()[i]
		job.Exit(errors.New("crashed"))
		apptest.EventuallyWithin(t, slow, "the exit noted", func() bool { return !r.x.toolRunning(id) })
	}
	e, _ := r.lib.Extension(tctx, id)
	if v := r.x.View(tctx, e); e.On || v.Off != api.ExtensionOffFailures || v.Failure != failureExited {
		t.Errorf("on %v, off %q, failure %q", e.On, v.Off, v.Failure)
	}
	if err := r.action(id); reason(err) != api.ReasonExtensionOff {
		t.Errorf("called after the switch-off: %v", err)
	}
}

// A program that changed is not started: the extension is off until
// Agree agrees to it again.
func TestAChangedProgramIsOffUntilAgreed(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	must(t, os.WriteFile(filepath.Join(r.dir, "extfake.exe"), []byte("v2"), 0o644))
	if err := r.action(id); reason(err) != api.ReasonExtensionChanged {
		t.Fatalf("started a changed program: %v", err)
	}
	e, _ := r.lib.Extension(tctx, id)
	if v := r.x.View(tctx, e); e.On || v.Off != api.ExtensionOffChanged || len(r.plat.started()) != 0 {
		t.Errorf("on %v, off %q, %d starts", e.On, v.Off, len(r.plat.started()))
	}
	if err := r.x.Switch(tctx, id, true); reason(err) != api.ReasonExtensionChanged {
		t.Errorf("switched on before agreeing: %v", err)
	}
	agree(t, r.x, id, nil)
	must(t, r.x.Switch(tctx, id, true))
	must(t, r.action(id))
}

// The files a command names in the extension's folder are agreed to with
// it: one changed turns the extension off, as does a row agreed to before
// they were looked at, which asks for one more Agree.
func TestAChangedFileOfACommandIsOffUntilAgreed(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, &extensions.Run{Runtime: "command", Command: "docker", Args: []string{"--app=dial/index.html", "{port}"}})
	must(t, r.action(id))
	must(t, os.WriteFile(filepath.Join(r.dir, "dial", "index.html"), []byte("<p>other</p>"), 0o644))
	if err := r.x.Switch(tctx, id, true); reason(err) != api.ReasonExtensionChanged {
		t.Fatalf("a changed file of the command went unnoticed: %v", err)
	}
	agree(t, r.x, id, nil)
	must(t, r.x.Switch(tctx, id, true))

	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	if e.ProgramSHA256 == "" {
		t.Error("no hash kept of the command's file")
	}
	e.ProgramSHA256 = ""
	must(t, r.x.putAgreed(tctx, e))
	if err := r.x.Switch(tctx, id, true); reason(err) != api.ReasonExtensionChanged {
		t.Errorf("a row without the hash: %v", err)
	}
	agree(t, r.x, id, nil)
	must(t, r.x.Switch(tctx, id, true))
}

// Python is started so it writes no __pycache__ into the folder hashed.
func TestAPythonToolWritesNoBytecode(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, &extensions.Run{Runtime: "python", Entry: &extensions.Entry{Path: "extfake.exe"}})
	must(t, r.action(id))
	if env := r.plat.started()[0].Start.Env; !slices.Contains(env, "PYTHONDONTWRITEBYTECODE=1") {
		t.Errorf("started without it: %d variables", len(env))
	}
}

// Nothing starts the program of an extension its source revoked: no call,
// not Check and not Try again.
func TestARevokedToolIsNotStarted(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	r.x.Market.RevokedBy = func(context.Context, c.Extension) (api.MarketRevoked, bool, error) {
		return api.MarketRevoked{Reason: "its key was stolen"}, true, nil
	}
	_, checked := r.x.Test(tctx, id)
	for what, err := range map[string]error{"a call": r.action(id), "Check": checked, "Try again": r.x.Reach(tctx, id)} {
		if reason(err) != api.ReasonMarketRevoked {
			t.Errorf("%s: %v", what, err)
		}
	}
	if n := len(r.plat.started()); n != 0 {
		t.Errorf("%d starts", n)
	}
}

// A call that waited while all extensions were switched off starts nothing.
func TestAWaitingCallStartsNothingOnceAllAreOff(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	before, err := r.lib.Extension(tctx, id)
	must(t, err)
	must(t, r.x.SwitchAll(tctx, false))
	if _, err := r.x.tools.Launch(tctx, before); reason(err) != api.ReasonExtensionsOff || len(r.plat.started()) != 0 {
		t.Errorf("%d starts, %v", len(r.plat.started()), err)
	}
}

// A docker tool runs its image with the port on loopback and the key by
// name; switched off, its container is stopped by name.
func TestADockerToolStartsAndStopsItsContainer(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, dockerRun())
	r.plat.Outputs[`C:\docker\docker.exe image inspect `+dockerRun().Image] = "[]"
	must(t, r.action(id))
	s := r.plat.started()[0].Start
	name := s.Args[3]
	if s.Path != `C:\docker\docker.exe` || s.Args[0] != "run" || !strings.HasPrefix(name, "smidja-ext-") ||
		!slices.Contains(s.Args, "SMIDJA_KEY") || !strings.HasPrefix(s.Args[slices.Index(s.Args, "-p")+1], "127.0.0.1:") {
		t.Errorf("started %s %v", s.Path, s.Args)
	}
	for _, a := range s.Args {
		if strings.Contains(a, "SMIDJA_KEY=") {
			t.Errorf("the key's value in the arguments: %q", a)
		}
	}
	must(t, r.x.Switch(tctx, id, false))
	apptest.EventuallyWithin(t, slow, "the job stopped", r.plat.started()[0].Stopped)
	r.plat.mu.Lock()
	ran := slices.Clone(r.plat.ran)
	r.plat.mu.Unlock()
	stop := []string{`C:\docker\docker.exe`, "stop", "--time", "5", name}
	if !slices.ContainsFunc(ran, func(a []string) bool { return slices.Equal(a, stop) }) {
		t.Errorf("stops %v", ran)
	}
}

// A runtime not ready refuses to switch the tool on, with what it lacks.
func TestAToolWithoutItsRuntimeStaysOff(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	must(t, r.x.Switch(tctx, id, false))
	r.plat.Found = nil
	err := r.x.Switch(tctx, id, true)
	if reason(err) != api.ReasonExtensionRuntime || apptest.Value(err, "status") != "no_entry" {
		t.Errorf("switched on without its program: %v", err)
	}
}

// A call under way is named in the crash marker; the next start finds it
// there and holds the notice until it is answered.
func TestTheCrashMarkerNamesTheCallUnderWay(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	r.x.calls.begin(id)
	apptest.EventuallyWithin(t, slow, "the marker naming the call", func() bool {
		data, err := os.ReadFile(filepath.Join(r.data, datafiles.ExtensionCalling))
		return err == nil && strings.Contains(string(data), id)
	})
	next := NewExtensions(&base.Base{Lib: r.lib, DataDir: r.data, Emit: (&apptest.Events{}).Add}, r.lib)
	next.ReadCrashMarker()
	if n := next.Notice(); n == nil || n.Code != api.ExtensionNoticeCrashed || n.Extension != id {
		t.Fatalf("notice %+v", n)
	}
	data, err := os.ReadFile(filepath.Join(r.data, datafiles.ExtensionCalling))
	must(t, err)
	if string(data) != `{"calling":[]}` {
		t.Errorf("marker after reading %s", data)
	}
	must(t, next.SwitchAll(tctx, false))
	if next.Notice() != nil {
		t.Error("the notice stays after switching off")
	}
	r.x.calls.end(id)
}

// dockerRun is the run of the dead-link checker's image.
func dockerRun() *extensions.Run {
	return &extensions.Run{Runtime: "docker", Image: "smidja/dead-links@sha256:" + strings.Repeat("ab", 32), Port: 8080}
}

// An image the engine lacks is pulled before the first start, so the
// handshake's 15 s do not have to cover the download; a pull that fails
// refuses the start with why pull.
func TestADockerImageIsPulledBeforeTheFirstStart(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, dockerRun())
	pull := []string{`C:\docker\docker.exe`, "pull", dockerRun().Image}
	err := r.action(id)
	if reason(err) != api.ReasonExtensionStart || apptest.Value(err, "why") != whyPull || len(r.plat.started()) != 0 {
		t.Fatalf("started with a pull that failed: %v", err)
	}
	r.plat.Outputs[strings.Join(pull, " ")] = "pulled"
	must(t, r.action(id))
	r.plat.mu.Lock()
	ran := slices.Clone(r.plat.ran)
	r.plat.mu.Unlock()
	inspect := []string{`C:\docker\docker.exe`, "image", "inspect", dockerRun().Image}
	at := slices.IndexFunc(ran, func(a []string) bool { return slices.Equal(a, inspect) })
	pulled := slices.IndexFunc(ran, func(a []string) bool { return slices.Equal(a, pull) })
	if at < 0 || pulled < at || len(r.plat.started()) != 1 {
		t.Errorf("ran %v, started %d", ran, len(r.plat.started()))
	}
}

// The crash marker is written by the writer in the background, the
// newest names last: calls at once leave it naming what is under way at
// the end, and the quit writes it empty.
func TestTheCrashMarkerIsWrittenInTheBackground(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cs := &calls{dataDir: dir}
	read := func() string {
		data, err := os.ReadFile(filepath.Join(dir, datafiles.ExtensionCalling))
		if err != nil {
			return ""
		}
		return string(data)
	}
	var wg sync.WaitGroup
	for i := range 30 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := "x" + itoa(i%3)
			cs.begin(id)
			cs.end(id)
		}()
	}
	wg.Wait()
	cs.begin("held")
	apptest.EventuallyWithin(t, slow, "the marker naming the call", func() bool { return read() == `{"calling":["held"]}` })
	cs.stop()
	if got := read(); got != `{"calling":[]}` {
		t.Errorf("after the quit: %s", got)
	}
	cs.end("held")
	cs.begin("late")
	if got := read(); got != `{"calling":[]}` {
		t.Errorf("a call after the quit: %s", got)
	}
}

// A write of the marker that fails is tried again by the writer: a marker
// whose rename was refused a while ends naming what is under way. The
// retry waits for the test, which lets the rename through first: no race
// with the writer's tries.
func TestAFailedMarkerWriteIsTriedAgain(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, datafiles.ExtensionCalling)
	must(t, os.Mkdir(path, 0o755)) // the rename over a folder fails
	failed, tick := make(chan struct{}, markerTries), make(chan time.Time)
	cs := &calls{dataDir: dir, retry: func() <-chan time.Time {
		failed <- struct{}{}
		return tick
	}}
	cs.begin("x")
	select {
	case <-failed:
	case <-time.After(slow):
		t.Fatal("the first write never failed")
	}
	must(t, os.Remove(path))
	tick <- time.Now()
	apptest.EventuallyWithin(t, slow, "the marker written", func() bool {
		data, err := os.ReadFile(path)
		return err == nil && string(data) == `{"calling":["x"]}`
	})
	cs.stop()
}
