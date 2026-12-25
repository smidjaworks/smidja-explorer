package lookalike_test

import (
	"context"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/lookalike"
	"reflib/internal/vectors"
)

const dim = 64

// library is generated vectors: clusters of files alike (each near its
// cluster's centre, about 0.92 to one another) and files alike to nothing.
type library struct {
	loaded   *vectors.Loaded
	clusters [][]c.FileID
}

func noisy(r *rand.Rand, centre []float32, sigma float64) []float32 {
	v := make([]float32, len(centre))
	for j := range v {
		v[j] = centre[j] + float32(sigma*r.NormFloat64()/8) // 8 = √dim
	}
	unit, _ := vectors.Normalised(v)
	return unit
}

func generate(t *testing.T, seed uint64, clusters, size, loners int) library {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, 5))
	lib := library{loaded: &vectors.Loaded{Model: "m"}}
	next := c.FileID(1)
	put := func(vec []float32) c.FileID {
		if err := lib.loaded.Add(next, c.ViewRef{Kind: c.ViewImage}, vec); err != nil {
			t.Fatal(err)
		}
		next++
		return next - 1
	}
	zero := make([]float32, dim)
	for range clusters {
		centre := noisy(r, zero, 1)
		var members []c.FileID
		for range size {
			members = append(members, put(noisy(r, centre, 0.3)))
		}
		lib.clusters = append(lib.clusters, members)
	}
	for range loners {
		put(noisy(r, zero, 1))
	}
	return lib
}

func build(t *testing.T, p *lookalike.Points, seed uint64) lookalike.Built {
	t.Helper()
	b, err := lookalike.Build(context.Background(), p, seed)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func memberSets(groups []c.LookalikeGroup) [][]c.FileID {
	out := [][]c.FileID{}
	for _, g := range groups {
		out = append(out, g.Members)
	}
	slices.SortFunc(out, func(a, b []c.FileID) int { return int(a[0] - b[0]) })
	return out
}

func TestTheGroupsAreTheClusters(t *testing.T) {
	lib := generate(t, 1, 5, 8, 120)
	p := lookalike.PointsOf(lib.loaded, nil)
	b := build(t, p, 42)
	if len(b.Centres) != lookalike.CellCount(160) || len(b.Lists) != 160 {
		t.Fatalf("%d cells and %d lists for 160 files", len(b.Centres), len(b.Lists))
	}
	groups := lookalike.Groups(b.Lists, lookalike.Options{Similarity: p.Similarity})
	if got := memberSets(groups); !reflect.DeepEqual(got, lib.clusters) {
		t.Fatalf("groups %v; want the clusters %v", got, lib.clusters)
	}
	for _, g := range groups {
		if g.Size != len(g.Members) || !slices.Contains(g.Members, g.Medoid) {
			t.Errorf("group %+v: its size or its medoid is wrong", g)
		}
	}
}

func TestTheSameSeedGivesTheSameCellsListsAndGroups(t *testing.T) {
	lib := generate(t, 2, 6, 7, 200)
	a := build(t, lookalike.PointsOf(lib.loaded, nil), 9)
	b := build(t, lookalike.PointsOf(lib.loaded, nil), 9)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("two builds with one seed differ")
	}
	ga := lookalike.Groups(a.Lists, lookalike.Options{})
	gb := lookalike.Groups(b.Lists, lookalike.Options{})
	if !reflect.DeepEqual(ga, gb) || len(ga) != 6 {
		t.Errorf("groups: %v and %v; want the same 6", ga, gb)
	}
}

func TestTheCopiesOfADuplicatesGroupCountOnce(t *testing.T) {
	lib := generate(t, 3, 1, 3, 40)
	copies := lib.clusters[0][1:]
	skip := func(f c.FileID) bool { return slices.Contains(copies, f) }
	p := lookalike.PointsOf(lib.loaded, skip)
	if p.Len() != 41 || p.Has(copies[0]) {
		t.Fatalf("%d points; want 41, the copies left out", p.Len())
	}
	if groups := lookalike.Groups(build(t, p, 1).Lists, lookalike.Options{}); len(groups) != 0 {
		t.Errorf("groups of one picture and loners: %v", groups)
	}
}

// list is a neighbour list as stored.
func list(file c.FileID, near ...any) c.Neighbours {
	n := c.Neighbours{File: file}
	for i := 0; i+1 < len(near); i += 2 {
		n.List = append(n.List, c.Neighbour{File: c.FileID(near[i].(int)), Similarity: float32(near[i+1].(float64))})
	}
	return n
}

// clique is lists in which every file has every other at sim.
func clique(files []c.FileID, sim float64) []c.Neighbours {
	out := []c.Neighbours{}
	for _, f := range files {
		var near []any
		for _, o := range files {
			if o != f {
				near = append(near, int(o), sim)
			}
		}
		out = append(out, list(f, near...))
	}
	return out
}

func ids(from, to int) []c.FileID {
	out := []c.FileID{}
	for f := from; f <= to; f++ {
		out = append(out, c.FileID(f))
	}
	return out
}

