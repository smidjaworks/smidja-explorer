package dupes

import (
	"slices"

	c "reflib/internal/contracts"
)

// Finder keeps what Groups finds between calls (ADR 0043). The pairs alike
// are found once for a set of hashes and cut into parts no pair crosses;
// an answer changes only the groups of the part its pairs are in, so a
// call groups again only the parts whose answers changed, and finds the
// pairs again only when the hashes changed. What it returns equals Groups.
// The zero value is ready; it is not safe for concurrent use.
type Finder struct {
	hashes []c.FileHash
	parts  []part
	// regrouped is how many parts the last call grouped again.
	regrouped int
}

// part is files linked by pairs alike, whatever the answers, with the
// answers its groups were made from.
type part struct {
	files   []c.FileHash
	pairs   []alike // positions in files
	answers []c.DuplicateAnswer
	grouped bool
	groups  []Group
}

// Groups is Groups(files, answered), grouping again only what changed
// since the last call.
func (f *Finder) Groups(files []c.FileHash, answered Answers) []Group {
	if f.parts == nil || !slices.Equal(files, f.hashes) {
		f.hashes = slices.Clone(files)
		f.parts = partsOf(files)
	}
	f.regrouped = 0
	out := []Group{}
	for i := range f.parts {
		if f.parts[i].regroup(answered) {
			f.regrouped++
		}
		out = append(out, f.parts[i].groups...)
	}
	sortGroups(out)
	return out
}

// regroup makes the part's groups again when its answers changed, and
// says whether it did.
func (p *part) regroup(answered Answers) bool {
	now := make([]c.DuplicateAnswer, len(p.pairs))
	for k, a := range p.pairs {
		now[k] = answered(c.PairOf(p.files[a.i].ID, p.files[a.j].ID))
	}
	if p.grouped && slices.Equal(now, p.answers) {
		return false
	}
	p.answers, p.grouped = now, true
	p.groups = linkGroups(p.files, p.pairs, answered)
	return true
}

// partsOf cuts the files with a pair alike into parts no pair crosses.
func partsOf(files []c.FileHash) []part {
	pairs := alikePairs(files)
	u := newUnion(len(files))
	for _, p := range pairs {
		u.join(p.i, p.j)
	}
	byRoot := map[int]int{} // the root of a part: its place in out
	at := make([]int, len(files))
	out := []part{}
	place := func(i int) *part {
		r := u.root(i)
		k, ok := byRoot[r]
		if !ok {
			k = len(out)
			byRoot[r] = k
			out = append(out, part{})
		}
		return &out[k]
	}
	seen := make([]bool, len(files))
	for _, p := range pairs {
		for _, i := range []int{p.i, p.j} {
			if !seen[i] {
				seen[i] = true
				pt := place(i)
				at[i] = len(pt.files)
				pt.files = append(pt.files, files[i])
			}
		}
		pt := place(p.i)
		pt.pairs = append(pt.pairs, alike{at[p.i], at[p.j]})
	}
	return out
}
