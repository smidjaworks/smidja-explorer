package livecheck

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const smoke = `{
  "name": "smoke",
  "about": "the app comes up",
  "steps": [
    {"do": "wait", "name": "Settings", "role": "button", "timeout": "90s"},
    {"do": "shot", "file": "browse"},
    {"do": "keys", "keys": ["ctrl+shift+f", "esc"]},
    {"do": "keys", "name": "Search", "role": "edit", "keys": ["enter"]},
    {"do": "type", "name": "Search", "text": "cat"},
    {"do": "pause", "for": "500ms", "label": "let the video catch up"},
    {"do": "invoke", "name": "Settings"},
    {"do": "menu", "name": "fake-sites", "role": "listitem"},
    {"do": "tree", "file": "browse"}
  ]
}`

func TestParseCheckAcceptsEveryKindOfStep(t *testing.T) {
	c, err := ParseCheck([]byte(smoke))
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "smoke" || len(c.Steps) != 9 {
		t.Fatalf("got %+v", c)
	}
}

func TestParseCheckRefuses(t *testing.T) {
	cases := map[string]string{
		"no name":         `{"steps":[{"do":"shot","file":"a"}]}`,
		"no steps":        `{"name":"x","steps":[]}`,
		"unknown field":   `{"name":"x","stepz":[]}`,
		"unknown step":    `{"name":"x","steps":[{"do":"click","name":"a"}]}`,
		"unknown role":    `{"name":"x","steps":[{"do":"invoke","name":"a","role":"slider"}]}`,
		"wait no name":    `{"name":"x","steps":[{"do":"wait"}]}`,
		"menu no name":    `{"name":"x","steps":[{"do":"menu"}]}`,
		"tree no file":    `{"name":"x","steps":[{"do":"tree"}]}`,
		"type no text":    `{"name":"x","steps":[{"do":"type","name":"a"}]}`,
		"bad chord":       `{"name":"x","steps":[{"do":"keys","keys":["meta+a"]}]}`,
		"bad key":         `{"name":"x","steps":[{"do":"keys","keys":["ctrl+banana"]}]}`,
		"upper case key":  `{"name":"x","steps":[{"do":"keys","keys":["Ctrl+A"]}]}`,
		"no keys":         `{"name":"x","steps":[{"do":"keys"}]}`,
		"file with path":  `{"name":"x","steps":[{"do":"shot","file":"../a"}]}`,
		"no file":         `{"name":"x","steps":[{"do":"shot"}]}`,
		"pause zero":      `{"name":"x","steps":[{"do":"pause","for":"0s"}]}`,
		"bad timeout":     `{"name":"x","steps":[{"do":"wait","name":"a","timeout":"soon"}]}`,
		"negative period": `{"name":"x","steps":[{"do":"wait","name":"a","timeout":"-1s"}]}`,
		"start no file":   `{"name":"x","steps":[{"do":"start","args":["serve"]}]}`,
		"start a path":    `{"name":"x","steps":[{"do":"start","file":"../fakesites"}]}`,
		"start an ending": `{"name":"x","steps":[{"do":"start","file":"Fakesites.EXE"}]}`,
		"env lower case":  `{"name":"x","env":{"path":"a"},"steps":[{"do":"shot","file":"a"}]}`,
		"env the app's":   `{"name":"x","env":{"REFLIB_DATA":"a"},"steps":[{"do":"shot","file":"a"}]}`,
	}
	for name, data := range cases {
		if _, err := ParseCheck([]byte(data)); err == nil {
			t.Errorf("%s: accepted %s", name, data)
		}
	}
}

func TestPlanFillsDefaultsInMilliseconds(t *testing.T) {
	c, err := ParseCheck([]byte(smoke))
	if err != nil {
		t.Fatal(err)
	}
	p := PlanOf(c, true, false)
	if !p.Record || p.Keep || p.Check != "smoke" {
		t.Fatalf("got %+v", p)
	}
	want := []PlanStep{
		{Do: "wait", Label: "wait Settings", Name: "Settings", Role: "button", TimeoutMs: 90_000},
		{Do: "shot", Label: "shot browse", File: "browse", TimeoutMs: 30_000},
	}
	for i, w := range want {
		if got := p.Steps[i]; got.Label != w.Label || got.TimeoutMs != w.TimeoutMs || got.Role != w.Role {
			t.Errorf("step %d: got %+v, want %+v", i, got, w)
		}
	}
	if s := p.Steps[5]; s.ForMs != 500 || s.Label != "let the video catch up" {
		t.Errorf("pause: got %+v", s)
	}
	data, err := p.Encode()
	if err != nil || !strings.Contains(string(data), `"timeoutMs": 90000`) {
		t.Fatalf("encoded %s, %v", data, err)
	}
}

