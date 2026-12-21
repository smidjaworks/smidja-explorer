package libtest

import (
	"errors"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

func fileOf(t *testing.T, l Store, id c.FileID) c.File {
	t.Helper()
	files, err := l.Files(ctx, []c.FileID{id})
	testkit.Must(t, err)
	if len(files) != 1 {
		t.Fatalf("file %d: %v", id, files)
	}
	return files[0]
}

func pathOf(t *testing.T, l Store, id c.FileID) string {
	t.Helper()
	path, err := l.Path(ctx, id)
	testkit.Must(t, err)
	return path
}

// renameFile moves a file to another name in the folder it is in.
func renameFile(t *testing.T, l Store, id c.FileID, name string, kind c.MediaKind) error {
	t.Helper()
	return l.MoveFile(ctx, id, fileOf(t, l, id).Dir, name, kind)
}

// A renamed file keeps its row, and so its note, and a listing after the
// rename finds it under its new name.
func testRenameFileKeepsTheRow(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, a, "the good one"))
	testkit.Must(t, l.SetProbe(ctx, a, c.ProbeInfo{Width: 4, Height: 3, Format: "png"}))
	testkit.Must(t, renameFile(t, l, a, "pose.png", c.KindImage))
	if got := pathOf(t, l, a); got != p("/lib/a/pose.png") {
		t.Errorf("path after the rename: %s", got)
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{
		entry("pose.png", 30, t0),
		entry("b.png", 10, t0.Add(time.Hour)),
	}))
	if n := len(query(t, l, c.Query{})); n != 3 {
		t.Errorf("after the listing: %d files, want the same 3", n)
	}
	if f := fileOf(t, l, a); f.Note != "the good one" || !f.Probed {
		t.Errorf("the renamed file lost its note or its probe: %+v", f)
	}

	testkit.Must(t, renameFile(t, l, a, "Pose.png", c.KindImage)) // a change of case alone
	if f := fileOf(t, l, a); f.Name != "Pose.png" {
		t.Errorf("after a change of case: %q", f.Name)
	}
	testkit.Must(t, renameFile(t, l, a, "Pose.txt", c.KindOther))
	if f := fileOf(t, l, a); f.Probed || f.Kind != c.KindOther {
		t.Errorf("a new ending kept the probe or the kind: %+v", f)
	}
	if err := l.MoveFile(ctx, 999999, 1, "x.png", c.KindImage); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

// A file on screen keeps its name; a hidden one that had it is set aside.
func testRenameFileOntoATakenName(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	if err := renameFile(t, l, a, "B.png", c.KindImage); !errors.Is(err, c.ErrNameTaken) {
		t.Fatalf("onto a file on screen: %v, want ErrNameTaken", err)
	}
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{b}, t0))
	testkit.Must(t, renameFile(t, l, a, "b.png", c.KindImage))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("b.png", 30, t0)}))
	if f := fileOf(t, l, a); f.Name != "b.png" || f.Missing || !f.DeletedAt.IsZero() {
		t.Errorf("the renamed file after the listing: %+v", f)
	}
	if f := fileOf(t, l, b); f.DeletedAt.IsZero() {
		t.Errorf("the deleted file was taken for the renamed one: %+v", f)
	}
	testkit.Same(t, "on screen", query(t, l, c.Query{Order: oldestFirst}), []c.FileID{a, cc})
}

// Renaming a folder moves the paths of everything below it.
func testRenameDirMovesThePathsBelow(t *testing.T, l Store) {
	_, _, deep := fill(t, l)
	top, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	inner, err := l.EnsureDir(ctx, p("/lib/a/deep"))
	testkit.Must(t, err)
	testkit.Must(t, l.MoveDir(ctx, top.ID, top.Parent, "Älbum"))
	if got := pathOf(t, l, deep); got != p("/lib/Älbum/deep/c.png") {
		t.Errorf("a file below: %s", got)
	}
	again, err := l.EnsureDir(ctx, p("/lib/älbum/deep"))
	testkit.Must(t, err)
	if again.ID != inner.ID {
		t.Errorf("the folder below under its new path is another row: %d, want %d", again.ID, inner.ID)
	}
	if d, err := l.Dir(ctx, top.ID); err != nil || d.Name != "Älbum" || d.Path != p("/lib/Älbum") {
		t.Errorf("the folder itself: %+v %v", d, err)
	}
	drive, err := l.EnsureDir(ctx, p("/"))
	testkit.Must(t, err)
	if err := l.MoveDir(ctx, drive.ID, drive.ID, "x"); err == nil {
		t.Error("a drive was renamed")
	}
}

