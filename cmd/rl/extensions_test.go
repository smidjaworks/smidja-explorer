package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reflib/internal/extensions"
	extcall "reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"
	"reflib/internal/instance"
	"reflib/internal/shape"
)

// A loaded machine's loopback is slow; a real tool keeps the protocol's
// times.
func init() {
	slow := 30 * time.Second
	checkTimeouts = map[string]time.Duration{extcall.Handshake: slow, extensions.HookSourceFind: slow, extensions.HookFilesCommand: slow, extensions.HookView: slow, extensions.HookAction: slow, extensions.HookCanvasCall: slow}
	for _, e := range extensions.Events() {
		checkTimeouts[e] = slow
	}
}

var twoExtensions = shape.Extensions{On: false, Extensions: []shape.Extension{
	{ID: "dead-links", Name: "Dead links", Version: "1.0.0", Form: "folder", FullPath: `C:\Tools\dead-links`, On: true, Reach: "reachable"},
	{ID: "lookup", Name: "Lookup", Version: "0.2.0", Form: "address", Address: "http://127.0.0.1:7890", Off: "failures", Reach: "failing", Failure: "error", FailureCode: "internal"},
}}

func TestExtensionsListPrintsOneALine(t *testing.T) {
	t.Parallel()
	code, out, errs, req := rlRun(t, shape.Reply{Shape: shape.Version, Data: twoExtensions}, "", "extensions", "list")
	if code != exitOK || req.Command != instance.CmdExtensions {
		t.Fatalf("exit %d, request %+v: %s", code, req, errs)
	}
	want := "dead-links\ton\treachable\t1.0.0\tDead links\tC:\\Tools\\dead-links\n" +
		"lookup\toff failures\tfailing error internal\t0.2.0\tLookup\thttp://127.0.0.1:7890\n"
	if out != want || !strings.Contains(errs, "switched off") {
		t.Fatalf("printed %q, said %q", out, errs)
	}
}

func TestExtensionsOffNamesOneOrAll(t *testing.T) {
	t.Parallel()
	_, _, _, req := rlRun(t, shape.Reply{Shape: shape.Version, Data: twoExtensions}, "", "extensions", "off", "lookup")
	if req.Command != instance.CmdExtensionsOff || req.Extension != "lookup" {
		t.Fatalf("request %+v", req)
	}
	_, _, _, req = rlRun(t, shape.Reply{Shape: shape.Version, Data: twoExtensions}, "", "extensions", "on")
	if req.Command != instance.CmdExtensionsOn || req.Extension != "" {
		t.Fatalf("request %+v", req)
	}
}

// rl run by a tool during a call hands the call's ID on with its request.
func TestTheCallOfSMIDJACALLIsHandedOn(t *testing.T) {
	t.Parallel()
	r, got := fakeCommands(t, shape.Reply{Shape: shape.Version, Data: shape.Write{Files: 1, Tags: []string{"cat"}, Changed: 1}})
	r.call = "call-1"
	var out, errs bytes.Buffer
	if code := run([]string{"tag", "add", "cat", "a.png"}, strings.NewReader(""), &out, &errs, r); code != exitOK {
		t.Fatalf("exit %d: %s", code, errs.String())
	}
	if req := <-got; req.Call != "call-1" {
		t.Fatalf("request %+v", req)
	}
}

// check runs rl extension check and reads its --json.
func check(t *testing.T, args ...string) (int, shape.Checks, string) {
	t.Helper()
	var out, errs bytes.Buffer
	code := run(append([]string{"extension", "check", "--json"}, args...), strings.NewReader(""), &out, &errs, reach{})
	var rep struct {
		Shape int          `json:"shape"`
		Data  shape.Checks `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil || rep.Shape != shape.Version {
		t.Fatalf("printed %q: %v (%s)", out.String(), err, errs.String())
	}
	return code, rep.Data, errs.String()
}

// asking is the fake's manifest asking for what its hook points, command
// and place need.
func asking() extensions.Manifest {
	m := exttest.Manifest()
	m.Permissions = []string{
		extensions.PermFacts, extensions.PermClaim, extensions.PermCommand, "ui.viewer",
		extensions.PermEventsFiles, extensions.PermEventsTags,
	}
	return m
}

func TestCheckPassesTheFakeAtItsAddress(t *testing.T) {
	t.Parallel()
	f := exttest.New()
	f.SetManifest(asking())
	address := f.Serve(t)
	code, got, errs := check(t, strings.TrimPrefix(address, "http://"), "--key", exttest.DefaultKey)
	if code != exitOK || !got.Passed || len(got.Checks) < 5 {
		t.Fatalf("exit %d, %+v: %s", code, got, errs)
	}
	for _, ch := range got.Checks {
		if ch.Status == "fail" {
			t.Errorf("failed %+v", ch)
		}
	}
}

func TestCheckFailsABrokenToolAndExitsOne(t *testing.T) {
	t.Parallel()
	f := exttest.New()
	f.SetManifest(asking())
	f.Script(extensions.HookSourceFind, exttest.Script{Status: 500})
	code, got, errs := check(t, f.Serve(t), "--key", exttest.DefaultKey)
	if code != exitFailed || got.Passed || !strings.Contains(errs, "failed") {
		t.Fatalf("exit %d, %+v: %s", code, got, errs)
	}
	if !hasCheck(got, "hook", extensions.HookSourceFind, "fail") {
		t.Fatalf("source.find not failed: %+v", got.Checks)
	}
}

func TestCheckOfAFolderReportsItsFindings(t *testing.T) {
	t.Parallel()
	good := folderWith(t, asking())
	if code, got, errs := check(t, good); code != exitOK || !hasCheck(got, "manifest", "", "pass") {
		t.Fatalf("exit %d, %+v: %s", code, got, errs)
	}
	m := asking()
	m.Commands[0].Hook = "not.served"
	code, got, _ := check(t, folderWith(t, m))
	if code != exitFailed || len(got.Checks) == 0 || got.Checks[0].Check != "manifest" || got.Checks[0].Status != "fail" {
		t.Fatalf("exit %d, %+v", code, got)
	}
}

// A folder with --address holds what its tool serves to the file: one
// asking more than the file is a failure.
func TestCheckHoldsTheServedManifestToTheFolder(t *testing.T) {
	t.Parallel()
	file, served := asking(), asking()
	served.Permissions = append(served.Permissions, extensions.PermPath)
	f := exttest.New()
	f.SetManifest(served)
	code, got, _ := check(t, folderWith(t, file), "--address", f.Serve(t), "--key", exttest.DefaultKey)
	if code != exitFailed || !hasCode(got, extensions.CodeServedAsksMore) {
		t.Fatalf("exit %d, %+v", code, got.Checks)
	}
}

func hasCheck(got shape.Checks, check, hook, status string) bool {
	for _, ch := range got.Checks {
		if ch.Check == check && ch.Hook == hook && ch.Status == status {
			return true
		}
	}
	return false
}

func hasCode(got shape.Checks, code string) bool {
	for _, ch := range got.Checks {
		if ch.Code == code && ch.Status == "fail" {
			return true
		}
	}
	return false
}

// folderWith is a folder holding m as its extension.json.
func folderWith(t *testing.T, m extensions.Manifest) string {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range map[string][]byte{"extension.json": b} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range m.Components {
		entry := filepath.Join(dir, filepath.FromSlash(c.Entry))
		if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(entry, []byte("<!doctype html>"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
