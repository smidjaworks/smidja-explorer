package lookalike

import (
	"cmp"
	"context"
	"slices"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// The neighbour lists (ADR 0047 §7): for each file its K nearest among the
// files of the NearCells cells nearest to it, its own first. Approximate,
// which is enough for groups; find similar stays exact.
const (
	K         = 10
	NearCells = 3
)

// Built is what a full build makes: the cells' centres, by cell number,
// and every file's neighbour list, by file ID.
type Built struct {
	Centres [][]float32
	Lists   []c.Neighbours
}

// Build makes the cells and every file's neighbours: the heavy job, run
// again when the library has grown by a fifth or the model changed.
func Build(ctx context.Context, p *Points, seed uint64) (Built, error) {
	centres, err := MakeCells(ctx, p, seed)
	if err != nil {
		return Built{}, err
	}
	near := make([][]int, p.Len())
	if err := each(ctx, p.Len(), func(k int) { near[k] = nearestCells(p.vecs[k], centres, NearCells) }); err != nil {
		return Built{}, err
	}
	members := make([][]int, len(centres))
	for k, cells := range near {
		members[cells[0]] = append(members[cells[0]], k)
	}
	lists := make([]c.Neighbours, p.Len())
	err = each(ctx, p.Len(), func(k int) {
		var cand []int
		for _, cell := range near[k] {
			cand = append(cand, members[cell]...)
		}
		lists[k] = c.Neighbours{File: p.files[k], Cell: near[k][0], List: nearest(p, k, cand)}
	})
	if err != nil {
		return Built{}, err
	}
	slices.SortFunc(lists, func(a, b c.Neighbours) int { return cmp.Compare(a.File, b.File) })
	return Built{Centres: centres, Lists: lists}, nil
}

// nearest are the K candidates most like point k, nearest first, ties by
// file ID; point k itself is passed over.
func nearest(p *Points, k int, cand []int) []c.Neighbour {
	q := p.wide(k)
	out := make([]c.Neighbour, 0, K+1)
	for _, o := range cand {
		if o == k {
			continue
		}
		out = insert(out, c.Neighbour{File: p.files[o], Similarity: vectors.Dot(p.vecs[o], q)}, K)
	}
	return out
}

// insert puts n into a list kept nearest first, ties by file ID, at most
// limit long; a file already in it is moved to its new place.
func insert(list []c.Neighbour, n c.Neighbour, limit int) []c.Neighbour {
	list = slices.DeleteFunc(list, func(x c.Neighbour) bool { return x.File == n.File })
	at, _ := slices.BinarySearchFunc(list, n, nearer)
	if at >= limit {
		return list
	}
	list = slices.Insert(list, at, n)
	return list[:min(len(list), limit)]
}

// nearer orders neighbours nearest first, then by file ID.
func nearer(a, b c.Neighbour) int {
	return cmp.Or(cmp.Compare(b.Similarity, a.Similarity), cmp.Compare(a.File, b.File))
}