// A bridge like both groups names files of each among its nearest, but
// none of them names it: no pair is mutual, so the two groups stay apart.
func TestOnlyMutualPairsJoinSoABridgeMakesNoChain(t *testing.T) {
	lists := append(clique(ids(1, 4), 0.95), clique(ids(11, 14), 0.95)...)
	lists = append(lists, list(99, 1, 0.9, 2, 0.9, 11, 0.9, 12, 0.9))
	groups := lookalike.Groups(lists, lookalike.Options{})
	if got := memberSets(groups); !reflect.DeepEqual(got, [][]c.FileID{ids(1, 4), ids(11, 14)}) {
		t.Errorf("groups %v; want 1-4 and 11-14 apart, without 99", got)
	}
	for _, g := range groups {
		if g.Tau != lookalike.DefaultTau {
			t.Errorf("group %d was made at τ %v; want the owner's, %v", g.Medoid, g.Tau, lookalike.DefaultTau)
		}
		if g.Alike != 0.95 {
			t.Errorf("group %d is alike %v; want 0.95, its files' mean to the medoid", g.Medoid, g.Alike)
		}
	}
}

// A chain of files each like the next makes one connected set at τ; its
// ends are not alike, so its mean falls below τ - 0.05 and it is split.
func TestAChainIsSplitByItsMeanSimilarity(t *testing.T) {
	lists := []c.Neighbours{}
	for f := 1; f <= 9; f++ {
		var near []any
		if f > 1 {
			near = append(near, f-1, 0.86)
		}
		if f < 9 {
			near = append(near, f+1, 0.86)
		}
		lists = append(lists, list(c.FileID(f), near...))
	}
	unlike := func(a, b c.FileID) (float32, bool) {
		if d := a - b; d == 1 || d == -1 {
			return 0.86, true
		}
		return 0.3, true
	}
	if groups := lookalike.Groups(lists, lookalike.Options{}); len(groups) != 1 || groups[0].Size != 9 {
		t.Fatalf("without the vectors the chain is one group of 9: %v", groups)
	}
	if groups := lookalike.Groups(lists, lookalike.Options{Similarity: unlike}); len(groups) != 0 {
		t.Errorf("a chain of unlike ends made groups: %v", groups)
	}
}

func TestAGroupLargerThan300IsSplitAtAHigherTau(t *testing.T) {
	// 320 files in two tight halves, joined by pairs at 0.86 alone: each
	// file names its ten next ones, so the lists stay short.
	lists := []c.Neighbours{}
	for f := 1; f <= 320; f++ {
		var near []any
		for o := f - 5; o <= f+5; o++ {
			if o < 1 || o > 320 || o == f {
				continue
			}
			sim := 0.95
			if (f <= 160) != (o <= 160) {
				sim = 0.86
			}
			near = append(near, o, sim)
		}
		lists = append(lists, list(c.FileID(f), near...))
	}
	groups := lookalike.Groups(lists, lookalike.Options{})
	if got := memberSets(groups); !reflect.DeepEqual(got, [][]c.FileID{ids(1, 160), ids(161, 320)}) {
		t.Errorf("%d groups; want the two halves of 160", len(groups))
	}
	for _, g := range groups {
		if want := lookalike.DefaultTau + lookalike.SplitStep; g.Tau != want {
			t.Errorf("a half was made at τ %v; want %v, one step above", g.Tau, want)
		}
	}
}

func TestTighterAndLooserMoveTau(t *testing.T) {
	lists := append(clique(ids(1, 3), 0.88), list(4, 1, 0.83, 2, 0.83, 3, 0.83))
	for i := range 3 {
		lists[i].List = append(lists[i].List, c.Neighbour{File: 4, Similarity: 0.83})
	}
	sizes := func(tau float32) []int {
		out := []int{}
		for _, g := range lookalike.Groups(lists, lookalike.Options{Tau: tau}) {
			out = append(out, g.Size)
		}
		return out
	}
	tau := lookalike.DefaultTau
	if got := sizes(tau); !slices.Equal(got, []int{3}) {
		t.Errorf("at %v: %v; want one group of 3", tau, got)
	}
	if tau = lookalike.Tighter(tau); tau != 0.88 || !slices.Equal(sizes(tau), []int{3}) {
		t.Errorf("tighter: %v, %v; want 0.88 and the group of 3", tau, sizes(tau))
	}
	if tau = lookalike.Tighter(tau); len(sizes(tau)) != 0 {
		t.Errorf("at %v the pairs at 0.88 still join: %v", tau, sizes(tau))
	}
	tau = lookalike.Looser(lookalike.Looser(lookalike.Looser(tau)))
	if tau != 0.82 || !slices.Equal(sizes(tau), []int{4}) {
		t.Errorf("looser: %v, %v; want 0.82 and a group of 4", tau, sizes(tau))
	}
	if lookalike.Tighter(lookalike.MaxTau) != lookalike.MaxTau || lookalike.Looser(lookalike.MinTau) != lookalike.MinTau {
		t.Error("τ went past its bounds")
	}
}

