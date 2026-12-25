package duplicates

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/dupes"

	c "reflib/internal/contracts"
)

// One copy of a group at a time (board 51, ADR 0043): Keep, its answer
// taken back, and Not a duplicate. Each answers the copy's pairs in its
// group as it is found now, and only those, as one step of undo. To the
// bin on one copy is RemoveDuplicates with that copy.

// KeepCopy answers "keep all" for every pair the copy has in its group.
func (k *Duplicates) KeepCopy(id int64) error {
	return k.answerCopy(id, "duplicates.keep_copy", c.AnswerKeepAll, func(g dupes.Group, f c.FileID) []c.FileID {
		return linked(g, f, g.Open)
	})
}

// UnkeepCopy forgets the "keep all" of every pair the copy keeps in its
// group.
func (k *Duplicates) UnkeepCopy(id int64) error {
	return k.answerCopy(id, "duplicates.unkeep_copy", "", func(g dupes.Group, f c.FileID) []c.FileID {
		return linked(g, f, func(a, b c.FileID) bool { return g.Paired(a, b) && !g.Open(a, b) })
	})
}

// NotADuplicate answers "not the same" for every pair the copy has in its
// group, so it leaves the group and a later search does not bring it
// back. Identical bytes are a duplicate by definition: refused for a group
// of the same file and for a copy with no other pair, and a copy with both
// stays with the ones it is the same as.
func (k *Duplicates) NotADuplicate(id int64) error {
	return k.answerCopy(id, "duplicates.not_duplicate", c.AnswerNotSame, notSame)
}

// KeepCopies is KeepCopy on several copies of one group (board 107): one
// step of undo for them all.
func (k *Duplicates) KeepCopies(ids []int64) error {
	return k.answerCopies(ids, stepKeepCopies, c.AnswerKeepAll, func(g dupes.Group, f c.FileID) []c.FileID {
		return linked(g, f, g.Open)
	})
}

// NotDuplicates is NotADuplicate on several copies of one group (board
// 107): one step of undo for them all. Refused for a group of the same
// file, and for every copy of a group: one stays with the tags.
func (k *Duplicates) NotDuplicates(ids []int64) error {
	return k.answerCopies(ids, stepNotDuplicates, c.AnswerNotSame, notSame)
}

// The actions of the steps of the answers on several copies.
const (
	stepKeepCopies    = "duplicates.keep_copies"
	stepNotDuplicates = "duplicates.not_duplicates"
)

// answerCopies records an answer for the pairs of each copy with the
// files pairs picks of their group, all in one step. Every copy must be
// in the group of the first, as it is found now.
func (k *Duplicates) answerCopies(
	ids []int64, action string, answer c.DuplicateAnswer, pairs func(dupes.Group, c.FileID) []c.FileID,
) error {
	ctx := context.Background()
	g, files, err := k.copiesOfOneGroup(ctx, ids)
	if err != nil {
		return err
	}
	switch {
	case answer == c.AnswerNotSame && g.Exact:
		return errExactCopy()
	case answer == c.AnswerNotSame && len(files) >= len(g.Files):
		return errEveryCopy()
	}
	return k.InStep(ctx, base.StepOf(action, len(files)), func(step c.StepID) error {
		for _, f := range files {
			if others := pairs(g, f); len(others) > 0 {
				if err := k.Lib.AnswerCopy(ctx, step, f, others, answer); err != nil {
					return apierr.Store(err, apierr.FileUnknown())
				}
			}
		}
		return nil
	})
}

// copiesOfOneGroup is the group of the first of the files, as it is found
// now, and the files once each; refused when one is not on disk or not in
// that group, or when there is none.
func (k *Duplicates) copiesOfOneGroup(ctx context.Context, ids []int64) (dupes.Group, []c.FileID, error) {
	files := conv.Typed[c.FileID](slices.Compact(slices.Sorted(slices.Values(ids))))
	if len(files) == 0 {
		return dupes.Group{}, nil, errTooFewFiles()
	}
	first, err := k.onDisk(ctx, files[0])
	if err != nil {
		return dupes.Group{}, nil, err
	}
	g, err := k.duplicateGroupOf(ctx, first.ID)
	if err != nil {
		return dupes.Group{}, nil, apierr.Store(err, apierr.FileUnknown())
	}
	for _, f := range files {
		if !g.Has(f) {
			return dupes.Group{}, nil, errNotInGroup()
		}
	}
	return g, files, nil
}

// answerCopy records an answer for the pairs of a copy with the files
// pairs picks of its group, as one step named by the copy.
func (k *Duplicates) answerCopy(
	id int64, action string, answer c.DuplicateAnswer, pairs func(dupes.Group, c.FileID) []c.FileID,
) error {
	ctx := context.Background()
	f, err := k.onDisk(ctx, c.FileID(id))
	if err != nil {
		return err
	}
	g, err := k.duplicateGroupOf(ctx, f.ID)
	if err != nil {
		return apierr.Store(err, apierr.FileUnknown())
	}
	switch {
	case !g.Has(f.ID):
		return errNotInGroup()
	case g.Exact && answer == c.AnswerNotSame:
		return errExactCopy()
	}
	others := pairs(g, f.ID)
	switch {
	case len(others) == 0 && answer == c.AnswerNotSame:
		return errExactCopy() // its only pairs are the same file
	case len(others) == 0:
		return nil
	}
	return k.InStep(ctx, base.StepOf(action, 1, append(base.FilesArg(f.ID), "name", f.Name)...), func(step c.StepID) error {
		return apierr.Store(k.Lib.AnswerCopy(ctx, step, f.ID, others, answer), apierr.FileUnknown())
	})
}

// notSame are the files a copy can be answered "not the same" with: its
// pairs in the group but those of the same bytes.
func notSame(g dupes.Group, id c.FileID) []c.FileID {
	return linked(g, id, func(a, b c.FileID) bool { return g.Paired(a, b) && !g.Same(a, b) })
}

// linked are the files of the group whose pair with a file keep says yes
// to: Group.Paired, or a part of it.
func linked(g dupes.Group, id c.FileID, keep func(a, b c.FileID) bool) []c.FileID {
	var out []c.FileID
	for _, other := range g.Files {
		if other != id && keep(id, other) {
			out = append(out, other)
		}
	}
	return out
}

func errNotInGroup() error {
	return apierr.New(api.APINotFound, api.ReasonNotInGroup, "The copy is in no group of duplicates now", nil)
}

func errEveryCopy() error {
	return apierr.New(api.APIInvalid, api.ReasonEveryCopy, "One copy of the group stays with the tags", nil)
}

func errExactCopy() error {
	return apierr.New(api.APIInvalid, api.ReasonExactCopy, "A copy of the same file is a duplicate", nil)
}
