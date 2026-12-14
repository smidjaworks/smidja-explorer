package libtest

import (
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// testHiddenFilesAreLeftOutUnlessShown: a file listed as hidden keeps its
// row and its mark, and a query takes it only with ShowHidden. Listed again
// without the mark, it is an ordinary file.
func testHiddenFilesAreLeftOutUnlessShown(t *testing.T, l Store) {
	hidden := entry("h.png", 5, t0.Add(3*time.Hour))
	hidden.Hidden = true
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 30, t0), hidden}))
	dir, _ := l.EnsureDir(ctx, p("/lib/a"))
	at := c.Query{Dirs: []c.DirID{dir.ID}, Order: oldestFirst}

	shown := query(t, l, c.Query{Dirs: at.Dirs, Order: oldestFirst, ShowHidden: true})
	if len(shown) != 2 {
		t.Fatalf("with ShowHidden: %v, want both files", shown)
	}
	if got := query(t, l, at); !slices.Equal(got, shown[:1]) {
		t.Errorf("without ShowHidden: %v, want %v", got, shown[:1])
	}
	if rows, _ := l.Files(ctx, shown[1:]); len(rows) != 1 || !rows[0].Hidden {
		t.Errorf("the hidden file's row: %+v", rows)
	}

	hidden.Hidden = false
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 30, t0), hidden}))
	if got := query(t, l, at); !slices.Equal(got, shown) {
		t.Errorf("after the mark went: %v, want %v", got, shown)
	}
}

// testHiddenFolderIsLeftOutUnlessShown: a recursive query, in the library or
// not, leaves out a hidden folder and everything below it unless ShowHidden.
// A hidden folder asked for by itself is still listed; the mark comes off.
func testHiddenFolderIsLeftOutUnlessShown(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	root, _ := l.EnsureDir(ctx, p("/lib/a"))
	deep, _ := l.EnsureDir(ctx, p("/lib/a/deep"))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a/deep/below"), []c.ScanEntry{entry("d.png", 1, t0.Add(4*time.Hour))}))
	testkit.Must(t, l.SetLibrary(ctx, root.ID, true))
	testkit.Must(t, l.SetDirHidden(ctx, deep.ID, true))

	if kids, _ := l.ChildDirs(ctx, root.ID); len(kids) != 1 || !kids[0].Hidden {
		t.Errorf("the hidden child in the tree: %+v", kids)
	}
	for _, inLib := range []bool{false, true} {
		q := c.Query{Dirs: []c.DirID{root.ID}, Recursive: true, InLibrary: inLib, Order: oldestFirst}
		if got := query(t, l, q); !slices.Equal(got, []c.FileID{a, b}) {
			t.Errorf("in library %v, without ShowHidden: %v, want %v", inLib, got, []c.FileID{a, b})
		}
		q.ShowHidden = true
		if got := query(t, l, q); len(got) != 4 {
			t.Errorf("in library %v, with ShowHidden: %v, want 4 files", inLib, got)
		}
	}
	if got := query(t, l, c.Query{Dirs: []c.DirID{deep.ID}, Recursive: true}); len(got) != 2 {
		t.Errorf("the hidden folder asked for itself: %v", got)
	}

	testkit.Must(t, l.SetDirHidden(ctx, deep.ID, false))
	if got, _ := l.Dir(ctx, deep.ID); got.Hidden {
		t.Errorf("the mark did not come off")
	}
	if got := query(t, l, c.Query{Dirs: []c.DirID{root.ID}, Recursive: true}); !slices.Contains(got, cc) || len(got) != 4 {
		t.Errorf("after the mark came off: %v", got)
	}
}
