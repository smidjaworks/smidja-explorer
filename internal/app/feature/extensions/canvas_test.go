package extensions

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/canvas"

	c "reflib/internal/contracts"
)

// inlineView is a view with an inline canvas.
const inlineView = `{"id":"cmp","blocks":[{"type":"canvas","id":"k","html":"<head></head><p>hi there</p>",` +
	`"data":{"item":"m1"}}]}`

// A canvas that names a src of its own does not get it: the frame loads
// from the app's route alone.
func TestACanvasNamingItsOwnSrcLoadsFromTheApp(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	scriptView(r.fake, strings.Replace(inlineView, `"data":`, `"src":"https://evil.example/x.html","data":`, 1))
	shown, err := r.x.ShowPlace(tctx, api.ExtensionShowPlace{Extension: r.id, Place: manifest().Places[0].ID, File: int64(r.files[0])})
	must(t, err)
	if view := string(shown.View); shown.Failure != "" || strings.Contains(view, "evil.example") || !strings.Contains(view, `"src":"/ext/fake/canvas/`) {
		t.Fatalf("shown %+v", shown)
	}
}

// canvasPart is the find rig's viewer part shown for its first file with
// view, and the src of its first canvas.
func canvasPart(t *testing.T, r *findRig, view string) (shown api.ExtensionShown, src string) {
	t.Helper()
	scriptView(r.fake, view)
	shown, err := r.x.ShowPlace(tctx, api.ExtensionShowPlace{Extension: r.id, Place: manifest().Places[0].ID, File: int64(r.files[0])})
	must(t, err)
	if shown.Shown == "" {
		t.Fatalf("not shown: %+v", shown)
	}
	var v struct {
		Blocks []struct {
			Type, Src, HTML string
			Height          int
		}
	}
	must(t, json.Unmarshal(shown.View, &v))
	for _, b := range v.Blocks {
		if b.Type == "canvas" {
			if b.HTML != "" {
				t.Fatalf("the window was handed the inline html: %s", shown.View)
			}
			return shown, b.Src
		}
	}
	return shown, ""
}

// written is an answer as internal/app writes it to the webview.
func written(a Answer) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	for _, h := range a.Headers {
		w.Header().Set(h.Name, h.Value)
	}
	w.WriteHeader(a.Status)
	_, _ = w.Write(a.Body)
	return w
}

// get asks the canvas's route for path as the webview would.
func get(r *findRig, path string) *httptest.ResponseRecorder {
	return written(r.x.Canvas(tctx, http.MethodGet, path, "http://wails.localhost"))
}

// An inline canvas is served from a token the app made, never from where
// its tool says, with the tokens and the app's lines first and the policy
// on the answer; gone with the view, and with the extension switched off.
func TestAnInlineCanvasIsServedFromItsToken(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	r.x.CanvasTokens = ":root{--panel:#fff}"
	shown, src := canvasPart(t, r, inlineView)
	if !strings.HasPrefix(src, "/ext/"+r.id+"/canvas/") || strings.Contains(string(shown.View), "evil") || strings.Contains(string(shown.View), "hi there") {
		t.Fatalf("the canvas's src %q in %s", src, shown.View)
	}
	w := get(r, src)
	body, csp := w.Body.String(), w.Header().Get("Content-Security-Policy")
	if w.Code != http.StatusOK || !strings.Contains(body, "<p>hi there</p>") || !strings.Contains(body, ":root{--panel:#fff}") || !strings.Contains(body, `data-smidja="app"`) {
		t.Fatalf("the document: %d %s", w.Code, body)
	}
	if !strings.Contains(csp, "script-src http://wails.localhost"+src+" 'unsafe-inline'") || !strings.Contains(csp, "connect-src 'none'") || !strings.Contains(csp, "sandbox allow-scripts") {
		t.Fatalf("the policy: %s", csp)
	}
	if ct := w.Header().Get("Content-Type"); ct != canvas.TypeHTML || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("the type %q", ct)
	}
	other := "/ext/" + r.id + "/canvas/0123456789abcdef0123456789abcdef/"
	for _, path := range []string{other, src + "more.js", "/ext/" + r.id + "/component/dial/", "/ext/other/canvas/" + src[len(src)-33:]} {
		if w := get(r, path); w.Code != http.StatusNotFound || w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: %d, policy %q", path, w.Code, w.Header().Get("Content-Security-Policy"))
		}
	}
	post := written(r.x.Canvas(tctx, http.MethodPost, src, "http://wails.localhost"))
	if post.Code != http.StatusMethodNotAllowed {
		t.Errorf("a POST: %d", post.Code)
	}
	must(t, r.x.Switch(tctx, r.id, false))
	if w := get(r, src); w.Code != http.StatusNotFound {
		t.Errorf("served while the extension is off: %d", w.Code)
	}
}

// A view shown anew drops the inline documents of the one before; a place
// hidden serves none.
func TestAnInlineCanvasGoesWithItsView(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	_, first := canvasPart(t, r, inlineView)
	shown, second := canvasPart(t, r, inlineView)
	if first == second || get(r, first).Code != http.StatusNotFound || get(r, second).Code != http.StatusOK {
		t.Fatalf("the first %q %d, the second %q %d", first, get(r, first).Code, second, get(r, second).Code)
	}
	r.x.CloseDialog(shown.Shown)
	if w := get(r, second); w.Code != http.StatusNotFound {
		t.Errorf("served after its place was hidden: %d", w.Code)
	}
}

