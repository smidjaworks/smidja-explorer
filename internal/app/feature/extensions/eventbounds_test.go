package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// A folder that enters or leaves the library, marked or left out, tells
// its files as a reset; a write that changes nothing, and a folder of no
// files, tell nothing.
func TestAFolderEnteringOrLeavingTheLibraryIsTold(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	must(t, k.w.SetLibrary(tctx, k.dir.ID, true))
	k.wantTold(t, "marked again")
	must(t, k.w.SetLibrary(tctx, k.dir.ID, false))
	k.wantTold(t, "unmarked", "files.removed reset")
	must(t, k.w.SetLibrary(tctx, k.dir.ID, true))
	k.wantTold(t, "marked", "files.added reset")

	empty := k.folder(t, filepath.Join(k.dir.Path, "empty"), false)
	must(t, k.w.SetExcluded(tctx, empty.ID, c.ExcludedBySetting))
	k.wantTold(t, "a folder of no files left out")
	cats := k.folder(t, filepath.Join(k.dir.Path, "cats"), false)
	k.file(t, cats, "c.png")
	must(t, k.w.SetExcluded(tctx, cats.ID, c.ExcludedBySetting))
	k.wantTold(t, "left out", "files.removed reset")
	must(t, k.w.SetExcluded(tctx, cats.ID, ""))
	k.wantTold(t, "taken in again", "files.added reset")
}

// Such a folder is told to the extensions whose folders it touches alone;
// one that stays in the library by the folder above it, to those that name
// it.
func TestAFoldersBoundsAreToldByTheScope(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	other := k.folder(t, filepath.Join(t.TempDir(), "other"), true)
	k.file(t, other, "o.png")
	scoped(t, k.rig, k.id, other.ID)
	must(t, k.w.SetLibrary(tctx, k.dir.ID, false))
	k.wantTold(t, "a folder outside its own")
	must(t, k.w.SetLibrary(tctx, other.ID, false))
	k.wantTold(t, "its own folder", "files.removed reset")

	must(t, k.lib.SetLibrary(tctx, k.dir.ID, true))
	cats := k.folder(t, filepath.Join(k.dir.Path, "cats"), true)
	k.file(t, cats, "c.png")
	scoped(t, k.rig, k.id, cats.ID)
	must(t, k.w.SetLibrary(tctx, cats.ID, false))
	k.wantTold(t, "its folder kept by the one above", "files.removed reset")
	scoped(t, k.rig, k.id)
	must(t, k.w.SetLibrary(tctx, cats.ID, true))
	k.wantTold(t, "to an extension of every folder")
}

// A new file is told at the path it has when its MD5 is known, not where
// it was listed.
func TestANewFileMovedBeforeItsMD5IsToldWhereItIs(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	must(t, k.w.UpsertScan(tctx, k.dir.Path, []c.ScanEntry{{Name: "new.png", Size: 3}}))
	id := k.idOf(t, k.dir, "new.png")
	parent, err := k.lib.Dir(tctx, k.dir.Parent)
	must(t, err)
	must(t, k.lib.MoveDir(tctx, k.dir.ID, parent.ID, "moved"))
	k.told(t)
	_, err = k.w.ClaimNew(tctx, id)
	must(t, err)
	k.wantTold(t, "ClaimNew", `files.added `+ref(id)+`,"path":"moved/new.png"}`)
}

// unreadLib does not give a folder's files.
type unreadLib struct{ *memlib.Library }

func (unreadLib) ScanState(context.Context, c.DirID) ([]c.ScanKnown, error) {
	return nil, errors.New("the database is locked")
}

// A listing whose folder could not be read is told as resets, not lost.
func TestAListingNotReadIsAReset(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	w := Watch(unreadLib{k.lib})
	w.Use(k.x)
	must(t, w.UpsertScan(tctx, k.dir.Path, []c.ScanEntry{{Name: "a.png", Size: 9}}))
	k.wantTold(t, "UpsertScan", "files.added reset", "files.changed reset")
}

// batchOf is a batch of changes of one event, as the hub gathers them.
func batchOf(changes ...Change) *batch {
	b := &batch{event: changes[0].Event, by: byOwner, seen: changes}
	for range changes {
		b.changes = append(b.changes, "sent")
	}
	return b
}

