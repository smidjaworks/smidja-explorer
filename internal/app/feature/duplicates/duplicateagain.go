package duplicates

import (
	"context"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/dupes"

	c "reflib/internal/contracts"
)

// A removal undone done again (ADR 0043, 0046 §3): the copies go to the
// recycle bin once more, one at a time, each after a look at the copy kept,
// as the first time. A copy whose kept one is gone, changed, no copy of it
// any more or not known stays, and is told as left.

// RemoveAgain sends the copies of an undone removal to the recycle bin
// again, by the paths of its step. The rows are the caller's to turn.
func (k *Duplicates) RemoveAgain(ctx context.Context, st c.Step, paths []c.PathChange) (api.UndoResult, error) {
	if !k.DeleteAllowed(ctx) {
		return api.UndoResult{Reason: api.UndoDeleteOff}, nil
	}
	var ids []c.FileID
	for _, p := range paths {
		ids = append(ids, c.FileID(p.ID), keptOf(st, p))
	}
	files, err := k.Lib.Files(ctx, ids)
	if err != nil {
		return api.UndoResult{}, apierr.Store(err, apierr.FileUnknown())
	}
	rows := conv.Keyed(files, func(f c.File) c.FileID { return f.ID })
	var r api.UndoResult
	var refused error
	k.whileOpen(func(life context.Context) {
		for _, p := range paths {
			if p.ID == 0 {
				continue // a companion goes with its picture
			}
			held, why, err := k.removeAgain(ctx, life.Err() != nil, p, rows[c.FileID(p.ID)], rows[keptOf(st, p)])
			if err != nil {
				refused = err
			}
			if why != "" {
				base.Leave(&r, p.Before, why)
				continue
			}
			for _, h := range held {
				base.Leave(&r, h, api.UndoFileChanged)
			}
			r.Done++
		}
	})
	if r.Done == 0 && refused != nil {
		return r, base.TrashError(refused)
	}
	return r, nil
}

// removeAgain sends one copy to the recycle bin; why is the reason it was
// left, and err what the bin refused it with. held are the files beside it
// that stayed, changed since they were listed. closing says the app closes:
// no more copies go.
func (k *Duplicates) removeAgain(ctx context.Context, closing bool, p c.PathChange, f, kept c.File) (held []string, why string, err error) {
	switch {
	case f.ID == 0, f.Size != p.Size, !f.ModifiedAt.Equal(p.Modified):
		return nil, api.UndoFileChanged, nil
	case closing:
		return nil, api.UndoFileFailed, nil
	case kept.ID == 0, !k.stillThere(ctx, kept), !dupes.Alike(hashOf(f), hashOf(kept)):
		return nil, api.UndoKeptChanged, nil
	}
	ready := k.Unchanged(ctx, []c.File{f})
	if len(ready) == 0 {
		return nil, api.UndoFileChanged, nil
	}
	gone, err := k.RecycleAll(ctx, ready)
	if len(gone.Moved) == 0 {
		return nil, api.UndoFileFailed, err
	}
	if err != nil {
		logger.Error("a duplicate moved again", "path", ready[0].Path, "err", err)
	}
	return gone.Held, "", nil
}

// keptOf is the copy kept for one that went. The steps recorded before each
// path named it hold it in their arguments when all their copies had the
// same; those of KeepSuggestedInExact did not hold it: 0.
func keptOf(st c.Step, p c.PathChange) c.FileID {
	if p.Kept != 0 || st.Action == StepKeepSuggested {
		return p.Kept
	}
	id, err := strconv.ParseInt(st.Args[base.ArgFiles], 10, 64)
	if err != nil {
		return 0
	}
	return c.FileID(id)
}

// hashOf is what two files are compared by.
func hashOf(f c.File) c.FileHash {
	return c.FileHash{ID: f.ID, Size: f.Size, MD5: f.MD5, PHash: f.PHash}
}
