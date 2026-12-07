package apptest

import (
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// SweepLib is a library with three files, the second of them missing:
// the sweeps' tests build on it, the feature's and the assembly's.
func SweepLib(t *testing.T) (*memlib.Library, []c.FileID) {
	t.Helper()
	ctx := Ctx
	lib := memlib.New()
	dir := filepath.Join(t.TempDir(), "lib")
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	entries := []c.ScanEntry{
		{Name: "a.png", Size: 1, ModifiedAt: at}, {Name: "b.png", Size: 2, ModifiedAt: at}, {Name: "c.png", Size: 3, ModifiedAt: at},
	}
	if err := lib.UpsertScan(ctx, dir, entries); err != nil {
		t.Fatal(err)
	}
	d, err := lib.EnsureDir(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	if err != nil || len(ids) != 3 {
		t.Fatalf("files: %v, %v", ids, err)
	}
	if err := lib.MarkMissing(ctx, ids[1:2]); err != nil {
		t.Fatal(err)
	}
	return lib, ids
}

// PutThumbs gives each file a normal thumbnail of size bytes.
func PutThumbs(t *testing.T, store c.ThumbStore, size int, ids ...c.FileID) {
	t.Helper()
	for _, id := range ids {
		if err := store.Put(Ctx, id, c.ThumbNormal, "v", make([]byte, size)); err != nil {
			t.Fatal(err)
		}
	}
}

// StoredIDs are the files store holds a thumbnail of.
func StoredIDs(t *testing.T, store c.ThumbStore) []c.FileID {
	t.Helper()
	ids, err := store.FileIDs(Ctx, 0, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// PutVectors gives each file a vector of model in s.
func PutVectors(t *testing.T, s c.VectorStore, model string, files ...c.FileID) {
	t.Helper()
	for _, f := range files {
		if err := s.PutVector(Ctx, model, f, c.ViewRef{Kind: c.ViewImage}, []float32{1, 0}); err != nil {
			t.Fatal(err)
		}
	}
}
