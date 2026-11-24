package libtest

import (
	"errors"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

func fileOf(t *testing.T, l Store, id c.FileID) c.File {
	t.Helper()
	files, err := l.Files(ctx, []c.FileID{id})
	must(t, err)
	if len(files) != 1 {
		t.Fatalf("file %d: %v", id, files)
	}
	return files[0]
}

func pathOf(t *testing.T, l Store, id c.FileID) string {
	t.Helper()
	path, err := l.Path(ctx, id)
	must(t, err)
	return path
}

// A renamed file keeps its row, and so its note, and a listing after the
// rename finds it under its new name.
func testRenameFileKeepsTheRow(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	must(t, l.SetNote(ctx, a, "the good one"))
	must(t, l.SetProbe(ctx, a, c.ProbeInfo{Width: 4, Height: 3, Format: "png"}))
	must(t, l.RenameFile(ctx, a, "pose.png", c.KindImage))
	if got := pathOf(t, l, a); got != p("/lib/a/pose.png") {
		t.Errorf("path after the rename: %s", got)
	}
	must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{
		entry("pose.png", 30, t0),
		entry("b.png", 10, t0.Add(time.Hour)),
	}))
	if n := len(query(t, l, c.Query{})); n != 3 {
		t.Errorf("after the listing: %d files, want the same 3", n)
	}
	if f := fileOf(t, l, a); f.Note != "the good one" || !f.Probed {
		t.Errorf("the renamed file lost its note or its probe: %+v", f)
	}

	must(t, l.RenameFile(ctx, a, "Pose.png", c.KindImage)) // a change of case alone
	if f := fileOf(t, l, a); f.Name != "Pose.png" {
		t.Errorf("after a change of case: %q", f.Name)
	}
	must(t, l.RenameFile(ctx, a, "Pose.txt", c.KindOther))
	if f := fileOf(t, l, a); f.Probed || f.Kind != c.KindOther {
		t.Errorf("a new ending kept the probe or the kind: %+v", f)
	}
	if err := l.RenameFile(ctx, 999999, "x.png", c.KindImage); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

// A file on screen keeps its name; a hidden one that had it is set aside.
func testRenameFileOntoATakenName(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	if err := l.RenameFile(ctx, a, "B.png", c.KindImage); !errors.Is(err, c.ErrNameTaken) {
		t.Fatalf("onto a file on screen: %v, want ErrNameTaken", err)
	}
	must(t, l.MarkDeleted(ctx, []c.FileID{b}, t0))
	must(t, l.RenameFile(ctx, a, "b.png", c.KindImage))
	must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("b.png", 30, t0)}))
	if f := fileOf(t, l, a); f.Name != "b.png" || f.Missing || !f.DeletedAt.IsZero() {
		t.Errorf("the renamed file after the listing: %+v", f)
	}
	if f := fileOf(t, l, b); f.DeletedAt.IsZero() {
		t.Errorf("the deleted file was taken for the renamed one: %+v", f)
	}
	same(t, "on screen", query(t, l, c.Query{Order: oldestFirst}), []c.FileID{a, cc})
}

// Renaming a folder moves the paths of everything below it.
func testRenameDirMovesThePathsBelow(t *testing.T, l Store) {
	_, _, deep := fill(t, l)
	top, err := l.EnsureDir(ctx, p("/lib/a"))
	must(t, err)
	inner, err := l.EnsureDir(ctx, p("/lib/a/deep"))
	must(t, err)
	must(t, l.RenameDir(ctx, top.ID, "Älbum"))
	if got := pathOf(t, l, deep); got != p("/lib/Älbum/deep/c.png") {
		t.Errorf("a file below: %s", got)
	}
	again, err := l.EnsureDir(ctx, p("/lib/älbum/deep"))
	must(t, err)
	if again.ID != inner.ID {
		t.Errorf("the folder below under its new path is another row: %d, want %d", again.ID, inner.ID)
	}
	if d, err := l.Dir(ctx, top.ID); err != nil || d.Name != "Älbum" || d.Path != p("/lib/Älbum") {
		t.Errorf("the folder itself: %+v %v", d, err)
	}
	drive, err := l.EnsureDir(ctx, p("/"))
	must(t, err)
	if err := l.RenameDir(ctx, drive.ID, "x"); err == nil {
		t.Error("a drive was renamed")
	}
}

// A folder on screen keeps its path; a missing one there is set aside.
func testRenameDirOntoATakenPath(t *testing.T, l Store) {
	fill(t, l)
	top, err := l.EnsureDir(ctx, p("/lib/a"))
	must(t, err)
	other, err := l.EnsureDir(ctx, p("/lib/b"))
	must(t, err)
	if err := l.RenameDir(ctx, top.ID, "B"); !errors.Is(err, c.ErrNameTaken) {
		t.Fatalf("onto a folder on screen: %v, want ErrNameTaken", err)
	}
	below, err := l.EnsureDir(ctx, p("/lib/b/old"))
	must(t, err)
	must(t, l.MarkDirsMissing(ctx, []c.DirID{other.ID}))
	must(t, l.RenameDir(ctx, top.ID, "b"))
	if d, err := l.EnsureDir(ctx, p("/lib/b")); err != nil || d.ID != top.ID {
		t.Errorf("/lib/b is row %d (%v), want the renamed folder %d", d.ID, err, top.ID)
	}
	if d, err := l.EnsureDir(ctx, p("/lib/b/old")); err != nil || d.ID == below.ID {
		t.Errorf("a missing folder below the old one was found again: %+v %v", d, err)
	}
}
