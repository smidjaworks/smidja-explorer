package extensions

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/call"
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
		if calls.Add(1) == 4 { // the press's is the first, source.find's the second, its answer's the third, the view's the fourth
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
	rows, err := r.lib.Files(tctx, r.files[:1])
	must(t, err)
	dir := rows[0].Dir
	give := r.x.Give
	var mu sync.Mutex
	var scopes [][]c.DirID
	r.x.Give = func(ctx context.Context, scope []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		mu.Lock()
		scopes = append(scopes, scope)
		mu.Unlock()
		return give(ctx, scope, g, ids)
	}
	must(t, r.lib.SetExtensionScope(tctx, r.id, json.RawMessage(`{"folders":[`+itoa(int(dir))+`]}`)))
	act(r.fake, `{"run":"source.find"}`)
	_, err = r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "start", Action: "find"})
	must(t, err)
	mu.Lock()
	if len(scopes) == 0 || !slices.Equal(scopes[0], []c.DirID{dir}) {
		t.Errorf("given with the folders %v, want the row's [%d]", scopes, dir)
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

// A view the protocol allows is kept, its images past the old 2 MiB too:
// the UI is handed the picture's address, and the route its bytes whole.
func TestABigViewIsKept(t *testing.T) {
	t.Parallel()
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 3<<20)...)
	view := `{"view":{"id":"big","blocks":[{"type":"image","mime":"image/png","width":10,"height":10,"alt":"A",` +
		`"data":"` + base64.StdEncoding.EncodeToString(png) + `"}]}}`
	r, _, run := openDialog(t, view)
	d, err := r.x.Dialog(run)
	must(t, err)
	if !strings.Contains(string(d.View), `"image"`) {
		t.Fatalf("the view handed on: %s", d.View)
	}
	if got := fetched(r, srcOf(t, d.View)).Body.Len(); got != len(png) {
		t.Fatalf("the picture kept is %d bytes, want %d", got, len(png))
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
	for _, files := range [][]any{{999999.0}, {1.5}, {0.0}, {-1.0}, {"1"}} {
		if out := press(map[string]any{"files": files}); out.Checks["files"] != api.CheckOutside || len(actions(t, f)) != 1 {
			t.Fatalf("files %v, not the library's shown: %+v", files, out)
		}
	}
}

// A never-send rule added while a place is shown holds its file back from
// the next press: refused, nothing sent, and the file is no longer the
// place's to write to.
func TestAPressAboutAFileNowHeldIsNotSent(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5, "ui.viewer")
	shown := shownPart(t, r)
	r.x.Give = func(_ context.Context, _ []c.DirID, _ extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		return []extensions.GivenFile{{Ref: int64(ids[0]), Kind: "image", Held: true}}, nil
	}
	act(r.fake, `{"toast":{"text":"Done."}}`)
	_, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "start", Action: "find"})
	if reason(err) != api.ReasonExtensionNoFiles {
		t.Fatalf("the press: %v, want %s", err, api.ReasonExtensionNoFiles)
	}
	if n := len(actions(t, r.fake)); n != 0 {
		t.Errorf("%d actions sent about a file held back", n)
	}
	d, _ := r.x.dialogs.get(shown)
	if d.gave(r.files[0]) || len(d.picked()) != 0 {
		t.Error("the file held back is still the place's")
	}
}

// A reply's writes go by the extension's folders as its row says after the
// call: a file the run gave, outside them now, is not written to.
func TestAnActionWritesOnlyInsideTheFoldersNow(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	reply(f, dialogView)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{int64(files[0])}})
	must(t, err)
	r.ranOf(t, run)
	must(t, r.lib.SetExtensionScope(tctx, id, json.RawMessage(`{"folders":[999]}`))) // as a SetScope during the call
	act(f, `{"tags":{"add":[{"refs":[`+itoa(int(files[0]))+`],"names":["dead link"]}]}}`)
	out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: run, View: "new-rule", Action: "save", Values: map[string]any{"rule.name": "abc"}})
	must(t, err)
	if out.Written.Added != 0 || len(actions(t, f)) != 1 {
		t.Fatalf("written %+v after %d actions", out.Written, len(actions(t, f)))
	}
}

// A press waiting for the one before gives up when its caller does.
func TestAWaitingPressEndsWithItsCaller(t *testing.T) {
	t.Parallel()
	r, f, run := openDialog(t, dialogView)
	f.Script(extensions.HookAction, exttest.Script{Delay: time.Second, Reply: []byte(`{"protocol":1,"ok":{}}`)})
	first := make(chan struct{})
	go func() {
		defer close(first)
		_, _ = r.x.Act(tctx, api.ExtensionAct{Dialog: run, View: "new-rule", Action: "save", Values: map[string]any{"rule.name": "abc"}})
	}()
	apptest.EventuallyWithin(t, slow, "the first press sent", func() bool { return len(actions(t, f)) == 1 })
	ctx, cancel := context.WithTimeout(tctx, 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	out, err := r.x.Act(ctx, api.ExtensionAct{Dialog: run, View: "new-rule", Action: "save", Values: map[string]any{"rule.name": "abc"}})
	if err != nil || out.Failure != string(call.KindCancelled) || time.Since(start) > 500*time.Millisecond {
		t.Errorf("the waiting press: %+v, %v after %v", out, err, time.Since(start))
	}
	<-first
	if n := len(actions(t, f)); n != 1 {
		t.Errorf("%d actions sent, want the first only", n)
	}
}

// A file's ID in a press is a whole number from 1.
func TestAFilesIDIsAWholeNumberFromOne(t *testing.T) {
	t.Parallel()
	for v, want := range map[any]bool{3.0: true, 1.0: true, 0.0: false, -2.0: false, 2.5: false, "3": false, nil: false, 1e300: false} {
		if _, ok := fileID(v); ok != want {
			t.Errorf("%v: %v, want %v", v, ok, want)
		}
	}
}

// A patch of two blocks naming other files asks the library about each
// block's files, once each.
func TestAPatchAsksAboutEachBlocksFiles(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	var mu sync.Mutex
	var asked [][]c.FileID
	r.x.RefsIn = func(_ context.Context, _ []c.DirID, refs []c.FileID) (shown, inScope map[c.FileID]bool, err error) {
		mu.Lock()
		asked = append(asked, refs)
		mu.Unlock()
		all := map[c.FileID]bool{}
		for _, f := range refs {
			all[f] = true
		}
		return all, all, nil
	}
	env := r.x.viewEnv(tctx, blocks.PlaceTab, nil)
	v, _, err := blocks.Check(json.RawMessage(`{"id":"v","blocks":[{"type":"files","id":"a","refs":[1]},{"type":"files","id":"b","refs":[2]}]}`), env)
	must(t, err)
	got, err := blocks.Patch(v, []blocks.PatchBlock{
		{ID: "a", Block: json.RawMessage(`{"type":"files","refs":[1,3]}`)},
		{ID: "b", Block: json.RawMessage(`{"type":"files","refs":[4]}`)},
	}, r.x.viewEnv(tctx, blocks.PlaceTab, nil))
	must(t, err)
	a, b := got.Blocks[0].(*blocks.Files), got.Blocks[1].(*blocks.Files)
	if len(a.Refs) != 2 || len(b.Refs) != 1 || a.Hidden+b.Hidden != 0 {
		t.Fatalf("patched %v and %v", a.Refs, b.Refs)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(asked) != 3 || len(asked[1]) != 2 || len(asked[2]) != 1 || asked[2][0] != 4 {
		t.Errorf("asked %v", asked)
	}
}
