package lookalikes

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/dupes"

	c "reflib/internal/contracts"
)

// Copies of one picture in a look-alike group (board 64, round C): the
// groups are made of one file per duplicates group (duplicateCopies), and
// the other copies are stored beside it, so a group's size counts files and
// Tag all reaches every copy. When a group is opened, each duplicates group
// among its files is shown as one tile: the copy Duplicates suggests
// keeping, with the others under it.

// withCopies gives each group the other copies of its files' duplicates
// groups, each copy in one group only: a copy that is a member of a group
// already stays where it is.
func (l *Lookalikes) withCopies(ctx context.Context, groups []c.LookalikeGroup) ([]c.LookalikeGroup, error) {
	dup, err := l.duplicateGroups(ctx)
	if err != nil || len(dup) == 0 {
		return groups, err
	}
	of := map[c.FileID]int{} // a file of a duplicates group -> its group's place in dup
	for i, g := range dup {
		for _, f := range g.Files {
			of[f] = i
		}
	}
	placed := map[c.FileID]bool{}
	for _, g := range groups {
		for _, f := range g.Members {
			placed[f] = true
		}
	}
	out := make([]c.LookalikeGroup, len(groups))
	for i, g := range groups {
		out[i] = withCopiesOf(g, dup, of, placed)
	}
	return out, nil
}

// withCopiesOf is a group with the copies of its members not placed in a
// group yet added after them; those it adds are placed.
func withCopiesOf(g c.LookalikeGroup, dup []dupes.Group, of map[c.FileID]int, placed map[c.FileID]bool) c.LookalikeGroup {
	members := g.Members
	g.Members = slices.Clone(members)
	for _, f := range members {
		at, ok := of[f]
		if !ok {
			continue
		}
		for _, other := range dup[at].Files {
			if !placed[other] {
				placed[other] = true
				g.Members = append(g.Members, other)
			}
		}
	}
	g.Size = len(g.Members)
	return g
}

// copyMark is what a member of a look-alike group is among the copies of
// one picture: the copy shown, with the others under it, or one of them.
type copyMark struct {
	others []int64  // on the copy shown: the other copies in the group
	shown  c.FileID // on a copy under it: the copy shown
}

// copiesAmong marks the members of a group that are copies of one picture
// (one duplicates group, exact or near): the copy Duplicates suggests
// keeping among them, by size, tags or note and age, is shown for the
// others. rows are the members' rows, for their tags.
func (l *Lookalikes) copiesAmong(ctx context.Context, members []c.FileID, rows []api.FileRow) (map[c.FileID]copyMark, error) {
	dup, err := l.duplicateGroups(ctx)
	if err != nil {
		return nil, err
	}
	in := make(map[c.FileID]bool, len(members))
	for _, f := range members {
		in[f] = true
	}
	var sets [][]c.FileID
	var all []c.FileID
	for _, g := range dup {
		inside := slices.DeleteFunc(slices.Clone(g.Files), func(f c.FileID) bool { return !in[f] })
		if len(inside) > 1 {
			sets = append(sets, inside)
			all = append(all, inside...)
		}
	}
	if len(sets) == 0 {
		return map[c.FileID]copyMark{}, nil
	}
	files, err := l.base.Lib.Files(ctx, all)
	if err != nil {
		return nil, err
	}
	return markCopies(sets, conv.Keyed(files, func(f c.File) c.FileID { return f.ID }), conv.Keyed(rows, func(r api.FileRow) c.FileID { return c.FileID(r.ID) })), nil
}

// markCopies marks each set: its copy to keep shown, the others under it.
func markCopies(sets [][]c.FileID, files map[c.FileID]c.File, rows map[c.FileID]api.FileRow) map[c.FileID]copyMark {
	out := map[c.FileID]copyMark{}
	for _, set := range sets {
		choices := conv.Map(set, func(id c.FileID) dupes.Choice {
			f := files[id]
			return dupes.Choice{ID: id, Size: f.Size, Created: f.CreatedAt, Owned: len(rows[id].Tags) > 0 || f.Note != ""}
		})

		keep, _ := dupes.SuggestKeep(choices)
		var others []int64
		for _, f := range set {
			if f != keep {
				others = append(others, int64(f))
				out[f] = copyMark{shown: keep}
			}
		}
		out[keep] = copyMark{others: others}
	}
	return out
}
