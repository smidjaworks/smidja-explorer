// Package tagcompare is the comparison of two taggers on the owner's
// answers (ADR 0047 §3, board 47): the sample of answered files, what each
// tagger would have suggested through the merge, and the score per kind.
// It is pure and deterministic; the run that asks the taggers is the app's.
package tagcompare

import (
	"cmp"
	"encoding/binary"
	"hash/fnv"
	"slices"

	c "reflib/internal/contracts"
)

// Kinds are the kinds of tag the report gives, in its order.
var Kinds = []c.TagType{c.TagCharacter, c.TagSeries, c.TagGeneral}

const (
	// MinAnswered is how many files must carry an answer of a kind before
	// the kind is compared (board 47, Q2).
	MinAnswered = 200
	// SampleSize is the most files a comparison reads (Q1).
	SampleSize = 2000
	// Seed is the sample's seed: the same answers give the same sample.
	Seed uint64 = 47
)

// Compared are the kinds with at least MinAnswered answered files, in the
// order of Kinds; none means there is nothing to compare yet.
func Compared(answered map[c.TagType]int) []c.TagType {
	var out []c.TagType
	for _, k := range Kinds {
		if answered[k] >= MinAnswered {
			out = append(out, k)
		}
	}
	return out
}

// Sample picks up to size files among the answered files of the kinds
// given, spread over them: each kind's files shuffled by the seed, then
// taken one kind after the other, a file once. It is sorted by ID.
func Sample(answered map[c.TagType][]c.FileID, kinds []c.TagType, size int, seed uint64) []c.FileID {
	lists := make([][]c.FileID, len(kinds))
	for i, k := range kinds {
		lists[i] = shuffled(answered[k], seed, uint64(i))
	}
	taken := map[c.FileID]bool{}
	out := []c.FileID{}
	for len(out) < size && anyLeft(lists) {
		for i := range lists {
			if f, ok := next(&lists[i], taken); ok && len(out) < size {
				taken[f] = true
				out = append(out, f)
			}
		}
	}
	slices.Sort(out)
	return out
}

// shuffled is a copy of files in an order set by the seed and the kind's
// place: each file by a hash of the three, the same every run.
func shuffled(files []c.FileID, seed, stream uint64) []c.FileID {
	out := slices.Clone(files)
	slices.SortFunc(out, func(a, b c.FileID) int {
		return cmp.Or(cmp.Compare(rank(seed, stream, a), rank(seed, stream, b)), cmp.Compare(a, b))
	})
	return out
}

// rank is a file's place in a shuffled list.
func rank(seed, stream uint64, f c.FileID) uint64 {
	var b [24]byte
	binary.LittleEndian.PutUint64(b[0:], seed)
	binary.LittleEndian.PutUint64(b[8:], stream)
	binary.LittleEndian.PutUint64(b[16:], uint64(f))
	h := fnv.New64a()
	_, _ = h.Write(b[:])
	return h.Sum64()
}

// next takes a list's next file not taken yet.
func next(list *[]c.FileID, taken map[c.FileID]bool) (c.FileID, bool) {
	for len(*list) > 0 {
		f := (*list)[0]
		*list = (*list)[1:]
		if !taken[f] {
			return f, true
		}
	}
	return 0, false
}

func anyLeft(lists [][]c.FileID) bool {
	for _, l := range lists {
		if len(l) > 0 {
			return true
		}
	}
	return false
}
