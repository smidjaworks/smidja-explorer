package libtest

import (
	"errors"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// pinPaths are the stored pins' paths, by position.
func pinPaths(t *testing.T, l Store) []string {
	t.Helper()
	pins, err := l.Pins(ctx)
	testkit.Must(t, err)
	out := []string{}
	for i, pin := range pins {
		if pin.Position != i {
			t.Errorf("pin %d is at position %d, want %d", pin.ID, pin.Position, i)
		}
		out = append(out, pin.Path)
	}
	return out
}

// addPin pins a folder or a file at a position.
func addPin(t *testing.T, l Store, kind c.PinKind, path string, at int) c.Pin {
	t.Helper()
	pin, err := l.AddPin(ctx, c.Pin{Kind: kind, Path: path, Icon: "folder", Tint: "ink"}, at)
	testkit.Must(t, err)
	return pin
}

// testPinsKeepTheOwnersOrder: a pin goes where it is put, held at the ends;
// moving and removing one numbers the others again; the pin's own name, icon
// and tint are written; an unknown pin is ErrNoRow.
func testPinsKeepTheOwnersOrder(t *testing.T, l Store) {
	a := addPin(t, l, c.PinDir, p("/a"), 0)
	b := addPin(t, l, c.PinDir, p("/b"), 99)
	addPin(t, l, c.PinDir, p("/c"), 1)
	if got, want := pinPaths(t, l), []string{p("/a"), p("/c"), p("/b")}; !slices.Equal(got, want) {
		t.Fatalf("added: %v, want %v", got, want)
	}
	testkit.Must(t, l.MovePin(ctx, b.ID, -5))
	if got, want := pinPaths(t, l), []string{p("/b"), p("/a"), p("/c")}; !slices.Equal(got, want) {
		t.Errorf("moved to the top: %v, want %v", got, want)
	}
	testkit.Must(t, l.RemovePin(ctx, a.ID))
	if got, want := pinPaths(t, l), []string{p("/b"), p("/c")}; !slices.Equal(got, want) {
		t.Errorf("one removed: %v, want %v", got, want)
	}
	b.Label, b.Icon, b.Tint = "Poses", "star", "warm"
	testkit.Must(t, l.UpdatePin(ctx, b))
	pins, err := l.Pins(ctx)
	testkit.Must(t, err)
	if got := pins[0]; got.Label != "Poses" || got.Icon != "star" || got.Tint != "warm" || got.Kind != c.PinDir {
		t.Errorf("changed: %+v", got)
	}
	for name, err := range map[string]error{
		"UpdatePin": l.UpdatePin(ctx, c.Pin{ID: a.ID, Kind: c.PinDir, Path: p("/a")}),
		"MovePin":   l.MovePin(ctx, a.ID, 0),
		"RemovePin": l.RemovePin(ctx, a.ID),
	} {
		if !errors.Is(err, c.ErrNoRow) {
			t.Errorf("%s of an unknown pin: %v, want ErrNoRow", name, err)
		}
	}
}

// testPinFollowsItsTarget: a pin is linked to the row at its path and
// follows a rename or a move made in the app, a file pin too; a path with no
// row gives a pin without a link.
func testPinFollowsItsTarget(t *testing.T, l Store) {
	_, _, deep := fill(t, l)
	top, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	folder := addPin(t, l, c.PinDir, p("/LIB/A"), 0)
	file := addPin(t, l, c.PinFile, p("/lib/a/deep/C.png"), 1)
	none := addPin(t, l, c.PinDir, p("/nowhere"), 2)
	if folder.Dir != top.ID || file.File != deep || none.Dir != 0 || none.File != 0 {
		t.Fatalf("linked: folder %d (want %d), file %d (want %d), none %+v", folder.Dir, top.ID, file.File, deep, none)
	}
	testkit.Must(t, l.MoveDir(ctx, top.ID, top.Parent, "album"))
	if got, want := pinPaths(t, l), []string{p("/lib/album"), p("/lib/album/deep/c.png"), p("/nowhere")}; !slices.Equal(got, want) {
		t.Errorf("after the folder's rename: %v, want %v", got, want)
	}
	other, err := l.EnsureDir(ctx, p("/lib/other"))
	testkit.Must(t, err)
	testkit.Must(t, l.MoveFile(ctx, deep, other.ID, "moved.png", c.KindImage))
	if got := pinPaths(t, l)[1]; got != p("/lib/other/moved.png") {
		t.Errorf("after the file's move: %s", got)
	}
}

// testPinOutlivesItsRow: when the row of a pinned file goes, the pin stays
// with its last path and no link; a new link is found by its path again.
func testPinOutlivesItsRow(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	dir, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	pin := addPin(t, l, c.PinFile, p("/lib/a/a.png"), 0)
	testkit.Must(t, l.MoveFile(ctx, a, dir.ID, "renamed.png", c.KindImage))
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a}))
	_, err = l.RemoveMissing(ctx, []c.FileID{a})
	testkit.Must(t, err)
	pins, err := l.Pins(ctx)
	testkit.Must(t, err)
	if got := pins[0]; got.File != 0 || got.Path != p("/lib/a/renamed.png") {
		t.Fatalf("after the row went: %+v", got)
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("renamed.png", 30, t0)}))
	pin.Path = pins[0].Path
	testkit.Must(t, l.UpdatePin(ctx, pin))
	pins, err = l.Pins(ctx)
	testkit.Must(t, err)
	if pins[0].File == 0 || pins[0].File == a {
		t.Errorf("looked again: linked to %d, want the new row", pins[0].File)
	}
}

// testPruneKeepsPinnedFolders: a folder with a pin, and one holding a pinned
// file, stay with the folders above them; nothing else is kept for a pin.
func testPruneKeepsPinnedFolders(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	_, err := l.EnsureDir(ctx, p("/old/pinned/below"))
	testkit.Must(t, err)
	testkit.Must(t, l.UpsertScan(ctx, p("/old/holder"), []c.ScanEntry{entry("kept.png", 1, t0)}))
	_, err = l.EnsureDir(ctx, p("/old/other"))
	testkit.Must(t, err)
	addPin(t, l, c.PinDir, p("/old/pinned"), 0)
	addPin(t, l, c.PinFile, p("/old/holder/kept.png"), 1)
	now = t0.Add(48 * time.Hour)
	_, err = l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	if !hasDir(t, l, "old", "pinned") || !hasDir(t, l, "old", "holder") {
		t.Errorf("a pinned folder, or the folder of a pinned file, was pruned")
	}
	if hasDir(t, l, "old", "other") || hasDir(t, l, "old", "pinned", "below") {
		t.Errorf("a folder without a pin was kept")
	}
	pins, err := l.Pins(ctx)
	testkit.Must(t, err)
	if pins[0].Dir == 0 || pins[1].File == 0 {
		t.Errorf("a pin lost its row: %+v", pins)
	}
}
