package vectors

import (
	"cmp"
	"context"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// The tags' vectors in memory (board 111), rounded to half precision as
// the SQLite store keeps them.

func (s *Memory) PutTagVectors(_ context.Context, model string, vecs []c.TagVector) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tags[model] == nil {
		s.tags[model] = map[c.TagID]c.TagVector{}
	}
	for _, v := range vecs {
		s.tags[model][v.Tag] = c.TagVector{Tag: v.Tag, Hash: v.Hash, Vec: Rounded(v.Vec)}
	}
	return nil
}

func (s *Memory) TagVectors(_ context.Context, model string) ([]c.TagVector, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := slices.Collect(maps.Values(s.tags[model]))
	for i, v := range out {
		out[i].Vec = slices.Clone(v.Vec)
	}
	slices.SortFunc(out, func(a, b c.TagVector) int { return cmp.Compare(a.Tag, b.Tag) })
	return out, nil
}

func (s *Memory) DeleteTagVectors(_ context.Context, model string, tags []c.TagID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range tags {
		delete(s.tags[model], t)
	}
	return nil
}
