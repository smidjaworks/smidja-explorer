package index

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// nsfwTree is a folder with one marked NSFW in it, which holds two
// pictures and a subfolder of one, all listed in lib, in a library or not.
func nsfwTree(t *testing.T, lib c.Library, library bool) (s *Scanner, root string) {
	t.Helper()
	root = filepath.Join(t.TempDir(), "Refs")
	write(t, filepath.Join(root, "a.png"), "a picture")
	write(t, filepath.Join(root, "Studies", "one.png"), "the first one")
	write(t, filepath.Join(root, "Studies", "two.png"), "the second")
	write(t, filepath.Join(root, "Studies", "deep", "three.png"), "three of them")
	if library {
		asLibrary(t, lib, root)
	}
	s = &Scanner{Store: lib, Files: platformtest.NewFake()}
	scanTree(t, s, root)
	d, err := lib.DirByPath(bg, filepath.Join(root, "Studies"))
	testkit.Must(t, err)
	testkit.Must(t, lib.SetDirsNsfw(bg, 0, []c.DirID{d.ID}, true))
	return s, root
}

func scanTree(t *testing.T, s *Scanner, root string) {
	t.Helper()
	_, err := s.ScanTree(bg, root, nil)
	testkit.Must(t, err)
}

// counts says the paths all count as NSFW, or none does.
func counts(t *testing.T, lib c.Library, want bool, paths ...string) {
	t.Helper()
	got, err := lib.NsfwAt(bg, paths)
	testkit.Must(t, err)
	for _, p := range paths {
		if got[p] != want {
			t.Errorf("%s counts as NSFW: %v, want %v", p, got[p], want)
		}
	}
}

func rename(t *testing.T, from, to string) {
	t.Helper()
	testkit.Must(t, os.MkdirAll(filepath.Dir(to), 0o755))
	testkit.Must(t, os.Rename(from, to))
}

// A marked folder renamed outside the app keeps its mark from the first
// listing of the folder it is in, before it is opened itself.
func TestAMarkedFolderRenamedOutsideKeepsItsMark(t *testing.T) {
	t.Parallel()
	for _, library := range []bool{true, false} {
		eachStore(t, func(t *testing.T, lib identityStore) {
			s, root := nsfwTree(t, lib, library)
			told := 0
			s.Marked = func() { told++ }
			now := filepath.Join(root, "Sketches")
			rename(t, filepath.Join(root, "Studies"), now)
			_, err := s.ScanDir(bg, root)
			testkit.Must(t, err)
			counts(t, lib, true, now)
			scanTree(t, s, root)
			counts(t, lib, true, filepath.Join(now, "one.png"), filepath.Join(now, "deep", "three.png"))
			counts(t, lib, false, filepath.Join(root, "a.png"))
			marked, err := lib.NsfwDirs(bg)
			testkit.Must(t, err)
			if told != 1 || len(marked) != 2 {
				t.Errorf("told %d times, marked %+v; want the old place and the new one", told, marked)
			}
		})
	}
}

// Moved elsewhere, also below a folder renamed, and found there before the
// old place is listed again: the folder that was marked is, not only the
// one its files were found in first.
func TestAMarkedFolderMovedOutsideKeepsItsMark(t *testing.T) {
	t.Parallel()
	eachStore(t, func(t *testing.T, lib identityStore) {
		s, root := nsfwTree(t, lib, true)
		now := filepath.Join(root, "Old", "Studies")
		rename(t, filepath.Join(root, "Studies"), now)
		_, err := s.ScanDir(bg, filepath.Join(now, "deep"))
		testkit.Must(t, err)
		counts(t, lib, true, now, filepath.Join(now, "deep", "three.png"))
		counts(t, lib, false, filepath.Join(root, "Old"))
		scanTree(t, s, root)
		counts(t, lib, true, filepath.Join(now, "two.png"))
	})
}

// A copy made outside the app is a folder of its own: the marked one still
// stands, and the copy takes no mark.
func TestACopyOfAMarkedFolderTakesNoMark(t *testing.T) {
	t.Parallel()
	eachStore(t, func(t *testing.T, lib identityStore) {
		s, root := nsfwTree(t, lib, true)
		from, to := filepath.Join(root, "Studies", "one.png"), filepath.Join(root, "Copy", "one.png")
		write(t, to, "the first one")
		info, err := os.Stat(from)
		testkit.Must(t, err)
		testkit.Must(t, os.Chtimes(to, info.ModTime(), info.ModTime()))
		scanTree(t, s, root)
		counts(t, lib, false, filepath.Join(root, "Copy"), to)
	})
}

// Outside every library gone files are forgotten, but for those that count
// as NSFW: they are known again where they turn up, though it is listed
// later.
func TestAMarkedFolderOutsideTheLibraryIsNotForgotten(t *testing.T) {
	t.Parallel()
	eachStore(t, func(t *testing.T, lib identityStore) {
		s, root := nsfwTree(t, lib, false)
		now := filepath.Join(t.TempDir(), "Away")
		rename(t, filepath.Join(root, "Studies"), now)
		scanTree(t, s, root)
		scanTree(t, s, root) // a second listing tells and drops nothing more
		scanTree(t, s, now)
		counts(t, lib, true, now, filepath.Join(now, "one.png"))
	})
}
