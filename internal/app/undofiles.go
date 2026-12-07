package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// Undoing a file operation (ADR 0046 §3): the app checks that each file is
// as it left it and that the name it goes back to is free, then turns it
// with the code that made the change. A file that is not is left as it is
// and reported. Renames, new folders and moves to the recycle bin are
// turned here and now; a move, and a copy done again, go through the
// transfer engine with its progress.

// fileTurn undoes (back) or does again one kind of file step.
type fileTurn func(k *Core, ctx context.Context, paths []c.PathChange, back bool) (api.UndoResult, error)

// fileTurns are the file steps by action.
var fileTurns = map[string]fileTurn{
	"file.rename":    turnRenames,
	"file.newFolder": turnNewFolders,
	"file.delete":    turnDeletes,
	"file.move":      turnMove,
	"file.copy":      turnCopy,
	"file.copyup":    turnCopy,
	"file.import":    turnCopy,
	"file.web":       turnCopy,
}

// turnFiles undoes a file step or does it again. Unless every file was left,
// the step changes state; the files left are listed.
func (k *Core) turnFiles(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	paths, err := k.Lib.StepPaths(ctx, st.ID)
	if err != nil {
		return api.UndoResult{}, storeError(err, errStepUnknown())
	}
	r, err := k.turnStep(ctx, st, paths, back)
	if err != nil {
		return r, err
	}
	if r.Reason == "" && r.Done == 0 && r.Transfer == 0 {
		r.Reason = api.UndoFilesLeft
	}
	if r.Reason == "" {
		st.State = c.StepDone
		if back {
			st.State = c.StepUndone
		}
		if err := k.Lib.SetStepState(ctx, st.ID, st.State); err != nil {
			return r, storeError(err, errStepUnknown())
		}
	}
	r.Step, r.State = stepOut(st), string(st.State)
	return r, nil
}

// turnStep undoes or does again a file step by its action.
func (k *Core) turnStep(ctx context.Context, st c.Step, paths []c.PathChange, back bool) (api.UndoResult, error) {
	if st.Action == stepMetadata {
		return k.turnMetadata(ctx, st, paths, back)
	}
	turn, ok := fileTurns[st.Action]
	if !ok {
		return api.UndoResult{}, errStepUnknown()
	}
	return turn(k, ctx, paths, back)
}

// ends is where a path is now and where it goes.
func ends(p c.PathChange, back bool) (from, to string) {
	if back {
		return p.After, p.Before
	}
	return p.Before, p.After
}

// leave adds a file left as it is to a result.
func leave(r *api.UndoResult, path, why string) {
	r.Left = append(r.Left, api.UndoLeft{Path: path, Reason: why})
}

// movable says why the file or folder at from may not go to to; empty means
// it may. sameTime asks for the changed time the step recorded too.
func (k *Core) movable(ctx context.Context, p c.PathChange, from, to string, sameTime bool) string {
	if why := k.asLeft(ctx, p, from, sameTime); why != "" {
		return why
	}
	if c.PathKey(from) != c.PathKey(to) && !k.free(ctx, to) {
		return api.UndoFileTaken
	}
	return ""
}

// asLeft says whether the thing at path is as the step left it: a folder,
// or a plain file of the size, and the time, it recorded.
func (k *Core) asLeft(ctx context.Context, p c.PathChange, path string, sameTime bool) string {
	e, err := k.Files.Stat(ctx, path)
	switch {
	case err != nil:
		return api.UndoFileChanged
	case p.Kind == c.PathDir:
		if !e.Dir {
			return api.UndoFileChanged
		}
	case e.Dir || e.Link || e.Size != p.Size:
		return api.UndoFileChanged
	case sameTime && !e.Changed.Equal(p.Modified):
		return api.UndoFileChanged
	}
	return ""
}

// free says nothing is at path.
func (k *Core) free(ctx context.Context, path string) bool {
	_, err := k.Files.Stat(ctx, path)
	return errors.Is(err, fs.ErrNotExist)
}

// turnRenames gives renamed files and folders their other name.
func turnRenames(k *Core, ctx context.Context, paths []c.PathChange, back bool) (api.UndoResult, error) {
	var r api.UndoResult
	for _, p := range paths {
		from, to := ends(p, back)
		if why := k.movable(ctx, p, from, to, true); why != "" {
			leave(&r, from, why)
			continue
		}
		if err := k.renameAt(ctx, p, from, filepath.Base(to)); err != nil {
			log.Printf("undo: renaming %s: %v", from, err)
			leave(&r, from, api.UndoFileFailed)
			continue
		}
		r.Done++
	}
	return r, nil
}

