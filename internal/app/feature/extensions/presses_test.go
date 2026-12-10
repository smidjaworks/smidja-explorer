package extensions

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"

	c "reflib/internal/contracts"
)

// openDialog is a dialog a run of the reply rig's command opened with
// view (a files.command reply's ok), and the rig and the fake.
func openDialog(t *testing.T, view string) (*rig, *exttest.Fake, string) {
	t.Helper()
	r, f, id, files := replyRig(t)
	reply(f, view)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{int64(files[0])}})
	must(t, err)
	if ran := r.ranOf(t, run); ran.Dialog != run {
		t.Fatalf("no dialog: %+v", ran)
	}
	return r, f, run
}

// shownPart is the find rig's viewer part shown for its first file, the
// view s1 with Find source online.
func shownPart(t *testing.T, r *findRig) string {
	t.Helper()
	scriptView(r.fake, `{"id":"start","state":"s1","blocks":[{"type":"actions","items":[{"id":"find","label":"Find source online"}]}]}`)
	shown, err := r.x.ShowPlace(tctx, api.ExtensionShowPlace{Extension: r.id, Place: manifest().Places[0].ID, File: int64(r.files[0])})
	must(t, err)
	if shown.Shown == "" {
		t.Fatalf("not shown: %+v", shown)
	}
	return shown.Shown
}

// A run from a place whose file is no longer given when the place is
// asked again (held back, or outside the folders now) keeps the view it
// had: no call, no failure.
func TestAPlacesRunKeepsItsViewWhenItsFileIsNoLongerGiven(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5, "ui.viewer")
	shown := shownPart(t, r)
	give := r.x.Give
	var calls atomic.Int32
	r.x.Give = func(ctx context.Context, scope []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		if calls.Add(1) == 2 { // source.find's is the first, the view's the second
			return []extensions.GivenFile{}, nil
		}
		return give(ctx, scope, g, ids)
	}
	act(r.fake, `{"run":"source.find"}`)
	out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "start", Action: "find"})
	must(t, err)
	if out.Failure != "" || out.View != nil || out.Written.Claims != 1 || len(viewRequests(t, r.fake)) != 1 {
		t.Fatalf("out %+v, %d views asked", out, len(viewRequests(t, r.fake)))
	}
}

// A press goes by the extension's folders as its row says now; a scope
// set, a switch off forget its places; once the app quits, none is asked
// for.
func TestAPlaceGoesByTheExtensionsFoldersNow(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5, "ui.viewer")
	shown := shownPart(t, r)
	give := r.x.Give
	var mu sync.Mutex
	var scopes [][]c.DirID
	r.x.Give = func(ctx context.Context, scope []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		mu.Lock()
		scopes = append(scopes, scope)
		mu.Unlock()
		return give(ctx, scope, g, ids)
	}
	must(t, r.lib.SetExtensionScope(tctx, r.id, json.RawMessage(`{"folders":[7]}`)))
	act(r.fake, `{"run":"source.find"}`)
	_, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "start", Action: "find"})
	must(t, err)
	mu.Lock()
	if len(scopes) == 0 || len(scopes[0]) != 1 || scopes[0][0] != 7 {
		t.Errorf("given with the folders %v, want the row's [7]", scopes)
	}
	mu.Unlock()
	must(t, r.x.SetScope(tctx, r.id, nil))
	pressGone(t, r, shown, "a scope set")
	shown = shownPart(t, r)
	must(t, r.x.Switch(tctx, r.id, false))
	pressGone(t, r, shown, "switched off")
	must(t, r.x.Switch(tctx, r.id, true))
	r.x.dialogs.dropAll()
	asked := len(viewRequests(t, r.fake))
	out, err := r.x.ShowPlace(tctx, api.ExtensionShowPlace{Extension: r.id, Place: manifest().Places[0].ID, File: int64(r.files[0])})
	must(t, err)
	if out.Shown != "" || out.Failure != "cancelled" || len(viewRequests(t, r.fake)) != asked {
		t.Errorf("shown after the quit: %+v", out)
	}
}

// pressGone fails unless a press in the place shown finds it gone.
func pressGone(t *testing.T, r *findRig, shown, why string) {
	t.Helper()
	if _, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "start", Action: "find"}); reason(err) != api.ReasonExtensionDialogGone {
		t.Errorf("%s: the place is still kept: %v", why, err)
	}
}

// Presses of one dialog go one at a time, each on the view the one
// before left.
func TestADialogsPressesGoOneAtATime(t *testing.T) {
	t.Parallel()
	r, f, run := openDialog(t, dialogView)
	const delay = 150 * time.Millisecond
	f.Script(extensions.HookAction, exttest.Script{
		Delay: delay, Reply: []byte(`{"protocol":1,"ok":{"patch":[{"id":"preview","block":{"type":"text","text":"Checked."}}]}}`),
	})
	start := time.Now()
	var wg sync.WaitGroup
	outs := make([]api.ExtensionActReply, 2)
	for i := range outs {
		wg.Go(func() {
			out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: run, View: "new-rule", Action: "save", Values: map[string]any{"rule.name": "abc"}})
			if err != nil {
				t.Error(err)
			}
			outs[i] = out
		})
	}
	wg.Wait()
	if took := time.Since(start); took < 2*delay {
		t.Errorf("two presses took %v: they overlapped", took)
	}
	for _, out := range outs {
		if len(out.Patch) != 1 || out.Misfit != "" {
			t.Errorf("a press %+v", out)
		}
	}
}

// A view the protocol allows is kept, its images past the old 2 MiB too.
func TestABigViewIsKept(t *testing.T) {
	t.Parallel()
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 3<<20)...)
	view := `{"view":{"id":"big","blocks":[{"type":"image","mime":"image/png","width":10,"height":10,"alt":"A",` +
		`"data":"` + base64.StdEncoding.EncodeToString(png) + `"}]}}`
	r, _, run := openDialog(t, view)
	d, err := r.x.Dialog(run)
	must(t, err)
	if len(d.View) < 3<<20 || !strings.Contains(string(d.View), `"image"`) {
		t.Fatalf("the view kept is %d bytes", len(d.View))
	}
}

// Only what is checked is sent: an enabled field's value and a press's
// own; a disabled field's, a field the view lacks, files outside the
// folders are not.
func TestOnlyCheckedValuesAreSent(t *testing.T) {
	t.Parallel()
	view := `{"view":{"id":"v","blocks":[{"type":"form","id":"rule","fields":[` +
		`{"name":"name","kind":"text","label":"Name"},{"name":"locked","kind":"text","label":"Locked","disabled":true}]},` +
		`{"type":"actions","items":[{"id":"save","label":"Save"}]}]}}`
	r, f, run := openDialog(t, view)
	act(f, `{"toast":{"text":"Saved."}}`)
	press := func(values map[string]any) api.ExtensionActReply {
		t.Helper()
		out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: run, View: "v", Action: "save", Values: values})
		must(t, err)
		return out
	}
	press(map[string]any{"rule.name": "a", "rule.locked": "x", "ghost.field": 1, "item": "r1"})
	got := actions(t, f)
	var values map[string]any
	if len(got) != 1 || json.Unmarshal(got[0].Values, &values) != nil || len(values) != 2 || values["rule.name"] != "a" || values["item"] != "r1" {
		t.Fatalf("sent %s", got[0].Values)
	}
	if out := press(map[string]any{"files": []any{1.0}}); out.Checks["files"] != api.CheckOutside || len(actions(t, f)) != 1 {
		t.Fatalf("files outside the folders: %+v", out)
	}
}
