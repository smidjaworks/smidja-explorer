package dupes

import (
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// Finder keeps what Groups finds between calls (ADR 0043). The files are
// cut into parts no pair alike crosses once for a set of hashes; an answer
// changes only the groups of the part its pair is in, so a call groups
// again only the parts whose answers changed, and cuts the parts again
// only when the hashes changed. What it returns equals Groups. The zero
// value is ready; it is not safe for concurrent use.
type Finder struct {
	hashes []c.FileHash
	parts  []part
	in     map[c.FileID]place // the files of the parts
	// regrouped is how many parts the last call grouped again.
	regrouped int
}

// part is files linked by pairs alike, whatever the answers, by ID, with
// the answers its groups were made from. The pairs are never listed: some
// thousands of copies of one file have millions.
type part struct {
	files   []c.FileHash
	answers Answers
	grouped bool
	groups  []Group
}

// place is where a file is: its part, and its place in the part's files.
type place struct{ part, at int }

// Groups is Groups(files, answers), grouping again only what changed
// since the last call.
func (f *Finder) Groups(files []c.FileHash, answers Answers) []Group {
	if f.parts == nil || !slices.Equal(files, f.hashes) {
		f.hashes = slices.Clone(files)
		f.parts = partsOf(files)
		f.in = placesOf(f.parts)
	}
	f.regrouped = 0
	now := f.answersByPart(answers)
	out := []Group{}
	for i := range f.parts {
		if f.parts[i].regroup(now[i]) {
			f.regrouped++
		}
		out = append(out, f.parts[i].groups...)
	}
	sortGroups(out)
	return out
}

// answersByPart is the answers for the pairs alike, by the part they are in.
func (f *Finder) answersByPart(answers Answers) map[int]Answers {
	out := map[int]Answers{}
	for p, answer := range answers {
		a, okA := f.in[p.A]
		b, okB := f.in[p.B]
		if answer == "" || !okA || !okB || a.part != b.part {
			continue
		}
		if files := f.parts[a.part].files; !alike(files[a.at], files[b.at]) {
			continue
		}
		if out[a.part] == nil {
			out[a.part] = Answers{}
		}
		out[a.part][p] = answer
	}
	return out
}

// regroup makes the part's groups again when its answers changed, and
// says whether it did.
func (p *part) regroup(now Answers) bool {
	if p.grouped && maps.Equal(now, p.answers) {
		return false
	}
	p.answers, p.grouped = now, true
	p.groups = linkGroups(p.files, now)
	return true
}

// partsOf cuts the files with a pair alike into parts no pair crosses.
func partsOf(files []c.FileHash) []part {
	u := newUnion(len(files))
	joinExact(files, u)
	joinNear(files, u)
	members := map[int][]c.FileHash{}
	for i, f := range files {
		r := u.root(i)
		members[r] = append(members[r], f)
	}
	out := []part{}
	for _, m := range members {
		if len(m) >= 2 {
			slices.SortFunc(m, byID)
			out = append(out, part{files: m})
		}
	}
	return out
}

// placesOf is where each file of the parts is.
func placesOf(parts []part) map[c.FileID]place {
	out := map[c.FileID]place{}
	for i, p := range parts {
		for at, f := range p.files {
			out[f.ID] = place{part: i, at: at}
		}
	}
	return out
}

// exactKey is what exact copies share.
type exactKey struct {
	size int64
	md5  string
}

// joinExact joins the files with the same size and MD5, each to the first.
func joinExact(files []c.FileHash, u *union) {
	first := map[exactKey]int{}
	for i, f := range files {
		if f.MD5 == "" {
			continue
		}
		k := exactKey{f.Size, f.MD5}
		if at, ok := first[k]; ok {
			u.join(at, i)
		} else {
			first[k] = i
		}
	}
}

// joinNear joins the files with hashes within NearDistance: those of one
// hash each to the first, then the hashes near each other. A hash of 0 (a
// plain picture) is left out.
func joinNear(files []c.FileHash, u *union) {
	first := map[uint64]int{}
	var hashes []uint64
	for i, f := range files {
		if f.PHash == 0 {
			continue
		}
		if at, ok := first[f.PHash]; ok {
			u.join(at, i)
		} else {
			first[f.PHash] = i
			hashes = append(hashes, f.PHash)
		}
	}
	Near(hashes, NearDistance, func(i, j int) { u.join(first[hashes[i]], first[hashes[j]]) })
}
