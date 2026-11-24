package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestMissingFilesAreListedAndRemovedByHand(t *testing.T) {
	ctx := context.Background()
	core, _, root := newCore(t)
	t.Cleanup(core.Scans.Stop)
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	lib := NewLibraryService(core)

	a := filepath.Join(root, "a.png")
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	if _, err := core.Scan.ScanDir(ctx, root); err != nil {
		t.Fatal(err)
	}
	if n, err := lib.MissingCount(); err != nil || n != 1 {
		t.Fatalf("missing count: %d (%v), want 1", n, err)
	}
	list, err := lib.Missing()
	if err != nil || len(list) != 1 || list[0].Name != "a.png" || list[0].Dir != root || list[0].SeenMs == 0 {
		t.Fatalf("missing list: %+v (%v)", list, err)
	}

	// Back on disk before the next listing: kept, and counted.
	if err := os.WriteFile(a, []byte("again"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := lib.RemoveMissing([]int64{list[0].ID})
	if err != nil || len(got.Removed) != 0 || got.Back != 1 {
		t.Fatalf("removing a file that is back: %+v (%v)", got, err)
	}

	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	got, err = lib.RemoveMissing([]int64{list[0].ID, 424242})
	if err != nil || len(got.Removed) != 1 || got.Removed[0] != list[0].ID || got.Back != 0 {
		t.Fatalf("removing the missing file: %+v (%v)", got, err)
	}
	if n, _ := lib.MissingCount(); n != 0 {
		t.Errorf("missing after the removal: %d", n)
	}
}
