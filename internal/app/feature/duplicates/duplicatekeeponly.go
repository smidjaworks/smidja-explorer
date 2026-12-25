package duplicates

import (
	"context"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/dupes"

	c "reflib/internal/contracts"
)

// StepKeepOnly is the action of a step of "Keep only these" (board 107):
// the copies picked kept beside each other, and the copies of the one
// marked to keep that were not picked nor answered moved to the recycle
// bin, with their folds. It turns as a removal.
const StepKeepOnly = "duplicates.keep_only"

// KeepOnlyCopies keeps the copies picked of one group and sends every
// other copy that is a pair of mark and not answered to the recycle bin,
// one at a time, folding what each had into mark (board 107, D5). mark is
// one of keep: the copy marked to keep, or the first picked when that one
// was not. Copies kept before stay. The answers, the moves and the folds
// are one step of undo. Refused while deleting is off.
func (k *Duplicates) KeepOnlyCopies(mark int64, keep []int64) (api.RemoveDuplicatesResult, error) {
	ctx := k.Owner(c.ByDelete)
	if !k.DeleteAllowed(ctx) {
		return api.RemoveDuplicatesResult{}, base.ErrDeleteOff()
	}
	if !slices.Contains(keep, mark) {
		return api.RemoveDuplicatesResult{}, errNotInGroup()
	}
	g, picked, err := k.copiesOfOneGroup(ctx, keep)
	if err != nil {
		return api.RemoveDuplicatesResult{}, err
	}
	kept, err := k.keepable(ctx, c.FileID(mark))
	if err != nil {
		return api.RemoveDuplicatesResult{}, err
	}
	going := othersOfMark(g, kept.ID, picked)
	step, err := k.Lib.NewStep(ctx, base.StepOf(StepKeepOnly, len(going), append(base.FilesArg(kept.ID), "name", kept.Name)...))
	if err != nil {
		return api.RemoveDuplicatesResult{}, apierr.Store(err, apierr.NotBuilt())
	}
	if err := k.keepAmong(ctx, step, g, picked); err != nil {
		return api.RemoveDuplicatesResult{}, err
	}
	return k.removeAll(ctx, &removal{kept: kept, group: g, step: step, at: time.Now()}, going)
}

// othersOfMark are the copies of the group that go with "Keep only
// these": not picked, and a pair of the mark not answered, so a copy kept
// before stays, as does one that is no pair of the mark.
func othersOfMark(g dupes.Group, mark c.FileID, picked []c.FileID) []int64 {
	var out []int64
	for _, f := range g.Files {
		if !slices.Contains(picked, f) && g.Open(mark, f) {
			out = append(out, int64(f))
		}
	}
	return out
}

// keepAmong keeps each copy picked beside the other copies picked, in the
// step: only their pairs with each other, so a copy that goes and is not
// moved stays open against them.
func (k *Duplicates) keepAmong(ctx context.Context, step c.StepID, g dupes.Group, picked []c.FileID) error {
	for _, f := range picked {
		others := linked(g, f, func(a, b c.FileID) bool { return g.Open(a, b) && slices.Contains(picked, b) })
		if len(others) == 0 {
			continue
		}
		if err := k.Lib.AnswerCopy(ctx, step, f, others, c.AnswerKeepAll); err != nil {
			return apierr.Store(err, apierr.FileUnknown())
		}
	}
	return nil
}

// removeAll sends the copies to the recycle bin one at a time in the
// removal's step, as RemoveDuplicates does, and says what became of each.
func (k *Duplicates) removeAll(ctx context.Context, rm *removal, remove []int64) (api.RemoveDuplicatesResult, error) {
	files, err := k.Lib.Files(ctx, conv.Typed[c.FileID](remove))
	if err != nil {
		k.removed(ctx, rm)
		return api.RemoveDuplicatesResult{}, apierr.Store(err, apierr.FileUnknown())
	}
	byID := conv.Keyed(files, func(f c.File) c.FileID { return f.ID })
	out := api.RemoveDuplicatesResult{Files: make([]api.DuplicateRemoval, 0, len(remove))}
	k.whileOpen(func(life context.Context) {
		rm.life = life
		for _, id := range remove {
			out.Files = append(out.Files, k.removeCopy(ctx, rm, byID[c.FileID(id)], id))
		}
		k.keepPaths(ctx, rm)
	})
	k.removed(ctx, rm)
	return out, nil
}
