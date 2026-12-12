package browse

import (
	"context"
	"errors"
	"path/filepath"

	"reflib/internal/app/apierr"
	"reflib/internal/app/base"

	c "reflib/internal/contracts"
)

// Leaving the library (board 170): a library folder removed, or a folder
// inside one left out, is one step of undo. Nothing of the folder's rows
// goes with it: pruning clears what is not the owner's after its wait
// (ADR 0020), so adding it again within that wait redoes nothing. The
// step holds the folder as a path row; its turn marks it again or takes
// the mark off.

// The actions of the steps of leaving the library.
const (
	StepRemoveLibrary = "library.remove"
	StepLeaveOut      = "library.exclude"
)

// FolderFiles is how many files of the library a folder holds, with its
// subfolders: what the questions of Remove from library and Leave out
// name. A folder the library never stored holds none.
func (k *Browser) FolderFiles(ctx context.Context, path string) (int, error) {
	d, err := k.Lib.DirByPath(ctx, c.CleanDirPath(path))
	if errors.Is(err, c.ErrNoRow) {
		return 0, nil
	}
	if err != nil {
		return 0, apierr.Store(err, apierr.FolderUnknown())
	}
	ids, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, Recursive: true, InLibrary: true, ShowHidden: k.ShowsHidden(), Nsfw: k.Nsfw()})
	if err != nil {
		return 0, apierr.Store(err, apierr.FolderUnknown())
	}
	return len(ids), nil
}

// RemoveLibraryStep takes the mark off a library folder as one step of
// undo. A folder that is not marked changes nothing and makes no step.
func (k *Browser) RemoveLibraryStep(ctx context.Context, path string) error {
	path = c.CleanDirPath(path)
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return apierr.Store(err, apierr.FolderUnknown())
	}
	for _, m := range marked {
		if c.PathKey(m.Path) == c.PathKey(path) {
			return k.removeMarked(ctx, m)
		}
	}
	return nil
}

// removeMarked unmarks one library folder and keeps the step.
func (k *Browser) removeMarked(ctx context.Context, m c.Dir) error {
	files, err := k.FolderFiles(ctx, m.Path)
	if err != nil {
		return err
	}
	if err := k.unmark(ctx, []c.Dir{m}, func(c.Dir) bool { return true }); err != nil {
		return err
	}
	k.FolderStep(ctx, StepRemoveLibrary, files, m)
	return nil
}

// FolderStep keeps the step of a folder that left the library: its path,
// as a path row, is what its turn reads. The change is made, so a failure
// here only loses the step.
func (k *Browser) FolderStep(ctx context.Context, action string, files int, d c.Dir) {
	info := base.StepOf(action, files, "name", filepath.Base(d.Path), "path", d.Path)
	k.FileStep(ctx, info, []c.PathChange{{Kind: c.PathDir, ID: int64(d.ID), Before: d.Path, After: d.Path}})
}

// StepFolder is the folder of a step of leaving the library.
func (k *Browser) StepFolder(ctx context.Context, st c.Step) (string, error) {
	paths, err := k.Lib.StepPaths(ctx, st.ID)
	if err != nil {
		return "", apierr.Store(err, apierr.StepUnknown())
	}
	if len(paths) == 0 {
		return "", apierr.StepUnknown()
	}
	return paths[0].Before, nil
}
