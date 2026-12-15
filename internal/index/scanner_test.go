package index

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func names(t *testing.T, lib *memlib.Library, q c.Query) []string {
	t.Helper()
	ctx := bg
	q.Order = []c.SortBy{{Key: c.SortName, Ascending: true}}
	ids, err := lib.QueryIDs(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	files, _ := lib.Files(ctx, ids)
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.Name
	}
	return out
}

// asLibrary makes the folder at path a library folder: files gone from it
// are marked missing, not forgotten.
func asLibrary(t *testing.T, lib c.FileStore, path string) {
	t.Helper()
	d, err := lib.EnsureDir(bg, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.SetLibrary(bg, d.ID, true); err != nil {
		t.Fatal(err)
	}
}

func TestScanDir(t *testing.T) {
	ctx := bg
	root := t.TempDir()
	write(t, filepath.Join(root, "a.png"), "aa")
	write(t, filepath.Join(root, "b.txt"), "b")
	write(t, filepath.Join(root, "sub", "deep.jpg"), "d")

	lib := memlib.New()
	asLibrary(t, lib, root)
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	dir, err := s.ScanDir(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if dir.ListedAt.IsZero() {
		t.Errorf("the folder is not marked as listed")
	}

	here := c.Query{Dirs: []c.DirID{dir.ID}}
	if got := names(t, lib, here); len(got) != 2 || got[0] != "a.png" || got[1] != "b.txt" {
		t.Errorf("files: %v (the subfolder's file must not be listed)", got)
	}
	kids, _ := lib.ChildDirs(ctx, dir.ID)
	if len(kids) != 1 || kids[0].Name != "sub" {
		t.Errorf("subfolders: %+v", kids)
	}
	ids, _ := lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{dir.ID}, Kinds: []c.MediaKind{c.KindImage}})
	files, _ := lib.Files(ctx, ids)
	if len(files) != 1 || files[0].Size != 2 || files[0].CreatedAt.IsZero() {
		t.Errorf("image row: %+v", files)
	}

	// A file that goes away is marked missing; one that appears is added.
	if err := os.Remove(filepath.Join(root, "b.txt")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "c.gif"), "c")
	if _, err := s.ScanDir(ctx, root); err != nil {
		t.Fatal(err)
	}
	if got := names(t, lib, here); len(got) != 2 || got[0] != "a.png" || got[1] != "c.gif" {
		t.Errorf("after the change: %v", got)
	}
	missing := here
	missing.Missing = true
	if got := names(t, lib, missing); len(got) != 1 || got[0] != "b.txt" {
		t.Errorf("missing: %v", got)
	}

	if _, err := s.ScanDir(ctx, filepath.Join(root, "nope")); err == nil {
		t.Errorf("a folder that does not exist gave no error")
	}
}

