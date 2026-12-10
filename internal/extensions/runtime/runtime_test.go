package runtime

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/contracts"
	"reflib/internal/platform/platformtest"
)

// machine is a fake platform with the programs given, each found at
// C:\bin\<name> and answering --version with its output.
func machine(versions map[string]string) *platformtest.Fake {
	f := platformtest.NewFake()
	f.Found = map[string]contracts.FoundProgram{}
	f.Outputs = map[string]string{}
	for name, out := range versions {
		path := `C:\bin\` + name
		f.Found[name] = contracts.FoundProgram{Path: path}
		args := " --version"
		if name == "py" {
			args = " -3 --version"
		}
		f.Outputs[path+args] = out
	}
	return f
}

func TestNodeFoundAndRequired(t *testing.T) {
	cases := []struct {
		name, out, requires string
		want                Status
	}{
		{"recent", "v20.11.0\n", ">=18", Ready},
		{"exactly the bound", "v18.0.0", ">=18", Ready},
		{"too old", "v16.20.2", ">=18", TooOld},
		{"too new", "v22.1.0", ">=18 <22", TooNew},
		{"no requires", "v12.0.0", "", Ready},
		{"unreadable", "segmentation fault", ">=18", NoVersion},
		{"bad requires", "v20.0.0", "eighteen", BadRequires},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := machine(map[string]string{"node": c.out})
			got := Check(context.Background(), f, Run{Runtime: Node, Requires: c.requires}, Where{})
			if got.Status != c.want {
				t.Fatalf("status %q, want %q (%+v)", got.Status, c.want, got)
			}
			if got.Download != "https://nodejs.org/en/download" {
				t.Errorf("download %q", got.Download)
			}
		})
	}
}

func TestNodeMissing(t *testing.T) {
	got := Check(context.Background(), machine(nil), Run{Runtime: Node, Requires: ">=18"}, Where{})
	if got.Status != Missing || got.Program != "" || got.Download == "" {
		t.Fatalf("got %+v", got)
	}
}

func TestPythonPrefersPyLauncher(t *testing.T) {
	f := machine(map[string]string{"py": "Python 3.12.1", "python": "Python 3.11.0"})
	got := Check(context.Background(), f, Run{Runtime: Python, Requires: ">=3.10"}, Where{})
	if !got.OK() || got.Program != `C:\bin\py` || !slices.Equal(got.Prefix, []string{"-3"}) || got.Version != "3.12.1" {
		t.Fatalf("got %+v", got)
	}
}

func TestPythonFallsBackToPython3ThenPython(t *testing.T) {
	f := machine(map[string]string{"python3": "Python 3.11.4"})
	got := Check(context.Background(), f, Run{Runtime: Python, Requires: ">=3.10"}, Where{})
	if !got.OK() || got.Program != `C:\bin\python3` || len(got.Prefix) != 0 {
		t.Fatalf("python3: %+v", got)
	}
	f = machine(map[string]string{"python": "Python 3.13.0"})
	if got := Check(context.Background(), f, Run{Runtime: Python}, Where{}); !got.OK() || got.Program != `C:\bin\python` {
		t.Fatalf("python: %+v", got)
	}
}

func TestPythonTooOldLauncherThenANewerPython(t *testing.T) {
	f := machine(map[string]string{"py": "Python 3.8.10", "python": "Python 3.12.0"})
	got := Check(context.Background(), f, Run{Runtime: Python, Requires: ">=3.10"}, Where{})
	if !got.OK() || got.Program != `C:\bin\python` {
		t.Fatalf("got %+v", got)
	}
	f = machine(map[string]string{"py": "Python 3.8.10"})
	if got := Check(context.Background(), f, Run{Runtime: Python, Requires: ">=3.10"}, Where{}); got.Status != TooOld || got.Version != "3.8.10" {
		t.Fatalf("only an old one: %+v", got)
	}
}

func TestPythonTwoIsTooOld(t *testing.T) {
	f := machine(map[string]string{"python": "Python 2.7.18"})
	if got := Check(context.Background(), f, Run{Runtime: Python}, Where{}); got.Status != TooOld {
		t.Fatalf("got %+v", got)
	}
}

func TestPythonStoreAlias(t *testing.T) {
	f := machine(nil)
	f.Found["python"] = contracts.FoundProgram{Path: `C:\Users\o\AppData\Local\Microsoft\WindowsApps\python`, StoreAlias: true}
	f.Found["python3"] = f.Found["python"]
	got := Check(context.Background(), f, Run{Runtime: Python, Requires: ">=3.10"}, Where{})
	if got.Status != StoreAlias || got.Program != "" {
		t.Fatalf("got %+v", got)
	}
	f.Found["py"] = contracts.FoundProgram{Path: `C:\bin\py`}
	f.Outputs[`C:\bin\py -3 --version`] = "Python 3.12.0"
	if got := Check(context.Background(), f, Run{Runtime: Python}, Where{}); !got.OK() {
		t.Fatalf("with py beside the alias: %+v", got)
	}
}

func TestThePathTheOwnerSet(t *testing.T) {
	f := machine(map[string]string{"node": "v16.0.0"})
	f.Found[`D:\node20\node`] = contracts.FoundProgram{Path: `D:\node20\node`}
	f.Outputs[`D:\node20\node --version`] = "v20.1.0"
	got := Check(context.Background(), f, Run{Runtime: Node, Requires: ">=18"}, Where{Path: `D:\node20\node`})
	if !got.OK() || got.Program != `D:\node20\node` {
		t.Fatalf("got %+v", got)
	}
	got = Check(context.Background(), f, Run{Runtime: Node}, Where{Path: `D:\gone\node`})
	if got.Status != Missing {
		t.Fatalf("a set path not there: %+v", got)
	}
}

func TestExeForThisSystem(t *testing.T) {
	dir := filepath.Join("C:", "ext")
	f := machine(nil)
	exe := filepath.Join(dir, "bin", "lookup.exe")
	f.Found[exe] = contracts.FoundProgram{Path: exe}
	run := Run{Runtime: Exe, Entries: map[string]string{"windows-amd64": "bin/lookup.exe", "linux-amd64": "bin/lookup"}}
	got := Check(context.Background(), f, run, Where{Dir: dir, Target: "windows-amd64"})
	if !got.OK() || got.Program != exe {
		t.Fatalf("got %+v", got)
	}
	if got := Check(context.Background(), f, run, Where{Dir: dir, Target: "darwin-arm64"}); got.Status != NoEntry {
		t.Fatalf("no entry for the system: %+v", got)
	}
	if got := Check(context.Background(), f, run, Where{Dir: dir, Target: "linux-amd64"}); got.Status != NoEntry {
		t.Fatalf("an entry not in the folder: %+v", got)
	}
}

func TestCommandByNameOrPath(t *testing.T) {
	f := machine(nil)
	f.Found["deno"] = contracts.FoundProgram{Path: `C:\bin\deno`}
	if got := Check(context.Background(), f, Run{Runtime: Command, Command: "deno"}, Where{}); !got.OK() {
		t.Fatalf("by name: %+v", got)
	}
	tool := filepath.Join("C:", "ext", "tools", "run.cmd")
	f.Found[tool] = contracts.FoundProgram{Path: tool}
	if got := Check(context.Background(), f, Run{Runtime: Command, Command: "tools/run.cmd"}, Where{Dir: filepath.Join("C:", "ext")}); !got.OK() {
		t.Fatalf("by path: %+v", got)
	}
	if got := Check(context.Background(), f, Run{Runtime: Command, Command: "gone"}, Where{}); got.Status != Missing {
		t.Fatalf("missing: %+v", got)
	}
}

func TestUnknownRuntime(t *testing.T) {
	if got := Check(context.Background(), machine(nil), Run{Runtime: "uv"}, Where{}); got.Status != Unknown {
		t.Fatalf("got %+v", got)
	}
}

func TestStartBuildsTheCommand(t *testing.T) {
	f := machine(map[string]string{"py": "Python 3.12.0"})
	run := Run{Runtime: Python, Entry: "server.py", Args: []string{"--port", "{port}", "--url=http://127.0.0.1:{port}/"}}
	w := Where{Dir: `C:\ext`}
	launch, err := Start(run, Check(context.Background(), f, run, w), w, Tool{ID: "x", Port: 51234})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-3", "server.py", "--port", "51234", "--url=http://127.0.0.1:51234/"}
	if launch.Program != `C:\bin\py` || !slices.Equal(launch.Args, want) || launch.Dir != `C:\ext` {
		t.Fatalf("got %+v", launch)
	}
	exe := Result{Runtime: Exe, Status: Ready, Program: `C:\ext\tool.exe`}
	launch, _ = Start(Run{Runtime: Exe, Entry: "tool.exe", Args: []string{"{port}"}}, exe, w, Tool{Port: 7})
	if !slices.Equal(launch.Args, []string{"7"}) {
		t.Fatalf("exe: %+v", launch)
	}
	if _, err := Start(run, Result{Status: Missing}, w, Tool{Port: 1}); !errors.Is(err, ErrNotReady) {
		t.Fatalf("not ready: %v", err)
	}
}

func TestMissingPrograms(t *testing.T) {
	f := machine(map[string]string{"ffmpeg": ""})
	f.Found[`D:\tools\exiftool`] = contracts.FoundProgram{Path: `D:\tools\exiftool`}
	got := MissingPrograms(f, []string{"ffmpeg", "exiftool", "magick"}, map[string]string{"exiftool": `D:\tools\exiftool`})
	if !slices.Equal(got, []string{"magick"}) {
		t.Fatalf("got %v", got)
	}
}

func TestRequires(t *testing.T) {
	cases := []struct {
		requires, version string
		ok, low           bool
	}{
		{">=3.10", "3.9.18", false, true},
		{">=3.10", "3.10", true, false},
		{">=3.10,<4", "4.0.0", false, false},
		{">18", "18.0.0", false, true},
		{"<=20", "20.0.1", false, false},
		{"=20.1", "20.1.0", true, false},
		{"==20.1", "20.2", false, false},
	}
	for _, c := range cases {
		req, err := ParseRequires(c.requires)
		if err != nil {
			t.Fatalf("%s: %v", c.requires, err)
		}
		v, _ := ParseVersion(c.version)
		if ok, low := req.Within(v); ok != c.ok || low != c.low {
			t.Errorf("%s within %s = %v, %v", c.version, c.requires, ok, low)
		}
	}
	for _, bad := range []string{"18", ">=", ">=1..2", ">=v18", "~18", ">=+1"} {
		if _, err := ParseRequires(bad); !errors.Is(err, ErrBadRequires) {
			t.Errorf("%q read", bad)
		}
	}
}

func TestNamesAreTheTable(t *testing.T) {
	if got := Names(); !slices.Equal(got, []string{Command, Docker, Exe, Node, Python}) {
		t.Fatalf("got %v", got)
	}
}
