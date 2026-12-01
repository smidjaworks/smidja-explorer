package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/dupes"

	c "reflib/internal/contracts"
)

// One copy of a group at a time (board 51, ADR 0043): Keep, its answer
// taken back, and Not a duplicate. Each answers the copy's pairs in its
// group as it is found now, and only those, as one step of undo. To the
// bin on one copy is RemoveDuplicates with that copy.

// KeepCopy answers "keep all" for every pair the copy has in its group.
func (s *LibraryService) KeepCopy(id int64) error {
	return s.answerCopy(id, "duplicates.keep_copy", c.AnswerKeepAll, func(g dupes.Group, f c.FileID) []c.FileID {
		return linked(g, f, g.Open)
	})
}

// UnkeepCopy forgets the "keep all" of every pair the copy keeps in its
// group.
func (s *LibraryService) UnkeepCopy(id int64) error {
	return s.answerCopy(id, "duplicates.unkeep_copy", "", func(g dupes.Group, f c.FileID) []c.FileID {
		return linked(g, f, func(a, b c.FileID) bool { return !g.Open(a, b) })
	})
}

// NotADuplicate answers "not the same" for every pair the copy has in its
// group, so it leaves the group and a later search does not bring it
// back. Identical bytes are a duplicate by definition: refused for a group
// of the same file.
func (s *LibraryService) NotADuplicate(id int64) error {
	return s.answerCopy(id, "duplicates.not_duplicate", c.AnswerNotSame, func(g dupes.Group, f c.FileID) []c.FileID {
		return linked(g, f, g.Paired)
	})
}

// answerCopy records an answer for the pairs of a copy with the files
// pairs picks of its group, as one step named by the copy.
func (s *LibraryService) answerCopy(
	id int64, action string, answer c.DuplicateAnswer, pairs func(dupes.Group, c.FileID) []c.FileID,
) error {
	ctx := context.Background()
	f, err := s.core.onDisk(ctx, c.FileID(id))
	if err != nil {
		return err
	}
	g, err := s.core.duplicateGroupOf(ctx, f.ID)
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	switch {
	case !g.Has(f.ID):
		return errNotInGroup()
	case g.Exact && answer == c.AnswerNotSame:
		return errExactCopy()
	}
	others := pairs(g, f.ID)
	if len(others) == 0 {
		return nil
	}
	return s.core.inStep(ctx, stepOf(action, 1, "name", f.Name), func(step c.StepID) error {
		return storeError(s.core.Lib.AnswerCopy(ctx, step, f.ID, others, answer), errFileUnknown())
	})
}

// linked are the files of the group a file is linked to by a pair that
// keep says yes to.
func linked(g dupes.Group, id c.FileID, keep func(a, b c.FileID) bool) []c.FileID {
	var out []c.FileID
	for _, p := range g.Pairs {
		other := p.A
		if other == id {
			other = p.B
		} else if p.B != id {
			continue
		}
		if keep(id, other) {
			out = append(out, other)
		}
	}
	return out
}

func errNotInGroup() error {
	return fail(api.APINotFound, api.ReasonNotInGroup, "The copy is in no group of duplicates now", nil)
}

func errExactCopy() error {
	return fail(api.APIInvalid, api.ReasonExactCopy, "A copy of the same file is a duplicate", nil)
}

// turnRemoval undoes copies moved to the recycle bin, or moves them again:
// the files first, through turnDeletes, then, once one at least came back
// or went again, the rows their folds wrote. Files left are listed.
func (k *Core) turnRemoval(ctx context.Context, st c.Step, back bool) (api.UndoResult, error) {
	paths, err := k.Lib.StepPaths(ctx, st.ID)
	if err != nil {
		return api.UndoResult{}, storeError(err, errStepUnknown())
	}
	files, err := turnDeletes(k, ctx, paths, back)
	if err != nil || files.Reason != "" || files.Done == 0 {
		if err == nil && files.Reason == "" {
			files.Reason = api.UndoFilesLeft
		}
		files.Step, files.State = stepOut(st), string(st.State)
		return files, err
	}
	r, err := k.turnRows(ctx, st, back)
	r.Done, r.Left = files.Done, files.Left
	return r, err
}
