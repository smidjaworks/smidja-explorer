package index

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// A folder outside every library forgets the files gone from it: those
// gone now, one marked missing before, and those below a subfolder gone;
// each is told as forgotten, and none is left missing.
func TestAFolderOutsideTheLibraryForgetsGoneFiles(t *testing.T) {
	eachStore(t, func(t *testing.T, lib identityStore) {
		ctx := bg
		root := t.TempDir()
		for _, name := range []string{"a.png", "b.png", "d.png", filepath.Join("sub", "c.png")} {
			write(t, filepath.Join(root, name), name)
		}
		var got []c.Seen
		s := &Scanner{Files: platformtest.NewFake(), Store: lib, Seen: func(_ context.Context, seen []c.Seen) { got = append(got, seen...) }}
		_, err := s.ScanDir(ctx, root)
		must(t, err)
		_, err = s.ScanDir(ctx, filepath.Join(root, "sub"))
		must(t, err)
		must(t, lib.MarkMissing(ctx, []c.FileID{fileAt(t, lib, filepath.Join(root, "d.png"))})) // missing from before
		must(t, os.Remove(filepath.Join(root, "a.png")))
		must(t, os.Remove(filepath.Join(root, "d.png")))
		must(t, os.RemoveAll(filepath.Join(root, "sub")))
		_, err = s.ScanDir(ctx, root)
		must(t, err)

		if left, _ := lib.QueryIDs(ctx, c.Query{Missing: true, ShowHidden: true}); len(left) != 0 {
			t.Errorf("missing rows left: %v", left)
		}
		if all, _ := lib.QueryIDs(ctx, c.Query{ShowHidden: true}); len(all) != 1 || fileAt(t, lib, filepath.Join(root, "b.png")) != all[0] {
			t.Errorf("rows %v, want b.png's only", all)
		}
		want := []string{"outside.forgotten a.png", "outside.forgotten c.png", "outside.forgotten d.png"}
		if ops := opsOf(got); !slices.Equal(ops, want) {
			t.Errorf("told %v, want %v", ops, want)
		}
	})
}

// A library folder keeps marking its gone files missing, and tells them
// as gone.
func TestALibraryFolderKeepsGoneFilesMissing(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "go.png"), "x")
	s, got := seenScanner(t, root)
	must(t, os.Remove(filepath.Join(root, "go.png")))
	_, err := s.ScanDir(bg, root)
	must(t, err)
	if ops := opsOf(*got); !slices.Equal(ops, []string{"outside.gone go.png"}) {
		t.Errorf("told %v", ops)
	}
	if left, _ := s.Store.QueryIDs(bg, c.Query{Missing: true}); len(left) != 1 {
		t.Errorf("missing rows: %v, want go.png's", left)
	}
}
