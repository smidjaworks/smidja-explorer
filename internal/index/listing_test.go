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

// shortChunks makes listChunk small for one test, so a long folder is a
// few dozen files on the disk and not thousands. listChunk is the package's,
// so a test that calls this does not run in parallel: those that do wait
// until it has ended.
func shortChunks(t *testing.T) {
	t.Helper()
	was := listChunk
	listChunk = 16
	t.Cleanup(func() { listChunk = was })
}

// many makes a folder of n empty files.
func many(t *testing.T, n int) string {
	t.Helper()
	root := t.TempDir()
	for i := range n {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%05d.png", i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestALongListingSaysHowFarItIs(t *testing.T) {
	shortChunks(t)
	root := many(t, listChunk+5)
	lib := memlib.New()
	var told []int
	s := &Scanner{Files: platformtest.NewFake(), Store: lib, Listed: func(path string, files int) {
		if path != c.CleanDirPath(root) {
			t.Errorf("told of %q", path)
		}
		told = append(told, files)
	}}
	dir, err := s.ScanDir(bg, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(told) != 2 || told[0] != listChunk || told[1] != listChunk+5 {
		t.Errorf("told %v, want %d then %d", told, listChunk, listChunk+5)
	}
	if got := names(t, lib, c.Query{Dirs: []c.DirID{dir.ID}}); len(got) != listChunk+5 {
		t.Errorf("stored %d files, want %d", len(got), listChunk+5)
	}

	// A short listing, and a walk, say nothing.
	told = nil
	short := many(t, 3)
	if _, err := s.ScanDir(bg, short); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ScanTree(bg, root, nil); err != nil {
		t.Fatal(err)
	}
	if len(told) != 0 {
		t.Errorf("told %v of a short listing and a walk", told)
	}
}

func TestALongListingStopsBetweenTwoParts(t *testing.T) {
	shortChunks(t)
	root := many(t, 2*listChunk+1)
	ctx, cancel := context.WithCancel(bg)
	defer cancel()
	parts := 0
	s := &Scanner{Files: platformtest.NewFake(), Store: memlib.New(), Listed: func(string, int) {
		parts++
		cancel()
	}}
	if _, err := s.ScanDir(ctx, root); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped listing: %v, want context.Canceled", err)
	}
	if parts != 1 {
		t.Errorf("%d parts written after the stop, want 1", parts)
	}
}
