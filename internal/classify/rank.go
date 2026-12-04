package classify

import (
	"cmp"
	"context"
	"math/rand/v2"
	"slices"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// Background picks up to n of total library vectors as a tag's weak
// negatives, leaving out those skip names (the tag's confirmed images).
// The same seed picks the same ones, so a refit on the same library gives
// the same rule.
func Background(total, n int, skip func(i int) bool, seed uint64) []int {
	rng := rand.New(rand.NewPCG(seed, 0x636c617373696679))
	perm := rng.Perm(total)
	out := make([]int, 0, min(n, total))
	for _, i := range perm {
		if len(out) == n {
			break
		}
		if skip == nil || !skip(i) {
			out = append(out, i)
		}
	}
	slices.Sort(out)
	return out
}

// Match is a file ranked by its best view's cosine to a vector.
type Match struct {
	File   c.FileID
	Cosine float64
}

// Rank is the n files whose views are nearest a unit vector, nearest first
// ("Find images for this tag", ADR 0036, 0047 §8): it writes nothing. It
// stops with ctx's error when ctx ends, as the other rankings do.
func Rank(ctx context.Context, views Views, query []float32, n int) ([]Match, error) {
	return rankBy(ctx, views, n, -2, func(v []float32) float64 { return dot(query, v) })
}

// RankRule is the n files whose views score highest under a tag's rule,
// best first, each with its probability in Cosine's place ("Find images
// for this tag" from the owner's examples). It writes nothing.
func RankRule(ctx context.Context, views Views, r c.ClassifierRule, n int) ([]Match, error) {
	return rankBy(ctx, views, n, 0, func(v []float32) float64 { return Score(r, v) })
}

// RankShare is RankRule for a tag among the rules scored with it: a
// medium by its share of the media's softmax, the probability its evidence
// is written at, not its rule's probability alone (ADR 0047 §8). The set
// holds the tag's rule; for a medium, the media's rules alone keep it
// cheap. It writes nothing.
func RankShare(ctx context.Context, views Views, s Set, tag c.TagID, n int) ([]Match, error) {
	i := s.Index(tag)
	if i < 0 {
		return nil, nil
	}
	p := make([]float64, len(s.Rules))
	return rankBy(ctx, views, n, 0, func(v []float32) float64 {
		s.Probabilities(v, p)
		return p[i]
	})
}

// rankBy is the n files whose best view scores highest, best first, ties
// by file; a file starts from least.
func rankBy(ctx context.Context, views Views, n int, least float64, score func(v []float32) float64) ([]Match, error) {
	if n <= 0 {
		return nil, nil
	}
	top := vectors.NewTopN(n, func(a, b Match) int {
		return cmp.Or(cmp.Compare(b.Cosine, a.Cosine), cmp.Compare(a.File, b.File))
	})
	seen := 0
	for file, vecs := range views {
		if err := looked(ctx, &seen); err != nil {
			return nil, err
		}
		m := Match{File: file, Cosine: least}
		for _, v := range vecs {
			m.Cosine = max(m.Cosine, score(v))
		}
		top.Push(m)
	}
	return top.Sorted(), nil
}
