package app

import (
	"path/filepath"
	"testing"

	"reflib/internal/app/feature/browse"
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
