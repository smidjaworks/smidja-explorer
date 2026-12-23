package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"reflib/internal/app/feature/browse"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// countingLib counts the reads of subfolders.
type countingLib struct {
	*memlib.Library
	childDirs atomic.Int32
}

func (l *countingLib) ChildDirs(ctx context.Context, parent c.DirID) ([]c.Dir, error) {
	l.childDirs.Add(1)
	return l.Library.ChildDirs(ctx, parent)
}

// countingPlat counts the questions about drives.
type countingPlat struct {
	*platformtest.Fake
	driveKinds atomic.Int32
}

func (p *countingPlat) DriveKind(path string) (string, error) {
	p.driveKinds.Add(1)
	return p.Fake.DriveKind(path)
}

func TestAFolderViewReadsItsSubfoldersAtOnce(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	ctx := tctx
	root := t.TempDir()
	const n = 12
	for i := range n {
		dir := filepath.Join(root, fmt.Sprintf("d%02d", i))
		if i%2 == 0 {
			dir = filepath.Join(dir, "inner")
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	lib, plat := &countingLib{Library: memlib.New()}, &countingPlat{Fake: platformtest.NewFake()}
	core := NewCore(lib, plat, plat, aRun())
	if _, err := core.Scan.ScanTree(ctx, root, nil); err != nil {
		t.Fatal(err)
	}
	lib.childDirs.Store(0)
	loc, err := browse.NewNavService(core.Browser).Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	// Once for the listing and once for the tiles; once each for the tiles,
	// the folder and the crumbs. None of it grows with the number of
	// subfolders.
	if got := lib.childDirs.Load(); got > 2 {
		t.Errorf("subfolders read %d times, want at most twice", got)
	}
	if got := plat.driveKinds.Load(); got > 3 {
		t.Errorf("the drive asked about %d times, want at most three times", got)
	}
	if len(loc.Dirs) != n {
		t.Fatalf("%d tiles, want %d", len(loc.Dirs), n)
	}
	for i, d := range loc.Dirs {
		if want := i%2 == 0; d.HasChildren != want || !d.CanBeLibrary {
			t.Errorf("%s: has subfolders %v, may be a library folder %v; want %v, true", d.Name, d.HasChildren, d.CanBeLibrary, want)
		}
	}
}
