package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/sqlitedb"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// folderHolding makes a data folder holding files of these sizes.
func folderHolding(t *testing.T, sizes map[string]int) string {
	t.Helper()
	dir := t.TempDir()
	for name, size := range sizes {
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestDiagnosticsTellTheAppAndTheDataFolder(t *testing.T) {
	core, plat, _ := newCore(t)
	plat.FreeBytes = 5 << 30
	core.DataDir = folderHolding(t, map[string]int{
		"library.db": 100, "library.db-wal": 20, "thumbs.db": 300,
		sqlitedb.BackupName("library.db", time.UnixMilli(1_700_000_000_000)): 90, "notes.txt": 7,
	})
	core.About = About{WebView: "131.0.2903.70", DatabaseFormat: 7, Started: time.UnixMilli(1_700_000_000_000)}
	got, err := NewAppService("1.2.3", nil, core).Diagnostics()
	if err != nil {
		t.Fatal(err)
	}
	a := got.App
	if a.Version != "1.2.3" || a.DatabaseFormat != 7 || a.WebView != "131.0.2903.70" || a.StartedMs != 1_700_000_000_000 {
		t.Errorf("app: %+v", a)
	}
	if a.Windows != "11" || a.WindowsBuild != 26200 || a.BuiltMs == 0 {
		t.Errorf("windows %q build %d, built %d", a.Windows, a.WindowsBuild, a.BuiltMs)
	}
	d := got.Data
	want := []api.AboutFile{{Name: "library.db", Bytes: 120}, {Name: "thumbs.db", Bytes: 300}}
	if d.Path != core.DataDir || len(d.Files) != 2 || d.Files[0] != want[0] || d.Files[1] != want[1] {
		t.Errorf("data files: %+v, want %+v", d.Files, want)
	}
	if d.FreeBytes != 5<<30 || d.CopyMs != 1_700_000_000_000 || d.CopyKind != api.CopyBeforeUpdate {
		t.Errorf("free %d, copy at %d of kind %q", d.FreeBytes, d.CopyMs, d.CopyKind)
	}
	if got.Worker.State != worker.StateStarting || got.Worker.Formats == nil || got.Problems == nil {
		t.Errorf("without a worker or problems: %+v, %+v", got.Worker, got.Problems)
	}
}

func TestWindowsIsNamedByItsBuild(t *testing.T) {
	for _, tc := range []struct {
		major, build int
		want         string
	}{{10, 26200, "11"}, {10, 22000, "11"}, {10, 19045, "10"}, {6, 9600, ""}} {
		if got := windowsRelease(tc.major, tc.build); got != tc.want {
			t.Errorf("%d.%d: %q, want %q", tc.major, tc.build, got, tc.want)
		}
	}
}

func TestDiagnosticsCountTheLibraryAndListTheProblems(t *testing.T) {
	core, _, root := newCore(t)
	ctx := tctx
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	ids, err := core.Lib.QueryIDs(ctx, c.Query{})
	if err != nil || len(ids) == 0 {
		t.Fatalf("files: %v, %v", ids, err)
	}
	if err := core.Lib.MarkMissing(ctx, ids[:1]); err != nil {
		t.Fatal(err)
	}
	core.Problems.Add(api.ProblemThumbnail, "decode_failed", filepath.Join(root, "a.png"))

	// The folder goes away: its walk finds it missing, which is a problem too.
	if err := os.Rename(root, root+"-gone"); err != nil {
		t.Fatal(err)
	}
	core.Scans.Queue(root)
	core.Scans.Wait()

	got, err := NewAppService("t", nil, core).Diagnostics()
	if err != nil {
		t.Fatal(err)
	}
	if l := got.Library; l.Folders != 1 || l.Connected != 0 || l.Files != 3 || l.Missing != 1 {
		t.Errorf("library: %+v, want 1 folder, none connected, 3 files and 1 missing", l)
	}
	p := got.Problems
	if len(p) != 2 || p[0].Kind != api.ProblemScan || p[0].Code != api.ScanMissing || p[0].Subject != root ||
		p[1].Kind != api.ProblemThumbnail || p[1].Code != "decode_failed" || p[1].AtMs == 0 {
		t.Errorf("problems, newest first: %+v", p)
	}
}

func TestProblemsKeepTheLatestFew(t *testing.T) {
	p := NewProblems()
	for i := range problemsKept + 5 {
		p.Add(api.ProblemScan, api.ScanFailed, string(rune('a'+i)))
	}
	got := p.List()
	if len(got) != problemsKept || got[0].Subject != string(rune('a'+problemsKept+4)) || got[problemsKept-1].Subject != "f" {
		t.Errorf("kept %d, newest %q, oldest %q", len(got), got[0].Subject, got[len(got)-1].Subject)
	}
	var none *Problems
	none.Add(api.ProblemScan, api.ScanFailed, "x")
	if len(none.List()) != 0 {
		t.Error("a nil list kept a problem")
	}
}

func TestAWorkerThatGoesAwayIsAProblem(t *testing.T) {
	h := NewWorkerHost(nil, nil)
	h.Problems = NewProblems()
	h.report(worker.State{State: worker.StateReady})
	h.report(worker.State{State: worker.StateRestarting, Stop: worker.StopHung})
	got := h.Problems.List()
	if len(got) != 1 || got[0].Kind != api.ProblemWorker || got[0].Code != worker.StopHung {
		t.Errorf("problems: %+v", got)
	}
	if about := h.About(); about.Protocol != c.ProtocolVersion || about.Formats == nil {
		t.Errorf("about: %+v", about)
	}
}

func TestLicencesListTheBuildWithTheirTexts(t *testing.T) {
	core, _, _ := newCore(t)
	got, err := NewAppService("1.2.3", nil, core).Licences()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Parts) == 0 || got.Parts[0].Part != "app" || got.Parts[0].Licence != "MIT" {
		t.Fatalf("the app's own licence comes first: %+v", got.Parts)
	}
	parts := map[string]bool{}
	for _, p := range got.Parts {
		parts[p.Part] = true
		if got.Texts[p.Text] == "" {
			t.Errorf("%s has no text", p.Name)
		}
	}
	for _, want := range []string{"app", "go", "npm", "font", "worker"} {
		if !parts[want] {
			t.Errorf("nothing listed for %s", want)
		}
	}
}
