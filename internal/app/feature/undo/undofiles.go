package undo

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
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
type fileTurn func(k *Undoing, ctx context.Context, st c.Step, paths []c.PathChange, back bool) (api.UndoResult, error)

// fileTurns are the undo's own file steps by action.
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

// rowsToo are the file steps that may hold rows of the library besides
// their files: an import that tagged the files it skipped as already
// there in its own step (board 219). Their rows turn after the files, and
// set the step's state. Their rows are checked before the files turn: a
// row changed since blocks the step with its files as they are.
var rowsToo = map[string]bool{"file.import": true}

// turnRowsToo turns the rows of a file step whose files were turned: the
// files' counts stay, the rows' state and reason are the step's.
func (k *Undoing) turnRowsToo(ctx context.Context, st c.Step, back bool, files api.UndoResult) (api.UndoResult, error) {
	rows, err := k.TurnRows(ctx, st, back)
	rows.Done, rows.Left, rows.Transfer = files.Done, files.Left, files.Transfer
	return rows, err
}

// rowsBlocked says whether a row of the step changed since, so that its
// turn would be blocked (review 2026-12-11): asked before its files turn.
func (k *Undoing) rowsBlocked(ctx context.Context, st c.Step, back bool) (bool, error) {
	res, err := k.Lib.CheckStep(ctx, st.ID, back)
	if err != nil {
		return false, apierr.Store(err, apierr.StepUnknown())
	}
	return res.State == c.StepBlocked, nil
}

// turnFiles undoes a file step or does it again. Unless every file was left,
// the step changes state; the files left are listed.
func (k *Undoing) turnFiles(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	paths, err := k.Lib.StepPaths(ctx, st.ID)
	if err != nil {
		return api.UndoResult{}, apierr.Store(err, apierr.StepUnknown())
	}
	if rowsToo[st.Action] {
		blocked, err := k.rowsBlocked(ctx, st, back)
		if err != nil || blocked {
			if err != nil {
				return api.UndoResult{}, err
			}
			return k.TurnRows(ctx, st, back) // blocks the step, files untouched
		}
	}
	r, err := k.turnStep(ctx, st, paths, back)
	if err != nil {
		return r, err
	}
	if r.Reason == "" && r.Done == 0 && r.Transfer == 0 {
		r.Reason = api.UndoFilesLeft
	}
	if r.Reason == "" && rowsToo[st.Action] {
		return k.turnRowsToo(ctx, st, back, r)
	}
	if r.Reason == "" {
		st.State = turnedState(back)
		if r.Transfer == 0 { // transferBack set it before the transfer, which may have ended
			if err := k.Lib.SetStepState(ctx, st.ID, st.State); err != nil {
				return r, apierr.Store(err, apierr.StepUnknown())
			}
		}
	}
	r.Step, r.State = k.StepOut(ctx, st), string(st.State)
	return r, nil
}

// turnedState is the state of a step undone (back) or done again.
func turnedState(back bool) c.StepState {
	if back {
		return c.StepUndone
	}
	return c.StepDone
}

// turnStep undoes or does again a file step by its action: by the turns
// of the features first, then by the undo's own.
func (k *Undoing) turnStep(ctx context.Context, st c.Step, paths []c.PathChange, back bool) (api.UndoResult, error) {
	if told, ok := k.Turns.Files[st.Action]; ok {
		return told(ctx, st, paths, back)
	}
	turn, ok := fileTurns[st.Action]
	if !ok {
		return api.UndoResult{}, apierr.StepUnknown()
	}
	return turn(k, ctx, st, paths, back)
}

// ends is where a path is now and where it goes.
func ends(p c.PathChange, back bool) (from, to string) {
	if back {
		return p.After, p.Before
	}
	return p.Before, p.After
}

// movable says why the file or folder at from may not go to to; empty means
// it may. sameTime asks for the changed time the step recorded too.
func (k *Undoing) movable(ctx context.Context, p c.PathChange, from, to string, sameTime bool) string {
	if why := k.asLeft(ctx, p, from, sameTime); why != "" {
		return why
	}
	if c.PathKey(from) != c.PathKey(to) && !k.Gone(ctx, to) {
		return api.UndoFileTaken
	}
	return ""
}