func TestScanDirMarksGoneSubfolders(t *testing.T) {
	ctx := bg
	root := t.TempDir()
	write(t, filepath.Join(root, "sub", "deep.jpg"), "d")
	write(t, filepath.Join(root, "stay", "s.jpg"), "s")

	lib := memlib.New()
	asLibrary(t, lib, root)
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	dir, err := s.ScanDir(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ScanDir(ctx, filepath.Join(root, "sub")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "sub")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ScanDir(ctx, root); err != nil {
		t.Fatal(err)
	}
	state := func() map[string]bool {
		kids, _ := lib.ChildDirs(ctx, dir.ID)
		out := map[string]bool{}
		for _, k := range kids {
			out[k.Name] = k.Missing
		}
		return out
	}
	if got := state(); len(got) != 2 || !got["sub"] || got["stay"] {
		t.Errorf("missing flags: %v, want only sub", got)
	}
	if got := names(t, lib, c.Query{Missing: true}); len(got) != 1 || got[0] != "deep.jpg" {
		t.Errorf("files of the gone folder: %v", got)
	}

	// The folder comes back: the mark goes.
	write(t, filepath.Join(root, "sub", "new.jpg"), "n")
	if _, err := s.ScanDir(ctx, root); err != nil {
		t.Fatal(err)
	}
	if got := state(); got["sub"] {
		t.Errorf("a folder that is back is still marked missing")
	}
}

// TestHiddenIsMarkedNotMissing: hidden files and folders get rows with the
// mark, a walk goes into a hidden folder only while the scanner shows them,
// and walking again with the switch off marks nothing missing.
func TestHiddenIsMarkedNotMissing(t *testing.T) {
	ctx := bg
	root := t.TempDir()
	write(t, filepath.Join(root, "a.png"), "a")
	write(t, filepath.Join(root, "h.png"), "h")
	write(t, filepath.Join(root, "inside", "x.png"), "x")
	hide(t, filepath.Join(root, "h.png"))
	hide(t, filepath.Join(root, "inside"))

	lib := memlib.New()
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	walk := func(show bool) c.DirID {
		t.Helper()
		s.SetShowHidden(show)
		if _, err := s.ScanTree(ctx, root, nil); err != nil {
			t.Fatal(err)
		}
		d, _ := lib.EnsureDir(ctx, root)
		return d.ID
	}
	dir := walk(false)
	everything := c.Query{Dirs: []c.DirID{dir}, Recursive: true, ShowHidden: true}
	if got := names(t, lib, c.Query{Dirs: []c.DirID{dir}, Recursive: true}); len(got) != 1 || got[0] != "a.png" {
		t.Errorf("without hidden: %v", got)
	}
	if got := names(t, lib, everything); len(got) != 2 {
		t.Errorf("rows with the switch off: %v, want a.png and h.png (the hidden folder is not walked)", got)
	}
	if kids, _ := lib.ChildDirs(ctx, dir); len(kids) != 1 || !kids[0].Hidden {
		t.Errorf("the hidden folder's row: %+v", kids)
	}

	walk(true)
	if got := names(t, lib, everything); len(got) != 3 {
		t.Errorf("with the switch on: %v, want three files", got)
	}
	walk(false)
	if got := names(t, lib, c.Query{Missing: true, ShowHidden: true}); len(got) != 0 {
		t.Errorf("turning the switch off marked files missing: %v", got)
	}
}

// A format the app learns to read: its files were stored as other, and the
// next listing makes them images though nothing on disk changed.
func TestAnUnchangedFileTakesItsNewKind(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "board.pur"), "board")
	lib := memlib.New()
	asLibrary(t, lib, root)
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	dir, err := s.ScanDir(bg, root)
	testkit.Must(t, err)
	ids, err := lib.QueryIDs(bg, c.Query{Dirs: []c.DirID{dir.ID}})
	testkit.Must(t, err)
	files, err := lib.Files(bg, ids)
	testkit.Must(t, err)
	if len(files) != 1 {
		t.Fatalf("%d files, want 1", len(files))
	}
	was := files[0]
	testkit.Must(t, lib.UpsertScan(bg, root, []c.ScanEntry{{
		Name: was.Name, Kind: c.KindOther, Size: was.Size, CreatedAt: was.CreatedAt, ModifiedAt: was.ModifiedAt,
	}}))
	_, err = s.ScanDir(bg, root)
	testkit.Must(t, err)
	files, err = lib.Files(bg, ids)
	testkit.Must(t, err)
	if len(files) != 1 || files[0].Kind != c.KindImage {
		t.Errorf("after the listing: %+v, want an image", files)
	}
}

func TestKindOf(t *testing.T) {
	for name, want := range map[string]c.MediaKind{
		"a.JPG": c.KindImage, "b.webm": c.KindVideo, "c.pdf": c.KindDocument,
		"d.md": c.KindText, "f.PUR": c.KindImage, "e.bin": c.KindOther, "noext": c.KindOther,
	} {
		if got := KindOf(name); got != want {
			t.Errorf("KindOf(%s) = %s, want %s", name, got, want)
		}
	}
}

// A folder whose path is longer than Windows' old limit of 260 characters
// is listed and walked like any other.
func TestScanALongPath(t *testing.T) {
	ctx := bg
	root := t.TempDir()
	deep := root
	for len(deep) < 300 {
		deep = filepath.Join(deep, strings.Repeat("d", 40))
	}
	write(t, filepath.Join(deep, "a.png"), "aa")
	write(t, filepath.Join(deep, "sub", "b.png"), "b")

	lib := memlib.New()
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	dir, err := s.ScanDir(ctx, deep)
	if err != nil {
		t.Fatalf("list a folder of %d characters: %v", len(deep), err)
	}
	if got := names(t, lib, c.Query{Dirs: []c.DirID{dir.ID}}); len(got) != 1 || got[0] != "a.png" {
		t.Errorf("files: %v", got)
	}
	got, err := s.ScanTree(ctx, root, nil)
	if err != nil || got.Files != 2 || got.Skipped != 0 {
		t.Errorf("walk down to it: %+v %v", got, err)
	}
}

func TestWalkCountsTheFilesItAdds(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.png"), "a")
	write(t, filepath.Join(root, "sub", "b.png"), "b")
	s := &Scanner{Files: platformtest.NewFake(), Store: memlib.New()}
	p, err := s.ScanTree(bg, root, nil)
	if err != nil || p.Files != 2 || p.Added != 2 {
		t.Fatalf("first walk %+v, %v; want 2 files, 2 added", p, err)
	}
	write(t, filepath.Join(root, "sub", "c.png"), "c")
	if err := os.Remove(filepath.Join(root, "a.png")); err != nil {
		t.Fatal(err)
	}
	p, err = s.ScanTree(bg, root, nil)
	if err != nil || p.Files != 2 || p.Added != 1 {
		t.Errorf("second walk %+v, %v; want 2 files, 1 added", p, err)
	}
	write(t, filepath.Join(root, "a.png"), "a") // back from missing
	if p, _ = s.ScanTree(bg, root, nil); p.Added != 1 {
		t.Errorf("a file back from missing: %+v", p)
	}
}
