package dupes

import (
	"cmp"
	"math/bits"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// Group is files offered together as duplicates: every one is linked to
// another by a pair the owner has not answered, an exact or a near one.
type Group struct {
	Files []c.FileID // by ID
	Exact bool       // every file has the same size and MD5
}

// Groups finds the groups among the files. Two files are a pair when they
// have the same size and MD5, or perceptual hashes other than 0 within
// NearDistance bits; a pair answered is no link. The groups come exact
// ones first, then by their first file.
func Groups(files []c.FileHash, answered func(c.DuplicatePair) bool) []Group {
	u := newUnion(len(files))
	link := func(i, j int) {
		if !answered(c.PairOf(files[i].ID, files[j].ID)) {
			u.join(i, j)
		}
	}
	exactPairs(files, link)
	nearPairs(files, link)
	return collect(files, u)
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

// collect makes the groups of two or more files.
func collect(files []c.FileHash, u *union) []Group {
	members := map[int][]int{}
	for i := range files {
		r := u.root(i)
		members[r] = append(members[r], i)
	}
	out := []Group{}
	for _, at := range members {
		if len(at) < 2 {
			continue
		}
		g := Group{Exact: true}
		first := files[at[0]]
		for _, i := range at {
			f := files[i]
			g.Files = append(g.Files, f.ID)
			g.Exact = g.Exact && f.MD5 != "" && f.MD5 == first.MD5 && f.Size == first.Size
		}
		slices.Sort(g.Files)
		out = append(out, g)
	}
	slices.SortFunc(out, func(a, b Group) int {
		if a.Exact != b.Exact {
			if a.Exact {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Files[0], b.Files[0])
	})
	return out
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

// SuggestKeep is the copy suggested to keep (ADR 0043): the largest file;
// then one with tags or a note; then the oldest; then the lowest ID. 0
// for none.
func SuggestKeep(files []Choice) c.FileID {
	if len(files) == 0 {
		return 0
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
	return best.ID
}

// Alike says whether two files are a pair: the same size and MD5, or
// perceptual hashes other than 0 within NearDistance bits.
func Alike(a, b c.FileHash) bool {
	if a.MD5 != "" && a.MD5 == b.MD5 && a.Size == b.Size {
		return true
	}
	return a.PHash != 0 && b.PHash != 0 && bits.OnesCount64(a.PHash^b.PHash) <= NearDistance
}
