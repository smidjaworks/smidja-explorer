package classify

import (
	"cmp"
	"math/rand/v2"
	"slices"

	c "reflib/internal/contracts"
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
// ("Find images for this tag", ADR 0036, 0047 §8): it writes nothing.
func Rank(views Views, query []float32, n int) []Match {
	if n <= 0 {
		return nil
	}
	var all []Match
	for file, vecs := range views {
		m := Match{File: file, Cosine: -2}
		for _, v := range vecs {
			m.Cosine = max(m.Cosine, dot(query, v))
		}
		all = append(all, m)
	}
	slices.SortFunc(all, func(a, b Match) int {
		return cmp.Or(cmp.Compare(b.Cosine, a.Cosine), cmp.Compare(a.File, b.File))
	})
	return all[:min(n, len(all))]
}

// RankRule is the n files whose views score highest under a tag's rule,
// best first, each with its probability in Cosine's place ("Find images
// for this tag" from the owner's examples). It writes nothing.
func RankRule(views Views, r c.ClassifierRule, n int) []Match {
	if n <= 0 {
		return nil
	}
	var all []Match
	for file, vecs := range views {
		m := Match{File: file}
		for _, v := range vecs {
			m.Cosine = max(m.Cosine, Score(r, v))
		}
		all = append(all, m)
	}
	slices.SortFunc(all, func(a, b Match) int {
		return cmp.Or(cmp.Compare(b.Cosine, a.Cosine), cmp.Compare(a.File, b.File))
	})
	return all[:min(n, len(all))]
}
