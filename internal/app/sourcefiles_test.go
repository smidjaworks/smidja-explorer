package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/base"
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
	rows, err := r.core.EnsureRowsIn(tctx, r.root)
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

// changeSource writes the picture's source file again after its listing.
func changeSource(t *testing.T, root, name string) {
	t.Helper()
	must(t, os.WriteFile(filepath.Join(root, name+".json"), []byte(`{"changed": true}`), 0o600))
}

// leftChanged checks the one file a redo left as changed, and that it is there.
func leftChanged(t *testing.T, res api.UndoResult, path string) {
	t.Helper()
	if len(res.Left) != 1 || res.Left[0] != (api.UndoLeft{Path: path, Reason: api.UndoFileChanged}) || free(path) {
		t.Errorf("left %+v, %s gone: %v", res.Left, path, free(path))
	}
}

// A delete done again holds back a source file changed since, and says so.
func TestADeleteDoneAgainLeavesAChangedSourceFile(t *testing.T) {
	t.Parallel()
	for _, grouped := range []bool{false, true} {
		r := newSourceRig(t, grouped, map[string]string{"sea.jpg": "sea", "sea.jpg.json": "{}"})
		_, err := r.lib.Delete([]int64{r.id(t, "sea.jpg")})
		must(t, err)
		undo := newUndo(r.core)
		mustTurn(t, undo.Undo, api.StepUndone)
		changeSource(t, r.root, "sea.jpg")
		res := mustTurn(t, undo.Redo, api.StepDone)
		if res.Done != 1 || !free(filepath.Join(r.root, "sea.jpg")) {
			t.Errorf("grouped %v: the picture: %+v", grouped, res)
		}
		leftChanged(t, res, filepath.Join(r.root, "sea.jpg.json"))
	}
}

// A source file held back by the delete is in no step of undo: done again,
// the delete holds it back once more and says so.
func TestADeleteDoneAgainLeavesASourceFileItNeverTook(t *testing.T) {
	t.Parallel()
	r := newSourceRig(t, false, map[string]string{"sea.jpg": "sea", "sea.jpg.json": "{}"})
	sea := r.id(t, "sea.jpg")
	changeSource(t, r.root, "sea.jpg")
	_, err := r.lib.Delete([]int64{sea})
	must(t, err)
	undo := newUndo(r.core)
	mustTurn(t, undo.Undo, api.StepUndone)
	must(t, os.WriteFile(filepath.Join(r.root, "sea.jpg.json"), []byte("changed again, longer"), 0o600))
	leftChanged(t, mustTurn(t, undo.Redo, api.StepDone), filepath.Join(r.root, "sea.jpg.json"))
}

// A duplicate removed takes its source file along as it was listed; one
// changed since stays, the first time and done again.
func TestARemovedDuplicateLeavesAChangedSourceFile(t *testing.T) {
	t.Parallel()
	d := newDupLibWith(t, map[string]string{"copy.png.json": "{}"}, nil)
	d.plat.BinDir = t.TempDir()
	allowDelete(t, d.core, true)
	source := filepath.Join(d.root, "copy.png.json")
	remove := func() {
		t.Helper()
		res, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png"))
		if err != nil || !res.Files[0].Recycled || res.Files[0].Reason != "" {
			t.Fatalf("removed: %+v, %v", res, err)
		}
	}
	undo := newUndo(d.core)
	remove()
	if !free(source) {
		t.Error("the source file as listed stayed")
	}
	mustTurn(t, undo.Undo, api.StepUndone)
	changeSource(t, d.root, "copy.png")
	res := mustTurn(t, undo.Redo, api.StepDone)
	if res.Done != 1 {
		t.Errorf("done again: %+v", res)
	}
	leftChanged(t, res, source)

	mustTurn(t, undo.Undo, api.StepUndone)
	changeSource(t, d.root, "copy.png")
	must(t, os.WriteFile(source, []byte("changed again, longer"), 0o600))
	remove()
	if free(source) {
		t.Error("a removal took the changed source file")
	}
}

// pathless is a library that cannot say where one file is.
type pathless struct {
	c.Library
	file c.FileID
}

func (l pathless) Path(ctx context.Context, id c.FileID) (string, error) {
	if id == l.file {
		return "", errDisk
	}
	return l.Library.Path(ctx, id)
}

// A source file the library lists, but cannot say where it is, cannot be
// told changed or not: nothing goes to the bin, not even its picture.
func TestADeleteThatCannotCheckASourceFileTakesNothing(t *testing.T) {
	t.Parallel()
	for _, grouped := range []bool{false, true} {
		r := newSourceRig(t, grouped, map[string]string{"sea.jpg": "sea", "sea.jpg.json": "{}"})
		sea, source := r.id(t, "sea.jpg"), r.id(t, "sea.jpg.json")
		lib := r.core.Lib
		r.core.Lib = pathless{Library: lib, file: c.FileID(source)}
		if _, err := r.lib.Delete([]int64{sea}); err == nil {
			t.Errorf("grouped %v: the delete said nothing", grouped)
		}
		ready := []base.Doomed{{ID: c.FileID(sea), Path: filepath.Join(r.root, "sea.jpg")}}
		if gone, err := r.core.RecycleAll(tctx, ready); !errors.Is(err, errDisk) || len(gone.Moved) != 0 {
			t.Errorf("grouped %v: recycled %+v, %v", grouped, gone, err)
		}
		if free(filepath.Join(r.root, "sea.jpg")) || free(filepath.Join(r.root, "sea.jpg.json")) {
			t.Errorf("grouped %v: a file went", grouped)
		}
	}
}
