package extensions

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"

	c "reflib/internal/contracts"
)

// folderOf is a library folder of the rig with one file of each name, and
// the files' IDs in the names' order.
func folderOf(t *testing.T, r *rig, name string, files ...string) (c.Dir, []c.FileID) {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	entries := make([]c.ScanEntry, len(files))
	for i, f := range files {
		entries[i] = c.ScanEntry{Name: f, Kind: c.KindImage, Size: 1}
	}
	must(t, r.lib.UpsertScan(tctx, path, entries))
	d, err := r.lib.DirByPath(tctx, path)
	must(t, err)
	must(t, r.lib.SetLibrary(tctx, d.ID, true))
	rows, err := r.lib.FileNames(tctx, d.ID)
	must(t, err)
	ids := make([]c.FileID, len(files))
	for _, row := range rows {
		ids[slices.Index(files, row.Name)] = row.ID
	}
	return d, ids
}

// scoped keeps the extension to folders, as the owner's choice does.
func scoped(t *testing.T, r *rig, id string, folders ...c.DirID) {
	t.Helper()
	list := make([]int64, len(folders))
	for i, f := range folders {
		list[i] = int64(f)
	}
	raw, err := json.Marshal(map[string]any{"folders": list})
	must(t, err)
	must(t, r.lib.SetExtensionScope(tctx, id, raw))
	r.x.ev.stale()
}

// eventNames are the events of got, in order.
func eventNames(got []eventRequest) []string {
	out := make([]string, len(got))
	for i, e := range got {
		out[i] = e.Event
	}
	return out
}

// An extension kept to a folder the library no longer has is told of
// nothing, not of the whole library.
func TestAScopeWhoseFolderIsGoneHearsNothing(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, id, w := r.listened(t, 20*time.Millisecond)
	_, ids := folderOf(t, r, "Refs", "a.png", "b.png")
	scoped(t, r, id, 999)
	must(t, w.MarkMissing(tctx, ids[:1]))
	scoped(t, r, id) // every folder again: told, so the one before was not merely late
	must(t, w.MarkMissing(tctx, ids[1:]))
	got := waitEvents(t, f, 1)
	ch, _ := got[0].Changes[0].(map[string]any)
	if len(got) != 1 || len(got[0].Changes) != 1 || ch["ref"] != float64(ids[1]) {
		t.Errorf("sent %+v, want file %d alone", got, ids[1])
	}
}

// A file moved out of an extension's folders is told as removed, one moved
// into them as added, also to an extension that does not listen to moves.
func TestAMoveInOrOutIsToldWithoutFilesMoved(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	m := manifest()
	m.Events = []string{extensions.EventFilesAdded, extensions.EventFilesRemoved}
	m.Hooks = slices.DeleteFunc(m.Hooks, func(h string) bool { return isEvent(h) && !slices.Contains(m.Events, h) })
	f, address := r.served(t, m)
	e, err := r.x.AddAddress(tctx, address)
	must(t, err)
	must(t, r.x.Grant(tctx, e.ID, []string{extensions.PermEventsFiles}))
	must(t, r.x.Switch(tctx, e.ID, true))
	r.x.ev.mu.Lock()
	r.x.ev.every = 20 * time.Millisecond
	r.x.ev.mu.Unlock()
	w := Watch(r.lib)
	w.Use(r.x)
	in, ids := folderOf(t, r, "Refs", "a.png")
	out, _ := folderOf(t, r, "Other", "z.png")
	scoped(t, r, e.ID, in.ID)
	must(t, w.MoveFile(tctx, ids[0], out.ID, "a.png", c.KindImage))
	waitEvents(t, f, 1)
	must(t, w.MoveFile(tctx, ids[0], in.ID, "a.png", c.KindImage))
	if got := eventNames(waitEvents(t, f, 2)); !slices.Equal(got, []string{extensions.EventFilesRemoved, extensions.EventFilesAdded}) {
		t.Errorf("sent %v", got)
	}
}

