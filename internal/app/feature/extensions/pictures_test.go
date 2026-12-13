package extensions

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions/blocks"
)

// pictureSVG is the picture of the tests' image blocks.
const pictureSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"><rect width="40" height="20"/></svg>`

// imageBlock is an image block of svg, clickable as map, with a hotspot.
func imageBlock(svg string) string {
	return `{"type":"image","id":"pic","mime":"image/svg+xml","width":40,"height":20,"alt":"A map","clickable":"map",` +
		`"hotspots":[{"shape":"rect","coords":[0,0,10,10],"label":"Spot","action":"spot"}],` +
		`"data":"` + base64.StdEncoding.EncodeToString([]byte(svg)) + `"}`
}

// srcOf is the address of the one image of a view or a block as the UI
// got it, which carries no data.
func srcOf(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	if strings.Contains(string(raw), `"data"`) {
		t.Fatalf("the UI was handed an image's bytes: %s", raw)
	}
	_, rest, ok := strings.Cut(string(raw), `"src":"`)
	src, _, _ := strings.Cut(rest, `"`)
	if !ok || src == "" {
		t.Fatalf("no address in %s", raw)
	}
	return src
}

// fetched asks the picture route for path.
func fetched(r *rig, path string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	r.x.ServePicture(w, req)
	return w
}

// An image's bytes stay in Go: the UI is handed an address of the app's,
// good while the view is kept, for that extension and that picture only;
// a patch's image gets its own; once the dialog closes, the address is
// gone.
func TestAnImageIsServedFromTheViewKept(t *testing.T) {
	t.Parallel()
	r, f, dialog := openDialog(t, `{"view":{"id":"v","blocks":[`+imageBlock(pictureSVG)+`]}}`)
	d, err := r.x.Dialog(dialog)
	must(t, err)
	src := srcOf(t, d.View)
	if !strings.HasPrefix(src, api.RouteExtension+d.Extension+"/image/"+dialog+".") {
		t.Fatalf("address %q", src)
	}
	got := fetched(r, src)
	if got.Code != http.StatusOK || got.Body.String() != pictureSVG || got.Header().Get("Content-Type") != "image/svg+xml" ||
		got.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(got.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("served %d %q %v", got.Code, got.Body.String(), got.Header())
	}
	if again := fetched(r, src, "If-None-Match", got.Header().Get("ETag")); again.Code != http.StatusNotModified || again.Body.Len() != 0 {
		t.Errorf("asked again: %d", again.Code)
	}
	other := strings.Replace(src, "/"+d.Extension+"/", "/another/", 1)
	for _, bad := range []string{other, src + "0", strings.TrimSuffix(src, src[len(src)-4:]), api.RouteExtension + d.Extension + "/image/", "/ext/"} {
		if w := fetched(r, bad); w.Code != http.StatusNotFound {
			t.Errorf("%s answered %d", bad, w.Code)
		}
	}

	changed := strings.Replace(pictureSVG, `width="40" height="20"/>`, `width="20" height="20"/>`, 1)
	act(f, `{"patch":[{"id":"pic","block":`+imageBlock(changed)+`}]}`)
	out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: dialog, View: "v", Action: "spot", Values: map[string]any{"spot": 0}})
	must(t, err)
	if len(out.Patch) != 1 {
		t.Fatalf("the patch %+v", out)
	}
	patched := srcOf(t, out.Patch[0].Block)
	if patched == src || fetched(r, patched).Body.String() != changed || fetched(r, src).Code != http.StatusNotFound {
		t.Errorf("after the patch: %q, the old one %d", patched, fetched(r, src).Code)
	}
	r.x.CloseDialog(dialog)
	if w := fetched(r, patched); w.Code != http.StatusNotFound {
		t.Errorf("after the dialog closed: %d", w.Code)
	}
}

// A press's point reaches the tool only for the clickable of an image of
// the view, inside the picture.
func TestAPointIsSentForAClickableImageOnly(t *testing.T) {
	t.Parallel()
	view := `{"view":{"id":"v","blocks":[{"type":"card","id":"c","blocks":[` + imageBlock(pictureSVG) + `]}]}}`
	r, f, dialog := openDialog(t, view)
	press := func(action string, x, y float64) {
		t.Helper()
		_, err := r.x.Act(tctx, api.ExtensionAct{Dialog: dialog, View: "v", Action: action, Point: &api.ExtensionPoint{X: x, Y: y}})
		must(t, err)
	}
	press("map", 12.5, 7)
	press("spot", 1, 1)  // a hotspot's action: no point
	press("map", 41, 7)  // outside the picture
	press("map", 12, -1) // outside the picture
	sent := actions(t, f)
	if len(sent) != 4 {
		t.Fatalf("%d actions sent", len(sent))
	}
	if p := sent[0].Point; p == nil || p.X != 12.5 || p.Y != 7 {
		t.Errorf("the point sent: %+v", p)
	}
	for i, a := range sent[1:] {
		if a.Point != nil {
			t.Errorf("press %d sent the point %+v", i+1, a.Point)
		}
	}
}

func TestPointInWalksTheGroups(t *testing.T) {
	t.Parallel()
	img := &blocks.Image{Width: 10, Height: 10, Clickable: "go"}
	bs := []blocks.Block{&blocks.Section{Blocks: []blocks.Block{&blocks.Text{}, img}}}
	if p := pointIn(bs, api.ExtensionAct{Action: "go", Point: &api.ExtensionPoint{X: 10, Y: 0}}); p == nil || p.X != 10 {
		t.Errorf("inside a section: %+v", p)
	}
	if p := pointIn(bs, api.ExtensionAct{Action: "go"}); p != nil {
		t.Errorf("no point given: %+v", p)
	}
}
