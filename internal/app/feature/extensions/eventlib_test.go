package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/app/base"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// watchRig is a watched library with one library folder, lib, holding
// a.png and b.png, and an extension that listens to everything. Its
// batches are never due, so a test reads them where they wait.
type watchRig struct {
	*rig
	id   string
	w    *Watched
	dir  c.Dir
	a, b c.FileID
	step c.StepID
}

func newWatchRig(t *testing.T) *watchRig {
	t.Helper()
	r := newRig(t)
	_, id, w := r.listened(t, time.Hour)
	k := &watchRig{rig: r, id: id, w: w}
	k.dir = k.folder(t, filepath.Join(t.TempDir(), "lib"), true)
	k.a, k.b = k.file(t, k.dir, "a.png"), k.file(t, k.dir, "b.png")
	var err error
	k.step, err = r.lib.NewStep(tctx, base.StepOf("tag", 2))
	must(t, err)
	return k
}

// folder is a folder of the store, a library folder when library.
func (k *watchRig) folder(t *testing.T, path string, library bool) c.Dir {
	t.Helper()
	d, err := k.lib.EnsureDir(tctx, path)
	must(t, err)
	must(t, k.lib.SetLibrary(tctx, d.ID, library))
	d, err = k.lib.Dir(tctx, d.ID)
	must(t, err)
	return d
}

// file is a file put in the store untold.
func (k *watchRig) file(t *testing.T, d c.Dir, name string) c.FileID {
	t.Helper()
	must(t, k.lib.UpsertScan(tctx, d.Path, []c.ScanEntry{{Name: name, Size: 1}}))
	return k.idOf(t, d, name)
}

func (k *watchRig) idOf(t *testing.T, d c.Dir, name string) c.FileID {
	t.Helper()
	known, err := k.lib.ScanState(tctx, d.ID)
	must(t, err)
	i := slices.IndexFunc(known, func(s c.ScanKnown) bool { return s.Name == name })
	if i < 0 {
		t.Fatalf("no file %s", name)
	}
	return known[i].ID
}

// tag is a tag put in the store untold.
func (k *watchRig) tag(t *testing.T, name string) c.TagID {
	t.Helper()
	id, err := k.lib.PutTag(tctx, k.step, c.Tag{Type: c.TagGeneral, Name: name})
	must(t, err)
	return id
}

// hold has the never-send rules hold back the files and name the tags.
func (k *watchRig) hold(files []c.FileID, tags ...c.TagID) {
	k.x.HeldBack = func(context.Context, []c.FileID) (held map[c.FileID]bool, never map[c.TagID]bool, err error) {
		held, never = map[c.FileID]bool{}, map[c.TagID]bool{}
		for _, f := range files {
			held[f] = true
		}
		for _, tag := range tags {
			never[tag] = true
		}
		return held, never, nil
	}
}

// told is what waits for the extension, taken out of its hub: an event's
// name and its change, or "reset".
func (k *watchRig) told(t *testing.T) []string {
	t.Helper()
	out := []string{}
	k.x.ev.mu.Lock()
	defer k.x.ev.mu.Unlock()
	l := k.x.ev.all[k.id]
	if l == nil {
		return out
	}
	l.hub.mu.Lock()
	defer l.hub.mu.Unlock()
	for _, b := range l.hub.queue {
		if b.reset {
			out = append(out, b.event+" reset")
		}
		for _, ch := range b.changes {
			text, err := json.Marshal(ch)
			must(t, err)
			out = append(out, b.event+" "+string(text))
		}
	}
	l.hub.queue, l.hub.waiting = nil, 0
	return out
}

// wantTold checks what one write told.
func (k *watchRig) wantTold(t *testing.T, write string, want ...string) {
	t.Helper()
	if got := k.told(t); !slices.Equal(got, want) {
		t.Errorf("%s told\n%q, want\n%q", write, got, want)
	}
}

// ref is a file's ref as a change writes it.
func ref(id c.FileID) string {
	text, _ := json.Marshal(id)
	return `{"ref":` + string(text)
}

// A listing tells a file whose size changed and one back at its path; a
// new one waits for its MD5, and a folder outside the library tells
// nothing.
func TestAListingTellsWhatItChanged(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	must(t, k.lib.MarkMissing(tctx, []c.FileID{k.b}))
	must(t, k.w.UpsertScan(tctx, k.dir.Path, []c.ScanEntry{{Name: "a.png", Size: 9}, {Name: "b.png", Size: 1}, {Name: "new.png", Size: 3}}))
	k.wantTold(t, "the listing",
		`files.changed `+ref(k.a)+`,"path":"lib/a.png"}`,
		`files.added `+ref(k.b)+`,"path":"lib/b.png"}`)
	must(t, k.w.UpsertScan(tctx, k.dir.Path, []c.ScanEntry{{Name: "a.png", Size: 9}}))
	k.wantTold(t, "the same listing again")

	id := k.idOf(t, k.dir, "new.png")
	_, err := k.w.ClaimNew(tctx, id)
	must(t, err)
	k.wantTold(t, "the new file claimed", `files.added `+ref(id)+`,"path":"lib/new.png"}`)
	_, err = k.w.ClaimNew(tctx, id)
	must(t, err)
	k.wantTold(t, "claimed again")

	out := k.folder(t, filepath.Join(t.TempDir(), "outside"), false)
	must(t, k.w.UpsertScan(tctx, out.Path, []c.ScanEntry{{Name: "x.png", Size: 1}}))
	_, err = k.w.ClaimNew(tctx, k.idOf(t, out, "x.png"))
	must(t, err)
	k.wantTold(t, "a folder outside the library")
}

