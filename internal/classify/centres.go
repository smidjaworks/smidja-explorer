package classify

import (
	"cmp"
	"slices"

	"reflib/internal/vectors"
)

// Several centres for a person's faces (ADR 0074 §2): a person seen in
// different looks (costumes, make-up, years apart) has example faces in
// several clumps, and their one mean lies between them, near none. Split
// into the clumps, each with its own centre, a face is scored by the
// centre it is nearest.

// Centres says when a rule on faces has several centres: from From
// examples, at most Most, each made of at least Least faces, and only
// where the faces of two clumps are on average less alike than Apart. The
// zero value is one centre.
type Centres struct {
	From  int
	Most  int
	Least int
	Apart float64
}

// on says whether the examples are split at all.
func (s Centres) on(n int) bool { return s.Most >= 2 && s.Least >= 1 && n >= max(s.From, 2*s.Least) }

// clusterAtMost bounds the faces the clumps are found among; the others
// join the clump whose centre is nearest.
const clusterAtMost = 200

// centresOf are the examples' centres, each the centre of its clump
// (centreOf, on the scale of measuredWith examples), the largest clump
// first; one, that of all, when they do not split. ok is false when they
// have no mean.
func centresOf(positives [][]float32, s Centres, measuredWith int) ([][]float32, bool) {
	all, ok := centreOf(positives, measuredWith)
	if !ok || !s.on(len(positives)) {
		return [][]float32{all}, ok
	}
	sample := positives[:min(len(positives), clusterAtMost)]
	clumps := joinClumps(sample, s)
	var centres [][]float32
	for _, cl := range clumps {
		if len(cl) < s.Least {
			continue
		}
		members := make([][]float32, len(cl))
		for i, at := range cl {
			members[i] = sample[at]
		}
		if m, ok := vectors.Mean(members); ok {
			centres = append(centres, m)
		}
	}
	if len(centres) < 2 {
		return [][]float32{all}, true
	}
	return regathered(positives, centres, measuredWith), true
}

// joinClumps joins the faces into clumps, the two most alike on average
// first, until no two are as alike as Apart and no more than Most are of
// Least faces or more. The clumps come largest first, then by their first
// face.
func joinClumps(vecs [][]float32, s Centres) [][]int {
	n := len(vecs)
	clumps := make([][]int, n)
	sums := make([][]float64, n) // the sum of the cosines between two clumps' faces
	for i := range n {
		clumps[i] = []int{i}
		sums[i] = make([]float64, n)
		for j := range n {
			sums[i][j] = dot(vecs[i], vecs[j])
		}
	}
	for {
		a, b, alike := mostAlike(clumps, sums)
		if a < 0 || (alike < s.Apart && counted(clumps, s.Least) <= s.Most) {
			break
		}
		join(clumps, sums, a, b)
	}
	var out [][]int
	for _, cl := range clumps {
		if len(cl) > 0 {
			out = append(out, cl)
		}
	}
	slices.SortStableFunc(out, func(x, y []int) int { return cmp.Or(cmp.Compare(len(y), len(x)), cmp.Compare(x[0], y[0])) })
	return out
}

// mostAlike are the two clumps whose faces are on average most alike, and
// that average; -1 when fewer than two are left.
func mostAlike(clumps [][]int, sums [][]float64) (a, b int, alike float64) {
	a, b, alike = -1, -1, -2
	for i := range clumps {
		for j := i + 1; j < len(clumps); j++ {
			if len(clumps[i]) == 0 || len(clumps[j]) == 0 {
				continue
			}
			if avg := sums[i][j] / float64(len(clumps[i])*len(clumps[j])); avg > alike {
				a, b, alike = i, j, avg
			}
		}
	}
	return a, b, alike
}

// join puts clump b into clump a.
func join(clumps [][]int, sums [][]float64, a, b int) {
	clumps[a] = append(clumps[a], clumps[b]...)
	clumps[b] = nil
	for k := range sums {
		sums[a][k] += sums[b][k]
		sums[k][a] = sums[a][k]
	}
}

// counted is how many clumps have least faces or more.
func counted(clumps [][]int, least int) int {
	n := 0
	for _, cl := range clumps {
		if len(cl) >= least {
			n++
		}
	}
	return n
}

// regathered are the centres made again from every example, each joining
// the centre it is nearest; a centre no example joins keeps its own.
func regathered(positives, centres [][]float32, measuredWith int) [][]float32 {
	groups := make([][][]float32, len(centres))
	for _, v := range positives {
		best, at := -2.0, 0
		for i, ce := range centres {
			if d := dot(v, ce); d > best {
				best, at = d, i
			}
		}
		groups[at] = append(groups[at], v)
	}
	out := make([][]float32, len(centres))
	for i, g := range groups {
		if m, ok := centreOf(g, measuredWith); ok {
			out[i] = m
		} else {
			out[i] = centres[i]
		}
	}
	return out
}
