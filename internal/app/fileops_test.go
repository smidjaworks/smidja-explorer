package app

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

func TestCheckName(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	ops := browse.NewFileOpsService(core.Browser)
	cases := []struct{ name, current, problem, chars string }{
		{"pose.png", "a.png", "", ""},
		{"A.PNG", "a.png", "", ""},                  // a change of case alone
		{"b.tif", "a.png", api.ReasonNameTaken, ""}, // a file
		{"SUB", "", api.ReasonNameTaken, ""},        // a folder
		{"ref:final?", "a.png", api.ReasonNameChars, ":?"},
		{"  ", "a.png", api.ReasonNameEmpty, ""},
		{"x.", "a.png", api.ReasonNameEnd, ""},
		{"con.png", "a.png", api.ReasonNameReserved, ""},
	}
	for _, tc := range cases {
		got, err := ops.CheckName(o.loc.Dir.ID, tc.name, tc.current)
		if err != nil || got.Problem != tc.problem || got.Chars != tc.chars {
			t.Errorf("CheckName(%q): %+v, %v; want %q %q", tc.name, got, err, tc.problem, tc.chars)
		}
	}
	if _, err := ops.CheckName(999999, "x", ""); reason(err) != api.ReasonFolderUnknown {
		t.Errorf("an unknown folder: %v", err)
	}
}

func TestRenameKeepsTheRowAndItsNote(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	o := openRoot(t, core, root)
	a := o.rows[0] // a.png
	if err := o.lib.SetNote(a.ID, "keep"); err != nil {
		t.Fatal(err)
	}
	renamed, err := browse.NewFileOpsService(core.Browser).Rename(a.ID, "pose.jpg")
	row := renamed.Row
	if err != nil || row.ID != a.ID || row.Name != "pose.jpg" || row.Kind != "image" {
		t.Fatalf("rename: %+v, %v", row, err)
	}
	if f, _, err := fileAndPath(core, c.FileID(a.ID)); err != nil || f.Note != "keep" {
		t.Errorf("the note: %+v, %v", f, err)
	}
	if !exists(filepath.Join(root, "pose.jpg")) || exists(filepath.Join(root, "a.png")) {
		t.Errorf("the disk: %v", plat.Renamed)
	}
	// The listing the watch makes afterwards finds the same row.
	if _, err := core.Scan.ScanDir(tctx, root); err != nil {
		t.Fatal(err)
	}
	rows, err := o.lib.Rows([]int64{a.ID})
	if err != nil || len(rows) != 1 || rows[0].Name != "pose.jpg" || rows[0].Missing {
		t.Errorf("after the listing: %+v, %v", rows, err)
	}
}

func TestRenameNeverReplaces(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	core, plat, root := newCore(t)
	o := openRoot(t, core, root)
	ops := browse.NewFileOpsService(core.Browser)
	_, err := ops.Rename(o.rows[0].ID, "B.tif")
	if reason(err) != api.ReasonNameTaken || code(err) != api.APIInvalid {
		t.Errorf("onto a taken name: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "b.tif")); string(b) != "t" {
		t.Errorf("the file there changed: %q", b)
	}
	if _, err := ops.Rename(o.rows[0].ID, "a?.png"); reason(err) != api.ReasonNameChars {
		t.Errorf("a name with ?: %v", err)
	}
	plat.RenameErr = c.ErrInUse
	_, err = ops.Rename(o.rows[0].ID, "free.png")
	if reason(err) != api.ReasonInUse || code(err) != api.APIFileSystem {
		t.Errorf("a file in use: %v", err)
	}
	if !exists(filepath.Join(root, "a.png")) {
		t.Error("a refused rename moved the file")
	}
}

func TestNewFolderTakesAFreeName(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	ops := browse.NewFileOpsService(core.Browser)
	first, err := ops.NewFolder(o.loc.Dir.ID, "New folder")
	if err != nil || first.Name != "New folder" || first.Parent != o.loc.Dir.ID {
		t.Fatalf("first: %+v, %v", first, err)
	}
	second, err := ops.NewFolder(o.loc.Dir.ID, "New folder")
	if err != nil || second.Name != "New folder (2)" || second.ID == first.ID {
		t.Fatalf("second: %+v, %v", second, err)
	}
	if !exists(filepath.Join(root, "New folder (2)")) {
		t.Error("not on disk")
	}
	if _, err := ops.NewFolder(o.loc.Dir.ID, "a|b"); reason(err) != api.ReasonNameChars {
		t.Errorf("a bad name: %v", err)
	}
}

func TestRenameDirMovesWhatIsBelow(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	ops := browse.NewFileOpsService(core.Browser)
	sub := o.loc.Dirs[0]
	inside, err := o.nav.OpenDir(tctx, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	res, err := o.lib.Query(tctx, api.Filter{Dirs: []int64{inside.Dir.ID}})
	if err != nil || len(res.IDs) != 1 {
		t.Fatalf("sub's files: %v, %v", res.IDs, err)
	}
	node, err := ops.RenameDir(sub.ID, "Sketches")
	if err != nil || node.ID != sub.ID || node.Path != filepath.Join(root, "Sketches") {
		t.Fatalf("rename: %+v, %v", node, err)
	}
	path, err := core.Lib.Path(tctx, c.FileID(res.IDs[0]))
	if err != nil || path != filepath.Join(root, "Sketches", "c.jpg") || !exists(path) {
		t.Errorf("the file below: %s, %v", path, err)
	}
	if _, err := ops.RenameDir(sub.ID, "notes.txt"); reason(err) != api.ReasonNameTaken {
		t.Errorf("onto a file's name: %v", err)
	}
	if _, err := ops.RenameDir(o.loc.Crumbs[0].ID, "x"); reason(err) != api.ReasonDriveName {
		t.Errorf("a drive: %v", err)
	}
}

func TestRenameDirStartsTheLibraryAgain(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	sub := o.loc.Dirs[0]
	if err := core.Lib.SetLibrary(ctx, c.DirID(sub.ID), true); err != nil {
		t.Fatal(err)
	}
	if _, err := browse.NewFileOpsService(core.Browser).RenameDir(sub.ID, "Kept"); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	if st := core.Scans.Status(filepath.Join(root, "Kept")); st.State == "" {
		t.Errorf("the library folder under its new name was not walked: %+v", st)
	}
	core.Scans.Stop()
}

// fileAndPath is a file's row and where it is, as the browse reads them.
func fileAndPath(k *Core, id c.FileID) (c.File, string, error) {
	f, err := k.File(tctx, id)
	if err != nil {
		return c.File{}, "", err
	}
	path, err := k.FilePath(tctx, int64(id))
	return f, path, err
}
