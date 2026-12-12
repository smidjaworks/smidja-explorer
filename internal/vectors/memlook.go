package vectors

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The look-alike groups' storage of Memory (ADR 0047 §7).

func (s *Memory) PutCells(_ context.Context, model string, centres [][]float32) error {
	kept := make([][]float32, len(centres))
	for i, centre := range centres {
		kept[i] = Rounded(centre)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cells[model] = kept
	return nil
}

func (s *Memory) Cells(_ context.Context, model string) ([][]float32, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([][]float32, len(s.cells[model]))
	for i, centre := range s.cells[model] {
		out[i] = slices.Clone(centre)
	}
	return out, nil
}

func (s *Memory) PutNeighbours(_ context.Context, model string, lists []c.Neighbours) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.neighbours[model] == nil {
		s.neighbours[model] = map[c.FileID]c.Neighbours{}
	}
	for _, n := range lists {
		s.neighbours[model][n.File] = RoundedNeighbours(n)
	}
	return nil
}

// EachNeighbours calls fn outside the store's lock, so fn may use the store.
func (s *Memory) EachNeighbours(_ context.Context, model string, fn func(c.Neighbours) error) error {
	s.mu.RLock()
	lists := make([]c.Neighbours, 0, len(s.neighbours[model]))
	for _, n := range s.neighbours[model] {
		lists = append(lists, RoundedNeighbours(n))
	}
	s.mu.RUnlock()
	slices.SortFunc(lists, func(a, b c.Neighbours) int { return cmp.Compare(a.File, b.File) })
	for _, n := range lists {
		if err := fn(n); err != nil {
			return err
		}
	}
	return nil
}

func (s *Memory) NeighboursOf(_ context.Context, model string, files []c.FileID) ([]c.Neighbours, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []c.Neighbours{}
	for _, f := range files {
		if n, ok := s.neighbours[model][f]; ok {
			out = append(out, RoundedNeighbours(n))
		}
	}
	slices.SortFunc(out, func(a, b c.Neighbours) int { return cmp.Compare(a.File, b.File) })
	return slices.CompactFunc(out, func(a, b c.Neighbours) bool { return a.File == b.File }), nil
}

func (s *Memory) ReplaceGroups(_ context.Context, model string, groups []c.LookalikeGroup) error {
	places := map[c.FileID]c.FileID{}
	made := map[c.FileID]c.LookalikeGroup{}
	for _, g := range groups {
		for _, f := range g.Members {
			places[f] = g.Medoid
		}
		made[g.Medoid] = c.LookalikeGroup{Medoid: g.Medoid, Alike: g.Alike, Tau: g.Tau}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.groups[model] = places
	s.made[model] = made
	return nil
}

func (s *Memory) Groups(_ context.Context, model string, offset, limit int) ([]c.LookalikeGroup, error) {
	sizes := map[c.FileID]int{}
	s.mu.RLock()
	for _, medoid := range s.groups[model] {
		sizes[medoid]++
	}
	made := s.made[model]
	s.mu.RUnlock()
	out := make([]c.LookalikeGroup, 0, len(sizes))
	for medoid, size := range sizes {
		g := made[medoid]
		g.Size = size
		out = append(out, g)
	}
	slices.SortFunc(out, func(a, b c.LookalikeGroup) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), cmp.Compare(a.Medoid, b.Medoid))
	})
	return conv.Window(out, offset, limit), nil
}

func (s *Memory) GroupFiles(_ context.Context, model string) (map[c.FileID][]c.FileID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[c.FileID][]c.FileID{}
	for f, medoid := range s.groups[model] {
		out[medoid] = append(out[medoid], f)
	}
	for _, files := range out {
		slices.Sort(files)
	}
	return out, nil
}

func (s *Memory) GroupOf(_ context.Context, model string, file c.FileID) (c.LookalikeGroup, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	medoid, ok := s.groups[model][file]
	if !ok {
		return c.LookalikeGroup{}, false, nil
	}
	g := s.made[model][medoid]
	for f, m := range s.groups[model] {
		if m == medoid {
			g.Members = append(g.Members, f)
		}
	}
	slices.Sort(g.Members)
	g.Size = len(g.Members)
	return g, true, nil
}
