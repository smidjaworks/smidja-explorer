package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"

	c "reflib/internal/contracts"
)

// viewRequests are the view requests the fake got.
func viewRequests(t *testing.T, f *exttest.Fake) []extensions.ViewRequest {
	t.Helper()
	var out []extensions.ViewRequest
	for _, req := range f.Requests() {
		if req.Path == "/hooks/"+extensions.HookView {
			var got extensions.Request[extensions.ViewRequest]
			must(t, json.Unmarshal(req.Body, &got))
			out = append(out, got.Data)
		}
	}
	return out
}

// scriptView scripts the fake's view to answer the view ok.
func scriptView(f *exttest.Fake, ok string) {
	f.Script(extensions.HookView, exttest.Script{Reply: []byte(`{"protocol":1,"ok":` + ok + `}`)})
}

// The viewer's part: opened, the tool is asked with the file shown (given
// as granted, recorded in Sent) and its view kept; a file held back is not
// given; Find source online's run asks source.find about the file, keeps
// the answer and asks the place again with the view's state; Use this
// source keeps the claim.
func TestAViewerPartsRoundTrip(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5, "ui.viewer")
	place := manifest().Places[0].ID
	scriptView(r.fake, `{"id":"start","state":"s1","blocks":[{"type":"empty","title":"Not looked up yet"},`+
		`{"type":"actions","items":[{"id":"find","label":"Find source online","variant":"primary"}]}]}`)
	ask := api.ExtensionShowPlace{Extension: r.id, Place: place, File: int64(r.files[0]), Why: "shown", Width: 360, Theme: "dark"}
	shown, err := r.x.ShowPlace(tctx, ask)
	must(t, err)
	views := viewRequests(t, r.fake)
	if shown.Shown == "" || !strings.Contains(string(shown.View), `"start"`) || len(views) != 1 {
		t.Fatalf("shown %+v, %d asked", shown, len(views))
	}
	if v := views[0]; v.Place != place || v.Why != "shown" || v.Width != 360 || v.Theme != "dark" || v.File == nil || v.File.Ref != int64(r.files[0]) {
		t.Fatalf("view request %+v", v)
	}
	checkSent(t, r, r.files[0], r.files[1])
	held, err := r.x.ShowPlace(tctx, api.ExtensionShowPlace{Extension: r.id, Place: place, File: int64(r.files[1])})
	must(t, err)
	if !held.Held || held.Shown != "" || len(viewRequests(t, r.fake)) != 1 {
		t.Fatalf("a file held back: %+v", held)
	}
	findFromPart(t, r, place, shown.Shown)
}

// A view with a block this app does not know draws the rest (ADR 0072): the
// app's notice stands for that block, and the call did not fail.
func TestAViewWithABlockNotKnownDrawsTheRest(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, "ui.viewer")
	scriptView(r.fake, `{"id":"start","blocks":[{"type":"globe","id":"g","spin":true},{"type":"text","text":"The rest."}]}`)
	shown, err := r.x.ShowPlace(tctx, api.ExtensionShowPlace{Extension: r.id, Place: manifest().Places[0].ID, File: int64(r.files[0]), Why: "shown"})
	must(t, err)
	got := string(shown.View)
	if shown.Failure != "" || !strings.Contains(got, `"The rest."`) || !strings.Contains(got, `"code":"newer"`) || strings.Contains(got, "spin") {
		t.Fatalf("shown %+v, its view %s", shown, got)
	}
}

// findFromPart presses Find source online and Use this source in the part
// kept as shown.
func findFromPart(t *testing.T, r *findRig, place, shown string) {
	t.Helper()
	act(r.fake, `{"run":"source.find"}`)
	scriptView(r.fake, `{"id":"matches","blocks":[{"type":"text","text":"One match."}]}`)
	out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "start", Action: "find"})
	must(t, err)
	if !strings.Contains(string(out.View), `"matches"`) || out.Written.Claims != 1 || out.Failure != "" {
		t.Fatalf("the run %+v", out)
	}
	if _, ok := kept(t, r)[r.files[0]]; !ok || len(findRequests(r)) != 1 {
		t.Fatalf("source.find not asked: %d", len(findRequests(r)))
	}
	sentAct := actions(t, r.fake)[0]
	if sentAct.Place != place || !slices.Equal(sentAct.Refs, []int64{int64(r.files[0])}) || sentAct.State != "s1" {
		t.Fatalf("action %+v", sentAct)
	}
	if again := viewRequests(t, r.fake); len(again) != 2 || again[1].Why != "refresh" || again[1].State != "s1" {
		t.Fatalf("asked again %+v", again)
	}
	act(r.fake, `{"claims":{"ref":`+itoa(int(r.files[0]))+`,"claims":[{"postURL":"https://example.org/post/2","confidence":0.9}]},"toast":{"text":"Source saved"}}`)
	out, err = r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "matches", Action: "use", Values: map[string]any{"item": "m1"}})
	must(t, err)
	if out.Toast != "Source saved" || out.Failure != "" || len(out.Refused) != 0 {
		t.Fatalf("use %+v", out)
	}
	results, err := r.lib.ExtensionResultsFor(tctx, r.files[:1])
	must(t, err)
	if !slices.ContainsFunc(results[r.files[0]], func(res c.ExtensionResult) bool {
		return bytes.Contains(res.Payload, []byte("post/2"))
	}) {
		t.Errorf("the claim of Use this source is not kept: %+v", results)
	}
}

// An ask its caller gave up after the tool answered (a press goes by the
// view before) keeps nothing: the view before stays, its press goes on.
func TestAnAskGivenUpLeavesTheViewBefore(t *testing.T) {
	t.Parallel()
	ds := &dialogs{}
	kept := func(id string) *dialog {
		d := &dialog{id: id, key: "place", ext: "x"}
		d.ctx, d.cancel = context.WithCancel(t.Context())
		return d
	}
	before := kept("before")
	if !ds.keep(before) {
		t.Fatal("the view before is not kept")
	}
	caller, giveUp := context.WithCancel(t.Context())
	ctx, a, done := ds.ask(caller, "x", "place")
	defer done()
	giveUp()
	late := kept("late")
	if ds.keepAsked(ctx, late, a) || !late.closed() {
		t.Error("the answer of an ask given up is kept")
	}
	if d, ok := ds.get("before"); !ok || d.closed() {
		t.Error("the view before is gone")
	}
}

// A place needs its permission and must be one its manifest names; a
// place hidden is forgotten, so a press is refused.
func TestAPlaceIsRefused(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim)
	place := manifest().Places[0].ID
	ask := api.ExtensionShowPlace{Extension: r.id, Place: place, File: int64(r.files[0])}
	if _, err := r.x.ShowPlace(tctx, ask); reason(err) != api.ReasonExtensionDenied || apptest.Value(err, "permission") != "ui.viewer" {
		t.Fatalf("without ui.viewer: %v", err)
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermClaim, "ui.viewer"}))
	ask.Place = "nowhere"
	if _, err := r.x.ShowPlace(tctx, ask); reason(err) != api.ReasonExtensionNoPlace {
		t.Fatalf("a place it lacks: %v", err)
	}
	ask.Place = place
	shown, err := r.x.ShowPlace(tctx, ask)
	must(t, err)
	r.x.CloseDialog(shown.Shown)
	if _, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown.Shown, View: place, Action: "x"}); reason(err) != api.ReasonExtensionDialogGone {
		t.Fatalf("a press in a place hidden: %v", err)
	}
}
