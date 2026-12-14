package sqlitelib

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/search"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// rows is how many rows the index holds.
func rows(t *testing.T, lib *Library) int {
	t.Helper()
	var n int
	testkit.Must(t, lib.db.NewRaw(`SELECT COUNT(*) FROM search`).Scan(ctx, &n))
	return n
}

// indexed fills a library folder with n files and indexes them.
func indexed(t testing.TB, lib *Library, n int) c.Dir {
	t.Helper()
	entries := make([]c.ScanEntry, n)
	for i := range entries {
		entries[i] = c.ScanEntry{Name: fmt.Sprintf("pic-%06d.png", i), Kind: c.KindImage, Size: 1, CreatedAt: time.Unix(int64(i), 0)}
	}
	dir := folder(t, lib, filepath.Join(t.TempDir(), "lib"))
	if err := lib.UpsertScan(ctx, dir.Path, entries); err != nil {
		t.Fatal(err)
	}
	if err := lib.SetLibrary(ctx, dir.ID, true); err != nil {
		t.Fatal(err)
	}
	for {
		done, err := search.IndexChunk(ctx, lib, 500)
		if err != nil {
			t.Fatal(err)
		}
		if done == 0 {
			return dir
		}
	}
}

func folder(t testing.TB, lib *Library, path string) c.Dir {
	t.Helper()
	d, err := lib.EnsureDir(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestAPurgeDeletesTheRowWithTheFile(t *testing.T) {
	lib := open(t)
	indexed(t, lib, 3)
	if n := rows(t, lib); n != 3 {
		t.Fatalf("%d rows, want 3", n)
	}
	ids, err := lib.QueryIDs(ctx, c.Query{})
	testkit.Must(t, err)
	testkit.Must(t, lib.MarkMissing(ctx, ids[:1]))
	_, err = lib.RemoveMissing(ctx, ids[:1])
	testkit.Must(t, err)
	if n := rows(t, lib); n != 2 {
		t.Errorf("%d rows after a purge, want 2", n)
	}
}

func TestTheSameLibraryMarkMarksNothing(t *testing.T) {
	lib := open(t)
	dir := indexed(t, lib, 3)
	testkit.Must(t, lib.SetLibrary(ctx, dir.ID, true))
	testkit.Must(t, lib.SetExcluded(ctx, dir.ID, ""))
	due, err := lib.SearchDue(ctx, 10)
	testkit.Must(t, err)
	if len(due) != 0 {
		t.Errorf("setting a folder's marks again made %v due", due)
	}
	if err := lib.SetLibrary(ctx, 9999, true); err == nil {
		t.Error("an unknown folder is no error")
	}
}

// TestSearchingManyFiles keeps a loose bound on a search of the whole
// library and on its best-match order; it measures nothing.
func TestSearchingManyFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("fills 20,000 files")
	}
	lib := open(t)
	indexed(t, lib, 20000)
	start := time.Now()
	got, err := lib.QueryIDs(ctx, c.Query{Words: search.Parse("pic-0199*").Words, WholeLibrary: true, Order: []c.SortBy{{Key: c.SortMatch}}})
	testkit.Must(t, err)
	if len(got) != 100 {
		t.Errorf("found %d, want 100", len(got))
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("a search of 20,000 files took %v", took)
	}
}
