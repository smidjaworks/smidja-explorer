package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/canvas"
	"reflib/internal/smallfile"

	c "reflib/internal/contracts"
)

// The extensions that find sources are named with their version, whether
// on or off: the sources of every file are read again when one comes, goes
// or is another version. One that finds none is not named.
func TestOnlyTheExtensionsThatFindSourcesNameTheSourcesVersion(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand)
	r.installed(t, "0.2.0", keyA) // serves files.command alone
	e, err := r.lib.Extension(tctx, r.id)
	must(t, err)
	want := []string{r.id + "@" + e.Version}
	named := func(when string, want []string) {
		t.Helper()
		got, err := r.x.SourceVersions(tctx)
		must(t, err)
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", when, got, want)
		}
	}
	named("on", want)
	must(t, r.x.Switch(tctx, r.id, false))
	named("off", want)
	must(t, r.x.Remove(tctx, r.id, false))
	named("removed", nil)
}

// A read of a canvas goes through the assembly with the extension's folders
// as they are now; its answer is handed back and the files it names go into
// Sent. One that fails says so by the bridge's codes, with no answer and
// nothing in Sent.
func TestABridgeReadIsKeptToTheFoldersAndRecorded(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	must(t, r.lib.SetExtensionGrant(tctx, r.id, json.RawMessage(`["ui.viewer","`+canvas.LibraryRead+`"]`)))
	shown, _ := canvasPart(t, r, inlineView)
	search := func() api.ExtensionBridgeReply {
		t.Helper()
		return bridged(t, r, shown.Shown, canvas.OpSearch, json.RawMessage(`{"query":"cat"}`))
	}
	if got := search(); got.Error != canvas.CodeFailed || got.Value != nil {
		t.Errorf("before the library is ready: %+v", got)
	}
	must(t, r.lib.SetExtensionScope(tctx, r.id, json.RawMessage(`{"folders":[7]}`)))
	var fails error
	r.x.BridgeRead = func(_ context.Context, scope []c.DirID, op string, args json.RawMessage) (any, []int64, error) {
		if !slices.Equal(scope, []c.DirID{7}) || op != canvas.OpSearch || string(args) != `{"query":"cat"}` {
			t.Errorf("asked %v %s %s", scope, op, args)
		}
		return map[string]int{"total": 1}, []int64{int64(r.files[2])}, fails
	}
	for _, tc := range []struct {
		fails error
		code  string
	}{
		{&BridgeFailure{canvas.CodeInvalid, "no such order"}, canvas.CodeInvalid},
		{context.Canceled, canvas.CodeCancelled},
		{errors.New("the disk is gone"), canvas.CodeFailed},
	} {
		fails = tc.fails
		if got := search(); got.Error != tc.code || got.Value != nil {
			t.Errorf("%v: %+v, want %s", tc.fails, got, tc.code)
		}
	}
	if sent, _ := r.lib.SentFor(tctx, r.files[2]); len(sent) != 0 {
		t.Errorf("a read that failed is in Sent: %+v", sent)
	}
	fails = nil
	if got := search(); got.Error != "" || string(got.Value) != `{"total":1}` {
		t.Errorf("the answer: %+v", got)
	}
	sent, err := r.lib.SentFor(tctx, r.files[2])
	must(t, err)
	if len(sent) != 1 || sent[0].Host != r.id || sent[0].What != "facts" {
		t.Errorf("Sent has %+v", sent)
	}
	if last := r.x.Calls(r.id)[0]; last.Hook != "bridge.search" || last.Result != resultOK || last.Files != 1 {
		t.Errorf("the call log has %+v", last)
	}
}

