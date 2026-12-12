package lookalikes

import (
	"cmp"
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// The groups as the window shows them while files marked NSFW are hidden
// (ADR 0079): made of every file, each shown without its hidden ones, and
// not at all with fewer than two left. A group whose medoid is hidden is
// named by the first of its files shown.

// shownGroups are the groups of a model with their sizes, largest first.
func (l *Lookalikes) shownGroups(ctx context.Context, model string) ([]c.LookalikeGroup, error) {
	all, err := l.base.Vectors.Groups(ctx, model, 0, -1)
	if err != nil {
		return nil, err
	}
	hidden, err := l.base.WithHidden(ctx, nil)
	if err != nil || len(hidden) == 0 {
		return all, err
	}
	members, err := l.base.Vectors.GroupFiles(ctx, model)
	if err != nil {
		return nil, err
	}
	out := make([]c.LookalikeGroup, 0, len(all))
	for _, g := range all {
		g.Members = members[g.Medoid]
		if g, ok := shownGroup(g, hidden); ok {
			g.Members = nil
			out = append(out, g)
		}
	}
	slices.SortStableFunc(out, func(a, b c.LookalikeGroup) int { return cmp.Compare(b.Size, a.Size) })
	return out, nil
}

// shownGroupOf is the group a file is in as it is shown; ok is false when
// it is in none, or is hidden.
func (l *Lookalikes) shownGroupOf(ctx context.Context, model string, file c.FileID) (c.LookalikeGroup, bool, error) {
	g, ok, err := l.base.Vectors.GroupOf(ctx, model, file)
	if err != nil || !ok {
		return g, ok, err
	}
	hidden, err := l.base.HiddenFiles(ctx, g.Members)
	if err != nil || len(hidden) == 0 {
		return g, err == nil, err
	}
	g, ok = shownGroup(g, hidden)
	return g, ok && !hidden[file], nil
}

// shownGroup is a group without its hidden files; ok is false with fewer
// than two left.
func shownGroup(g c.LookalikeGroup, hidden map[c.FileID]bool) (c.LookalikeGroup, bool) {
	g.Members = slices.DeleteFunc(slices.Clone(g.Members), func(f c.FileID) bool { return hidden[f] })
	g.Size = len(g.Members)
	if g.Size < 2 {
		return g, false
	}
	if hidden[g.Medoid] {
		g.Medoid = g.Members[0]
	}
	return g, true
}