// A folder on screen keeps its path; a missing one there is set aside.
func testRenameDirOntoATakenPath(t *testing.T, l Store) {
	fill(t, l)
	top, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	other, err := l.EnsureDir(ctx, p("/lib/b"))
	testkit.Must(t, err)
	if err := l.MoveDir(ctx, top.ID, top.Parent, "B"); !errors.Is(err, c.ErrNameTaken) {
		t.Fatalf("onto a folder on screen: %v, want ErrNameTaken", err)
	}
	below, err := l.EnsureDir(ctx, p("/lib/b/old"))
	testkit.Must(t, err)
	testkit.Must(t, l.MarkDirsMissing(ctx, []c.DirID{other.ID}))
	testkit.Must(t, l.MoveDir(ctx, top.ID, top.Parent, "b"))
	if d, err := l.EnsureDir(ctx, p("/lib/b")); err != nil || d.ID != top.ID {
		t.Errorf("/lib/b is row %d (%v), want the renamed folder %d", d.ID, err, top.ID)
	}
	if d, err := l.EnsureDir(ctx, p("/lib/b/old")); err != nil || d.ID == below.ID {
		t.Errorf("a missing folder below the old one was found again: %+v %v", d, err)
	}
}

// A file moved to another folder keeps its row; a name on screen there is
// refused, and a listing of the new folder finds the same row.
func testMoveFileToAnotherFolder(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, a, "the good one"))
	deep, err := l.EnsureDir(ctx, p("/lib/a/deep"))
	testkit.Must(t, err)
	if err := l.MoveFile(ctx, a, deep.ID, "c.png", c.KindImage); !errors.Is(err, c.ErrNameTaken) {
		t.Fatalf("onto a file on screen there: %v, want ErrNameTaken", err)
	}
	testkit.Must(t, l.MoveFile(ctx, a, deep.ID, "a.png", c.KindImage))
	if got := pathOf(t, l, a); got != p("/lib/a/deep/a.png") {
		t.Errorf("path after the move: %s", got)
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a/deep"), []c.ScanEntry{entry("a.png", 30, t0), entry("c.png", 20, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("b.png", 10, t0.Add(time.Hour))}))
	if f := fileOf(t, l, a); f.Note != "the good one" || f.Missing || f.Dir != deep.ID {
		t.Errorf("the moved file after the listings: %+v", f)
	}
	if f := fileOf(t, l, b); f.Missing {
		t.Errorf("the file left behind went missing: %+v", f)
	}
	if n := len(query(t, l, c.Query{})); n != 3 {
		t.Errorf("after the listings: %d files, want the same 3", n)
	}
}

// A folder moved into another takes everything below it along; it cannot
// go into itself.
func testMoveDirIntoAnother(t *testing.T, l Store) {
	_, _, deepFile := fill(t, l)
	deep, err := l.EnsureDir(ctx, p("/lib/a/deep"))
	testkit.Must(t, err)
	other, err := l.EnsureDir(ctx, p("/lib/other"))
	testkit.Must(t, err)
	top, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	if err := l.MoveDir(ctx, top.ID, deep.ID, "a"); !errors.Is(err, c.ErrIntoItself) {
		t.Fatalf("into a folder below it: %v, want ErrIntoItself", err)
	}
	if err := l.MoveDir(ctx, top.ID, top.ID, "a"); !errors.Is(err, c.ErrIntoItself) {
		t.Fatalf("into itself: %v, want ErrIntoItself", err)
	}
	testkit.Must(t, l.MoveDir(ctx, deep.ID, other.ID, "deeper"))
	if got := pathOf(t, l, deepFile); got != p("/lib/other/deeper/c.png") {
		t.Errorf("a file below: %s", got)
	}
	kids, err := l.ChildDirs(ctx, other.ID)
	testkit.Must(t, err)
	if len(kids) != 1 || kids[0].ID != deep.ID || kids[0].Name != "deeper" {
		t.Errorf("the folders in the new parent: %+v", kids)
	}
	if kids, _ := l.ChildDirs(ctx, top.ID); len(kids) != 0 {
		t.Errorf("the old parent still holds %+v", kids)
	}
}

