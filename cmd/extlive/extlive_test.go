package main

import (
	"bytes"
	"encoding/json"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/extensions"
)

// ask calls the tool as the app does: the whole envelope, the key.
func ask[T any](t *testing.T, url, key, hook string, data T) (status int, body []byte) {
	t.Helper()
	req := extensions.Request[T]{
		Protocol: extensions.Protocol,
		App:      extensions.App{ID: "explorer", Name: "smidja explorer", Version: "1.0.0", Profile: 1},
		Call:     extensions.Call{ID: "call-1", Hook: hook, Attempt: 1, At: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)},
		Language: "en",
		Data:     data,
	}
	sent, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url+"/hooks/"+hook, bytes.NewReader(sent))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("X-Smidja-Key", key)
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(res.Body); err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, buf.Bytes()
}

func serveTool(t *testing.T) string {
	t.Helper()
	tl, err := newTool(kitPlaces, "key")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(tl)
	t.Cleanup(srv.Close)
	return srv.URL
}

// The tool answers each place's view and each press's toast, and refuses
// a call without the app's key.
func TestTheToolAnswersItsPlaces(t *testing.T) {
	url := serveTool(t)
	for place, id := range map[string]string{"board": "board", "prefs": "prefs"} {
		_, body := ask(t, url, "key", extensions.HookView, extensions.ViewRequest{Place: place, Why: extensions.WhyShown})
		var got extensions.Reply[struct {
			ID string `json:"id"`
		}]
		if err := json.Unmarshal(body, &got); err != nil || got.OK == nil || got.OK.ID != id {
			t.Errorf("the view of %s: %s", place, body)
		}
	}
	for action, text := range pressed {
		_, body := ask(t, url, "key", extensions.HookAction, extensions.ActionRequest{Place: "tab", View: "board", Action: action})
		var got extensions.Reply[extensions.ActionReply]
		if err := json.Unmarshal(body, &got); err != nil || got.OK == nil || got.OK.Toast == nil || got.OK.Toast.Text != text {
			t.Errorf("the press %s: %s", action, body)
		}
	}
	if status, _ := ask(t, url, "another", extensions.HookView, extensions.ViewRequest{Place: "board", Why: extensions.WhyShown}); status != http.StatusUnauthorized {
		t.Errorf("a call with another key got %d", status)
	}
}

// What the tool does not serve, does not know or cannot read is an error
// of the protocol, never a view.
func TestTheToolSaysWhatItRefuses(t *testing.T) {
	url := serveTool(t)
	cases := []struct {
		hook string
		data any
		want extensions.ErrorCode
	}{
		{extensions.HookSourceFind, struct{}{}, extensions.CodeUnsupported},
		{extensions.HookView, extensions.ViewRequest{Place: "elsewhere", Why: extensions.WhyShown}, extensions.CodeNotFound},
		{extensions.HookAction, extensions.ActionRequest{Place: "tab", View: "board", Action: "other"}, extensions.CodeNotFound},
		{extensions.HookView, struct{}{}, extensions.CodeInvalid},
	}
	for _, c := range cases {
		_, body := ask(t, url, "key", c.hook, c.data)
		var got extensions.Reply[json.RawMessage]
		if err := json.Unmarshal(body, &got); err != nil || got.Error == nil || got.Error.Code != c.want {
			t.Errorf("%s with %v: %s, want the error %s", c.hook, c.data, body, c.want)
		}
	}
}

// The manifest the tool serves has no run; the one packed starts the tool
// with serve, and every place has a view the app draws whole.
func TestPlacesFilesHoldTheToolAndItsRun(t *testing.T) {
	tl, err := newTool(kitPlaces, "")
	if err != nil {
		t.Fatal(err)
	}
	var served map[string]json.RawMessage
	if err := json.Unmarshal(tl.manifest, &served); err != nil {
		t.Fatal(err)
	}
	if _, has := served["run"]; has || served["$schema"] != nil || served["id"] == nil {
		t.Fatalf("served %s", tl.manifest)
	}
	files, err := kitFiles(kitPlaces, program{system: "windows-amd64", name: "extlive.exe", data: []byte("the tool")})
	if err != nil {
		t.Fatal(err)
	}
	var packed struct {
		Run struct {
			Runtime string            `json:"runtime"`
			Entry   map[string]string `json:"entry"`
			Args    []string          `json:"args"`
		} `json:"run"`
	}
	if err := json.Unmarshal(files[manifestFile], &packed); err != nil {
		t.Fatal(err)
	}
	if packed.Run.Runtime != "exe" || packed.Run.Entry["windows-amd64"] != "bin/extlive.exe" ||
		!slices.Equal(packed.Run.Args, []string{"serve", "--port", "{port}", "--kit", "places"}) {
		t.Fatalf("packed %s", files[manifestFile])
	}
	for _, want := range []string{"bin/extlive.exe", "views/board.json", "views/prefs.json"} {
		if _, ok := files[want]; !ok {
			t.Errorf("the package lacks %s", want)
		}
	}
}

func TestPicturesAreNeverTheSame(t *testing.T) {
	c := color.RGBA{1, 2, 3, 255}
	a, err := picture(c, "s", 0)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := picture(c, "s", 1)
	other, _ := picture(c, "a", 0)
	if bytes.Equal(a, b) || bytes.Equal(a, other) {
		t.Fatal("two pictures are the same")
	}
	dir := t.TempDir()
	if err := pictures([]string{"-out", dir, "-n", "3", "-prefix", "a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a0003.png")); err != nil {
		t.Fatal(err)
	}
}

// copy makes the folder and every folder of it; a value added to vars.json
// leaves what another tool wrote.
func TestCopyAndVars(t *testing.T) {
	from, to := t.TempDir(), filepath.Join(t.TempDir(), "Refs")
	if err := writeFile(filepath.Join(from, "studies", "s0001.png"), []byte("picture")); err != nil {
		t.Fatal(err)
	}
	files, err := copyTree(from, to)
	if err != nil || files != 1 {
		t.Fatalf("copied %d: %v", files, err)
	}
	if data, err := os.ReadFile(filepath.Join(to, "studies", "s0001.png")); err != nil || string(data) != "picture" {
		t.Fatalf("got %q, %v", data, err)
	}
	dir := t.TempDir()
	if err := addVars(dir, map[string]string{"package": "p"}); err != nil {
		t.Fatal(err)
	}
	if err := addVars(dir, map[string]string{"places": "q"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "vars.json"))
	var vars map[string]string
	if err != nil || json.Unmarshal(data, &vars) != nil || vars["package"] != "p" || vars["places"] != "q" {
		t.Fatalf("got %s, %v", data, err)
	}
}