// renameAt renames the file or folder of a path's row, which must be at
// from.
func (k *Core) renameAt(ctx context.Context, p c.PathChange, from, name string) error {
	if p.Kind == c.PathDir {
		d, err := k.Dir(ctx, p.ID)
		if err != nil || c.PathKey(d.Path) != c.PathKey(from) {
			return errors.Join(err, errors.New("the folder's row is elsewhere"))
		}
		return k.renameDir(ctx, d, name)
	}
	f, path, err := k.fileAndPath(ctx, c.FileID(p.ID))
	if err != nil || c.PathKey(path) != c.PathKey(from) {
		return errors.Join(err, errors.New("the file's row is elsewhere"))
	}
	return k.renameFile(ctx, f, path, name)
}

// turnNewFolders removes new folders while they are empty, or makes them
// again.
func turnNewFolders(k *Core, ctx context.Context, paths []c.PathChange, back bool) (api.UndoResult, error) {
	var r api.UndoResult
	for _, p := range paths {
		why := k.newFolder(ctx, p.After, back)
		if why != "" {
			leave(&r, p.After, why)
			continue
		}
		r.Done++
		k.relist(ctx, filepath.Dir(p.After))
	}
	return r, nil
}

// newFolder removes the folder at path (back) or makes it, and says why it
// did not.
func (k *Core) newFolder(ctx context.Context, path string, back bool) string {
	if !back {
		if !k.free(ctx, path) {
			return api.UndoFileTaken
		}
		if err := k.Files.MakeDir(ctx, path); err != nil {
			return api.UndoFileFailed
		}
		if _, err := k.Lib.EnsureDir(ctx, path); err != nil {
			log.Printf("undo: the row of %s: %v", path, err)
		}
		return ""
	}
	if entries, err := k.Files.List(ctx, path); err != nil || len(entries) > 0 {
		return api.UndoFileChanged
	}
	if err := k.Files.RemoveEmptyDir(ctx, path); err != nil {
		return api.UndoFileFailed
	}
	return ""
}

// makeDirs makes the folder at path and every folder missing above it,
// one at a time through the gateway; a folder there already is kept.
func makeDirs(ctx context.Context, files c.Files, path string) error {
	if e, err := files.Stat(ctx, path); err == nil {
		if e.Dir || e.Link {
			return nil
		}
		return fmt.Errorf("make %s: %w", path, c.ErrNameTaken)
	}
	if parent := filepath.Dir(path); parent != path {
		if err := makeDirs(ctx, files, parent); err != nil {
			return err
		}
	}
	err := files.MakeDir(ctx, path)
	if errors.Is(err, c.ErrNameTaken) {
		if e, serr := files.Stat(ctx, path); serr == nil && (e.Dir || e.Link) {
			return nil // made meanwhile
		}
	}
	return err
}

// relist lists a folder again, so the library follows what an undo did.
func (k *Core) relist(ctx context.Context, dir string) {
	if _, err := k.Scan.ScanDir(ctx, dir); err != nil && ctx.Err() == nil {
		log.Printf("undo: listing %s again: %v", dir, err)
	}
}

// turnDeletes takes files back out of the recycle bin, or sends them there
// again while deleting is allowed.
func turnDeletes(k *Core, ctx context.Context, paths []c.PathChange, back bool) (api.UndoResult, error) {
	if !back {
		return k.deleteAgain(ctx, paths)
	}
	var r api.UndoResult
	dirs := map[string]string{}
	for _, p := range paths {
		if why := restoreError(k.Files.Restore(ctx, p.Before, p.At)); why != "" {
			leave(&r, p.Before, why)
			continue
		}
		if p.ID != 0 {
			r.Done++ // a companion (ID 0) comes back with its picture, uncounted
		}
		dirs[c.PathKey(filepath.Dir(p.Before))] = filepath.Dir(p.Before)
	}
	for _, dir := range dirs {
		k.relist(ctx, dir)
	}
	return r, nil
}

// restoreError is why Restore left a file in the bin; empty when it did not.
func restoreError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, c.ErrNameTaken):
		return api.UndoFileTaken
	case errors.Is(err, c.ErrNotInBin):
		return api.UndoFileNotInBin
	}
	log.Printf("undo: restoring from the recycle bin: %v", err)
	return api.UndoFileFailed
}

