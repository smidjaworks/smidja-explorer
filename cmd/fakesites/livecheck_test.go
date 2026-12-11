package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The manifest's run becomes the exe runtime's program; everything else
// and idleAfterMinutes stay.
func TestAsProgramSwapsTheRun(t *testing.T) {
	raw := []byte(`{"id":"dead-links","permissions":["tags.add"],"run":{"runtime":"docker","image":"x@sha256:0","port":8080,"idleAfterMinutes":10}}`)
	out, err := AsProgram(raw, "windows-amd64", "bin/dead-links.exe")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		ID          string   `json:"id"`
		Permissions []string `json:"permissions"`
		Run         struct {
			Runtime string            `json:"runtime"`
			Entry   map[string]string `json:"entry"`
			Image   string            `json:"image"`
			Idle    int               `json:"idleAfterMinutes"`
		} `json:"run"`
	}
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	if m.ID != "dead-links" || len(m.Permissions) != 1 || m.Run.Runtime != "exe" || m.Run.Image != "" ||
		m.Run.Entry["windows-amd64"] != "bin/dead-links.exe" || m.Run.Idle != 10 {
		t.Fatalf("got %s", out)
	}
}

// The toast and the count of pictures tagged are worded with the plan's
// totals.
func TestVarsNameWhatTheCheckLooksFor(t *testing.T) {
	e := Plan(40, 1, "http://"+sitesAddr)
	vars, err := Vars(e, joinAt(`C:\fixture`, "dead-links-0.1.0.smidja-extension"))
	if err != nil {
		t.Fatal(err)
	}
	if vars["package"] != `C:\fixture\dead-links-0.1.0.smidja-extension` || vars["tag"] != DeadTag {
		t.Fatalf("got %v", vars)
	}
	if want := fmt.Sprint(e.Totals.DeadFiles); vars["deadFiles"] != want || want == "0" {
		t.Fatalf("deadFiles %q, the plan's %s", vars["deadFiles"], want)
	}
	if want := fmt.Sprintf("Dead: %d, on pictures: %d.", e.Totals.Dead, e.Totals.DeadFiles); !strings.Contains(vars["toast"], want) {
		t.Fatalf("toast %q", vars["toast"])
	}
	if _, err := Vars(Expected{Files: []Picture{{Name: "a.png"}}}, "/fixture/p"); err == nil {
		t.Fatal("a plan with no dead picture was accepted")
	}
}

func TestLivecheckWritesTheLibraryAndTheFixture(t *testing.T) {
	ext, out := t.TempDir(), t.TempDir()
	files := map[string]string{
		"extension.json":  manifest,
		"icon.svg":        `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M2 2h12v12H2z"/></svg>`,
		"locales/en.json": `{"name":"Dead link checker","about":"Checks links.","command.check-links":"Check links"}`,
		"main.go":         "package main",
	}
	for name, text := range files {
		path := filepath.Join(ext, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tool := filepath.Join(out, extensionDir, "bin", "dead-links.exe")
	if err := os.MkdirAll(filepath.Dir(tool), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tool, []byte("built by the task"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := livecheck([]string{"-out", out, "-ext", ext, "-entry", "windows-amd64=bin/dead-links.exe", "-at", `C:\fixture`, "-n", "12"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"library/fake-sites/expected.json", "fixture/vars.json", "fixture/dead-links-0.1.0.smidja-extension",
		"extension/extension.json", "extension/icon.svg", "extension/locales/en.json",
	} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(want))); err != nil {
			t.Errorf("%s: %v", want, err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, extensionDir, "main.go")); err == nil {
		t.Error("the extension's code was copied into the fixture")
	}
}

// manifest is the dead-link checker's as smidja-explorer-extensions has it,
// in Docker, which the live check makes the program the task builds.
const manifest = `{
  "protocol": [1],
  "app": "explorer",
  "profile": [1],
  "id": "dead-links",
  "version": "0.1.0",
  "name": "%name%",
  "about": "%about%",
  "icon": { "file": "icon.svg", "fallback": "link" },
  "publisher": { "id": "smidja", "name": "smidja" },
  "license": "MIT",
  "permissions": ["file.facts", "file.sources", "tags.add", "ui.command"],
  "declaresSourceHosts": true,
  "tags": [{ "name": "dead link", "kind": "meta" }],
  "hooks": ["files.command", "action"],
  "commands": [{ "id": "check-links", "scope": "folder", "label": "%command.check-links%", "max": 100 }],
  "concurrency": 1,
  "checksKey": true,
  "run": { "runtime": "docker", "image": "ghcr.io/smidjaworks/dead-links:0.1.0@sha256:0000000000000000000000000000000000000000000000000000000000000000", "port": 8080, "idleAfterMinutes": 10 }
}`
