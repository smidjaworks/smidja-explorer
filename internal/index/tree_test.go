package index

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

func TestScanTree(t *testing.T) {
	t.Parallel()
	ctx := bg
	root := t.TempDir()
	write(t, filepath.Join(root, "a.png"), "aa")
	write(t, filepath.Join(root, "sub", "deep.jpg"), "d")
	write(t, filepath.Join(root, "sub", "deeper", "x.png"), "x")

	lib := memlib.New()
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	calls := 0
	got, err := s.ScanTree(ctx, root, func(Progress) { calls++ })
	if err != nil {
		t.Fatal(err)
	}
	if got.Folders != 3 || got.Files != 3 || got.Skipped != 0 || calls != 3 {
		t.Errorf("progress %+v after %d reports, want 3 folders and 3 files", got, calls)
	}
	dir, _ := lib.EnsureDir(ctx, root)
	all := c.Query{Dirs: []c.DirID{dir.ID}, Recursive: true}
	if found := names(t, lib, all); len(found) != 3 {
		t.Errorf("files under the root: %v", found)
	}

	// A file that goes away is marked missing by the next walk.
	if err := os.Remove(filepath.Join(root, "sub", "deeper", "x.png")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ScanTree(ctx, root, nil); err != nil {
		t.Fatal(err)
	}
	if found := names(t, lib, all); len(found) != 2 {
		t.Errorf("after a file left: %v", found)
	}
}

func TestScanTreeLeavesAnUnreachableRootAlone(t *testing.T) {
	t.Parallel()
	ctx := bg
	root := filepath.Join(t.TempDir(), "lib")
	write(t, filepath.Join(root, "a.png"), "aa")
	lib := memlib.New()
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	if _, err := s.ScanTree(ctx, root, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(root, root+"-away"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ScanTree(ctx, root, nil); !errors.Is(err, ErrRootUnreadable) {
		t.Fatalf("error %v, want ErrRootUnreadable", err)
	}
	dir, _ := lib.EnsureDir(ctx, root)
	if found := names(t, lib, c.Query{Dirs: []c.DirID{dir.ID}}); len(found) != 1 {
		t.Errorf("the files of a root that is away must stay: %v", found)
	}
}

func TestScanTreeStopsWhenCancelled(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "sub", "a.png"), "a")
	ctx, cancel := context.WithCancel(bg)
	s := &Scanner{Files: platformtest.NewFake(), Store: memlib.New()}
	got, err := s.ScanTree(ctx, root, func(Progress) { cancel() })
	if !errors.Is(err, context.Canceled) || got.Folders != 1 {
		t.Errorf("progress %+v, error %v; want one folder, then cancelled", got, err)
	}
}