func TestParseResultsWithAByteOrderMark(t *testing.T) {
	d, err := ParseDone(append(append([]byte{}, utf8BOM...), `{"ok":true,"video":"check.mkv"}`...))
	if err != nil || !d.OK || d.Video != "check.mkv" {
		t.Fatalf("got %+v, %v", d, err)
	}
	steps, err := ParseSteps([]byte("\xEF\xBB\xBF{\"step\":1,\"ok\":true}\r\n\r\n{\"step\":2,\"ok\":false,\"error\":\"not found\"}\n"))
	if err != nil || len(steps) != 2 || steps[1].Error != "not found" {
		t.Fatalf("got %+v, %v", steps, err)
	}
	if _, err := ParseSteps([]byte("{\"step\":1}\nnot json\n")); err == nil {
		t.Fatal("a broken line was accepted")
	}
}

func TestResultOK(t *testing.T) {
	ok := StepResult{OK: true}
	cases := []struct {
		r    Result
		want bool
	}{
		{Result{Done: Done{OK: true}, Steps: []StepResult{ok, ok}}, true},
		{Result{Done: Done{OK: false}, Steps: []StepResult{ok, ok}}, false},
		{Result{Done: Done{OK: true}, Steps: []StepResult{ok}}, false},
		{Result{Done: Done{OK: true}, Steps: []StepResult{ok, {}}}, false},
	}
	for i, c := range cases {
		if got := c.r.OK(2); got != c.want {
			t.Errorf("case %d: got %v", i, got)
		}
	}
}

// fakeSandbox plays the driver: on Start it reads the plan and, unless it
// is told to hang, writes a result for every step.
type fakeSandbox struct {
	hang, fail bool
	started    Setup
	stopped    int
}

func (f *fakeSandbox) Name() string { return "fake" }

func (f *fakeSandbox) Start(_ context.Context, s Setup) error {
	f.started = s
	if f.hang {
		return nil
	}
	return writeResults(s.Results.Host, f.fail)
}

func (f *fakeSandbox) Stop() error { f.stopped++; return nil }

func writeResults(dir string, fail bool) error {
	data, err := os.ReadFile(filepath.Join(dir, PlanFile))
	if err != nil {
		return err
	}
	var p Plan
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	var lines []string
	for i, s := range p.Steps {
		b, _ := json.Marshal(StepResult{Step: i + 1, Do: s.Do, Label: s.Label, OK: !fail || i != 1})
		lines = append(lines, string(b))
	}
	if err := os.WriteFile(filepath.Join(dir, StepsFile), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, DoneFile), []byte(`{"ok":true}`), 0o644)
}

func options(t *testing.T) Options {
	t.Helper()
	c, err := ParseCheck([]byte(smoke))
	if err != nil {
		t.Fatal(err)
	}
	return Options{
		Check:   c,
		Setup:   Setup{Results: Mount{Host: filepath.Join(t.TempDir(), "run"), Write: true}},
		Timeout: 2 * time.Second,
		Poll:    10 * time.Millisecond,
	}
}

func TestRunPassesAndStops(t *testing.T) {
	sb := &fakeSandbox{}
	res, err := Run(context.Background(), sb, options(t))
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK(9) || sb.stopped != 1 {
		t.Fatalf("ok %v, stopped %d", res.OK(9), sb.stopped)
	}
}

func TestRunReportsAFailedStep(t *testing.T) {
	res, err := Run(context.Background(), &fakeSandbox{fail: true}, options(t))
	if err != nil {
		t.Fatal(err)
	}
	if res.OK(9) || res.Steps[1].OK {
		t.Fatalf("got %+v", res.Steps)
	}
}

func TestRunTimesOutAndStops(t *testing.T) {
	o := options(t)
	o.Timeout = 50 * time.Millisecond
	o.Keep = true
	sb := &fakeSandbox{hang: true}
	_, err := Run(context.Background(), sb, o)
	if !errors.Is(err, ErrTimedOut) || sb.stopped != 1 {
		t.Fatalf("err %v, stopped %d", err, sb.stopped)
	}
}

func TestRunKeepsTheSandboxWhenAsked(t *testing.T) {
	o := options(t)
	o.Keep = true
	sb := &fakeSandbox{}
	if _, err := Run(context.Background(), sb, o); err != nil {
		t.Fatal(err)
	}
	if sb.stopped != 0 {
		t.Fatalf("stopped %d times", sb.stopped)
	}
}

func TestRunRefusesAUsedOrReadOnlyResultsFolder(t *testing.T) {
	o := options(t)
	if _, err := Run(context.Background(), &fakeSandbox{}, o); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(context.Background(), &fakeSandbox{}, o); err == nil {
		t.Fatal("a used results folder was accepted")
	}
	o = options(t)
	o.Setup.Results.Write = false
	if _, err := Run(context.Background(), &fakeSandbox{}, o); err == nil {
		t.Fatal("a read-only results folder was accepted")
	}
}

