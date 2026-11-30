package lookalike

import (
	"cmp"
	"slices"

	c "reflib/internal/contracts"
)

// The groups (ADR 0047 §7) and the numbers that shape them.
const (
	// DefaultTau is τ before the owner has made it tighter or looser: a
	// guess for SigLIP 2 images.
	DefaultTau float32 = 0.85
	// TauStep is how far Tighter and Looser move τ.
	TauStep float32 = 0.03
	// MinTau and MaxTau bound what Tighter and Looser reach.
	MinTau float32 = 0.40
	MaxTau float32 = 0.99
	// MinSize is the fewest files a group has.
	MinSize = 3
	// MaxSize is the most files a group has before it is split.
	MaxSize = 300
	// MeanSlack is how far below τ a group's mean similarity may fall
	// before it is split.
	MeanSlack float32 = 0.05
	// SplitStep is how much τ rises inside a group split.
	SplitStep float32 = 0.02
)

// Tighter is τ one step tighter, at most MaxTau.
func Tighter(tau float32) float32 { return min(MaxTau, round2(tau+TauStep)) }

// Looser is τ one step looser, at least MinTau.
func Looser(tau float32) float32 { return max(MinTau, round2(tau-TauStep)) }

// round2 keeps τ at two decimals, so steps up and down meet again.
func round2(f float32) float32 { return float32(int(f*100+0.5)) / 100 }

// Options are what shapes the groups besides the lists.
type Options struct {
	// Tau is the similarity two files need to be joined; 0 is DefaultTau.
	Tau float32
	// Dismissed are the owner's answers: each file taken out of a group
	// whose medoid was the anchor, by "Not alike" or "Take out".
	Dismissed []c.LookalikePair
	// Similarity is the cosine of two files, for a group's mean; nil, or
	// ok false, falls back on the similarities the lists hold.
	Similarity func(a, b c.FileID) (float32, bool)
}

// Groups are the look-alike groups of the neighbour lists, largest first,
// then by medoid; each group's members by ID.
func Groups(lists []c.Neighbours, o Options) []c.LookalikeGroup {
	if o.Tau == 0 {
		o.Tau = DefaultTau
	}
	g := newGraph(lists, o)
	out := []c.LookalikeGroup{}
	for _, set := range g.components(g.files, o.Tau) {
		out = append(out, g.settle(set, o.Tau)...)
	}
	slices.SortFunc(out, func(a, b c.LookalikeGroup) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), cmp.Compare(a.Medoid, b.Medoid))
	})
	return out
}

// edge is a mutual pair: each file among the other's nearest.
type edge struct {
	to  c.FileID
	sim float32
}

// graph is the mutual pairs of the lists, and what the groups heed.
type graph struct {
	files   []c.FileID // with any mutual pair, by ID
	edges   map[c.FileID][]edge
	known   map[[2]c.FileID]float32 // every pair a list names, either way
	near    map[c.FileID][]edge     // the same pairs, from each file
	anchors map[c.FileID][]c.FileID // the anchors each file was taken out with
	o       Options
}

func newGraph(lists []c.Neighbours, o Options) *graph {
	g := &graph{
		edges: map[c.FileID][]edge{}, known: map[[2]c.FileID]float32{}, near: map[c.FileID][]edge{},
		anchors: map[c.FileID][]c.FileID{}, o: o,
	}
	for _, p := range o.Dismissed {
		g.anchors[p.File] = append(g.anchors[p.File], p.Anchor)
	}
	listed := map[[2]c.FileID]float32{}
	for _, n := range lists {
		for _, x := range n.List {
			listed[[2]c.FileID{n.File, x.File}] = x.Similarity
			g.know(n.File, x.File, x.Similarity)
		}
	}
	for pair, sim := range listed {
		a, b := pair[0], pair[1]
		back, ok := listed[[2]c.FileID{b, a}]
		if !ok || a == b {
			continue
		}
		g.edges[a] = append(g.edges[a], edge{to: b, sim: min(sim, back)})
	}
	for f := range g.edges {
		slices.SortFunc(g.edges[f], func(x, y edge) int { return cmp.Compare(x.to, y.to) })
		g.files = append(g.files, f)
	}
	slices.Sort(g.files)
	return g
}

// know keeps a pair a list names, once either way round.
func (g *graph) know(a, b c.FileID, sim float32) {
	key := pairKey(a, b)
	if _, ok := g.known[key]; ok || a == b {
		return
	}
	g.known[key] = sim
	g.near[a] = append(g.near[a], edge{to: b, sim: sim})
	g.near[b] = append(g.near[b], edge{to: a, sim: sim})
}