// What a batch names is judged again by the rules and the folders as they
// are when it is sent.
func TestABatchIsJudgedAgain(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	secret, cat := k.tag(t, "secret"), k.tag(t, "cat")
	at := func(name string) string { return filepath.Join(k.dir.Path, name) }
	outside := filepath.Join(filepath.Dir(k.dir.Path), "outside.png")
	added := batchOf(Change{Event: extensions.EventFilesAdded, Ref: k.b, Path: at("b.png")}, Change{Event: extensions.EventFilesAdded, Ref: k.a, Path: at("a.png")})
	removed := batchOf(Change{Event: extensions.EventFilesRemoved, Ref: k.a, Path: at("a.png")})
	gone := batchOf(Change{Event: extensions.EventFilesRemoved, Ref: k.a, Path: outside})
	moved := batchOf(Change{Event: extensions.EventFilesMoved, Ref: k.b, From: outside, Path: at("b.png")})
	tags := batchOf(Change{Event: extensions.EventTagsChanged, Ref: k.b, Path: at("b.png"), Added: []TagNamed{{cat, "cat"}, {secret, "secret"}}})
	vocabulary := batchOf(Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyMade, Tag: TagNamed{secret, "secret"}})
	all := []*batch{added, removed, gone, moved, tags, vocabulary}
	want := func(when string, want ...bool) {
		t.Helper()
		got := make([]bool, len(all))
		for i, b := range all {
			got[i] = k.x.stillTold(tctx, k.id, b)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", when, got, want)
		}
	}
	want("as they were told", true, true, true, true, true, true)
	k.hold([]c.FileID{k.a}, secret)
	want("a.png and the tag held back since", false, true, true, true, false, false)
	k.hold(nil)
	scoped(t, k.rig, k.id, k.dir.ID)
	want("kept to its folder since", true, true, false, false, true, true)
	k.x.HeldBack = nil
	want("the rules not read", false, false, false, false, false, false)
}

// A batch that waited while its file was held back is sent as a reset.
func TestABatchHeldBackWhileItWaitedIsAReset(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, _, _ := r.listened(t, 20*time.Millisecond)
	paused := &atomic.Bool{}
	paused.Store(true)
	r.x.UseEventHold(paused.Load)
	r.x.Tell(tctx, []Change{{Event: extensions.EventFilesAdded, Ref: 1, Path: `C:\lib\a.png`}})
	r.x.HeldBack = func(context.Context, []c.FileID) (map[c.FileID]bool, map[c.TagID]bool, error) {
		return map[c.FileID]bool{1: true}, nil, nil
	}
	paused.Store(false)
	if got := waitEvents(t, f, 1); !got[0].Reset || got[0].Changes != nil || got[0].Event != extensions.EventFilesAdded {
		t.Errorf("sent %+v, want a reset", got[0])
	}
}

// A batch whose file is held back before its retry is not sent again as
// it was: it comes back as a reset.
func TestABatchHeldBackBeforeItsRetryIsAReset(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, _, _ := r.listened(t, 20*time.Millisecond)
	f.Script(extensions.EventFilesAdded, exttest.Script{Status: 500})
	asked := &atomic.Int32{}
	r.x.HeldBack = func(_ context.Context, files []c.FileID) (map[c.FileID]bool, map[c.TagID]bool, error) {
		return map[c.FileID]bool{1: asked.Add(1) > 1}, nil, nil // free at the first send alone
	}
	r.x.Tell(tctx, []Change{{Event: extensions.EventFilesAdded, Ref: 1, Path: `C:\lib\a.png`}})
	apptest.EventuallyWithin(t, slow, "the reset", func() bool {
		return slices.ContainsFunc(sentEvents(f), func(e eventRequest) bool { return e.Reset })
	})
	got := sentEvents(f)
	if first := slices.IndexFunc(got, func(e eventRequest) bool { return e.Reset }); first != 1 || got[0].Seq != 1 || got[1].Seq != 2 {
		raw, err := json.Marshal(got)
		must(t, err)
		t.Errorf("sent %s, want the batch once, then a reset", raw)
	}
}