// deleteAgain sends the files of a delete undone to the recycle bin again,
// with the checks of a delete.
func (k *Core) deleteAgain(ctx context.Context, paths []c.PathChange) (api.UndoResult, error) {
	if !k.DeleteAllowed(ctx) {
		return api.UndoResult{Reason: api.UndoDeleteOff}, nil
	}
	paths = slices.DeleteFunc(slices.Clone(paths), func(p c.PathChange) bool { return p.ID == 0 }) // companions go with their pictures
	files, err := k.Lib.Files(ctx, conv.Map(paths, func(p c.PathChange) c.FileID { return c.FileID(p.ID) }))
	if err != nil {
		return api.UndoResult{}, storeError(err, errFileUnknown())
	}
	moved, err := k.Recycle(ctx, k.Unchanged(ctx, files))
	r := api.UndoResult{Done: len(moved)}
	for _, p := range paths {
		if !slices.Contains(moved, c.FileID(p.ID)) {
			leave(&r, p.Before, api.UndoFileChanged)
		}
	}
	if err != nil {
		return r, trashError(err)
	}
	return r, nil
}

// turnMove moves files and folders back where they were, or there again,
// through the transfer engine.
func turnMove(k *Core, ctx context.Context, paths []c.PathChange, back bool) (api.UndoResult, error) {
	return k.transferBack(ctx, transfer.Move, paths, back, true)
}

// turnCopy sends the copies to the recycle bin, which needs deleting to be
// allowed (ADR 0033), or copies again.
func turnCopy(k *Core, ctx context.Context, paths []c.PathChange, back bool) (api.UndoResult, error) {
	if !back {
		return k.transferBack(ctx, transfer.Copy, paths, false, false)
	}
	if !k.DeleteAllowed(ctx) {
		return api.UndoResult{Reason: api.UndoDeleteOff}, nil
	}
	var r api.UndoResult
	var doomed []doomed
	for _, p := range paths {
		if p.Kind == c.PathDir {
			continue
		}
		if why := k.asLeft(ctx, p, p.After, true); why != "" {
			leave(&r, p.After, why)
			continue
		}
		doomed = append(doomed, k.doomedAt(ctx, p.After))
	}
	moved, err := k.Recycle(ctx, doomed)
	r.Done = len(moved)
	if err != nil {
		return r, trashError(err)
	}
	k.removeMade(ctx, paths)
	return r, nil
}

// doomedAt is the file at path, with its row when it has one.
func (k *Core) doomedAt(ctx context.Context, path string) doomed {
	rows, err := k.rowsIn(ctx, filepath.Dir(path))
	if err != nil {
		log.Printf("undo: the rows of %s: %v", filepath.Dir(path), err)
	}
	return doomed{ID: rows[c.NameKey(filepath.Base(path))], Path: path}
}

// removeMade removes the folders a copy made, the deepest first, while they
// are empty.
func (k *Core) removeMade(ctx context.Context, paths []c.PathChange) {
	for _, p := range slices.Backward(paths) {
		if p.Kind != c.PathDir || p.Before != "" {
			continue
		}
		if err := k.Files.RemoveEmptyDir(ctx, p.After); err == nil {
			k.relist(ctx, filepath.Dir(p.After))
		}
	}
}

// transferBack starts the transfer that turns a move or a copy: the files
// and folders that may go, each to its own path. The folders the step made
// are made first going forward; going back they are left, empty.
func (k *Core) transferBack(ctx context.Context, op transfer.Op, paths []c.PathChange, back, sameTime bool) (api.UndoResult, error) {
	if k.Transfers == nil {
		return api.UndoResult{}, errNotBuilt()
	}
	var r api.UndoResult
	actor, _ := c.ActorOf(ctx)
	actor.Job = api.JobTransfer
	req := transfer.Request{Op: op, Undoing: true, Actor: actor}
	for _, p := range paths {
		from, to := ends(p, back)
		if p.Before == "" {
			if !back {
				logError("undo: making "+to, makeDirs(ctx, k.Files, to))
			}
			continue
		}
		if why := k.movable(ctx, p, from, to, sameTime); why != "" {
			leave(&r, from, why)
			continue
		}
		logError("undo: making "+filepath.Dir(to), makeDirs(ctx, k.Files, filepath.Dir(to)))
		req.Sources, req.To = append(req.Sources, from), append(req.To, to)
	}
	if len(req.Sources) == 0 {
		return r, nil
	}
	req.Dest = filepath.Dir(req.To[0])
	r.Transfer = k.Transfers.Start(req)
	r.Done = len(req.Sources)
	return r, nil
}
