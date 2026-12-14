package sqlitelib

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// ADR 0035: only the first key of an order can use an index; the others are
// sorted by SQLite in memory. This measures the expanded view of a whole
// library in one key and in three.
func TestAnExpandedViewOfAWholeLibraryInSeveralKeys(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped with -short")
	}
	const n, perDir = 150_000, 500
	lib := open(t)
	root := filepath.Join(t.TempDir(), "lib")
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	exts := []string{"png", "jpg", "webp", "gif", "mp4"}
	for d := 0; d < n/perDir; d++ {
		entries := make([]c.ScanEntry, perDir)
		for i := range entries {
			k := d*perDir + i
			at := base.Add(time.Duration(k) * time.Second)
			kind := c.KindImage
			if k%5 == 4 {
				kind = c.KindVideo
			}
			entries[i] = c.ScanEntry{Name: fmt.Sprintf("f-%06d.%s", k, exts[k%5]), Kind: kind, Size: int64(k % 977), CreatedAt: at, ModifiedAt: at}
		}
		testkit.Must(t, lib.UpsertScan(ctx, filepath.Join(root, fmt.Sprintf("d%03d", d)), entries))
	}
	top, err := lib.EnsureDir(ctx, root)
	testkit.Must(t, err)
	for _, run := range []struct {
		what  string
		order []c.SortBy
	}{
		{"added, newest first", nil},
		{"kind, file type, size", []c.SortBy{{Key: c.SortKind, Ascending: true}, {Key: c.SortExt, Ascending: true}, {Key: c.SortSize}}},
		{"name, then added", []c.SortBy{{Key: c.SortName, Ascending: true}, {Key: c.SortCreated}}},
	} {
		start := time.Now()
		ids, err := lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{top.ID}, Recursive: true, Order: run.order})
		testkit.Must(t, err)
		t.Logf("%-24s %d files in %v", run.what, len(ids), time.Since(start).Round(time.Millisecond))
		if len(ids) != n {
			t.Fatalf("%s: %d files, want %d", run.what, len(ids), n)
		}
	}
}
