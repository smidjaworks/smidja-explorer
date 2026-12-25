package dupes

import (
	"cmp"
	"math/bits"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// Group is files offered together as duplicates: every one is linked to
// another by a pair the owner has not said is "not the same", an exact or
// a near one, and at least one link is not answered at all. Its links are
// worked out when asked, never listed: some thousands of copies of one
// file have millions.
type Group struct {
	Files []c.FileID // by ID
	Exact bool       // every file has the same size and MD5
	// hashes are those of Files, in their order.
	hashes []c.FileHash
	// answers are the owner's for the pairs alike among Files; nil for none.
	answers Answers
}

// Answers is what the owner said of the pairs answered.
type Answers map[c.DuplicatePair]c.DuplicateAnswer

// Paired says whether two files of the group are one of its links: alike,
// and not answered "not the same". In a chain of near copies, A like B and
// B like C, A and C may be no pair.
func (g Group) Paired(a, b c.FileID) bool {
	i, okA := slices.BinarySearch(g.Files, a)
	j, okB := slices.BinarySearch(g.Files, b)
	return okA && okB && i != j && g.link(i, j) != noLink
}

// Open says whether two files of the group are a link not answered. A link
// answered "keep all" holds the group together but asks nothing.
func (g Group) Open(a, b c.FileID) bool {
	i, okA := slices.BinarySearch(g.Files, a)
	j, okB := slices.BinarySearch(g.Files, b)
	return okA && okB && i != j && g.link(i, j) == openLink
}

// OpenWith are the files a file of the group has an open link with, by ID.
func (g Group) OpenWith(id c.FileID) []c.FileID {
	out := []c.FileID{}
	i, ok := slices.BinarySearch(g.Files, id)
	if !ok {
		return out
	}
	for j, f := range g.Files {
		if j != i && g.link(i, j) == openLink {
			out = append(out, f)
		}
	}
	return out
}

// Same says whether two files of the group are the same bytes.
func (g Group) Same(a, b c.FileID) bool {
	i, okA := slices.BinarySearch(g.Files, a)
	j, okB := slices.BinarySearch(g.Files, b)
	return okA && okB && exact(g.hashes[i], g.hashes[j])
}

// KeptCopy says whether every link of a file is kept: the owner keeps it
// beside the others (board 51).
func (g Group) KeptCopy(id c.FileID) bool {
	i, ok := slices.BinarySearch(g.Files, id)
	if !ok || len(g.answers) == 0 {
		return false
	}
	linked := false
	for j := range g.Files {
		if j == i {
			continue
		}
		switch g.link(i, j) {
		case openLink:
			return false
		case keptLink:
			linked = true
		}
	}
	return linked
}

// Has says whether a file is in the group.
func (g Group) Has(id c.FileID) bool {
	_, ok := slices.BinarySearch(g.Files, id)
	return ok
}

// link is what two files are to each other.
type link int

const (
	noLink   link = iota // not alike, or answered "not the same" while the bytes differ
	openLink             // alike, not answered
	keptLink             // alike, answered "keep all"
)

// link is what the files at two places of the group are to each other.
func (g Group) link(i, j int) link { return linkOf(g.hashes[i], g.hashes[j], g.answers) }

// linkOf is what two files are to each other, heeding the answers: "not
// the same" is none for the same bytes, a duplicate by definition (ADR
// 0043), "keep all" is.
func linkOf(a, b c.FileHash, answers Answers) link {
	if !alike(a, b) {
		return noLink
	}
	if len(answers) == 0 {
		return openLink
	}
	switch answers[c.PairOf(a.ID, b.ID)] {
	case c.AnswerNotSame:
		if exact(a, b) {
			return openLink // given while they only looked alike: the bytes are the same now
		}
		return noLink
	case c.AnswerKeepAll:
		return keptLink
	}
	return openLink
}

// Alike says whether two files are copies now, by their hashes alone.
func Alike(a, b c.FileHash) bool { return alike(a, b) }

// alike says whether two files are copies: exact ones, or near ones by
// their perceptual hashes.
func alike(a, b c.FileHash) bool {
	return exact(a, b) || a.PHash != 0 && b.PHash != 0 && bits.OnesCount64(a.PHash^b.PHash) <= NearDistance
}

// exact says whether two files have the same size and MD5.
func exact(a, b c.FileHash) bool { return a.MD5 != "" && a.MD5 == b.MD5 && a.Size == b.Size }

// Groups finds the groups among the files. Two files are a pair when they
// have the same size and MD5, or perceptual hashes other than 0 within
// NearDistance bits. A pair answered "not the same" is no link unless
// its bytes are the same, a pair
// answered "keep all" a kept one; a group with no link left open is not
// offered. The groups come exact ones first, then by their first file.
// Groups finds every group from nothing; Finder keeps them between calls.
func Groups(files []c.FileHash, answers Answers) []Group {
	var f Finder
	return f.Groups(files, answers)
}

// linkGroups makes the groups of files linked by pairs alike, by ID,
// heeding the answers among them; not sorted.
func linkGroups(files []c.FileHash, answers Answers) []Group {
	out := []Group{}
	for _, linked := range linkedFiles(files, answers) {
		if len(linked) < 2 {
			continue
		}
		if g := groupOf(linked, answers); g.asks() {
			out = append(out, g)
		}
	}
	return out
}

// linkedFiles cuts files linked by pairs alike into those still linked,
// each by ID: only a pair answered "not the same" takes a link away.
func linkedFiles(files []c.FileHash, answers Answers) [][]c.FileHash {
	apart := false
	for _, a := range answers {
		apart = apart || a == c.AnswerNotSame
	}
	if !apart {
		return [][]c.FileHash{files}
	}
	var out [][]c.FileHash
	left := slices.Clone(files)
	for len(left) > 0 {
		reached := []c.FileHash{left[0]}
		left = left[1:]
		for k := 0; k < len(reached) && len(left) > 0; k++ {
			rest := left[:0]
			for _, f := range left {
				if linkOf(reached[k], f, answers) == noLink {
					rest = append(rest, f)
				} else {
					reached = append(reached, f)
				}
			}
			left = rest
		}
		slices.SortFunc(reached, byID)
		out = append(out, reached)
	}
	return out
}

func byID(a, b c.FileHash) int { return cmp.Compare(a.ID, b.ID) }

// groupOf is the group of the files, by ID, with the answers among them.
func groupOf(files []c.FileHash, answers Answers) Group {
	g := Group{Exact: true, Files: make([]c.FileID, len(files)), hashes: files}
	for i, f := range files {
		g.Files[i] = f.ID
		g.Exact = g.Exact && exact(files[0], f)
	}
	for p, a := range answers {
		if g.Has(p.A) && g.Has(p.B) {
			if g.answers == nil {
				g.answers = Answers{}
			}
			g.answers[p] = a
		}
	}
	return g
}

// asks says whether a link of the group is open.
func (g Group) asks() bool {
	if len(g.answers) == 0 {
		return true
	}
	for i := range g.Files {
		for j := i + 1; j < len(g.Files); j++ {
			if g.link(i, j) == openLink {
				return true
			}
		}
	}
	return false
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
