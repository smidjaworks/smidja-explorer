package app

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/filegrouping"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// A picture's source file, sea.jpg.json, always goes with it through the
// app's delete, rename, copy and Replace, whatever the grouping switch says
// (ADR 0083 §3, ADR 0084).

// sourceRig is a library folder with a picture and its source file, its
// groups found by name (grouped) or not.
type sourceRig struct {
	core   *Core
	root   string
	lib    *LibraryService
	groups *filegrouping.FileGroupService
	ops    *browse.FileOpsService
}

func newSourceRig(t *testing.T, grouped bool, files map[string]string) *sourceRig {
	t.Helper()
	core, plat, _ := newCore(t)
	plat.BinDir = t.TempDir()
	root := t.TempDir()
	putFiles(t, root, files)
	if grouped {
		must(t, core.LoadGrouping(tctx))
	}
	loc, err := browse.NewNavService(core.Browser).Open(tctx, root)
	must(t, err)
	must(t, core.Lib.SetLibrary(tctx, c.DirID(loc.Dir.ID), true))
	allowDelete(t, core, true)
	return &sourceRig{core, root, NewLibraryService(core), filegrouping.NewFileGroupService(core.Base), browse.NewFileOpsService(core.Browser)}
}

func (r *sourceRig) id(t *testing.T, name string) int64 {
	t.Helper()
	rows, err := r.core.RowsIn(tctx, r.root)
	must(t, err)
	return int64(rows[c.NameKey(name)])
}

func TestASourceFileGoesWithItsPictureToTheBinAndBack(t *testing.T) {
	t.Parallel()
	for _, grouped := range []bool{false, true} {
		r := newSourceRig(t, grouped, map[string]string{"sea.jpg": "sea", "sea.jpg.json": "{}", "notes.txt": "n"})
		sea := r.id(t, "sea.jpg")
		if n, err := r.groups.Count([]int64{sea}); err != nil || n != 2 {
			t.Errorf("grouped %v: the question says %d files, %v", grouped, n, err)
		}
		if n, err := r.groups.Count([]int64{sea, r.id(t, "sea.jpg.json")}); err != nil || n != 2 {
			t.Errorf("grouped %v: both picked, the question says %d files, %v", grouped, n, err)
		}
		res, err := r.lib.Delete([]int64{sea})
		if err != nil || len(res.Recycled) != 2 || res.Skipped != 0 {
			t.Fatalf("grouped %v: delete: %+v, %v", grouped, res, err)
		}
		if got := fileNames(t, r.root); got != "notes.txt" {
			t.Errorf("grouped %v: left %s", grouped, got)
		}
		undone, err := newUndo(r.core).Undo()
		if err != nil || len(undone.Left) != 0 {
			t.Fatalf("grouped %v: undo: %+v, %v", grouped, undone, err)
		}
		if got := fileNames(t, r.root); got != "notes.txt,sea.jpg,sea.jpg.json" {
			t.Errorf("grouped %v: after the undo %s", grouped, got)
		}
	}
}

func TestAChangedSourceFileIsSkippedAndStays(t *testing.T) {
	t.Parallel()
	for _, grouped := range []bool{false, true} {
		r := newSourceRig(t, grouped, map[string]string{"sea.jpg": "sea", "sea.jpg.json": "{}"})
		sea := r.id(t, "sea.jpg")
		must(t, os.WriteFile(filepath.Join(r.root, "sea.jpg.json"), []byte(`{"changed": true}`), 0o600))
		res, err := r.lib.Delete([]int64{sea})
		if err != nil || len(res.Recycled) != 1 || res.Skipped != 1 {
			t.Fatalf("grouped %v: delete: %+v, %v", grouped, res, err)
		}
		if got := fileNames(t, r.root); got != "sea.jpg.json" {
			t.Errorf("grouped %v: left %s", grouped, got)
		}
	}
}

func TestASourceFileIsRenamedWithItsPictureAndBack(t *testing.T) {
	t.Parallel()
	for _, grouped := range []bool{false, true} {
		r := newSourceRig(t, grouped, map[string]string{"sea.jpg": "sea", "sea.jpg.json": "{}"})
		sea := r.id(t, "sea.jpg")
		also, err := r.groups.Renamed(sea, "wave.jpg")
		must(t, err)
		testkit.Same(t, "also renamed", also, []api.NewName{{From: "sea.jpg.json", To: "wave.jpg.json"}})
		_, err = r.ops.Rename(sea, "wave.jpg")
		must(t, err)
		if got := fileNames(t, r.root); got != "wave.jpg,wave.jpg.json" {
			t.Errorf("grouped %v: renamed %s", grouped, got)
		}
		res, err := newUndo(r.core).Undo()
		if err != nil || len(res.Left) != 0 {
			t.Fatalf("grouped %v: undo: %+v, %v", grouped, res, err)
		}
		if got := fileNames(t, r.root); got != "sea.jpg,sea.jpg.json" {
			t.Errorf("grouped %v: after the undo %s", grouped, got)
		}
	}
}

// A rename keeps the source file's ending as the folder spells it, and a
// rename of the letters' case alone takes the source file along.
func TestARenameKeepsTheSourceFilesEnding(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newSourceRig(t, false, map[string]string{"sea.jpg": "sea", "sea.jpg.JSON": "{}"})
	_, err := r.ops.Rename(r.id(t, "sea.jpg"), "Sea.jpg")
	must(t, err)
	if got := fileNames(t, r.root); got != "Sea.jpg,Sea.jpg.JSON" {
		t.Errorf("renamed %s", got)
	}
}

// The undo of a copy bins only what the copy wrote: a source file the
// owner put beside the copy since stays.
func TestTheUndoOfACopyBinsOnlyWhatItWrote(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	r.plat.BinDir = t.TempDir()
	allowDelete(t, r.core, true)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	id, err := r.ops.Copy([]int64{r.o.rows[0].ID}, nil, sub.ID) // a.png
	must(t, err)
	wait(id, "done")
	theirs := filepath.Join(sub.Path, "a.png.json")
	must(t, os.WriteFile(theirs, []byte("the owner's"), 0o600))
	res, err := newUndo(r.core).Undo()
	if err != nil || len(res.Left) != 0 {
		t.Fatalf("undo: %+v, %v", res, err)
	}
	if exists(filepath.Join(sub.Path, "a.png")) || !exists(theirs) {
		t.Errorf("sub holds %s", fileNames(t, sub.Path))
	}
}

// Replace sends the old picture's source file to the bin with it, and the
// arriving one's takes its place.
func TestReplaceTakesTheSourceFileAlong(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	bin := t.TempDir()
	r.plat.BinDir = bin
	allowDelete(t, r.core, true)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	putFiles(t, r.root, map[string]string{"a.png.json": "new", "sub/a.png": "old", "sub/a.png.json": "old"})
	id, err := r.ops.Copy([]int64{r.o.rows[0].ID}, nil, sub.ID)
	must(t, err)
	asked := wait(id, "asking")
	must(t, r.ops.AnswerClash(id, asked.Clash.Seq, "replace", false))
	wait(id, "done")
	if b, _ := os.ReadFile(filepath.Join(sub.Path, "a.png.json")); string(b) != "new" {
		t.Errorf("the source file there holds %q", b)
	}
	if got, _ := os.ReadDir(bin); len(got) != 2 {
		t.Errorf("the bin holds %d files, want the old picture and its source file", len(got))
	}
}