func TestNotAlikeAndTakeOutAreHeeded(t *testing.T) {
	lists := clique(ids(1, 5), 0.95)
	groups := lookalike.Groups(lists, lookalike.Options{})
	if len(groups) != 1 {
		t.Fatalf("groups: %v", groups)
	}
	medoid := groups[0].Medoid
	out := c.FileID(5)
	if medoid == out {
		out = 4
	}
	taken := lookalike.Groups(lists, lookalike.Options{Dismissed: []c.LookalikePair{{File: out, Anchor: medoid}}})
	if len(taken) != 1 || taken[0].Size != 4 || slices.Contains(taken[0].Members, out) {
		t.Errorf("after take out of %d: %v", out, taken)
	}
	var all []c.LookalikePair
	for _, f := range ids(1, 5) {
		if f != medoid {
			all = append(all, c.LookalikePair{File: f, Anchor: medoid})
		}
	}
	if got := lookalike.Groups(lists, lookalike.Options{Dismissed: all}); len(got) != 0 {
		t.Errorf("after not alike: %v", got)
	}
}

// A group dismissed as a whole and then rebuilt around another medoid,
// the old one gone, stays hidden: its medoid and most files were taken
// out with the same anchor.
func TestAGroupDismissedAsAWholeStaysHiddenUnderAnotherMedoid(t *testing.T) {
	lists := clique(ids(1, 5), 0.95)
	var all []c.LookalikePair
	for _, f := range ids(1, 5) {
		all = append(all, c.LookalikePair{File: f, Anchor: 77}) // 77, the old medoid, is gone
	}
	if got := lookalike.Groups(lists, lookalike.Options{Dismissed: all}); len(got) != 0 {
		t.Errorf("a dismissed group came back: %v", got)
	}
	if got := lookalike.Groups(lists, lookalike.Options{Dismissed: all[:2]}); len(got) != 1 {
		t.Errorf("two files of five dismissed hid the group: %v", got)
	}
}

func TestANewFileFindsItsNeighboursAndJoinsItsGroup(t *testing.T) {
	lib := generate(t, 4, 4, 6, 150)
	newcomer := lib.clusters[2][3]
	old := lookalike.PointsOf(lib.loaded, func(f c.FileID) bool { return f == newcomer })
	b := build(t, old, 5)
	before := lookalike.Groups(b.Lists, lookalike.Options{})
	st := lookalike.Restore(b.Centres, b.Lists)
	p := lookalike.PointsOf(lib.loaded, nil)
	if !st.Add(p, newcomer) || !st.Has(newcomer) {
		t.Fatal("the new file was not added")
	}
	changed := st.Changed()
	var own c.Neighbours
	named := 0
	for _, n := range changed {
		if n.File == newcomer {
			own = n
		} else if slices.ContainsFunc(n.List, func(x c.Neighbour) bool { return x.File == newcomer }) {
			named++
		}
	}
	if len(own.List) != lookalike.K || named < 5 {
		t.Fatalf("its list has %d; %d lists took it in; want %d and its 5 mates", len(own.List), named, lookalike.K)
	}
	after := lookalike.Groups(st.Lists(), lookalike.Options{})
	if len(after) != len(before) || !slices.ContainsFunc(after, func(g c.LookalikeGroup) bool {
		return slices.Equal(g.Members, lib.clusters[2])
	}) {
		t.Errorf("groups after the new file: %v; want its cluster whole", memberSets(after))
	}
}

// A file without a list of its own is placed anew: the others' lists hold
// no similarity to what it was.
func TestAFileWithoutAListLeavesTheListsOfTheOthers(t *testing.T) {
	lib := generate(t, 6, 2, 5, 40)
	b := build(t, lookalike.PointsOf(lib.loaded, nil), 1)
	again := lib.clusters[0][0]
	lists := slices.DeleteFunc(slices.Clone(b.Lists), func(n c.Neighbours) bool { return n.File == again })
	st := lookalike.Restore(b.Centres, lists)
	st.Prune(func(c.FileID) bool { return true })
	for _, n := range st.Lists() {
		if slices.ContainsFunc(n.List, func(x c.Neighbour) bool { return x.File == again }) {
			t.Errorf("file %d still holds a similarity to the file put again", n.File)
		}
	}
}

func TestAFileGoneLeavesTheListsThatNameIt(t *testing.T) {
	lib := generate(t, 6, 2, 5, 40)
	b := build(t, lookalike.PointsOf(lib.loaded, nil), 1)
	st := lookalike.Restore(b.Centres, b.Lists)
	gone := lib.clusters[0][0]
	st.Prune(func(f c.FileID) bool { return f != gone })
	if st.Has(gone) {
		t.Error("the gone file kept its list")
	}
	for _, n := range st.Lists() {
		if slices.ContainsFunc(n.List, func(x c.Neighbour) bool { return x.File == gone }) {
			t.Errorf("file %d still names the gone file", n.File)
		}
	}
	if len(st.Changed()) < 4 {
		t.Errorf("%d lists changed; want at least its 4 mates", len(st.Changed()))
	}
}
