package index

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// A folder outside every library forgets the files gone from it: those
// gone now, one marked missing before, and those below a subfolder gone;
// each is told as forgotten, and none is left missing.
func TestAFolderOutsideTheLibraryForgetsGoneFiles(t *testing.T) {
	t.Parallel()
	eachStore(t, func(t *testing.T, lib identityStore) {
		ctx := bg
		root := t.TempDir()
		for _, name := range []string{"a.png", "b.png", "d.png", filepath.Join("sub", "c.png")} {
			write(t, filepath.Join(root, name), name)
		}
		var got []c.Seen
		s := &Scanner{Files: platformtest.NewFake(), Store: lib, Seen: func(_ context.Context, seen []c.Seen) { got = append(got, seen...) }}
		_, err := s.ScanDir(ctx, root)
		testkit.Must(t, err)
		_, err = s.ScanDir(ctx, filepath.Join(root, "sub"))
		testkit.Must(t, err)
		testkit.Must(t, lib.MarkMissing(ctx, []c.FileID{fileAt(t, lib, filepath.Join(root, "d.png"))})) // missing from before
		testkit.Must(t, os.Remove(filepath.Join(root, "a.png")))
		testkit.Must(t, os.Remove(filepath.Join(root, "d.png")))
		testkit.Must(t, os.RemoveAll(filepath.Join(root, "sub")))
		_, err = s.ScanDir(ctx, root)
		testkit.Must(t, err)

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
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "go.png"), "x")
	s, got := seenScanner(t, root)
	testkit.Must(t, os.Remove(filepath.Join(root, "go.png")))
	_, err := s.ScanDir(bg, root)
	testkit.Must(t, err)
	if ops := opsOf(*got); !slices.Equal(ops, []string{"outside.gone go.png"}) {
		t.Errorf("told %v", ops)
	}
	if left, _ := s.Store.QueryIDs(bg, c.Query{Missing: true}); len(left) != 1 {
		t.Errorf("missing rows: %v, want go.png's", left)
	}
}

// A library folder whose parent outside every library is listed after
// the library folder was renamed (or its drive went away) keeps its rows,
// marked missing, while a gone subfolder outside the library is
// forgotten (review 2026-12-11).
func TestABrowsedParentNeverForgetsALibraryFolder(t *testing.T) {
	t.Parallel()
	eachStore(t, func(t *testing.T, lib identityStore) {
		ctx := bg
		parent := t.TempDir()
		refs, other := filepath.Join(parent, "Refs"), filepath.Join(parent, "Other")
		write(t, filepath.Join(refs, "a.png"), "a")
		write(t, filepath.Join(refs, "deep", "b.png"), "b")
		write(t, filepath.Join(other, "c.png"), "c")
		d, err := lib.EnsureDir(ctx, refs)
		testkit.Must(t, err)
		testkit.Must(t, lib.SetLibrary(ctx, d.ID, true))
		s := &Scanner{Files: platformtest.NewFake(), Store: lib}
		_, err = s.ScanTree(ctx, refs, nil)
		testkit.Must(t, err)
		for _, p := range []string{parent, other} {
			_, err = s.ScanDir(ctx, p)
			testkit.Must(t, err)
		}
		a, b := fileAt(t, lib, filepath.Join(refs, "a.png")), fileAt(t, lib, filepath.Join(refs, "deep", "b.png"))
		testkit.Must(t, os.Rename(refs, filepath.Join(parent, "Refs renamed")))
		testkit.Must(t, os.RemoveAll(other))
		_, err = s.ScanDir(ctx, parent)
		testkit.Must(t, err)

		missing, err := lib.QueryIDs(ctx, c.Query{Missing: true, ShowHidden: true})
		testkit.Must(t, err)
		slices.Sort(missing)
		want := []c.FileID{a, b}
		slices.Sort(want)
		if !slices.Equal(missing, want) {
			t.Errorf("missing rows %v, want the library's %v (c.png forgotten)", missing, want)
		}
	})
}

// An excluded folder inside a library never forgets its gone files: they
// are marked missing, as in the library folder around it.
func TestAnExcludedFolderInALibraryKeepsGoneFiles(t *testing.T) {
	t.Parallel()
	eachStore(t, func(t *testing.T, lib identityStore) {
		ctx := bg
		root := t.TempDir()
		skip := filepath.Join(root, "skip")
		write(t, filepath.Join(skip, "a.png"), "a")
		d, err := lib.EnsureDir(ctx, root)
		testkit.Must(t, err)
		testkit.Must(t, lib.SetLibrary(ctx, d.ID, true))
		sd, err := lib.EnsureDir(ctx, skip)
		testkit.Must(t, err)
		testkit.Must(t, lib.SetExcluded(ctx, sd.ID, c.ExcludedBySetting))
		s := &Scanner{Files: platformtest.NewFake(), Store: lib}
		_, err = s.ScanDir(ctx, skip)
		testkit.Must(t, err)
		a := fileAt(t, lib, filepath.Join(skip, "a.png"))
		testkit.Must(t, os.Remove(filepath.Join(skip, "a.png")))
		_, err = s.ScanDir(ctx, skip)
		testkit.Must(t, err)

		if left, _ := lib.QueryIDs(ctx, c.Query{Missing: true, ShowHidden: true}); !slices.Equal(left, []c.FileID{a}) {
			t.Errorf("missing rows %v, want a.png's %d", left, a)
		}
	})
}