// runTakenBack runs the folder command of three calls, with take called
// while the first is being answered, and gives how the run ended.
func runTakenBack(t *testing.T, take func(r *rig, id string)) (api.ExtensionRan, *rig, *exttest.Fake, []c.FileID) {
	t.Helper()
	r, f, id, files := replyRig(t)
	f.Script(extensions.HookFilesCommand, exttest.Script{
		Delay: 300 * time.Millisecond,
		Reply: []byte(`{"protocol":1,"ok":{"tags":{"add":[{"refs":` + refsJSON(files) + `,"names":["dead link"]}]}}}`),
	})
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "walk", Folder: 7})
	must(t, err)
	for len(commandRequests(t, f)) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	take(r, id)
	return r.ranOf(t, run), r, f, files
}

// A permission to write taken back during a run stops the run's writes at
// once, the answer under way included.
func TestAPermissionTakenBackStopsARunsWrites(t *testing.T) {
	t.Parallel()
	ran, r, _, files := runTakenBack(t, func(r *rig, id string) {
		must(t, r.x.Grant(tctx, id, []string{extensions.PermCommand, extensions.PermSources}))
	})
	if on, _ := tagged(t, r, "dead link", files); len(on) != 0 || ran.Written.Added != 0 {
		t.Errorf("tagged %v after tags.add was taken back; ran %+v", on, ran)
	}
}

// A run whose permission to run commands was taken back makes no further
// call.
func TestACommandTakenBackMakesNoFurtherCall(t *testing.T) {
	t.Parallel()
	ran, _, f, _ := runTakenBack(t, func(r *rig, id string) { must(t, r.x.Grant(tctx, id, nil)) })
	if n := len(commandRequests(t, f)); n != 1 || ran.State != api.ExtensionRunFailed {
		t.Errorf("%d calls, ran %+v; want 1 and failed", n, ran)
	}
}

// Each call of a run is given what the extension's folders and grant are
// then.
func TestARunIsGivenWhatTheRowSaysNow(t *testing.T) {
	t.Parallel()
	type gave struct {
		scope []c.DirID
		grant extensions.Grant
	}
	var seen []gave
	r, f, id, _ := replyRig(t)
	give := r.x.Give
	r.x.Give = func(ctx context.Context, scope []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		seen = append(seen, gave{scope, g})
		if len(seen) == 1 {
			must(t, r.lib.SetExtensionScope(tctx, id, json.RawMessage(`{"folders":[7]}`)))
			must(t, r.lib.SetExtensionGrant(tctx, id, json.RawMessage(`["`+extensions.PermCommand+`"]`)))
		}
		return give(ctx, scope, g, ids)
	}
	reply(f, `{}`)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "walk", Folder: 7})
	must(t, err)
	r.ranOf(t, run)
	if len(seen) != 3 || !slices.Equal(seen[1].scope, []c.DirID{7}) || slices.Contains(seen[1].grant, extensions.PermSources) {
		t.Errorf("given %+v", seen)
	}
}

// A press in a place asks whether its file may still be given, and makes
// nothing of it.
func TestAPressDoesNotMakeItsFileAgain(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5, "ui.viewer")
	shown := shownPart(t, r)
	r.x.MayGive = func(_ context.Context, _ []c.DirID, files []c.FileID) (map[c.FileID]bool, error) {
		return map[c.FileID]bool{files[0]: true}, nil
	}
	r.x.Give = func(context.Context, []c.DirID, extensions.Grant, []c.FileID) ([]extensions.GivenFile, error) {
		t.Error("a press made its file again")
		return nil, nil
	}
	act(r.fake, `{"toast":{"text":"Done."}}`)
	_, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "start", Action: "find"})
	must(t, err)
	if n := len(actions(t, r.fake)); n != 1 {
		t.Errorf("%d actions sent", n)
	}
}

