package facegroups

import (
	"cmp"
	"math"
	"slices"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// MinSize is the fewest faces a group has (ADR 0070 §3).
const MinSize = 3

// Options are what shapes the groups besides the faces.
type Options struct {
	// Cut is the cosine two faces need to be a pair, and the faces of two
	// sets on the whole to be joined by one: the recogniser's own (its
	// catalogue entry's faces.group). At 0 or less nothing is grouped.
	Cut float32
	// Apart are the owner's answers: pairs of faces that are not the same
	// person. A pair naming a face not among the state's is passed over.
	Apart []c.FacePair
}

// Groups are the groups of the state's faces: largest first, then by
// representative; each group's members by picture and number. No face is
// in two groups, and no group holds two faces the owner said are apart.
func (s *State) Groups(o Options) []c.FaceGroup {
	if o.Cut <= 0 || s.p.Len() < MinSize {
		return []c.FaceGroup{}
	}
	m := newMerging(s.p, o)
	for _, e := range s.pairs(o.Cut) {
		m.join(e)
	}
	out := []c.FaceGroup{}
	for _, set := range m.sets() {
		if len(set) >= MinSize {
			out = append(out, s.p.group(set, m.middle(m.find(set[0]))))
		}
	}
	slices.SortFunc(out, func(a, b c.FaceGroup) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), a.Face.Compare(b.Face))
	})
	return out
}

// pair is two points each among the other's nearest, a before b by
// picture and number.
type pair struct {
	a, b int
	sim  float32
}

// pairs are the mutual pairs of at least cut, most alike first, then by
// their faces.
func (s *State) pairs(cut float32) []pair {
	var out []pair
	for a, list := range s.lists {
		for _, n := range list {
			if n.Similarity < cut || a.Compare(n.Face) >= 0 {
				continue
			}
			back := slices.IndexFunc(s.lists[n.Face], func(x c.FaceNeighbour) bool { return x.Face == a })
			if back < 0 || s.lists[n.Face][back].Similarity < cut {
				continue
			}
			out = append(out, pair{a: s.p.at[a], b: s.p.at[n.Face], sim: min(n.Similarity, s.lists[n.Face][back].Similarity)})
		}
	}
	refs := s.p.refs
	slices.SortFunc(out, func(x, y pair) int {
		return cmp.Or(cmp.Compare(y.sim, x.sim), refs[x.a].Compare(refs[y.a]), refs[x.b].Compare(refs[y.b]))
	})
	return out
}

// merging is the sets as the pairs join them: each set under its root,
// with how many faces it has, the sum of their vectors and the points the
// owner said are apart from one of its faces. floor is the least mean
// cosine of the faces of one set to the faces of the other that a pair
// may join them at: what keeps a row of faces, each a little like the
// next, and two people who look alike, from making one group.
type merging struct {
	p      *Points
	parent []int
	size   []int
	sum    map[int][]float64 // by root, for a set of two or more
	foes   map[int][]int     // by root
	floor  float64
}

func newMerging(p *Points, o Options) *merging {
	m := &merging{p: p, parent: make([]int, p.Len()), size: make([]int, p.Len()), sum: map[int][]float64{}, foes: map[int][]int{}, floor: float64(o.Cut)}
	for k := range m.parent {
		m.parent[k], m.size[k] = k, 1
	}
	for _, pr := range o.Apart {
		a, okA := p.at[pr.A]
		b, okB := p.at[pr.B]
		if okA && okB && a != b {
			m.foes[a] = append(m.foes[a], b)
			m.foes[b] = append(m.foes[b], a)
		}
	}
	return m
}

func (m *merging) find(k int) int {
	for m.parent[k] != k {
		m.parent[k] = m.parent[m.parent[k]]
		k = m.parent[k]
	}
	return k
}

// join puts the sets of a pair's faces together, unless the owner said a
// face of one is apart from a face of the other, or the faces of one are
// on the whole less like the faces of the other than the floor. The
// vectors being of unit length, the mean cosine of every face of one to
// every face of the other is the product of the two sums over the product
// of the two sizes.
func (m *merging) join(e pair) {
	a, b := m.find(e.a), m.find(e.b)
	if a == b || m.apart(a, b) || m.apart(b, a) {
		return
	}
	ma, mb := m.middle(a), m.middle(b)
	if dot(ma, mb)/float64(m.size[a]*m.size[b]) < m.floor {
		return
	}
	sum := make([]float64, len(ma))
	for j := range sum {
		sum[j] = ma[j] + mb[j]
	}
	delete(m.sum, b)
	m.sum[a] = sum
	m.parent[b] = a
	m.size[a] += m.size[b]
	if foes := append(m.foes[a], m.foes[b]...); len(foes) > 0 {
		m.foes[a] = foes
	}
	delete(m.foes, b)
}

// apart reports whether a face of set b is one the owner said is apart
// from a face of set a.
func (m *merging) apart(a, b int) bool {
	return slices.ContainsFunc(m.foes[a], func(k int) bool { return m.find(k) == b })
}

// middle is the sum of a set's vectors.
func (m *merging) middle(root int) []float64 {
	if sum, ok := m.sum[root]; ok {
		return sum
	}
	vec := m.p.vecs[root]
	out := make([]float64, len(vec))
	for j, h := range vec {
		out[j] = float64(vectors.Widen(h))
	}
	return out
}

// sets are the sets of two faces or more, each by picture and number.
func (m *merging) sets() [][]int {
	by := map[int][]int{}
	for k := range m.parent {
		if root := m.find(k); m.sum[root] != nil {
			by[root] = append(by[root], k)
		}
	}
	out := make([][]int, 0, len(by))
	for _, set := range by {
		slices.SortFunc(set, func(x, y int) int { return m.p.refs[x].Compare(m.p.refs[y]) })
		out = append(out, set)
	}
	return out
}

// dot is the product of two vectors of one size.
func dot(a, b []float64) float64 {
	var sum float64
	for j := range a {
		sum += a[j] * b[j]
	}
	return sum
}

// group is a set as a group: named by the face nearest the middle, the
// first by picture and number of those equally near.
func (p *Points) group(set []int, middle []float64) c.FaceGroup {
	best, bestDot := set[0], math.Inf(-1)
	for _, k := range set {
		var near float64
		for j, h := range p.vecs[k] {
			near += float64(vectors.Widen(h)) * middle[j]
		}
		if near > bestDot {
			best, bestDot = k, near
		}
	}
	g := c.FaceGroup{Face: p.refs[best], Size: len(set), Members: make([]c.FaceRef, len(set))}
	q := p.wide(best)
	var sum float64
	for i, k := range set {
		g.Members[i] = p.refs[k]
		if k != best {
			sum += float64(vectors.Dot(p.vecs[k], q))
		}
	}
	g.Alike = float32(sum / float64(len(set)-1))
	return g
}
