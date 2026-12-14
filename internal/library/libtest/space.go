package libtest

import (
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Settings › Storage (board 70): the pictures by extension, and the tables.

func testExtSpaceSumsTheLibraryFolder(t *testing.T, l Store) {
	a, _, _ := fill(t, l) // /lib/a: a.png 30, b.png 10; /lib/a/deep: c.png 20
	hidden := entry("h.png", 5, t0)
	hidden.Hidden = true
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a/deep"), []c.ScanEntry{entry("c.png", 20, t0), entry("d.JPG", 100, t0), hidden}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a/skip"), []c.ScanEntry{entry("s.png", 7, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 30, t0), entry("b.png", 10, t0), entry("gone.png", 9, t0), entry("noext", 3, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/elsewhere"), []c.ScanEntry{entry("x.png", 1000, t0)}))
	root, _ := l.EnsureDir(ctx, p("/lib/a"))
	skip, _ := l.EnsureDir(ctx, p("/lib/a/skip"))
	testkit.Must(t, l.SetLibrary(ctx, root.ID, true))
	testkit.Must(t, l.SetExcluded(ctx, skip.ID, c.ExcludedByIgnore))
	names, err := l.FileNames(ctx, root.ID)
	testkit.Must(t, err)
	for _, n := range names {
		if n.Name == "gone.png" {
			testkit.Must(t, l.MarkMissing(ctx, []c.FileID{n.ID}))
		}
	}
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{a}, t0.Add(time.Hour)))

	got, err := l.ExtSpace(ctx, root.ID, c.NsfwAll)
	testkit.Must(t, err)
	want := []c.ExtSpace{{Ext: "jpg", Files: 1, Bytes: 100}, {Ext: "png", Files: 3, Bytes: 35}, {Ext: "", Files: 1, Bytes: 3}}
	if !slices.Equal(got, want) {
		t.Errorf("by extension: %+v\nwant %+v (hidden in; deleted, missing, excluded and outside out)", got, want)
	}
}

func testTableSpaceIsLargestFirst(t *testing.T, l Store) {
	fill(t, l)
	got, err := l.TableSpace(ctx)
	testkit.Must(t, err)
	if got == nil {
		t.Fatal("nil, not an empty list")
	}
	seen := map[string]bool{}
	for i, tb := range got {
		if tb.Name == "" || tb.Bytes <= 0 || seen[tb.Name] {
			t.Errorf("table %d: %+v", i, tb)
		}
		seen[tb.Name] = true
		if i > 0 && got[i-1].Bytes < tb.Bytes {
			t.Errorf("not largest first: %+v", got)
		}
	}
}
