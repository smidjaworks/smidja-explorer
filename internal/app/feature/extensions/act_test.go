package extensions

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
)

// dialogView is a view of a form with a pattern, a notice to patch, and
// the foot's Save rule.
const dialogView = `{"view":{"id":"new-rule","title":"New rule","state":"s1","blocks":[` +
	`{"type":"form","id":"rule","fields":[{"name":"name","kind":"text","label":"Name","pattern":"[a-z]+"}]},` +
	`{"type":"notice","id":"preview","text":"Check the rule first."},` +
	`{"type":"actions","align":"end","items":[{"id":"save","label":"Save rule","variant":"primary"}]}]}}`

// act scripts the fake's action to answer ok.
func act(f *exttest.Fake, ok string) {
	f.Script(extensions.HookAction, exttest.Script{Reply: []byte(`{"protocol":1,"ok":` + ok + `}`)})
}

// actions are the action requests the fake got.
func actions(t *testing.T, f *exttest.Fake) []extensions.ActionRequest {
	t.Helper()
	var out []extensions.ActionRequest
	for _, req := range f.Requests() {
		if req.Path == "/hooks/"+extensions.HookAction {
			var got extensions.Request[extensions.ActionRequest]
			must(t, json.Unmarshal(req.Body, &got))
			out = append(out, got.Data)
		}
	}
	return out
}

// A command's view opens a dialog; a press is checked by Go first, then
// sent with the picked files and the view's state; a patch replaces the
// block named, an unknown id is not taken; tags and close end it, the
// writes in one step named after the action.
func TestADialogsRoundTrip(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	reply(f, dialogView)
	picked := []int64{int64(files[0]), int64(files[1])}
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: picked})
	must(t, err)
	ran := r.ranOf(t, run)
	if !ran.HasView || ran.Dialog != run {
		t.Fatalf("ran %+v", ran)
	}
	d, err := r.x.Dialog(ran.Dialog)
	must(t, err)
	if !strings.Contains(string(d.View), `"new-rule"`) || d.Command != "count" {
		t.Fatalf("dialog %+v", d)
	}
	press := func(action string, values map[string]any) api.ExtensionActReply {
		t.Helper()
		out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: run, View: "new-rule", Action: action, Values: values})
		must(t, err)
		return out
	}
	if out := press("save", map[string]any{"rule.name": "ABC"}); out.Checks["rule.name"] != api.CheckPattern || len(actions(t, f)) != 0 {
		t.Fatalf("a value against its pattern: %+v", out)
	}
	act(f, `{"patch":[{"id":"preview","block":{"type":"facts","items":[{"label":"Would tag","value":"2"}]}}]}`)
	out := press("save", map[string]any{"rule.name": "abc"})
	got := actions(t, f)
	if len(out.Patch) != 1 || out.Patch[0].ID != "preview" || !strings.Contains(string(out.Patch[0].Block), `"facts"`) || out.Misfit != "" {
		t.Fatalf("patch %+v", out)
	}
	if len(got) != 1 || got[0].Place != extensions.PlaceDialog || got[0].State != "s1" || !slices.Equal(got[0].Refs, picked) {
		t.Fatalf("action sent %+v", got)
	}
	act(f, `{"patch":[{"id":"nowhere","block":{"type":"text","text":"x"}}]}`)
	if out := press("save", map[string]any{"rule.name": "abc"}); out.Misfit != api.MisfitPatch {
		t.Fatalf("a patch of an unknown id: %+v", out)
	}
	act(f, `{"tags":{"add":[{"refs":[`+itoa(int(files[0]))+`],"names":["dead link"]}]},"close":true,"toast":{"text":"Saved."}}`)
	out = press("save", map[string]any{"rule.name": "abc"})
	if !out.Close || out.Toast != "Saved." || out.Written.Added != 1 || out.Written.Step == 0 {
		t.Fatalf("close %+v", out)
	}
	steps, err := r.lib.Steps(tctx, 10)
	must(t, err)
	if len(steps) != 1 || steps[0].Args["command"] != "Save rule" {
		t.Fatalf("steps %+v", steps)
	}
	if _, err := r.x.Dialog(run); apptest.Value(err, "dialog") != run {
		t.Errorf("a dialog closed is still kept: %v", err)
	}
}

// A later run of the same command replaces its dialog, and at most
// maxDialogs are kept.
func TestDialogsAreBounded(t *testing.T) {
	t.Parallel()
	var ds dialogs
	for i := range maxDialogs + 2 {
		d := &dialog{id: itoa(i), key: "k" + itoa(i%(maxDialogs+1))}
		d.ctx, d.cancel = tctx, func() {}
		ds.keep(d)
	}
	if len(ds.open) != maxDialogs {
		t.Fatalf("kept %d", len(ds.open))
	}
	if _, ok := ds.get("0"); ok {
		t.Error("the dialog of a command run again is still kept")
	}
}
