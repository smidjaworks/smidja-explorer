package app

import (
	"os"
	"slices"
	"sync"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"

	c "reflib/internal/contracts"
)

// pinRig is the ops rig with the pin service and the events it sent.
type pinRig struct {
	*opsRig
	pins *browse.PinService

	mu     sync.Mutex
	events int
}

func newPinRig(t *testing.T) *pinRig {
	t.Helper()
	r := &pinRig{opsRig: newOpsRig(t)}
	r.pins = browse.NewPinService(r.core.Browser)
	r.core.UseEvents(func(name string, _ any) {
		if name == api.EvPinsChanged {
			r.mu.Lock()
			r.events++
			r.mu.Unlock()
		}
	})
	return r
}

// sent is how many pins.changed went out so far.
func (r *pinRig) sent() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.events
}

// dirID is the row of the folder at rel.
func (r *pinRig) dirID(t *testing.T, rel string) int64 {
	t.Helper()
	d, err := r.core.Lib.EnsureDir(tctx, r.path(rel))
	if err != nil {
		t.Fatal(err)
	}
	return int64(d.ID)
}

// list is the pins as the sidebar gets them.
func (r *pinRig) list(t *testing.T) api.PinList {
	t.Helper()
	got, err := r.pins.Pins(tctx)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAPinFollowsARenameInTheApp(t *testing.T) {
	t.Parallel()
	r := newPinRig(t)
	tree, err := r.pins.PinDir(r.dirID(t, "A/tree"), 0)
	if err != nil || tree.Icon != "folder" || tree.Tint != api.TintInk || tree.Name != "tree" {
		t.Fatalf("pinned a folder: %+v, %v", tree, err)
	}
	file, err := r.pins.PinFile(r.file(t, "A/tree/deep/t2.png"), 1)
	if err != nil || file.Icon != "image" || file.Kind != api.PinFile {
		t.Fatalf("pinned a file: %+v, %v", file, err)
	}
	before := r.sent()
	if _, err := r.ops.RenameDir(tree.Dir, "poses"); err != nil {
		t.Fatal(err)
	}
	got := r.list(t).Pins
	if got[0].Path != r.path("A/poses") || got[1].Path != r.path("A/poses/deep/t2.png") || got[0].Away != "" {
		t.Errorf("after the rename: %+v", got)
	}
	if r.sent() != before+1 {
		t.Errorf("%d pins.changed after the rename, want 1", r.sent()-before)
	}
}

func TestAPinWhoseFolderIsGone(t *testing.T) {
	t.Parallel()
	r := newPinRig(t)
	pin, err := r.pins.PinDir(r.dirID(t, "outside"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(r.path("outside"), r.path("away")); err != nil {
		t.Fatal(err)
	}
	if got := r.list(t).Pins[0]; got.Away != api.UnreachableFolder || got.Path != r.path("outside") {
		t.Errorf("gone: %+v", got)
	}
	if err := os.Rename(r.path("away"), r.path("outside")); err != nil {
		t.Fatal(err)
	}
	if got, err := r.pins.LookAgain(pin.ID); err != nil || got.Away != "" || got.Dir != pin.Dir {
		t.Errorf("looked again: %+v, %v", got, err)
	}
	moved, err := r.pins.PointAt(pin.ID, r.path("B/keep"))
	if err != nil || moved.Path != r.path("B/keep") || moved.Name != "keep" || moved.Dir == pin.Dir {
		t.Errorf("pointed at another folder: %+v, %v", moved, err)
	}
	if _, err := r.pins.PointAt(pin.ID, r.path("nowhere")); code(err) != api.APINotFound {
		t.Errorf("pointed at no folder: %v", err)
	}
}

func TestChangingPins(t *testing.T) {
	t.Parallel()
	r := newPinRig(t)
	if r.list(t).Used {
		t.Fatal("used before the first pin")
	}
	a, _ := r.pins.PinDir(r.dirID(t, "A"), 0)
	b, _ := r.pins.PinDir(r.dirID(t, "B"), 1)
	if again, err := r.pins.PinDir(a.Dir, 1); err != nil || again.ID != a.ID || len(r.list(t).Pins) != 2 {
		t.Errorf("a folder pinned twice: %+v, %v", again, err)
	}
	if err := r.pins.Rename(a.ID, "  Refs "); err != nil {
		t.Fatal(err)
	}
	if err := r.pins.SetIcon(a.ID, "star", api.TintWarm); err != nil {
		t.Fatal(err)
	}
	if err := r.pins.SetIcon(a.ID, "rocket", api.TintWarm); code(err) != api.APIInvalid {
		t.Errorf("an icon not offered: %v", err)
	}
	if err := r.pins.Move(b.ID, 0); err != nil {
		t.Fatal(err)
	}
	got := r.list(t).Pins
	if got[0].ID != b.ID || got[1].Label != "Refs" || got[1].Icon != "star" || got[1].Tint != api.TintWarm {
		t.Errorf("changed: %+v", got)
	}
	if err := r.pins.Rename(a.ID, "A"); err != nil || r.list(t).Pins[1].Label != "" {
		t.Errorf("renamed to the folder's own name: %+v, %v", r.list(t).Pins[1], err)
	}
	for _, id := range []int64{a.ID, b.ID} {
		if err := r.pins.Unpin(id); err != nil {
			t.Fatal(err)
		}
	}
	if list := r.list(t); len(list.Pins) != 0 || !list.Used {
		t.Errorf("all unpinned: %+v", list)
	}
	if err := r.pins.Unpin(a.ID); code(err) != api.APINotFound {
		t.Errorf("an unknown pin: %v", err)
	}
}

func TestDroppedFromExplorerOntoThePins(t *testing.T) {
	t.Parallel()
	r := newPinRig(t)
	if _, err := r.pins.PinDir(r.dirID(t, "A"), 0); err != nil {
		t.Fatal(err)
	}
	paths := []string{r.path("outside/o.png"), r.path("B"), "relative"}
	if _, err := r.core.Dropped(tctx, paths, browse.DropTarget{Pin: "0"}); err != nil {
		t.Fatal(err)
	}
	got := r.list(t).Pins
	want := []string{r.path("outside/o.png"), r.path("B"), r.path("A")}
	if !slices.EqualFunc(got, want, func(p api.Pin, path string) bool { return p.Path == path }) {
		t.Fatalf("pins: %+v, want %v", got, want)
	}
	if got[0].File == 0 || got[0].Kind != api.PinFile || got[1].Dir == 0 {
		t.Errorf("not linked to their rows: %+v", got)
	}
}

func TestTheFoldsAreRemembered(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	s := NewSettingsService(core)
	if got, err := s.get(); err != nil || got.Folded == nil || len(got.Folded) != 0 {
		t.Fatalf("the default: %v, %v", got.Folded, err)
	}
	if err := s.SaveFolded([]string{"pins", "pc"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.get(); !slices.Equal(got.Folded, []string{"pins", "pc"}) {
		t.Errorf("saved: %v", got.Folded)
	}
}

// The folders whose Not in the library banner was closed are kept by path
// (board 168), each once, left alone by Set, and given back when shown again.
func TestTheClosedNotInLibraryBannersAreRemembered(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	s := NewSettingsService(core)
	if got, err := s.get(); err != nil || got.NotInLibraryHidden == nil || len(got.NotInLibraryHidden) != 0 {
		t.Fatalf("the default: %v, %v", got.NotInLibraryHidden, err)
	}
	if err := s.SaveNotInLibraryHidden([]string{`C:\Downloads`, `C:\Desktop`, `C:\Downloads`}); err != nil {
		t.Fatal(err)
	}
	got, _ := s.get()
	got.NotInLibraryHidden = nil
	if err := s.Set(got); err != nil {
		t.Fatal(err)
	}
	if got, _ = s.get(); !slices.Equal(got.NotInLibraryHidden, []string{`C:\Downloads`, `C:\Desktop`}) {
		t.Errorf("saved once each and left alone by Set: %v", got.NotInLibraryHidden)
	}
	if err := s.SaveNotInLibraryHidden(nil); err != nil {
		t.Fatal(err)
	}
	if got, _ = s.get(); got.NotInLibraryHidden == nil || len(got.NotInLibraryHidden) != 0 {
		t.Errorf("shown again everywhere: %v", got.NotInLibraryHidden)
	}
}

// Imported pins go after the owner's, each target once; one not on this
// computer is pinned as away, and an icon the sidebar does not offer is a
// new pin's.
func TestImportedPinsAreAddedAfterTheOwners(t *testing.T) {
	t.Parallel()
	r := newPinRig(t)
	if _, err := r.pins.PinDir(r.dirID(t, "outside"), 0); err != nil {
		t.Fatal(err)
	}
	before := r.sent()
	added, away, err := r.core.ImportPins(tctx, []c.Pin{
		{Kind: c.PinDir, Path: r.path("A/tree"), Label: "Trees", Icon: "star", Tint: api.TintWarm},
		{Kind: c.PinDir, Path: r.path("outside"), Label: "Theirs", Icon: "star", Tint: api.TintWarm},
		{Kind: c.PinDir, Path: r.path("not/here"), Icon: "sticker", Tint: "pink"},
	})
	if err != nil || added != 2 || away != 1 {
		t.Fatalf("added %d, away %d, %v; want 2, 1", added, away, err)
	}
	got := r.list(t).Pins
	if len(got) != 3 || got[0].Label != "" || got[1].Label != "Trees" || got[1].Dir == 0 || got[1].Away != "" {
		t.Fatalf("pins %+v", got)
	}
	if last := got[2]; last.Away != api.UnreachableFolder || last.Icon != "folder" || last.Tint != api.TintInk {
		t.Errorf("a target not here: %+v", last)
	}
	if r.sent() != before+1 {
		t.Errorf("%d pins.changed after the import, want 1", r.sent()-before)
	}
}
