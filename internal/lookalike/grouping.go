package lookalike

import (
	"cmp"
	"slices"

	c "reflib/internal/contracts"
)

// Grouping is the groups of the neighbour lists under one set of Options,
// kept with what lets a change redo only its part (ADR 0047 §7): the
// connected sets at τ of MinSize files or more, each with the groups
// settled from it. A smaller set never makes a group, at τ or above.
//
// A Grouping is never changed once made: With makes a new one, sharing
// the lists, so the old one stays whole while the new one is made. It
// keeps no Similarity, so it does not hold the vectors in memory.
type Grouping struct {
	lists  map[c.FileID]c.Neighbours
	o      Options // without Similarity
	sets   [][]c.FileID
	groups [][]c.LookalikeGroup // by set
}

// NewGrouping groups the lists from nothing.
func NewGrouping(lists []c.Neighbours, o Options) *Grouping {
	if o.Tau == 0 {
		o.Tau = DefaultTau
	}
	gr := &Grouping{lists: make(map[c.FileID]c.Neighbours, len(lists)), o: withoutSimilarity(o)}
	for _, n := range lists {
		gr.lists[n.File] = n
	}
	g := newGraph(lists, o)
	for _, set := range g.components(g.files, o.Tau) {
		gr.keep(g, set)
	}
	return gr
}

// keep settles a set into the grouping, when it is large enough to make
// a group.
func (gr *Grouping) keep(g *graph, set []c.FileID) {
	if len(set) < MinSize {
		return
	}
	gr.sets = append(gr.sets, set)
	gr.groups = append(gr.groups, g.settle(set, gr.o.Tau))
}

// withoutSimilarity are the options as a Grouping keeps them.
func withoutSimilarity(o Options) Options {
	o.Similarity = nil
	return o
}

// Tau is the τ the groups were made at.
func (gr *Grouping) Tau() float32 { return gr.o.Tau }

// Groups are the groups, largest first, then by medoid; each group's
// members by ID. The same as Groups of the lists and the options.
func (gr *Grouping) Groups() []c.LookalikeGroup {
	out := []c.LookalikeGroup{}
	for _, groups := range gr.groups {
		out = append(out, groups...)
	}
	slices.SortFunc(out, func(a, b c.LookalikeGroup) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), cmp.Compare(a.Medoid, b.Medoid))
	})
	return out
}

// With is the grouping under other options, the same as NewGrouping of
// the same lists with them, as long as Similarity gives what it gave:
//   - a higher τ only splits: the connected sets at it lie inside those at
//     the old τ, so only the sets kept are split, from their own lists;
//   - the same τ with other answers settles again only the sets holding a
//     file whose answers changed, since a set's groups heed only the
//     answers of its own files;
//   - a lower τ joins sets, so the lists are grouped again from nothing.
func (gr *Grouping) With(o Options) *Grouping {
	if o.Tau == 0 {
		o.Tau = DefaultTau
	}
	switch {
	case o.Tau < gr.o.Tau:
		return NewGrouping(sortedLists(gr.lists), o)
	case o.Tau > gr.o.Tau:
		return gr.split(o)
	default:
		return gr.answered(o)
	}
}

// sortedLists are the lists by file ID.
func sortedLists(lists map[c.FileID]c.Neighbours) []c.Neighbours {
	out := make([]c.Neighbours, 0, len(lists))
	for _, n := range lists {
		out = append(out, n)
	}
	slices.SortFunc(out, func(a, b c.Neighbours) int { return cmp.Compare(a.File, b.File) })
	return out
}

// graphOf is the graph of the lists of the sets' files alone: every pair
// inside a connected set is named by the lists of its own files, so
// within the sets it is the graph of all the lists.
func (gr *Grouping) graphOf(sets [][]c.FileID, o Options) *graph {
	var lists []c.Neighbours
	for _, set := range sets {
		for _, f := range set {
			if n, ok := gr.lists[f]; ok {
				lists = append(lists, n)
			}
		}
	}
	return newGraph(lists, o)
}

// split is the grouping at a higher τ: each set kept, parted at it.
func (gr *Grouping) split(o Options) *Grouping {
	out := &Grouping{lists: gr.lists, o: withoutSimilarity(o)}
	g := gr.graphOf(gr.sets, o)
	for _, set := range gr.sets {
		for _, sub := range g.components(set, o.Tau) {
			out.keep(g, sub)
		}
	}
	return out
}

// answered is the grouping at the same τ with other answers: the sets
// holding a file whose answers changed are settled again, the others kept.
func (gr *Grouping) answered(o Options) *Grouping {
	touched := answersChanged(gr.o.Dismissed, o.Dismissed)
	out := &Grouping{lists: gr.lists, o: withoutSimilarity(o), sets: gr.sets, groups: slices.Clone(gr.groups)}
	var redo []int
	for i, set := range gr.sets {
		if slices.ContainsFunc(set, func(f c.FileID) bool { return touched[f] }) {
			redo = append(redo, i)
		}
	}
	if len(redo) == 0 {
		return out
	}
	sets := make([][]c.FileID, len(redo))
	for j, i := range redo {
		sets[j] = gr.sets[i]
	}
	g := gr.graphOf(sets, o)
	for _, i := range redo {
		out.groups[i] = g.settle(gr.sets[i], o.Tau)
	}
	return out
}

// answersChanged are the files of the answers in one list and not the
// other.
func answersChanged(before, after []c.LookalikePair) map[c.FileID]bool {
	count := map[c.LookalikePair]int{}
	for _, p := range before {
		count[p] = 1
	}
	for _, p := range after {
		count[p] |= 2
	}
	out := map[c.FileID]bool{}
	for p, n := range count {
		if n != 3 {
			out[p.File] = true
		}
	}
	return out
}
