package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Why a file is in a look-alike group (ADR 0047 §7): worked out when the
// group is opened, from the vectors and the neighbour lists of its files
// alone, so it is exact and needs nothing stored beyond the group's τ.

// splitAbove is how far above the owner's τ a group's τ must be to have
// been split: the steps are hundredths, the stored τ a float.
const splitAbove = 0.005

// madeWith is what the groups of a page were made with: the model and τ.
type madeWith struct {
	model, name string
	tau         float32
}

// mark puts the model and the group's τ on a group as the list shows it;
// a group stored before its τ was kept takes the owner's.
func (m madeWith) mark(g *api.LookalikeGroup) {
	g.Model, g.ModelName = m.model, m.name
	if g.Tau == 0 {
		g.Tau = float64(m.tau)
	}
}

// modelName is a model's name in the catalogue, else its ID.
func (k *Core) modelName(model string) string {
	if k.Models == nil {
		return model
	}
	if info, ok := k.Models.Registry().Info(model); ok && info.Name != "" {
		return info.Name
	}
	return model
}

// LookalikeGroupFiles lists the files of the group named by its medoid,
// each with its likeness to the medoid, why it is in the group, and the
// copies of one picture among them.
func (s *LookalikeService) LookalikeGroupFiles(id int64) ([]api.LookalikeMember, error) {
	ctx := context.Background()
	model, g, err := s.groupOf(ctx, id)
	if err != nil {
		return nil, err
	}
	owner, err := s.tau(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := NewLibraryService(s.core).Rows(plain(g.Members))
	if err != nil {
		return nil, err
	}
	why, err := s.core.whyInGroup(ctx, model, g, owner)
	if err != nil {
		return nil, err
	}
	copies, err := s.core.copiesAmong(ctx, g.Members, rows)
	if err != nil {
		return nil, err
	}
	return mapSlice(rows, func(r api.FileRow) api.LookalikeMember {
		m := why[c.FileID(r.ID)]
		mark := copies[c.FileID(r.ID)]
		m.File, m.Copies, m.CopyOf = r, mark.others, int64(mark.shown)
		if m.Copies == nil {
			m.Copies = []int64{}
		}
		return m
	}), nil
}

// whyInGroup is each member's likeness to the medoid, whether the pair is
// mutual, and its reason, by file.
func (k *Core) whyInGroup(ctx context.Context, model string, g c.LookalikeGroup, owner float32) (map[c.FileID]api.LookalikeMember, error) {
	tau := g.Tau
	if tau == 0 {
		tau = owner
	}
	sims, err := k.medoidCosines(ctx, model, g)
	if err != nil {
		return nil, storeError(err, errLookalikeGroup())
	}
	mutual, err := k.mutualWithMedoid(ctx, model, g, tau)
	if err != nil {
		return nil, storeError(err, errLookalikeGroup())
	}
	reason := api.LookalikeMutual
	if tau > owner+splitAbove {
		reason = api.LookalikeSplit
	}
	out := make(map[c.FileID]api.LookalikeMember, len(g.Members))
	for _, f := range g.Members {
		m := api.LookalikeMember{Similarity: float64(sims[f]), Mutual: mutual[f], Reason: reason}
		if f == g.Medoid {
			m.Similarity, m.Mutual, m.Reason = 1, false, api.LookalikeNamed
		}
		out[f] = m
	}
	return out, nil
}

// medoidCosines is each member's cosine similarity to the medoid, by the
// stored vectors' whole-file views; a file without a vector is left out.
func (k *Core) medoidCosines(ctx context.Context, model string, g c.LookalikeGroup) (map[c.FileID]float32, error) {
	got, err := k.Vectors.GetVectors(ctx, model, g.Members)
	if err != nil {
		return nil, err
	}
	medoid, ok := normalisedView(got[g.Medoid])
	out := map[c.FileID]float32{}
	if !ok {
		return out, nil
	}
	for f, views := range got {
		if v, ok := normalisedView(views); ok {
			out[f] = dot(v, medoid)
		}
	}
	return out, nil
}

// normalisedView is a file's whole-file view made of length one.
func normalisedView(views []c.ViewVector) ([]float32, bool) {
	if len(views) == 0 {
		return nil, false
	}
	return vectors.Normalised(wholeView(views).Vec)
}

// wholeView is a file's whole-file view, else its first.
func wholeView(views []c.ViewVector) c.ViewVector {
	for _, v := range views {
		if v.View.Index == 0 {
			return v
		}
	}
	return views[0]
}

func dot(a, b []float32) float32 {
	var sum float32
	for i := range min(len(a), len(b)) {
		sum += a[i] * b[i]
	}
	return sum
}

// mutualWithMedoid says, by member, whether it and the medoid name each
// other in their lists at tau or more, as the groups join them.
func (k *Core) mutualWithMedoid(ctx context.Context, model string, g c.LookalikeGroup, tau float32) (map[c.FileID]bool, error) {
	lists, err := k.Vectors.NeighboursOf(ctx, model, g.Members)
	if err != nil {
		return nil, err
	}
	toMedoid := map[c.FileID]float32{}
	fromMedoid := map[c.FileID]float32{}
	for _, n := range lists {
		for _, x := range n.List {
			switch {
			case n.File == g.Medoid:
				fromMedoid[x.File] = x.Similarity
			case x.File == g.Medoid:
				toMedoid[n.File] = x.Similarity
			}
		}
	}
	out := map[c.FileID]bool{}
	for f, there := range toMedoid {
		back, ok := fromMedoid[f]
		out[f] = ok && min(there, back) >= tau
	}
	return out, nil
}
