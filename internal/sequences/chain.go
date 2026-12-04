package sequences

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// chains joins the pairs the table is sure of into chains of two to
// MaxSequenceSteps pictures, each put in order, named, with the signals
// that found it and how sure it is.
func chains(items []item, pairs map[[2]int]evidence, not func(a, b c.FileID) bool, w Weights) []Found {
	parent := make([]int, len(items))
	for i := range parent {
		parent[i] = i
	}
	find := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	keys := slices.SortedFunc(maps.Keys(pairs), func(a, b [2]int) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
	for _, k := range keys {
		if linked(pairs[k], w) && !not(items[k[0]].ID, items[k[1]].ID) {
			parent[find(k[0])] = find(k[1])
		}
	}
	named := namedCounts(items)
	groups := map[int][]int{}
	for i := range items {
		groups[find(i)] = append(groups[find(i)], i)
	}
	var out []Found
	for _, root := range slices.Sorted(maps.Keys(groups)) {
		g := apart(items, groups[root], not)
		if len(g) < 2 || len(g) > c.MaxSequenceSteps {
			continue
		}
		out = append(out, found(items, pairs, g, named, w))
	}
	slices.SortFunc(out, func(a, b Found) int { return cmp.Compare(a.Steps[0].File, b.Steps[0].File) })
	return out
}

// apart keeps those of a chain, in order, that the owner did not answer
// are not together with one kept before them.
func apart(items []item, g []int, not func(a, b c.FileID) bool) []int {
	sortSteps(items, g)
	kept := []int{}
	for _, i := range g {
		if !slices.ContainsFunc(kept, func(k int) bool { return not(items[k].ID, items[i].ID) }) {
			kept = append(kept, i)
		}
	}
	return kept
}

// sortSteps puts a chain in order: by the post's pages when each has one,
// else by the names' roles and numbers when each name has a step token,
// else by the time saved; then by name.
func sortSteps(items []item, g []int) {
	all := func(ok func(item) bool) bool {
		return !slices.ContainsFunc(g, func(i int) bool { return !ok(items[i]) })
	}
	pages := all(func(it item) bool { return it.hasPage })
	tokens := all(func(it item) bool { return it.hasTok })
	slices.SortStableFunc(g, func(x, y int) int {
		a, b := items[x], items[y]
		switch {
		case pages:
			return cmp.Or(cmp.Compare(a.page, b.page), strings.Compare(a.Name, b.Name))
		case tokens:
			ra, na := a.tok.orderKey()
			rb, nb := b.tok.orderKey()
			return cmp.Or(cmp.Compare(ra, rb), cmp.Compare(na, nb), strings.Compare(a.Name, b.Name))
		}
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), strings.Compare(a.Name, b.Name))
	})
}

// found is a chain as Found: its steps with the roles the names give, its
// name, its signals and its confidence.
func found(items []item, pairs map[[2]int]evidence, g []int, named map[string]int, w Weights) Found {
	var seen signals
	var sum float64
	n := 0
	for x, i := range g {
		for _, j := range g[x+1:] {
			if e := pairs[[2]int{min(i, j), max(i, j)}]; linked(e, w) {
				seen |= e.signals()
				sum += e.p
				n++
			}
		}
	}
	steps := make([]c.SequenceStep, len(g))
	for x, i := range g {
		steps[x] = c.SequenceStep{File: items[i].ID, Role: items[i].tok.Role}
	}
	sure := sum / float64(max(1, n)) * min(1, w.CoverageFloor+coverage(items, g, named))
	return Found{Name: nameOf(items, g), FoundBy: seen.codes(), Confidence: sure, Steps: steps}
}

// linked says whether the table is sure of a pair.
func linked(e evidence, w Weights) bool { return !e.never && e.p >= w.Sure }

// namedKeys are the post and the stem a picture's name gives.
func namedKeys(it item) []string {
	var out []string
	if it.hasPage {
		out = append(out, "post "+it.post)
	}
	if it.hasTok && !it.generic {
		out = append(out, "stem "+it.tok.Key)
	}
	return out
}

// namedCounts are how many pictures of the folder each post and stem has.
func namedCounts(items []item) map[string]int {
	out := map[string]int{}
	for _, it := range items {
		for _, k := range namedKeys(it) {
			out[k]++
		}
	}
	return out
}

// coverage is how much of its post or stem a chain holds: the steps of
// one drawing are the whole post, or every picture of the stem, while a
// few alike pictures among many of one post or stem are a set.
func coverage(items []item, g []int, named map[string]int) float64 {
	in := map[string]int{}
	for _, i := range g {
		for _, k := range namedKeys(items[i]) {
			in[k]++
		}
	}
	best := 0.0
	for _, k := range slices.Sorted(maps.Keys(in)) {
		if in[k] >= 2 {
			best = max(best, float64(in[k])/float64(named[k]))
		}
	}
	return best
}

// nameOf is the stem most of the chain's names share, else the first
// picture's name without its extension.
func nameOf(items []item, g []int) string {
	count := map[string]int{}
	spelled := map[string]string{}
	for _, i := range g {
		if it := items[i]; it.hasTok {
			count[it.tok.Key]++
			if _, ok := spelled[it.tok.Key]; !ok {
				spelled[it.tok.Key] = it.tok.Stem
			}
		}
	}
	best := ""
	for _, k := range slices.Sorted(maps.Keys(count)) {
		if best == "" || count[k] > count[best] {
			best = k
		}
	}
	if best != "" {
		return spelled[best]
	}
	name := items[g[0]].Name
	if i := strings.LastIndex(name, "."); i > 0 {
		name = name[:i]
	}
	return name
}
