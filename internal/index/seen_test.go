package index

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// seenScanner is a scanner over a new library folder at root, walked
// once, with what it sees gathered.
func seenScanner(t *testing.T, root string) (*Scanner, *[]c.Seen) {
	t.Helper()
	lib := memlib.New()
	d, err := lib.EnsureDir(bg, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.SetLibrary(bg, d.ID, true); err != nil {
		t.Fatal(err)
	}
	var got []c.Seen
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	if _, err := s.ScanTree(bg, root, nil); err != nil {
		t.Fatal(err)
	}
	s.Seen = func(_ context.Context, seen []c.Seen) { got = append(got, seen...) }
	return s, &got
}

// opsOf is each change seen as its op and the file's name.
func opsOf(seen []c.Seen) []string {
	out := make([]string, 0, len(seen))
	for _, s := range seen {
		out = append(out, s.Op+" "+filepath.Base(s.Path))
	}
	slices.Sort(out)
	return out
}

// A listing of a library folder tells what appeared, changed, went and
// came back since it was last listed, one entry per file; the first walk
// of a new library folder tells nothing.
func TestAListingTellsWhatChangedOutside(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "keep.png"), "k")
	write(t, filepath.Join(root, "grow.png"), "g")
	write(t, filepath.Join(root, "go.png"), "x")
	s, got := seenScanner(t, root)
	if len(*got) != 0 {
		t.Fatalf("the first walk told %v", opsOf(*got))
	}
	write(t, filepath.Join(root, "new.png"), "n")
	write(t, filepath.Join(root, "grow.png"), "grown")
	if err := os.Remove(filepath.Join(root, "go.png")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ScanDir(bg, root); err != nil {
		t.Fatal(err)
	}
	want := []string{"outside.appeared new.png", "outside.changed grow.png", "outside.gone go.png"}
	if ops := opsOf(*got); !slices.Equal(ops, want) {
		t.Errorf("seen %v, want %v", ops, want)
	}
	for _, seen := range *got {
		if seen.Op == c.SeenChanged && (seen.Size != 5 || seen.Was != 1) {
			t.Errorf("the change says %d from %d", seen.Size, seen.Was)
		}
	}
	*got = nil
	write(t, filepath.Join(root, "go.png"), "x")
	if _, err := s.ScanDir(bg, root); err != nil {
		t.Fatal(err)
	}
	if ops := opsOf(*got); !slices.Equal(ops, []string{"outside.back go.png"}) {
		t.Errorf("seen %v, want the file back", ops)
	}
}

// A listing that finds nothing changed tells nothing; one of a folder
// outside the library tells nothing either.
func TestAListingOutsideTheLibraryTellsNothing(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "lib", "a.png"), "a")
	write(t, filepath.Join(root, "other", "b.png"), "b")
	s, got := seenScanner(t, filepath.Join(root, "lib"))
	other := filepath.Join(root, "other")
	if _, err := s.ScanDir(bg, other); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(other, "c.png"), "c")
	for _, dir := range []string{filepath.Join(root, "lib"), other} {
		if _, err := s.ScanDir(bg, dir); err != nil {
			t.Fatal(err)
		}
	}
	if len(*got) != 0 {
		t.Errorf("seen %v", opsOf(*got))
	}
}

// A folder that appeared is told file by file when a watch walks it, and
// a folder gone is one entry; a walk's first listing of a folder tells
// nothing.
func TestAWatchTellsANewFolderAndAWalkDoesNot(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "old", "a.png"), "a")
	s, got := seenScanner(t, root)
	write(t, filepath.Join(root, "new", "b.png"), "b")
	if _, err := s.ScanTree(bg, root, nil); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 0 {
		t.Fatalf("a walk told %v", opsOf(*got))
	}
	write(t, filepath.Join(root, "came", "d.png"), "d")
	if err := os.RemoveAll(filepath.Join(root, "old")); err != nil {
		t.Fatal(err)
	}
	watch := c.WithActor(bg, c.Actor{By: c.ByWatch})
	if _, err := s.Refresh(watch, Refresh{Root: root, Dirs: []string{root}, Trees: []string{filepath.Join(root, "came")}}); err != nil {
		t.Fatal(err)
	}
	want := []string{"outside.appeared d.png", "outside.gone old"}
	if ops := opsOf(*got); !slices.Equal(ops, want) {
		t.Errorf("seen %v, want %v", ops, want)
	}
}

// seenOf compares one file with its row: the size or the time changed.
func TestSeenOfComparesSizeAndTime(t *testing.T) {
	t.Parallel()
	at := time.Unix(1_700_000_000, 0)
	row := c.ScanKnown{ID: 1, Name: "a.png", Size: 3, ModifiedAt: at}
	if _, ok := seenOf(row, c.ScanEntry{Name: "a.png", Size: 3, ModifiedAt: at}); ok {
		t.Error("an unchanged file is told")
	}
	if s, ok := seenOf(row, c.ScanEntry{Name: "a.png", Size: 3, ModifiedAt: at.Add(time.Second)}); !ok || s.Op != c.SeenChanged || s.Was != 3 {
		t.Errorf("a new date: %+v, %v", s, ok)
	}
	row.Deleted = true
	if s, _ := seenOf(row, c.ScanEntry{Name: "a.png", Size: 3, ModifiedAt: at}); s.Op != c.SeenBack {
		t.Errorf("a deleted row found again: %+v", s)
	}
}
