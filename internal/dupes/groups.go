package dupes

import (
	"cmp"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// Group is files offered together as duplicates: every one is linked to
// another by a pair the owner has not said is "not the same", an exact or
// a near one, and at least one link is not answered at all.
type Group struct {
	Files []c.FileID // by ID
	Exact bool       // every file has the same size and MD5
	// Pairs are the links of the group, sorted: two of its files alike
	// whose pair is not answered "not the same". In a chain of near
	// copies, A like B and B like C, A and C may be no pair.
	Pairs []c.DuplicatePair
	// Kept are the links the owner answered "keep all", sorted: a subset
	// of Pairs. A kept link holds the group together but asks nothing.
	Kept []c.DuplicatePair
}

// Paired says whether two files of the group are one of its links.
func (g Group) Paired(a, b c.FileID) bool {
	_, ok := slices.BinarySearchFunc(g.Pairs, c.PairOf(a, b), comparePairs)
	return ok
}

// Open says whether two files of the group are a link not answered.
func (g Group) Open(a, b c.FileID) bool {
	_, kept := slices.BinarySearchFunc(g.Kept, c.PairOf(a, b), comparePairs)
	return !kept && g.Paired(a, b)
}

// KeptCopy says whether every link of a file is kept: the owner keeps it
// beside the others (board 51).
func (g Group) KeptCopy(id c.FileID) bool {
	linked := false
	for _, p := range g.Pairs {
		if p.A != id && p.B != id {
			continue
		}
		if g.Open(p.A, p.B) {
			return false
		}
		linked = true
	}
	return linked
}

// Has says whether a file is in the group.
func (g Group) Has(id c.FileID) bool {
	_, ok := slices.BinarySearch(g.Files, id)
	return ok
}

func comparePairs(x, y c.DuplicatePair) int {
	if x.A != y.A {
		return cmp.Compare(x.A, y.A)
	}
	return cmp.Compare(x.B, y.B)
}

// Groups finds the groups among the files. Two files are a pair when they
// have the same size and MD5, or perceptual hashes other than 0 within
// NearDistance bits. A pair answered "not the same" is no link, a pair
// answered "keep all" a kept one; a group with no link left open is not
// offered. The groups come exact ones first, then by their first file.
// Groups finds every group from nothing; Finder keeps them between calls.
func Groups(files []c.FileHash, answered Answers) []Group {
	out := linkGroups(files, alikePairs(files), answered)
	sortGroups(out)
	return out
}

// alike is two positions of files alike, i before j.
type alike struct{ i, j int }

// alikePairs are every two files alike, exact or near, each pair once.
func alikePairs(files []c.FileHash) []alike {
	var out []alike
	seen := map[alike]bool{}
	add := func(i, j int) {
		p := alike{min(i, j), max(i, j)}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	exactPairs(files, add)
	nearPairs(files, add)
	return out
}

// linkGroups makes the groups of files from the pairs alike, heeding the
// answers; not sorted.
func linkGroups(files []c.FileHash, pairs []alike, answered Answers) []Group {
	u := newUnion(len(files))
	links := make([]link, 0, len(pairs))
	for _, p := range pairs {
		a := answered(c.PairOf(files[p.i].ID, files[p.j].ID))
		if a == c.AnswerNotSame {
			continue
		}
		u.join(p.i, p.j)
		links = append(links, link{i: p.i, j: p.j, kept: a == c.AnswerKeepAll})
	}
	return collect(files, u, links)
}

// Answers is what the owner said of a pair; "" for nothing.
type Answers func(c.DuplicatePair) c.DuplicateAnswer

// link is two positions alike, and whether the owner keeps both.
type link struct {
	i, j int
	kept bool
}

// exactKey is what exact copies share.
type exactKey struct {
	size int64
	md5  string
}

// exactPairs calls link for every two files with the same size and MD5.
func exactPairs(files []c.FileHash, link func(i, j int)) {
	same := map[exactKey][]int{}
	for i, f := range files {
		if f.MD5 != "" {
			k := exactKey{f.Size, f.MD5}
			same[k] = append(same[k], i)
		}
	}
	for _, at := range same {
		for x, i := range at {
			for _, j := range at[x+1:] {
				link(i, j)
			}
		}
	}
}

// nearPairs calls link for every two files with hashes within
// NearDistance; a hash of 0 (a plain picture) is left out.
func nearPairs(files []c.FileHash, link func(i, j int)) {
	var at []int
	var hashes []uint64
	for i, f := range files {
		if f.PHash != 0 {
			at = append(at, i)
			hashes = append(hashes, f.PHash)
		}
	}
	Near(hashes, NearDistance, func(i, j int) { link(at[i], at[j]) })
}

// collect makes the groups of two or more files with a link open, each
// with its links; not sorted.
func collect(files []c.FileHash, u *union, links []link) []Group {
	members := map[int][]int{}
	for i := range files {
		r := u.root(i)
		members[r] = append(members[r], i)
	}
	pairs, kept := map[int][]c.DuplicatePair{}, map[int][]c.DuplicatePair{}
	for _, l := range links {
		r := u.root(l.i)
		p := c.PairOf(files[l.i].ID, files[l.j].ID)
		pairs[r] = append(pairs[r], p)
		if l.kept {
			kept[r] = append(kept[r], p)
		}
	}
	out := []Group{}
	for r, at := range members {
		if len(at) < 2 || len(kept[r]) == len(pairs[r]) {
			continue
		}
		g := Group{Exact: true, Pairs: pairs[r], Kept: kept[r]}
		first := files[at[0]]
		for _, i := range at {
			f := files[i]
			g.Files = append(g.Files, f.ID)
			g.Exact = g.Exact && f.MD5 != "" && f.MD5 == first.MD5 && f.Size == first.Size
		}
		slices.Sort(g.Files)
		slices.SortFunc(g.Pairs, comparePairs)
		slices.SortFunc(g.Kept, comparePairs)
		out = append(out, g)
	}
	return out
}

// sortGroups puts the exact groups first, then each kind by its first file.
func sortGroups(out []Group) {
	slices.SortFunc(out, func(a, b Group) int {
		if a.Exact != b.Exact {
			if a.Exact {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Files[0], b.Files[0])
	})
}

// GroupOf is the group a file is in; ok is false when it is in none.
func GroupOf(groups []Group, id c.FileID) (Group, bool) {
	at := slices.IndexFunc(groups, func(g Group) bool { return g.Has(id) })
	if at < 0 {
		return Group{}, false
	}
	return groups[at], true
}

// union is a disjoint-set forest over positions.
type union struct{ up []int }

func newUnion(n int) *union {
	u := &union{up: make([]int, n)}
	for i := range u.up {
		u.up[i] = i
	}
	return u
}

func (u *union) root(i int) int {
	for u.up[i] != i {
		u.up[i] = u.up[u.up[i]]
		i = u.up[i]
	}
	return i
}

func (u *union) join(i, j int) {
	if a, b := u.root(i), u.root(j); a != b {
		u.up[max(a, b)] = min(a, b)
	}
}

// Choice is what the suggestion of the copy to keep reads of a file.
type Choice struct {
	ID      c.FileID
	Size    int64
	Owned   bool      // has a confirmed tag or a note
	Created time.Time // when it landed on this disk
}

// KeepReason is the rule that chose the copy suggested to keep.
type KeepReason string

const (
	KeepLargest = KeepReason("largest")      // it is the largest file
	KeepOwned   = KeepReason("tags_or_note") // as large as another, and it has tags or a note
	KeepOldest  = KeepReason("oldest")       // as large and as owned as another: the oldest, or the first of equals
)

// SuggestKeep is the copy suggested to keep (ADR 0043): the largest file;
// then one with tags or a note; then the oldest; then the lowest ID. 0
// for none. The reason is the first rule that set it apart.
func SuggestKeep(files []Choice) (c.FileID, KeepReason) {
	if len(files) == 0 {
		return 0, ""
	}
	best := slices.MinFunc(files, func(a, b Choice) int {
		if a.Size != b.Size {
			return cmp.Compare(b.Size, a.Size)
		}
		if a.Owned != b.Owned {
			if a.Owned {
				return -1
			}
			return 1
		}
		if !a.Created.Equal(b.Created) {
			return a.Created.Compare(b.Created)
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return best.ID, reasonFor(best, files)
}

// reasonFor is the first rule that sets best apart from the others.
func reasonFor(best Choice, files []Choice) KeepReason {
	asLarge := func(f Choice) bool { return f.ID != best.ID && f.Size == best.Size }
	if !slices.ContainsFunc(files, asLarge) {
		return KeepLargest
	}
	if slices.ContainsFunc(files, func(f Choice) bool { return asLarge(f) && f.Owned != best.Owned }) {
		return KeepOwned
	}
	return KeepOldest
}