// pairKey names a pair the same either way round.
func pairKey(a, b c.FileID) [2]c.FileID {
	if a > b {
		a, b = b, a
	}
	return [2]c.FileID{a, b}
}

// components are the connected sets among files by the pairs of at least
// tau, each by ID, in the order of their lowest file.
func (g *graph) components(files []c.FileID, tau float32) [][]c.FileID {
	in := make(map[c.FileID]bool, len(files))
	for _, f := range files {
		in[f] = true
	}
	seen := map[c.FileID]bool{}
	out := [][]c.FileID{}
	for _, start := range files {
		if seen[start] {
			continue
		}
		seen[start] = true
		set, queue := []c.FileID{}, []c.FileID{start}
		for len(queue) > 0 {
			f := queue[0]
			queue = queue[1:]
			set = append(set, f)
			for _, e := range g.edges[f] {
				if in[e.to] && !seen[e.to] && e.sim >= tau {
					seen[e.to] = true
					queue = append(queue, e.to)
				}
			}
		}
		slices.Sort(set)
		out = append(out, set)
	}
	return out
}

// settle makes groups of one connected set at tau: the files the owner
// took out of a group with an anchor in the set leave it; a set too small
// is none; one too large or too loose is split at a higher τ; one the
// owner dismissed as a whole stays hidden.
func (g *graph) settle(set []c.FileID, tau float32) []c.LookalikeGroup {
	if kept := g.withoutDismissed(set); len(kept) != len(set) {
		out := []c.LookalikeGroup{}
		for _, sub := range g.components(kept, tau) {
			out = append(out, g.settle(sub, tau)...)
		}
		return out
	}
	if len(set) < MinSize {
		return nil
	}
	medoid := g.medoid(set)
	if g.tooWide(set, medoid) && tau+SplitStep <= 1 {
		out := []c.LookalikeGroup{}
		for _, sub := range g.components(set, tau+SplitStep) {
			out = append(out, g.settle(sub, tau+SplitStep)...)
		}
		return out
	}
	if g.hidden(set, medoid) {
		return nil
	}
	return []c.LookalikeGroup{{Medoid: medoid, Size: len(set), Members: set, Alike: g.mean(set, medoid)}}
}

// tooWide reports whether a set is split: too large, or its mean
// similarity too far below the owner's τ.
func (g *graph) tooWide(set []c.FileID, medoid c.FileID) bool {
	return len(set) > MaxSize || g.mean(set, medoid) < g.o.Tau-MeanSlack
}

// withoutDismissed is the set without each file taken out with an anchor
// in the set.
func (g *graph) withoutDismissed(set []c.FileID) []c.FileID {
	in := make(map[c.FileID]bool, len(set))
	for _, f := range set {
		in[f] = true
	}
	return slices.DeleteFunc(slices.Clone(set), func(f c.FileID) bool {
		return slices.ContainsFunc(g.anchors[f], func(a c.FileID) bool { return in[a] })
	})
}

// hidden reports whether the owner dismissed the group as a whole before,
// under another medoid: its medoid and more than half of its files were
// taken out with the same anchor.
func (g *graph) hidden(set []c.FileID, medoid c.FileID) bool {
	for _, anchor := range g.anchors[medoid] {
		n := 0
		for _, f := range set {
			if f == medoid || slices.Contains(g.anchors[f], anchor) {
				n++
			}
		}
		if 2*n > len(set) {
			return true
		}
	}
	return false
}

// medoid is the file of the set with the greatest sum of similarities to
// the others, as the lists know them; ties by the lowest ID.
func (g *graph) medoid(set []c.FileID) c.FileID {
	in := make(map[c.FileID]bool, len(set))
	for _, f := range set {
		in[f] = true
	}
	best, bestSum := set[0], float32(-1)
	for _, f := range set {
		var sum float32
		for _, e := range g.near[f] {
			if in[e.to] {
				sum += e.sim
			}
		}
		if sum > bestSum {
			best, bestSum = f, sum
		}
	}
	return best
}

// mean is the set's mean similarity to its medoid: by the vectors where
// Options.Similarity gives them, else by the lists, pairs neither knows
// left out.
func (g *graph) mean(set []c.FileID, medoid c.FileID) float32 {
	var sum float32
	n := 0
	for _, f := range set {
		if f == medoid {
			continue
		}
		if s, ok := g.similarity(f, medoid); ok {
			sum += s
			n++
		}
	}
	if n == 0 {
		return 1
	}
	return sum / float32(n)
}

func (g *graph) similarity(a, b c.FileID) (float32, bool) {
	if g.o.Similarity != nil {
		if s, ok := g.o.Similarity(a, b); ok {
			return s, true
		}
	}
	s, ok := g.known[pairKey(a, b)]
	return s, ok
}
