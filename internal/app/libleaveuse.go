package app

import (
	"context"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The turns of the steps of leaving the library (board 170): a library
// folder removed is marked again, a folder left out is taken back in, and
// a redo does each again. The folder's rows never went, so nothing is
// redone but the walk.

// turnLibraryRemove undoes the removal of a library folder (back) or
// removes it again.
func (k *Core) turnLibraryRemove(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	return k.turnFolder(ctx, st, back, func(path string) error {
		if back {
			return k.AddLibrary(ctx, path)
		}
		return k.RemoveLibrary(ctx, path)
	})
}

// turnLeaveOut takes a folder left out back into the library (back), or
// leaves it out again. The step follows the list: it turns also when the
// walk after it could not be started, and that error is returned after.
func (k *Core) turnLeaveOut(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	var walked error
	r, err := k.turnFolder(ctx, st, back, func(path string) error {
		changed, err := k.setExcluded(ctx, path, !back)
		if changed {
			walked = err
			return nil
		}
		return err
	})
	if err == nil {
		err = walked
	}
	return r, err
}

// turnFolder does a step's change to its folder, then turns the step.
func (k *Core) turnFolder(ctx context.Context, st c.Step, back bool, do func(path string) error) (api.UndoResult, error) {
	path, err := k.StepFolder(ctx, st)
	if err == nil {
		err = do(path)
	}
	if err != nil {
		return api.UndoResult{Step: k.StepOut(ctx, st), State: string(st.State), Left: []api.UndoLeft{}}, err
	}
	r, err := k.TurnRows(ctx, st, back)
	r.Done = st.Files
	return r, err
}
