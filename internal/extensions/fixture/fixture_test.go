package fixture

import (
	"encoding/json"
	"slices"
	"testing"
	"testing/fstest"
)

// run is a manifest's run as the tests read it back.
type run struct {
	Runtime string            `json:"runtime"`
	Entry   map[string]string `json:"entry"`
	Args    []string          `json:"args"`
	Image   string            `json:"image"`
	Idle    int               `json:"idleAfterMinutes"`
}

func runOf(t *testing.T, manifest []byte) (id string, r run) {
	t.Helper()
	var m struct {
		ID  string `json:"id"`
		Run run    `json:"run"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatal(err)
	}
	return m.ID, m.Run
}

// The manifest's run becomes the exe runtime's program; everything else
// and idleAfterMinutes stay.
func TestAsProgramSwapsTheRun(t *testing.T) {
	raw := []byte(`{"id":"dead-links","run":{"runtime":"docker","image":"x@sha256:0","port":8080,"idleAfterMinutes":10}}`)
	out, err := AsProgram(raw, "windows-amd64", "bin/dead-links.exe", nil)
	if err != nil {
		t.Fatal(err)
	}
	id, r := runOf(t, out)
	if id != "dead-links" || r.Runtime != "exe" || r.Image != "" || r.Args != nil ||
		r.Entry["windows-amd64"] != "bin/dead-links.exe" || r.Idle != 10 {
		t.Fatalf("got %s", out)
	}
}

// A script's run becomes its runtime's program with the script and its
// args as the arguments.
func TestAsProgramStartsAScript(t *testing.T) {
	raw := []byte(`{"id":"rule-engine","run":{"runtime":"node","requires":">=18","entry":"server.mjs","args":["--port","{port}"]}}`)
	args, err := ScriptRun(raw)
	if err != nil {
		t.Fatal(err)
	}
	out, err := AsProgram(raw, "windows-amd64", "node.exe", args)
	if err != nil {
		t.Fatal(err)
	}
	_, r := runOf(t, out)
	if r.Runtime != "exe" || r.Entry["windows-amd64"] != "node.exe" || !slices.Equal(r.Args, []string{"server.mjs", "--port", "{port}"}) {
		t.Fatalf("got %s", out)
	}
	if _, err := ScriptRun([]byte(`{"run":{"runtime":"exe"}}`)); err == nil {
		t.Fatal("a run with no script was taken")
	}
}

func TestReadTreeReadsEveryFileByItsPath(t *testing.T) {
	files, err := ReadTree(fstest.MapFS{
		"extension.json":  {Data: []byte("{}")},
		"locales/en.json": {Data: []byte(`{"name":"x"}`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || string(files["locales/en.json"]) != `{"name":"x"}` {
		t.Fatalf("got %v", files)
	}
}

func TestJoinAtKeepsTheSeparator(t *testing.T) {
	if got := JoinAt(`C:\fixture\`, "a.smidja-extension"); got != `C:\fixture\a.smidja-extension` {
		t.Fatalf("got %s", got)
	}
	if got := JoinAt("/fixture", "a"); got != "/fixture/a" {
		t.Fatalf("got %s", got)
	}
}

// The values already there stay; one of the same name is replaced.
func TestAddVarsKeepsWhatIsThere(t *testing.T) {
	out, err := AddVars([]byte(`{"package":"p","tag":"dead link"}`), map[string]string{"tag": "t", "sample": "s"})
	if err != nil {
		t.Fatal(err)
	}
	var vars map[string]string
	if err := json.Unmarshal(out, &vars); err != nil {
		t.Fatal(err)
	}
	if len(vars) != 3 || vars["package"] != "p" || vars["tag"] != "t" || vars["sample"] != "s" {
		t.Fatalf("got %s", out)
	}
	if out, err = AddVars(nil, map[string]string{"a": "b"}); err != nil || string(out) != "{\n  \"a\": \"b\"\n}\n" {
		t.Fatalf("got %q, %v", out, err)
	}
	if _, err := AddVars([]byte("not json"), nil); err == nil {
		t.Fatal("a vars.json that is not JSON was taken")
	}
}