// Only a place whose view holds a canvas may say a component grew, and the
// place remembers that it did, so its next word is not logged again.
func TestOnlyACanvassPlaceSaysItGrew(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	if err := r.x.CanvasGrew(tctx, shownPart(t, r), 900); reason(err) != api.ReasonExtensionDialogGone {
		t.Errorf("a view without a canvas: %v", err)
	}
	shown, _ := canvasPart(t, r, inlineView)
	must(t, r.x.CanvasGrew(tctx, shown.Shown, 900))
	d, _ := r.x.dialogs.get(shown.Shown)
	if d.grown() {
		t.Error("the place forgot that its component grew")
	}
	must(t, r.x.CanvasGrew(tctx, shown.Shown, 950))
	r.x.CloseDialog(shown.Shown)
	if err := r.x.CanvasGrew(tctx, shown.Shown, 900); reason(err) != api.ReasonExtensionDialogGone {
		t.Errorf("a place closed: %v", err)
	}
}

// A listed update is dropped only by the package it was reviewed from: a
// download given up takes no other file's update along.
func TestAListedUpdateIsForgottenByItsOwnPackageAlone(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.installed(t, "0.1.0", keyA)
	path := packageFile(t, "0.2.0", keyA)
	must(t, r.x.ForgetListed(tctx, "versions", path)) // none waits
	_, err := r.x.ReviewFile(tctx, path)
	must(t, err)
	must(t, r.x.ForgetListed(tctx, "versions", packageFile(t, "0.2.0", keyA)))
	if v := r.view(t); v.Waiting != "0.2.0" {
		t.Fatalf("another package's word dropped the update: waiting %q", v.Waiting)
	}
	must(t, r.x.ForgetListed(tctx, "versions", path))
	if v := r.view(t); v.Waiting != "" || v.Version != "0.1.0" {
		t.Errorf("waiting %q, version %s", v.Waiting, v.Version)
	}
}

// Keeping the extensions on answers the notice of a crash: it goes, and the
// UI is told once.
func TestACrashsNoticeIsDismissedOnce(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	must(t, smallfile.WriteUnsynced(r.x.calls.dataDir, r.x.calls.path(), []byte(`{"calling":["dead-links"]}`)))
	r.x.ReadCrashMarker()
	if n := r.x.Notice(); n == nil || n.Extension != "dead-links" {
		t.Fatalf("notice %+v", n)
	}
	before := r.events.Count(api.EvExtensionsChanged)
	r.x.DismissNotice()
	r.x.DismissNotice() // nothing is left to dismiss: nothing is told
	if n := r.events.Count(api.EvExtensionsChanged) - before; r.x.Notice() != nil || n != 1 {
		t.Errorf("notice %+v after, told %d times", r.x.Notice(), n)
	}
}

// A form's folder is sent only when the extension may see it: a folder
// outside its own, one that cannot be read, a value that is no path and a
// folder nobody can judge are each refused, and nothing leaves.
func TestAFormsFolderIsOneTheExtensionMaySee(t *testing.T) {
	t.Parallel()
	view := `{"view":{"id":"v","blocks":[{"type":"form","id":"rule","fields":[{"name":"folder","kind":"folder","label":"Folder"}]},` +
		`{"type":"actions","items":[{"id":"save","label":"Save"}]}]}}`
	r, f, run := openDialog(t, view)
	act(f, `{"toast":{"text":"Saved."}}`)
	press := func(folder any) string {
		t.Helper()
		out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: run, View: "v", Action: "save", Values: map[string]any{"rule.folder": folder}})
		must(t, err)
		return out.Checks["rule.folder"]
	}
	if code := press("Refs/hands"); code != api.CheckOutside {
		t.Errorf("with nobody to judge it: %q", code)
	}
	r.x.FolderIn = func(_ context.Context, _ []c.DirID, path string) (bool, error) {
		if path == "Refs/broken" {
			return false, errors.New("the disk is gone")
		}
		return path == "Refs/hands", nil
	}
	for _, folder := range []any{"Refs/other", "Refs/broken", 7.0} {
		if code := press(folder); code != api.CheckOutside {
			t.Errorf("%v: %q", folder, code)
		}
	}
	if n := len(actions(t, f)); n != 0 {
		t.Fatalf("%d presses left with a folder refused", n)
	}
	if code := press("Refs/hands"); code != "" || len(actions(t, f)) != 1 {
		t.Errorf("a folder it may see: %q, %d sent", code, len(actions(t, f)))
	}
}
