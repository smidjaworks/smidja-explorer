package index

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// emptyFiles writes n empty files into dir.
func emptyFiles(t *testing.T, dir string, n int) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := range n {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%05d.png", i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWalkOutLeavesOutTheFoldersItIsToldTo(t *testing.T) {
	t.Parallel()
	ctx := bg
	root := t.TempDir()
	write(t, filepath.Join(root, "a.png"), "a")
	write(t, filepath.Join(root, "kept", "b.png"), "b")
	write(t, filepath.Join(root, "skipped", "c.png"), "c")
	lib := memlib.New()
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	got, err := s.WalkOut(ctx, root, Walk{Skip: func(d c.Dir) bool { return d.Name == "skipped" }})
	if err != nil {
		t.Fatal(err)
	}
	if got.Folders != 2 || got.Files != 2 {
		t.Errorf("progress %+v, want 2 folders and 2 files", got)
	}
	dir, _ := lib.EnsureDir(ctx, root)
	if found := names(t, lib, c.Query{Dirs: []c.DirID{dir.ID}, Recursive: true}); len(found) != 2 {
		t.Errorf("files below the root: %v", found)
	}
	kids, _ := lib.ChildDirs(ctx, dir.ID)
	if len(kids) != 2 {
		t.Errorf("a skipped folder keeps its row for the tree: %+v", kids)
	}
}

func TestWalkOutCountsUpInsideALongFolder(t *testing.T) {
	shortChunks(t)
	root := t.TempDir()
	emptyFiles(t, root, 2*listChunk+10)
	var seen []int
	s := &Scanner{Files: platformtest.NewFake(), Store: memlib.New()}
	got, err := s.WalkOut(bg, root, Walk{Report: func(p Progress) { seen = append(seen, p.Files) }})
	if err != nil {
		t.Fatal(err)
	}
	want := []int{listChunk, 2 * listChunk, 2*listChunk + 10, 2*listChunk + 10}
	if fmt.Sprint(seen) != fmt.Sprint(want) || got.Files != 2*listChunk+10 {
		t.Errorf("reports %v, want %v", seen, want)
	}
}

func TestWalkOutStoppedKeepsWhatItFound(t *testing.T) {
	shortChunks(t)
	ctx, cancel := context.WithCancel(bg)
	root := t.TempDir()
	write(t, filepath.Join(root, "a.png"), "a")
	emptyFiles(t, filepath.Join(root, "big"), 3*listChunk)
	lib := memlib.New()
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	got, err := s.WalkOut(ctx, root, Walk{Report: func(p Progress) {
		if p.Files > listChunk {
			cancel() // during the long folder, after its first part
		}
	}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want cancelled", err)
	}
	dir, _ := lib.EnsureDir(bg, root)
	found := names(t, lib, c.Query{Dirs: []c.DirID{dir.ID}, Recursive: true})
	if len(found) != 1+listChunk || got.Folders != 1 {
		t.Errorf("%d files stored after %+v, want the root's file and the first part", len(found), got)
	}
}