// A form's file the extension may not be given is refused; one it may be
// is sent by its ref, and Sent says so.
func TestAFormsFileIsCheckedAndInSent(t *testing.T) {
	t.Parallel()
	view := `{"view":{"id":"v","blocks":[{"type":"form","id":"rule","fields":[{"name":"like","kind":"file","label":"Like"}]},` +
		`{"type":"actions","items":[{"id":"save","label":"Save"}]}]}}`
	r, f, run := openDialog(t, view)
	_, ids := folderOf(t, r, "Other", "held.png", "free.png")
	held, free := ids[0], ids[1]
	r.x.MayGive = func(_ context.Context, _ []c.DirID, files []c.FileID) (map[c.FileID]bool, error) {
		return map[c.FileID]bool{files[0]: files[0] != held}, nil
	}
	act(f, `{"toast":{"text":"Saved."}}`)
	press := func(file c.FileID) api.ExtensionActReply {
		t.Helper()
		out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: run, View: "v", Action: "save", Values: map[string]any{"rule.like": float64(file)}})
		must(t, err)
		return out
	}
	if out := press(held); out.Checks["rule.like"] != api.CheckOutside || len(actions(t, f)) != 0 {
		t.Errorf("a file held back: %+v, %d sent", out, len(actions(t, f)))
	}
	press(free)
	sent, err := r.lib.SentFor(tctx, free)
	must(t, err)
	if len(actions(t, f)) != 1 || len(sent) != 1 || sent[0].What != "refs" {
		t.Errorf("%d actions, Sent %+v", len(actions(t, f)), sent)
	}
}

// What is held back is never told: no file, no tag's name; a move out of
// it is an addition, one into it a removal.
func TestTheEventsLeaveOutWhatIsHeld(t *testing.T) {
	t.Parallel()
	const secret = c.TagID(9)
	changes := lessHeld([]Change{
		{Event: extensions.EventFilesAdded, Ref: 1, Path: "x"},
		{Event: extensions.EventFilesMoved, Ref: 1, From: "a", Path: "b"},
		{Event: extensions.EventFilesMoved, Ref: 2, From: "a", Path: "b", WasHeld: true},
		{Event: extensions.EventFilesRemoved, Ref: 3, Path: "x", Held: true},
		{Event: extensions.EventTagsChanged, Ref: 2, Added: []TagNamed{{secret, "secret"}, {1, "cat"}}},
		{Event: extensions.EventTagsChanged, Ref: 2, Removed: []TagNamed{{secret, "secret"}}},
		{Event: extensions.EventVocabularyChanged, Kind: VocabularyRenamed, Tag: TagNamed{secret, "secret"}, To: TagNamed{secret, "private"}},
		{Event: extensions.EventVocabularyChanged, Kind: VocabularyMerged, Tag: TagNamed{1, "cat"}, To: TagNamed{secret, "secret"}},
	}, map[c.FileID]bool{1: true}, map[c.TagID]bool{secret: true})
	var got []string
	for _, ch := range changes {
		if seen, ok := (sight{all: true}).of(ch); ok {
			b, err := json.Marshal(payload(seen, func(p string) string { return p }))
			must(t, err)
			got = append(got, seen.Event+" "+string(b))
		}
	}
	want := []string{
		`files.removed {"ref":1,"path":"a","trashed":false}`,
		`files.added {"ref":2,"path":"b"}`,
		`tags.changed {"ref":2,"added":["cat"],"removed":[]}`,
		`vocabulary.changed {"kind":"removed","tag":"cat"}`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("told %q, want %q", got, want)
	}
}

// When the rules cannot be read, the events name nothing: resets.
func TestUnreadRulesMakeResets(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, _, w := r.listened(t, 20*time.Millisecond)
	r.x.HeldBack = nil
	_, ids := folderOf(t, r, "Refs", "a.png")
	must(t, w.MarkMissing(tctx, ids))
	if got := waitEvents(t, f, 1); got[0].Event != extensions.EventFilesRemoved || got[0].Changes != nil {
		t.Errorf("sent %+v", got[0])
	}
}