// asLeft says whether the thing at path is as the step left it: a folder,
// or a plain file of the size, and the time, it recorded.
func (k *Undoing) asLeft(ctx context.Context, p c.PathChange, path string, sameTime bool) string {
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

// turnRenames gives renamed files and folders their other name.
func turnRenames(k *Undoing, ctx context.Context, _ c.Step, paths []c.PathChange, back bool) (api.UndoResult, error) {
	var r api.UndoResult
	for _, p := range paths {
		from, to := ends(p, back)
		if why := k.movable(ctx, p, from, to, true); why != "" {
			base.Leave(&r, from, why)
			continue
		}
		if err := k.RenameAt(ctx, p, from, filepath.Base(to)); err != nil {
			logger.Error("renaming", "path", from, "err", err)
			base.Leave(&r, from, api.UndoFileFailed)
			continue
		}
		r.Done++
	}
	return r, nil
}

// turnNewFolders removes new folders while they are empty, or makes them
// again.
func turnNewFolders(k *Undoing, ctx context.Context, _ c.Step, paths []c.PathChange, back bool) (api.UndoResult, error) {
	var r api.UndoResult
	for _, p := range paths {
		why := k.newFolder(ctx, p.After, back)
		if why != "" {
			base.Leave(&r, p.After, why)
			continue
		}
		r.Done++
		k.relist(ctx, filepath.Dir(p.After))
	}
	return r, nil
}

// newFolder removes the folder at path (back) or makes it, and says why it
// did not.
func (k *Undoing) newFolder(ctx context.Context, path string, back bool) string {
	if !back {
		if !k.Gone(ctx, path) {
			return api.UndoFileTaken
		}
		if err := k.Files.MakeDir(ctx, path); err != nil {
			logger.Error("making a folder again", "path", path, "err", err)
			return api.UndoFileFailed
		}
		if _, err := k.Lib.EnsureDir(ctx, path); err != nil {
			logger.Error("the row of a folder", "path", path, "err", err)
		}
		return ""
	}
	if entries, err := k.Files.List(ctx, path); err != nil || len(entries) > 0 {
		return api.UndoFileChanged
	}
	if err := k.Files.RemoveEmptyDir(ctx, path); err != nil {
		logger.Error("removing a new folder", "path", path, "err", err)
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
func (k *Undoing) relist(ctx context.Context, dir string) {
	if _, err := k.Scan.ScanDir(ctx, dir); err != nil && ctx.Err() == nil {
		logger.Warn("listing a folder again", "folder", dir, "err", err)
	}
}

// turnDeletes is TurnDeletes of a step's files.
func turnDeletes(k *Undoing, ctx context.Context, _ c.Step, paths []c.PathChange, back bool) (api.UndoResult, error) {
	return k.TurnDeletes(ctx, paths, back)
}

// TurnDeletes takes files back out of the recycle bin, or sends them there
// again while deleting is allowed.
func (k *Undoing) TurnDeletes(ctx context.Context, paths []c.PathChange, back bool) (api.UndoResult, error) {
	if !back {
		return k.deleteAgain(ctx, paths)
	}
	var r api.UndoResult
	dirs := map[string]string{}
	errs := k.Files.RestoreAll(ctx, conv.Map(paths, func(p c.PathChange) c.Binned { return c.Binned{Path: p.Before, After: p.At} }))
	for i, p := range paths {
		if why := restoreError(errs[i]); why != "" {
			base.Leave(&r, p.Before, why)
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
	logger.Error("restoring from the recycle bin", "err", err)
	return api.UndoFileFailed
}

// deleteAgain sends the files of a delete undone to the recycle bin again,
// with the checks of a delete: a file changed since it was listed stays, one
// that would go along with its picture too, and is told as left.
func (k *Undoing) deleteAgain(ctx context.Context, paths []c.PathChange) (api.UndoResult, error) {
	if !k.DeleteAllowed(ctx) {
		return api.UndoResult{Reason: api.UndoDeleteOff}, nil
	}
	paths = slices.DeleteFunc(slices.Clone(paths), func(p c.PathChange) bool { return p.ID == 0 }) // companions go with their pictures
	files, err := k.Lib.Files(ctx, conv.Map(paths, func(p c.PathChange) c.FileID { return c.FileID(p.ID) }))
	if err != nil {
		return api.UndoResult{}, apierr.Store(err, apierr.FileUnknown())
	}
	gone, err := k.RecycleAll(ctx, k.Unchanged(ctx, files))
	r := api.UndoResult{Done: len(gone.Moved)}
	for _, path := range stayed(paths, gone) {
		base.Leave(&r, path, api.UndoFileChanged)
	}
	if err != nil {
		return r, base.TrashError(err)
	}
	return r, nil
}

// stayed are the paths of the files of a delete that did not go again, each
// once: the step's own, and those held back beside a picture, which the step
// need not name (one held back the first time too).
func stayed(paths []c.PathChange, gone base.Recycled) []string {
	moved, told := conv.Set(gone.Moved), map[string]bool{}
	var out []string
	for _, p := range paths {
		if !moved[c.FileID(p.ID)] {
			told[c.PathKey(p.Before)] = true
			out = append(out, p.Before)
		}
	}
	for _, h := range gone.Held {
		if !told[c.PathKey(h)] {
			out = append(out, h)
		}
	}
	return out
}

// turnMove moves files and folders back where they were, or there again,
// through the transfer engine.
func turnMove(k *Undoing, ctx context.Context, st c.Step, paths []c.PathChange, back bool) (api.UndoResult, error) {
	return k.transferBack(ctx, st, transfer.Move, paths, back)
}

// turnCopy sends the copies to the recycle bin, which needs deleting to be
// allowed (ADR 0033), or copies again.
func turnCopy(k *Undoing, ctx context.Context, st c.Step, paths []c.PathChange, back bool) (api.UndoResult, error) {
	if !back {
		return k.transferBack(ctx, st, transfer.Copy, paths, false)
	}
	if !k.DeleteAllowed(ctx) {
		return api.UndoResult{Reason: api.UndoDeleteOff}, nil
	}
	var r api.UndoResult
	var doomed []string
	for _, p := range paths {
		if p.Kind == c.PathDir {
			continue
		}
		if why := k.asLeft(ctx, p, p.After, true); why != "" {
			base.Leave(&r, p.After, why)
			continue
		}
		doomed = append(doomed, p.After)
	}
	moved, err := k.RecycleJust(ctx, k.DoomedAll(ctx, doomed)) // the step names each file the copy wrote, its travellers too
	r.Done = len(moved)
	if err != nil {
		return r, base.TrashError(err)
	}
	k.removeMade(ctx, paths)
	return r, nil
}

// removeMade removes the folders a copy made, the deepest first, while they
// are empty; one that was there before the copy stays.
func (k *Undoing) removeMade(ctx context.Context, paths []c.PathChange) {
	for _, p := range slices.Backward(paths) {
		if p.Kind != c.PathDir || p.Before != "" || p.There {
			continue
		}
		if err := k.Files.RemoveEmptyDir(ctx, p.After); err == nil {
			k.relist(ctx, filepath.Dir(p.After))
		}
	}
}

// transferBack starts the transfer that turns a step's move or copy: the
// files and folders that may go, each to its own path; a move only those
// with the changed time the step recorded. The folders the step made are
// made first going forward; going back they are left, empty. The step is
// turned as the transfer starts, and put back when it ends with nothing done
// (the browse's Ended): but for one of rows too, whose rows set its state.
func (k *Undoing) transferBack(ctx context.Context, st c.Step, op transfer.Op, paths []c.PathChange, back bool) (api.UndoResult, error) {
	if k.Transfers == nil {
		return api.UndoResult{}, apierr.NotBuilt()
	}
	var r api.UndoResult
	actor, _ := c.ActorOf(ctx)
	actor.Job = api.JobTransfer
	req := transfer.Request{Op: op, Undoing: true, Actor: actor}
	going := make([]c.PathChange, 0, len(paths))
	for _, p := range paths {
		from, to := ends(p, back)
		if p.Before == "" {
			if !back && op == transfer.Copy {
				base.LogError("undo: making "+to, makeDirs(ctx, k.Files, to))
			}
			continue
		}
		if why := k.movable(ctx, p, from, to, op == transfer.Move); why != "" {
			base.Leave(&r, from, why)
			continue
		}
		going = append(going, p)
		req.Sources, req.To = append(req.Sources, from), append(req.To, to)
	}
	if op == transfer.Move {
		k.carryDirs(ctx, paths, going, back)
	}
	for _, to := range req.To {
		base.LogError("undo: making "+filepath.Dir(to), makeDirs(ctx, k.Files, filepath.Dir(to)))
	}
	if len(req.Sources) == 0 {
		return r, nil
	}
	if !rowsToo[st.Action] {
		req.Step, req.Back = st.ID, back
		if err := k.Lib.SetStepState(ctx, st.ID, turnedState(back)); err != nil {
			return r, apierr.Store(err, apierr.StepUnknown())
		}
	}
	req.Dest = filepath.Dir(req.To[0])
	r.Transfer = k.Transfers.Start(req)
	r.Done = len(req.Sources)
	return r, nil
}

// carryDirs makes the folders the files of a move go to and has each take
// what the one it stands for has (CarryAt): a move file by file made or
// merged those of its step, and its files lie in them as they lay where they
// were. Going forward the step's empty folders are made too.
func (k *Undoing) carryDirs(ctx context.Context, paths, going []c.PathChange, back bool) {
	pairs := dirPairs{step: map[string]bool{}, told: map[string]bool{}}
	for _, p := range paths {
		if p.Before == "" {
			pairs.step[c.PathKey(p.After)] = true
		}
	}
	for _, p := range going {
		pairs.above(p, func(before, after string) {
			from, to := ends(c.PathChange{Before: before, After: after}, back)
			there := k.Exists(ctx, to)
			base.LogError("undo: making "+to, makeDirs(ctx, k.Files, to))
			if k.CarryAt != nil {
				k.CarryAt(ctx, from, to, !there)
			}
		})
	}
	for _, p := range paths {
		if p.Before == "" && !back {
			base.LogError("undo: making "+p.After, makeDirs(ctx, k.Files, p.After))
		}
	}
}

// dirPairs finds which folder of a move stands for which: step are those
// the step made or merged with, by their keys, and told the pairs given.
type dirPairs struct {
	step, told map[string]bool
}

// above gives each folder of the step that p's file lies in, with the one it
// stands for, the topmost first and each pair once.
func (d dirPairs) above(p c.PathChange, tell func(before, after string)) {
	before, after := filepath.Dir(p.Before), filepath.Dir(p.After)
	pair := c.PathKey(before) + "|" + c.PathKey(after)
	if !d.step[c.PathKey(after)] || d.told[pair] {
		return
	}
	d.told[pair] = true
	d.above(c.PathChange{Before: before, After: after}, tell)
	tell(before, after)
}