// A file replaced by another: its row is set aside, so the listing that
// finds the new file makes a new row, without the old one's note.
func testSetFileAsideMakesANewRow(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, a, "the old one"))
	if err := l.SetFileAside(ctx, a); !errors.Is(err, c.ErrNameTaken) {
		t.Fatalf("a row on screen: %v, want ErrNameTaken", err)
	}
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{a}, t0))
	testkit.Must(t, l.SetFileAside(ctx, a))
	testkit.Must(t, l.SetFileAside(ctx, a)) // once more: nothing changes
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{
		entry("a.png", 30, t0),
		entry("b.png", 10, t0.Add(time.Hour)),
	}))
	ids := query(t, l, c.Query{Dirs: []c.DirID{fileOf(t, l, b).Dir}, Order: oldestFirst})
	if len(ids) != 2 || ids[0] == a || ids[1] != b {
		t.Fatalf("the folder after the listing: %v (old a %d)", ids, a)
	}
	if f := fileOf(t, l, ids[0]); f.Note != "" || f.Name != "a.png" {
		t.Errorf("the new row: %+v", f)
	}
	if f := fileOf(t, l, a); f.DeletedAt.IsZero() || f.Note != "the old one" {
		t.Errorf("the old row: %+v", f)
	}
	if err := l.SetFileAside(ctx, 999999); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

// A missing folder set aside stays set aside when the folder it was in is
// moved, and a listing there does not find it again.
func testMoveDirLeavesARowSetAside(t *testing.T, l Store) {
	fill(t, l)
	top, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	old, err := l.EnsureDir(ctx, p("/lib/b"))
	testkit.Must(t, err)
	oldBelow, err := l.EnsureDir(ctx, p("/lib/b/deep"))
	testkit.Must(t, err)
	testkit.Must(t, l.MarkDirsMissing(ctx, []c.DirID{old.ID}))
	testkit.Must(t, l.MoveDir(ctx, top.ID, top.Parent, "b")) // sets the old b and its deep aside
	lib, err := l.EnsureDir(ctx, p("/lib"))
	testkit.Must(t, err)
	for _, name := range []string{"moved", "again"} {
		testkit.Must(t, l.MoveDir(ctx, lib.ID, lib.Parent, name))
		if d, err := l.EnsureDir(ctx, p("/"+name+"/b")); err != nil || d.ID != top.ID {
			t.Errorf("/%s/b is row %d (%v), want the folder moved, %d", name, d.ID, err, top.ID)
		}
		if d, err := l.EnsureDir(ctx, p("/"+name+"/b/deep")); err != nil || d.ID == oldBelow.ID {
			t.Errorf("/%s/b/deep is the row set aside: %+v %v", name, d, err)
		}
	}
	for _, id := range []c.DirID{old.ID, oldBelow.ID} {
		if d, err := l.Dir(ctx, id); err != nil || !d.Missing {
			t.Errorf("the row set aside came back: %+v %v", d, err)
		}
	}
}

// A row set aside that is given a name leaves the one it had to the file
// that has it now, and takes that one back only when it is free.
func testMoveFileSetAsideLeavesTheNameToTheOther(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{a}, t0))
	testkit.Must(t, l.SetFileAside(ctx, a))
	listed := []c.ScanEntry{entry("a.png", 30, t0), entry("b.png", 10, t0.Add(time.Hour))}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), listed))
	before := query(t, l, c.Query{Order: oldestFirst})
	if err := renameFile(t, l, a, "a.png", c.KindImage); !errors.Is(err, c.ErrNameTaken) {
		t.Errorf("back onto its name, held by another: %v, want ErrNameTaken", err)
	}
	testkit.Must(t, renameFile(t, l, a, "other.png", c.KindImage))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), listed))
	testkit.Same(t, "on screen after the listing", query(t, l, c.Query{Order: oldestFirst}), before)
}
