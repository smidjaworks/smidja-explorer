package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/feature/duplicates"

	c "reflib/internal/contracts"
)

// The duplicates as the assembly puts them together (ADR 0069 step 19):
// what the feature is handed of the origins, how undo turns its removals,
// and LibraryService's calls of it.

var _ api.DuplicatesAPI = (*LibraryService)(nil)

// useDuplicates makes the duplicates over the base, handing them the
// origins' reading again of a file's sources, read at each call: the
// sources job is set later (UseSources).
func (k *Core) useDuplicates() {
	k.Duplicates = duplicates.NewDuplicates(k.Base)
	k.Duplicates.Reread = func(ctx context.Context, files []c.FileID) {
		if k.Origins.Sources != nil {
			k.Origins.Sources.Reread(ctx, files)
		}
	}
}

// turnRemoval undoes copies moved to the recycle bin, or moves them again:
// the files first, back through TurnDeletes, again through RemoveAgain,
// which looks at the copy kept; then, once one at least came back or went
// again, the rows their folds wrote. Files left are listed.
func (k *Core) turnRemoval(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	paths, err := k.Lib.StepPaths(ctx, st.ID)
	if err != nil {
		return api.UndoResult{}, storeError(err, errStepUnknown())
	}
	var files api.UndoResult
	if back {
		files, err = k.TurnDeletes(ctx, paths, true)
	} else {
		files, err = k.Duplicates.RemoveAgain(ctx, st, paths)
	}
	if err != nil || files.Reason != "" || files.Done == 0 {
		if err == nil && files.Reason == "" {
			files.Reason = api.UndoFilesLeft
		}
		files.Step, files.State = k.StepOut(ctx, st), string(st.State)
		return files, err
	}
	r, err := k.TurnRows(ctx, st, back)
	r.Done, r.Left = files.Done, files.Left
	return r, err
}

// DuplicateGroups lists a page of the groups not answered yet that the
// query keeps, in its order.
func (s *LibraryService) DuplicateGroups(ctx context.Context, q api.DuplicateQuery, offset, limit int) (api.DuplicatePage, error) {
	return s.core.Duplicates.DuplicateGroups(ctx, q, offset, limit)
}

// DuplicateCount is how many groups there are.
func (s *LibraryService) DuplicateCount() (int, error) { return s.core.Duplicates.DuplicateCount() }

// KeepAllDuplicates remembers that the owner keeps every one of the files.
func (s *LibraryService) KeepAllDuplicates(fileIDs []int64) error {
	return s.core.Duplicates.KeepAllDuplicates(fileIDs)
}

// RemoveDuplicates keeps one file and sends each of the others to the
// recycle bin, one at a time, folding what was stored for each one that
// went into the file kept. Only a pair of the kept file in its group, as
// the group is found now, may go: the answers and the library folders are
// heeded as the list heeds them. The copies that went and their folds are
// one step of undo.
func (s *LibraryService) RemoveDuplicates(keep int64, remove []int64) (api.RemoveDuplicatesResult, error) {
	return s.core.Duplicates.RemoveDuplicates(keep, remove)
}

// ExactBulk is what KeepSuggestedInExact would do for the query.
func (s *LibraryService) ExactBulk(ctx context.Context, q api.DuplicateQuery) (api.DuplicateBulk, error) {
	return s.core.Duplicates.ExactBulk(ctx, q)
}

// KeepSuggestedInExact keeps the suggested copy in every exact group the
// query shows and moves the others to the recycle bin, in one step of undo.
func (s *LibraryService) KeepSuggestedInExact(q api.DuplicateQuery) (api.DuplicateBulkResult, error) {
	return s.core.Duplicates.KeepSuggestedInExact(q)
}

// KeepCopy answers "keep all" for every pair the copy has in its group.
func (s *LibraryService) KeepCopy(id int64) error { return s.core.Duplicates.KeepCopy(id) }

// UnkeepCopy forgets the "keep all" of every pair the copy keeps in its
// group.
func (s *LibraryService) UnkeepCopy(id int64) error { return s.core.Duplicates.UnkeepCopy(id) }

// NotADuplicate answers "not the same" for every pair the copy has in its
// group, so it leaves the group and a later search does not bring it
// back. Identical bytes are a duplicate by definition: refused for a group
// of the same file.
func (s *LibraryService) NotADuplicate(id int64) error { return s.core.Duplicates.NotADuplicate(id) }

// KeepCopies is KeepCopy on several copies of one group (board 107): one
// step of undo for them all.
func (s *LibraryService) KeepCopies(ids []int64) error { return s.core.Duplicates.KeepCopies(ids) }

// NotDuplicates is NotADuplicate on several copies of one group (board
// 107): one step of undo for them all. Refused for a group of the same
// file, and for every copy of a group: one stays with the tags.
func (s *LibraryService) NotDuplicates(ids []int64) error {
	return s.core.Duplicates.NotDuplicates(ids)
}

// KeepOnlyCopies keeps the copies picked of one group and sends every
// other copy that is a pair of mark and not answered to the recycle bin,
// one at a time, folding what each had into mark (board 107, D5). mark is
// one of keep: the copy marked to keep, or the first picked when that one
// was not. Copies kept before stay. The answers, the moves and the folds
// are one step of undo. Refused while deleting is off.
func (s *LibraryService) KeepOnlyCopies(mark int64, keep []int64) (api.RemoveDuplicatesResult, error) {
	return s.core.Duplicates.KeepOnlyCopies(mark, keep)
}
