package index

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/library/memlib"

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
	ctx := context.Background()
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

func TestScanDir(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	write(t, filepath.Join(root, "a.png"), "aa")
	write(t, filepath.Join(root, "b.txt"), "b")
	write(t, filepath.Join(root, "sub", "deep.jpg"), "d")

	lib := memlib.New()
	s := &Scanner{Store: lib}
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
	ctx := context.Background()
	root := t.TempDir()
	write(t, filepath.Join(root, "sub", "deep.jpg"), "d")
	write(t, filepath.Join(root, "stay", "s.jpg"), "s")

	lib := memlib.New()
	s := &Scanner{Store: lib}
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

func TestKindOf(t *testing.T) {
	for name, want := range map[string]c.MediaKind{
		"a.JPG": c.KindImage, "b.webm": c.KindVideo, "c.pdf": c.KindDocument,
		"d.md": c.KindText, "e.bin": c.KindOther, "noext": c.KindOther,
	} {
		if got := KindOf(name); got != want {
			t.Errorf("KindOf(%s) = %s, want %s", name, got, want)
		}
	}
}
