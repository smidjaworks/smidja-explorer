package shell

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/app"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/platform/platformtest"
	"reflib/internal/update"
)

// assembled is the shell's parts as the app makes them (shell.assemble),
// without Wails: the real stores in a scratch data folder, the files
// under the file log, and the fake platform. The parts are stopped and
// the stores closed when the test ends.
func assembled(t *testing.T) (*shell, *app.Core) {
	t.Helper()
	dir := t.TempDir()
	plat := platformtest.NewFake()
	gw := newGateway(dir)
	sh := &shell{
		dataDir: dir, folder: datafolder.DataFolder{Path: dir}, sessions: datafolder.OpenSessions(dir),
		gw: gw, lang: datafolder.NewLanguageService(dir, plat),
	}
	core, err := sh.assemble(plat)
	if err != nil {
		gw.close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if !within(shutdownLimit, sh.stop) {
			t.Errorf("the parts had not stopped after %s", shutdownLimit)
		}
		gw.close()
	})
	return sh, core
}

// The kinds of the background jobs the app runs, in the order they start
// (internal/app/job/jobplan.go). A job added or taken away changes this list.
var shellJobs = []string{
	"counts", "check", "governor", "prune", "hash", "palette", "layout", "sequences", "purge", "thumbnail", "sweep.animations",
	"sources", "merge", "census", "describe", "classify", "caption_match", "lookalike", "description_groups", "facegroups",
	"repair.vectors", "repair.textvectors", "search", "updates", "extensions", "runs", "compare", "cleanup", "copy",
}

// The shell registers every job of the plan with the runner, and no job
// the core holds is left outside it.
func TestTheShellRegistersEveryJob(t *testing.T) {
	t.Parallel()
	_, core := assembled(t)
	if missing := core.Runner.Missing(); len(missing) != 0 {
		t.Errorf("the shell makes no job for %v", missing)
	}
	if got := core.Runner.Kinds(); !slices.Equal(got, shellJobs) {
		t.Errorf("the jobs registered are\n%v, want\n%v", got, shellJobs)
	}
	held := 0
	for name, made := range coreJobs(t, reflect.ValueOf(core)) {
		held++
		if made == nil {
			t.Errorf("the core's %s, a job, was not made", name)
			continue
		}
		if registered, _ := core.Runner.Job(made.Kind()); registered != made {
			t.Errorf("the core's %s (%s) is made and not registered with the runner", name, made.Kind())
		}
	}
	if held < 10 {
		t.Errorf("the core holds %d jobs: the check looks at the wrong fields", held)
	}
}

// coreJobs are the jobs the core holds in its exported fields, by name,
// and in those of the parts it embeds (the base and the features), each
// once; a job's field left nil is nil here.
func coreJobs(t *testing.T, v reflect.Value) map[string]app.Job {
	t.Helper()
	job := reflect.TypeFor[app.Job]()
	out := map[string]app.Job{}
	seen := map[uintptr]bool{}
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		if v.IsNil() || seen[v.Pointer()] {
			return
		}
		seen[v.Pointer()] = true
		v = v.Elem()
		for i := range v.NumField() {
			f := v.Type().Field(i)
			switch {
			case !f.IsExported():
			case f.Type.Implements(job):
				made, _ := reflect.TypeAssert[app.Job](v.Field(i))
				if v.Field(i).IsNil() {
					made = nil
				}
				out[f.Name] = made
			case f.Anonymous && f.Type.Kind() == reflect.Pointer && f.Type.Elem().Kind() == reflect.Struct:
				walk(v.Field(i))
			}
		}
	}
	walk(v)
	return out
}

// No service the UI calls is registered as nil, or made on a part that is.
func TestTheShellsServicesAreMade(t *testing.T) {
	t.Parallel()
	sh, core := assembled(t)
	services := sh.allServices(core)
	if len(services) < 30 {
		t.Fatalf("%d services", len(services))
	}
	for _, svc := range services {
		v := reflect.ValueOf(svc.Instance())
		if !v.IsValid() || v.Kind() != reflect.Pointer || v.IsNil() {
			t.Errorf("a service is registered as %v", svc.Instance())
			continue
		}
		for i := range v.Elem().NumField() {
			f := v.Elem().Field(i)
			if nillable(f.Kind()) && f.IsNil() {
				t.Errorf("%s is made with no %s", v.Type(), v.Elem().Type().Field(i).Name)
			}
		}
	}
}

// nillable says a field of the kind can be nil.
func nillable(k reflect.Kind) bool {
	return k == reflect.Pointer || k == reflect.Interface || k == reflect.Func
}

// The jobs of the shell start and, with the parts between them, stop in
// time, in the order of the app's end.
func TestTheShellsJobsStartAndStop(t *testing.T) {
	t.Parallel()
	_, core := assembled(t)
	core.Runner.Start()
	core.Runner.StartShown()
	for _, kind := range shellJobs {
		if !core.Runner.Kick(kind) {
			t.Errorf("no job takes the kick of %s", kind)
		}
	}
}

// The picture a browser drags in as its address is fetched with the app's
// name as its User-Agent, as every request to the internet is, never Go's.
func TestTheWebDropClientSaysOnlyTheAppsName(t *testing.T) {
	t.Parallel()
	_, core := assembled(t)
	said := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { said <- r.UserAgent() }))
	defer srv.Close()
	resp, err := core.WebClient.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if got := <-said; got != update.UserAgent {
		t.Errorf("the User-Agent %q, not %q", got, update.UserAgent)
	}
}