// A file moved in the app, found again elsewhere, or chosen by the owner
// as the one that went, is one move under the ref it had.
func TestAMoveIsToldWithBothPaths(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	cats := k.folder(t, filepath.Join(k.dir.Path, "cats"), false)
	must(t, k.w.MoveFile(tctx, k.a, cats.ID, "c.png", c.KindImage))
	k.wantTold(t, "MoveFile", `files.moved `+ref(k.a)+`,"from":"lib/a.png","to":"lib/cats/c.png"}`)

	must(t, k.lib.MarkMissing(tctx, []c.FileID{k.a, k.b}))
	must(t, k.w.AttachFile(tctx, k.file(t, k.dir, "found.png"), k.a))
	k.wantTold(t, "AttachFile", `files.moved `+ref(k.a)+`,"from":"lib/cats/c.png","to":"lib/found.png"}`)

	chosen := k.file(t, k.dir, "chosen.png")
	must(t, k.lib.AddIdentityChoice(tctx, chosen, []c.FileID{k.b}))
	must(t, k.w.ResolveIdentityChoice(tctx, chosen, k.b))
	k.wantTold(t, "ResolveIdentityChoice", `files.moved `+ref(k.b)+`,"from":"lib/b.png","to":"lib/chosen.png"}`)

	fresh := k.file(t, k.dir, "fresh.png")
	must(t, k.lib.AddIdentityChoice(tctx, fresh, []c.FileID{k.b}))
	must(t, k.w.ResolveIdentityChoice(tctx, fresh, 0))
	k.wantTold(t, "none of them", `files.added `+ref(fresh)+`,"path":"lib/fresh.png"}`)

	must(t, k.w.MoveDir(tctx, cats.ID, k.dir.ID, "dogs"))
	k.wantTold(t, "MoveDir", "files.moved reset")
}

// A file removed is told by the path it had, and whether it went to the
// recycle bin; folders are a reset.
func TestARemovalIsTold(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	must(t, k.w.MarkDeleted(tctx, []c.FileID{k.a}, time.Now()))
	k.wantTold(t, "MarkDeleted", `files.removed `+ref(k.a)+`,"path":"lib/a.png","trashed":true}`)
	must(t, k.w.MarkGone(tctx, nil, []c.FileID{k.b}))
	k.wantTold(t, "MarkGone", `files.removed `+ref(k.b)+`,"path":"lib/b.png","trashed":false}`)
	must(t, k.w.MarkGone(tctx, []c.DirID{k.dir.ID}, nil))
	k.wantTold(t, "MarkGone of a folder", "files.removed reset")
	must(t, k.w.MarkDirsMissing(tctx, []c.DirID{k.dir.ID}))
	k.wantTold(t, "MarkDirsMissing", "files.removed reset")
}

// A file held back is never named, by no event; one moved from under the
// rules is new to the extension, one moved under them is gone.
func TestAHeldFileIsNeverNamed(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	tag := k.tag(t, "cat")
	k.hold([]c.FileID{k.a})
	both := []c.FileID{k.a, k.b}
	must(t, k.w.SetState(tctx, k.step, both, tag, c.TagConfirmed))
	k.wantTold(t, "SetState", `tags.changed `+ref(k.b)+`,"added":["cat"],"removed":[]}`)
	must(t, k.w.UpsertScan(tctx, k.dir.Path, []c.ScanEntry{{Name: "a.png", Size: 9}}))
	must(t, k.w.MoveFile(tctx, k.a, k.dir.ID, "secret.png", c.KindImage))
	k.wantTold(t, "a held file changed and moved")
	must(t, k.w.MarkMissing(tctx, both))
	k.wantTold(t, "MarkMissing", `files.removed `+ref(k.b)+`,"path":"lib/b.png","trashed":false}`)

	moved := func(was, is bool) Change {
		return Change{Event: extensions.EventFilesMoved, From: `C:\a.png`, Path: `C:\b.png`, WasHeld: was, Held: is}
	}
	all := sight{all: true}
	if got, ok := all.of(moved(true, false)); !ok || got.Event != extensions.EventFilesAdded || got.From != "" {
		t.Errorf("moved from under the rules: %+v, %v", got, ok)
	}
	if got, ok := all.of(moved(false, true)); !ok || got.Event != extensions.EventFilesRemoved || got.Path != `C:\a.png` {
		t.Errorf("moved under the rules: %+v, %v", got, ok)
	}
}

// When the never-send rules cannot be read nothing is named.
func TestUnreadableRulesNameNothing(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	tag := k.tag(t, "cat")
	k.x.HeldBack = func(context.Context, []c.FileID) (held map[c.FileID]bool, tags map[c.TagID]bool, err error) {
		return nil, nil, errors.New("not read")
	}
	must(t, k.w.SetState(tctx, k.step, []c.FileID{k.a, k.b}, tag, c.TagConfirmed))
	k.wantTold(t, "SetState", "tags.changed reset")
	must(t, k.w.MarkMissing(tctx, []c.FileID{k.a}))
	k.wantTold(t, "MarkMissing", "files.removed reset")
	k.x.HeldBack = nil
	_, err := k.w.PutTag(tctx, k.step, c.Tag{Type: c.TagGeneral, Name: "dog"})
	must(t, err)
	k.wantTold(t, "PutTag with no rules given", "vocabulary.changed reset")
}