// A component's files come from beside its entry in the extension's
// folder, each of a type the route serves; nothing above the entry's
// folder, no other type, and the entry with the app's lines first.
func TestAComponentsFilesStayInItsFolder(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	dir := t.TempDir()
	write := func(name, text string) {
		must(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755))
		must(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
	}
	write("ui/timer/index.html", "<html><head></head><body>timer</body></html>")
	write("ui/timer/app.js", "run()")
	write("ui/timer/img/a.png", "png")
	write("ui/timer/notes.exe", "no")
	write("ui/secret.js", "above")
	write("extension.json", "{}")
	m, err := json.Marshal(extensions.Manifest{ID: "timer", Components: []extensions.Component{{ID: "timer", Entry: "ui/timer/index.html"}}})
	must(t, err)
	e := c.Extension{ID: "timer", Path: dir, Manifest: m}
	served := map[string]string{"": "timer</body>", "app.js": "run()", "img/a.png": "png", "index.html": `data-smidja="app"`}
	for file, want := range served {
		body, kind, err := r.x.componentFile(tctx, e, canvas.Target{Extension: "timer", Component: "timer", File: file})
		if err != nil || !bytes.Contains(body, []byte(want)) || kind == "" {
			t.Errorf("%q: %q %q %v", file, body, kind, err)
		}
	}
	if body, _, _ := r.x.componentFile(tctx, e, canvas.Target{Extension: "timer", Component: "timer"}); !bytes.Contains(body, []byte(`data-smidja="app"`)) {
		t.Errorf("the entry without the app's lines: %s", body)
	}
	for _, file := range []string{"../secret.js", "../../extension.json", "notes.exe", "missing.js", "img"} {
		if body, _, err := r.x.componentFile(tctx, e, canvas.Target{Extension: "timer", Component: "timer", File: file}); err == nil {
			t.Errorf("%q is served: %q", file, body)
		}
	}
	if _, _, err := r.x.componentFile(tctx, e, canvas.Target{Extension: "timer", Component: "other"}); err == nil {
		t.Error("a component the manifest lacks is served")
	}
	e.Path = ""
	if _, _, err := r.x.componentFile(tctx, e, canvas.Target{Extension: "timer", Component: "timer"}); err == nil {
		t.Error("a component is served for an extension with no folder")
	}
}

// A canvas of a component is placed at its component's address with the
// manifest's height; a block's own height stays.
func TestPlaceCanvases(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	e, err := r.lib.Extension(tctx, r.id)
	must(t, err)
	m := r.x.manifestOf(e)
	m.Components = []extensions.Component{{ID: "dial", Entry: "dial/index.html", Height: 420}}
	d := &dialog{ext: r.id, in: "viewer"}
	env := r.x.placeEnv(tctx, d, nil).env
	if len(env.Components) != 0 || !env.InlineHTML {
		t.Fatalf("a tool added by address has no folder to serve components from: %+v", env)
	}
	raw := `{"id":"v","blocks":[{"type":"canvas","component":"dial"},{"type":"canvas","component":"dial","height":100}]}`
	env.Components = []string{"dial"}
	v, _, err := blocks.Check([]byte(raw), env)
	must(t, err)
	if inline := placeCanvases(r.id, m, v.Blocks); len(inline) != 0 {
		t.Fatalf("inline documents of components: %v", inline)
	}
	b, err := json.Marshal(v)
	must(t, err)
	want := `"src":"/ext/` + r.id + `/component/dial/"`
	if strings.Count(string(b), want) != 2 || !strings.Contains(string(b), `"height":420`) || !strings.Contains(string(b), `"height":100`) {
		t.Fatalf("placed: %s", b)
	}
}

// A press's reply hands its data to the place's canvases.
func TestAnActionsDataIsHandedOn(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	shown, _ := canvasPart(t, r, inlineView)
	act(r.fake, `{"data":{"step":2}}`)
	out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown.Shown, View: "cmp", Action: "next"})
	must(t, err)
	if string(out.Data) != `{"step":2}` || out.Failure != "" {
		t.Fatalf("the reply %+v", out)
	}
}

// The log's hooks of the calls logged for the rig's extension, oldest first.
func loggedHooks(r *findRig) []string {
	var out []string
	for _, l := range r.log.Latest() {
		if strings.HasPrefix(l.Hook, "bridge.") {
			out = append(out, l.Hook+"="+l.Result)
		}
	}
	slices.Reverse(out)
	return out
}

// A view naming a component whose entry is not in the extension's folder
// is not drawn, and says which; one whose entry is there is.
func TestAMissingComponentIsNamed(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	dir := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(dir, "ui", "timer"), 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "ui", "timer", "index.html"), []byte("<p>timer</p>"), 0o644))
	p := placed{
		e: c.Extension{ID: "timer", Path: dir},
		m: extensions.Manifest{Components: []extensions.Component{
			{ID: "timer", Entry: "ui/timer/index.html"}, {ID: "gone", Entry: "ui/gone/index.html"}, {ID: "tool", Entry: "ui/timer/run.exe"},
		}},
	}
	check := func(component string) error {
		raw := `{"id":"v","blocks":[{"type":"canvas","component":"` + component + `"}]}`
		v, _, err := blocks.Check([]byte(raw), blocks.Env{Place: blocks.PlaceTab, Components: []string{"timer", "gone", "tool"}})
		must(t, err)
		return r.x.componentsThere(tctx, p, v.Blocks)
	}
	if err := check("timer"); err != nil {
		t.Fatalf("a component that is there: %v", err)
	}
	for _, id := range []string{"gone", "tool"} {
		var missing *MissingComponent
		if err := check(id); !errors.As(err, &missing) || missing.Component != id || missing.Entry == "" {
			t.Errorf("%s: %v", id, err)
		}
	}
}
