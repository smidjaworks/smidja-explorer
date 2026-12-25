package index

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// datedStore counts the writes of folders' modified times.
type datedStore struct {
	*memlib.Library
	writes int
}

func (s *datedStore) SetDirsModified(ctx context.Context, times map[c.DirID]time.Time) error {
	s.writes++
	return s.Library.SetDirsModified(ctx, times)
}

// A listing stores the modified time of the subfolders and of the folder
// itself, writes nothing while none changed, and tells no count of it.
func TestAListingKeepsTheFoldersTimes(t *testing.T) {
	t.Parallel()
	root := c.CleanDirPath(t.TempDir())
	sub := filepath.Join(root, "sub")
	testkit.Must(t, os.Mkdir(sub, 0o755))
	first, later := time.Date(2020, 5, 6, 7, 8, 9, 0, time.UTC), time.Date(2021, 5, 6, 7, 8, 9, 0, time.UTC)
	testkit.Must(t, os.Chtimes(sub, first, first))
	testkit.Must(t, os.Chtimes(root, first, first))
	store := &datedStore{Library: memlib.New()}
	s := &Scanner{Files: platformtest.NewFake(), Store: store}
	has := func(when string, path string, want time.Time, writes int) {
		t.Helper()
		d, err := store.DirByPath(bg, path)
		testkit.Must(t, err)
		if !d.ModifiedAt.Equal(want) || store.writes != writes {
			t.Errorf("%s: %s modified %v after %d writes, want %v after %d", when, filepath.Base(path), d.ModifiedAt, store.writes, want, writes)
		}
	}
	list := func(path string) {
		t.Helper()
		_, err := s.ScanDir(bg, path)
		testkit.Must(t, err)
	}
	list(root)
	has("listed", sub, first, 2)
	has("listed", root, first, 2)

	list(root)
	has("listed again", sub, first, 2)

	told := 0
	store.OnChange(func(c.Change) { told++ })
	testkit.Must(t, os.Chtimes(sub, later, later))
	list(root)
	has("changed", sub, later, 3)
	testkit.Must(t, os.Chtimes(sub, first, first))
	list(sub)
	has("listed on its own", sub, first, 4)
	if told != 0 {
		t.Errorf("%d changes told of the times alone", told)
	}
}

// A drive that keeps no time of its folders says 1601 or 1970: no date.
func TestATimeNoDriveKeptIsNone(t *testing.T) {
	t.Parallel()
	store := &datedStore{Library: memlib.New()}
	d, err := store.EnsureDir(bg, c.CleanDirPath(t.TempDir()))
	testkit.Must(t, err)
	s := &Scanner{Store: store}
	for _, at := range []time.Time{time.Date(1601, 1, 1, 0, 0, 0, 0, time.UTC), time.Unix(0, 0), {}} {
		testkit.Must(t, s.date(bg, []c.Dir{d}, []subfolder{{modified: at}}))
	}
	if store.writes != 0 {
		t.Errorf("%d writes of a time that is none", store.writes)
	}
}
