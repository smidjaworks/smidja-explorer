package main

import (
	"encoding/json"
	"net"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/extensions"
	"reflib/internal/extensions/canvas"
	"reflib/internal/extensions/fixture"
)

// serveFrame is Frame check's tool with its trap open.
func serveFrame(t *testing.T) (string, *trap) {
	t.Helper()
	tl, err := newTool(kitFrame, "key")
	if err != nil {
		t.Fatal(err)
	}
	if tl.trap, err = openTrap([]string{"127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(tl)
	t.Cleanup(srv.Close)
	return srv.URL, tl.trap
}

// canvasCall is a component's call through the bridge, as the app sends it.
func canvasCall(t *testing.T, url, name string, payload any) extensions.Reply[json.RawMessage] {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	_, body := ask(t, url, "key", extensions.HookCanvasCall, extensions.CanvasCallRequest{Component: "isolation", Name: name, Payload: raw})
	var got extensions.Reply[json.RawMessage]
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("%s: %s", name, body)
	}
	return got
}

// verdictNow is the toast of Ask the trap at now.
func verdictNow(t *testing.T, tr *trap, now time.Time) string {
	t.Helper()
	text, ok := tr.verdict(actionVerdict, now)
	if !ok {
		t.Fatal("the verdict is not answered")
	}
	return text
}

var allLoaded = map[string]any{"ways": []string{"fetch", "navigate"}, "files": map[string]bool{"script": true, "style": true, "picture": true}}

// The component's run as the trap sees it: the addresses on begin, what it
// tried, that it goes; the verdict is the good one only once the trap has
// waited and nothing arrived, and each step left out is named.
func TestTheTrapSaysTheFrameHeldOnlyWhenAllWasDone(t *testing.T) {
	url, tr := serveFrame(t)
	if got := verdictNow(t, tr, time.Now()); !strings.Contains(got, "never reached its tool") {
		t.Errorf("before begin: %s", got)
	}
	begun := canvasCall(t, url, callBegin, struct{}{})
	var targets struct {
		Targets  []string `json:"targets"`
		Navigate string   `json:"navigate"`
	}
	if begun.OK == nil || json.Unmarshal(*begun.OK, &targets) != nil || len(targets.Targets) == 0 ||
		!strings.HasPrefix(targets.Targets[0], "http://127.0.0.1:") || !slices.Contains(targets.Targets, targets.Navigate) {
		t.Fatalf("begin: %+v", begun)
	}
	if got := verdictNow(t, tr, time.Now()); !strings.Contains(got, "did not say what it tried") {
		t.Errorf("before tried: %s", got)
	}
	canvasCall(t, url, callTried, allLoaded)
	if got := verdictNow(t, tr, time.Now()); !strings.Contains(got, "did not try to leave") {
		t.Errorf("before navigating: %s", got)
	}
	canvasCall(t, url, callNavigating, map[string]string{"to": targets.Navigate})
	if got := verdictNow(t, tr, time.Now()); !strings.HasPrefix(got, "Too early") {
		t.Errorf("at once: %s", got)
	}
	if got := verdictNow(t, tr, time.Now().Add(settle)); got != verdictOK {
		t.Errorf("after the wait: %s", got)
	}
}

// A file of the component's that did not load is named.
func TestTheTrapNamesTheFilesThatDidNotLoad(t *testing.T) {
	url, tr := serveFrame(t)
	canvasCall(t, url, callBegin, struct{}{})
	canvasCall(t, url, callTried, map[string]any{"ways": []string{}, "files": map[string]bool{"script": true}})
	if got := verdictNow(t, tr, time.Now()); got != "The component's own files did not all load: picture, style sheet." {
		t.Errorf("%s", got)
	}
}

// Any connection to an address of the trap fails the check, whatever was
// said before, and is named by its first line.
func TestAHitFailsTheCheck(t *testing.T) {
	url, tr := serveFrame(t)
	canvasCall(t, url, callBegin, struct{}{})
	canvasCall(t, url, callTried, allLoaded)
	canvasCall(t, url, callNavigating, struct{}{})
	conn, err := net.Dial("tcp", strings.TrimSuffix(strings.TrimPrefix(tr.targets[0], "http://"), "/"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("GET /image HTTP/1.1\r\n\r\n")); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	deadline := time.Now().Add(testkit.Patience)
	for {
		got := verdictNow(t, tr, time.Now().Add(settle))
		if strings.HasPrefix(got, "Requests reached the trap: 1,") && strings.Contains(got, "GET /image") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the hit is not counted: %s", got)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Places check serves no canvas.call; Frame check does, and refuses a name
// it does not know. Another action than the verdict is not found.
func TestCanvasCallIsFrameChecks(t *testing.T) {
	_, body := ask(t, serveTool(t), "key", extensions.HookCanvasCall, extensions.CanvasCallRequest{Component: "isolation", Name: callBegin})
	var refused extensions.Reply[json.RawMessage]
	if json.Unmarshal(body, &refused) != nil || refused.Error == nil || refused.Error.Code != extensions.CodeUnsupported {
		t.Errorf("Places check: %s", body)
	}
	url, _ := serveFrame(t)
	if got := canvasCall(t, url, "other", struct{}{}); got.Error == nil || got.Error.Code != extensions.CodeNotFound {
		t.Errorf("another name: %+v", got)
	}
	_, body = ask(t, url, "key", extensions.HookAction, extensions.ActionRequest{Place: "tab", View: "frame", Action: "press"})
	var other extensions.Reply[json.RawMessage]
	if json.Unmarshal(body, &other) != nil || other.Error == nil || other.Error.Code != extensions.CodeNotFound {
		t.Errorf("another action: %s", body)
	}
}

// Frame check's package holds its component as separate files, each one a
// file the canvas's route serves, its view draws the component, its run
// starts the tool as Frame check, and the app takes the package.
func TestFrameFilesHoldTheComponent(t *testing.T) {
	files, err := kitFiles(kitFrame, program{system: "windows-amd64", name: "extlive.exe", data: []byte("the tool")})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "frame.js", "frame.css", "mark.svg"} {
		name := "components/isolation/" + f
		if _, ok := files[name]; !ok {
			t.Errorf("the package lacks %s", name)
		}
		if _, ok := canvas.TypeOf(f); !ok {
			t.Errorf("%s is not served", f)
		}
	}
	entry := string(files["components/isolation/index.html"])
	for _, ref := range []string{`href="frame.css"`, `src="frame.js"`, `src="mark.svg"`} {
		if !strings.Contains(entry, ref) {
			t.Errorf("the entry does not load %s", ref)
		}
	}
	var packed struct {
		Hooks []string `json:"hooks"`
		Run   struct {
			Args []string `json:"args"`
		} `json:"run"`
	}
	if err := json.Unmarshal(files[manifestFile], &packed); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(packed.Run.Args, []string{"serve", "--port", "{port}", "--kit", "frame"}) || !slices.Contains(packed.Hooks, extensions.HookCanvasCall) {
		t.Errorf("packed %s", files[manifestFile])
	}
	if _, _, err := fixture.Pack(files); err != nil {
		t.Errorf("the app would refuse the package: %v", err)
	}
}

// The component's script names every call the trap answers and the
// press's id is the view's.
func TestTheComponentAndTheViewMatchTheTrap(t *testing.T) {
	files, err := kitFiles(kitFrame, program{system: "windows-amd64", name: "extlive.exe", data: nil})
	if err != nil {
		t.Fatal(err)
	}
	script := string(files["components/isolation/frame.js"])
	for _, name := range []string{callBegin, callTried, callNavigating} {
		if !strings.Contains(script, `ask("`+name+`"`) {
			t.Errorf("the script never calls %s", name)
		}
	}
	if !strings.Contains(string(files[viewFile("frame")]), `"id": "`+actionVerdict+`"`) {
		t.Errorf("the view has no %s", actionVerdict)
	}
}

// What of the app the component reached is named, a frame that reaches
// nothing passes.
func TestTheTrapNamesWhatTheFrameReached(t *testing.T) {
	url, tr := serveFrame(t)
	canvasCall(t, url, callBegin, struct{}{})
	canvasCall(t, url, callTried, map[string]any{
		"ways": []string{}, "files": map[string]bool{"script": true, "style": true, "picture": true},
		"reach": map[string]bool{"page": false, "webview": true, "storage": true},
	})
	if got := verdictNow(t, tr, time.Now()); got != "The component reaches what it must not: storage, webview." {
		t.Errorf("%s", got)
	}
}

// The trap's hosts are loopback first, then this computer's other
// addresses, none of them loopback again.
func TestTrapHostsStartWithLoopback(t *testing.T) {
	hosts := trapHosts()
	if hosts[0] != "127.0.0.1" {
		t.Fatalf("%v", hosts)
	}
	for _, h := range hosts[1:] {
		if ip := net.ParseIP(h); ip == nil || ip.IsLoopback() || ip.To4() == nil {
			t.Errorf("%s among %v", h, hosts)
		}
	}
}