const market = `{
  "name": "market",
  "steps": [
    {"do": "serve", "dir": "first"},
    {"do": "type", "name": "Address", "role": "edit", "text": "${address}"},
    {"do": "type", "name": "Key", "text": "key ${key}, again ${key}"},
    {"do": "invoke", "name": "Updates", "role": "radio"}
  ]
}`

func TestServeStepsAndValues(t *testing.T) {
	c, err := ParseCheck([]byte(market))
	if err != nil {
		t.Fatal(err)
	}
	if !c.NeedsFixture() {
		t.Fatal("a check that serves was said to need no fixture")
	}
	if _, err := c.With(map[string]string{"address": "http://127.0.0.1:8791/"}); err == nil {
		t.Fatal("a value missing from vars.json was accepted")
	}
	filled, err := c.With(map[string]string{"address": "http://127.0.0.1:8791/", "key": "K+/="})
	if err != nil {
		t.Fatal(err)
	}
	if filled.Steps[1].Text != "http://127.0.0.1:8791/" || filled.Steps[2].Text != "key K+/=, again K+/=" {
		t.Fatalf("got %+v", filled.Steps)
	}
	if c.Steps[1].Text != "${address}" {
		t.Fatal("With changed the check it was given")
	}
	p := PlanOf(filled, false, false)
	if p.Serve != ServeAddress || p.Steps[0].Dir != "first" || p.Steps[0].Label != "serve first" {
		t.Fatalf("got %+v", p)
	}
}

const sites = `{
  "name": "sites",
  "env": {"TOOL_HOST": "127.0.0.1"},
  "steps": [
    {"do": "start", "file": "fakesites", "args": ["serve", "-addr", "127.0.0.1:8790"]},
    {"do": "wait", "name": "${toast}", "role": "text"}
  ]
}`

// A start step and a value in a name need a fixture; the plan carries the
// program, its arguments and the check's environment.
func TestStartStepsEnvAndNamedValues(t *testing.T) {
	c, err := ParseCheck([]byte(sites))
	if err != nil {
		t.Fatal(err)
	}
	if !c.NeedsFixture() {
		t.Fatal("a check that starts a program was said to need no fixture")
	}
	if _, err := c.With(map[string]string{}); err == nil {
		t.Fatal("a name's value missing from vars.json was accepted")
	}
	filled, err := c.With(map[string]string{"toast": "Dead: 3"})
	if err != nil {
		t.Fatal(err)
	}
	p := PlanOf(filled, false, false)
	if p.Env["TOOL_HOST"] != "127.0.0.1" || p.Steps[1].Name != "Dead: 3" {
		t.Fatalf("got %+v", p)
	}
	s := p.Steps[0]
	if s.Do != DoStart || s.File != "fakesites" || len(s.Args) != 3 || s.Label != "start fakesites" {
		t.Fatalf("got %+v", s)
	}
	if PlanOf(mustParse(t, smoke), false, false).Env == nil {
		t.Fatal("a check without env gave the driver no object")
	}
}

func mustParse(t *testing.T, data string) Check {
	t.Helper()
	c, err := ParseCheck([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestServeRefusesAFolderOutsideTheFixture(t *testing.T) {
	for _, dir := range []string{"", "../x", `a\b`, "Big"} {
		data := `{"name":"x","steps":[{"do":"serve","dir":"` + strings.ReplaceAll(dir, `\`, `\\`) + `"}]}`
		if _, err := ParseCheck([]byte(data)); err == nil {
			t.Errorf("serve %q was accepted", dir)
		}
	}
}

func TestSmokeNeedsNoFixture(t *testing.T) {
	c, err := ParseCheck([]byte(smoke))
	if err != nil {
		t.Fatal(err)
	}
	if c.NeedsFixture() {
		t.Fatal("smoke was said to need a fixture")
	}
}

func TestReadVars(t *testing.T) {
	dir := t.TempDir()
	vars, err := ReadVars(dir)
	if err != nil || len(vars) != 0 {
		t.Fatalf("a fixture without vars.json: %v, %v", vars, err)
	}
	if err := os.WriteFile(filepath.Join(dir, VarsFile), []byte(`{"key":"abc"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if vars, err = ReadVars(dir); err != nil || vars["key"] != "abc" {
		t.Fatalf("got %v, %v", vars, err)
	}
	if err := os.WriteFile(filepath.Join(dir, VarsFile), []byte(`{"key":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadVars(dir); err == nil {
		t.Fatal("a value that is no string was accepted")
	}
}
