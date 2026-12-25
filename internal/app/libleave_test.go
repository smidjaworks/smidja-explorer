package app

import (
	"path/filepath"
	"testing"

	"reflib/internal/app/feature/browse"

	c "reflib/internal/contracts"
)

func TestRemovingALibraryFolderIsOneStepUndone(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	t.Cleanup(core.Scans.Stop)
	set, un := NewSettingsService(core), newUndo(core)
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	if n, err := set.FolderFiles(root); err != nil || n != 4 {
		t.Fatalf("files of the folder: %d, %v", n, err)
	}
	if err := set.RemoveLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	if dirs, _ := set.LibraryDirs(); len(dirs) != 0 {
		t.Fatalf("still listed: %+v", dirs)
	}
	res, err := un.Undo()
	if err != nil || res.Reason != "" || res.Step.Action != browse.StepRemoveLibrary || res.Done != 4 {
		t.Fatalf("undo: %+v, %v", res, err)
	}
	core.Scans.Wait()
	if dirs, _ := set.LibraryDirs(); len(dirs) != 1 || dirs[0].Path != root || dirs[0].Files != 4 {
		t.Fatalf("after the undo: %+v", dirs)
	}
	if _, err := un.Redo(); err != nil {
		t.Fatal(err)
	}
	if dirs, _ := set.LibraryDirs(); len(dirs) != 0 {
		t.Errorf("after the redo: %+v", dirs)
	}
}

func TestLeavingAFolderOutIsOneStepUndone(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	t.Cleanup(core.Scans.Stop)
	set, un := NewSettingsService(core), newUndo(core)
	if err := set.AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	sub := filepath.Join(root, "sub")
	if n, _ := set.FolderFiles(sub); n != 1 {
		t.Fatalf("files of sub: %d", n)
	}
	if err := set.ExcludeDir(sub); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	res, err := un.Undo()
	if err != nil || res.Reason != "" || res.Step.Action != browse.StepLeaveOut {
		t.Fatalf("undo: %+v, %v", res, err)
	}
	core.Scans.Wait()
	if ex, _ := set.Exclusions(); len(ex.Dirs) != 0 {
		t.Errorf("still left out after the undo: %+v", ex.Dirs)
	}
	if dirs, _ := set.LibraryDirs(); len(dirs) != 1 || dirs[0].Files != 4 {
		t.Errorf("files after the undo: %+v", dirs)
	}
	if _, err := un.Redo(); err != nil {
		t.Fatal(err)
	}
	if ex, _ := set.Exclusions(); len(ex.Dirs) != 1 {
		t.Errorf("left out again by the redo: %+v", ex.Dirs)
	}
}

// A folder left out whose walk after it could not be started is left out all
// the same: the step is kept beside the error, and its undo and redo turn
// with the list, also when their own walk fails. Rules that could not be
// stored changed nothing, and make no step.
func TestAFolderLeftOutWithoutItsWalkIsStillAStep(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	t.Cleanup(core.Scans.Stop)
	set, un := NewSettingsService(core), newUndo(core)
	must(t, set.AddLibraryDir(root))
	core.Scans.Wait()
	lib := newBrokenLib(core.Lib, "PutSetting")
	core.Lib = lib
	leftOut := func(want int, state c.StepState) {
		t.Helper()
		ex, err := set.Exclusions()
		must(t, err)
		steps, err := lib.Steps(tctx, 9)
		must(t, err)
		if state == "" {
			if len(ex.Dirs) != want || len(steps) != 0 {
				t.Fatalf("left out %+v, the steps %+v", ex.Dirs, steps)
			}
			return
		}
		if len(ex.Dirs) != want || len(steps) != 1 || steps[0].Action != browse.StepLeaveOut || steps[0].State != state {
			t.Fatalf("left out %+v, the steps %+v; want %d and one step %s", ex.Dirs, steps, want, state)
		}
	}
	sub := filepath.Join(root, "sub")
	if err := set.ExcludeDir(sub); err == nil {
		t.Fatal("rules not stored, and no error")
	}
	leftOut(0, "")

	lib.broken = map[string]bool{"Setting " + keyShowHidden: true} // read as the walk starts
	if err := set.ExcludeDir(sub); err == nil {
		t.Fatal("no walk, and no error")
	}
	leftOut(1, c.StepDone)
	if _, err := un.Undo(); err == nil {
		t.Fatal("undone without a walk, and no error")
	}
	leftOut(0, c.StepUndone)
	if _, err := un.Redo(); err == nil {
		t.Fatal("done again without a walk, and no error")
	}
	leftOut(1, c.StepDone)
}
