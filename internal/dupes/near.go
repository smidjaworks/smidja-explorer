// Package dupes finds the duplicates among the library's files (ADR 0043):
// exact ones by size and MD5, near ones by the perceptual hash of
// internal/phash. It reads nothing itself; the app hands it the hashes.
//
// Near ones are within NearDistance bits, found by multi-index hashing on
// four 16-bit bands. Finder keeps the groups between calls, so an answer
// groups again only its part; it also suggests the copy to keep. The list,
// the answers and the removals are internal/app/feature/duplicates.
package dupes

import "math/bits"

// NearDistance is how many bits two perceptual hashes may differ in and
// still be offered as the same picture.
//
// The hash (internal/phash) sets bit i when the i-th low-frequency
// coefficient is above the median of the 63 after the first, so about half
// of its 63 live bits are set, whatever the picture. Two unrelated pictures
// then differ like two random 63-bit strings: in 31.5 bits on average, 6 or
// fewer with a chance of about 8e-12 per pair. A library of 150,000 files
// has 1.1e10 pairs, so 6 offers about 0.1 unrelated pair by chance, where 8
// would offer about 5 and 10 about 200. A copy resized, recompressed or
// made a little brighter stays within 4 (the test of phash asserts a
// brighter copy does), so 6 leaves room for a crop of a few pixels too.
const NearDistance = 6

// The index cuts a hash into bands of bandBits bits.
const (
	bands    = 4
	bandBits = 64 / bands
	bandSize = 1 << bandBits
)

// index is multi-index hashing: for each band, the hashes sorted by the
// value of that band, with where each value starts. Two hashes within d
// bits agree within d/bands bits in at least one band (if every band
// differed in more, the whole would differ in more than d), so the
// candidates of a hash are those found in some band at one of the values
// within d/bands bits of its own.
type index struct {
	start [bands][]int32 // start[b][v] is where value v of band b starts in at[b]; bandSize+1 of them
	at    [bands][]int32 // positions of the hashes, by the value of band b
}

func band(h uint64, b int) int { return int(h>>(b*bandBits)) & (bandSize - 1) }

// newIndex sorts the positions of the hashes by each band, by counting.
func newIndex(hashes []uint64) *index {
	x := &index{}
	for b := range bands {
		start := make([]int32, bandSize+1)
		for _, h := range hashes {
			start[band(h, b)+1]++
		}
		for v := 1; v <= bandSize; v++ {
			start[v] += start[v-1]
		}
		at := make([]int32, len(hashes))
		next := append([]int32(nil), start[:bandSize]...)
		for i, h := range hashes {
			v := band(h, b)
			at[next[v]] = int32(i)
			next[v]++
		}
		x.start[b], x.at[b] = start, at
	}
	return x
}

// Near calls pair once for every two hashes, by position, i < j, that
// differ in at most d bits.
//
// It costs four passes over the hashes to build the index (1 MB of starts
// and 16 bytes a hash) and, for each hash, a look at every value within
// d/4 bits of each of its four bands: 4 × 17 values for d = 6. With hashes
// spread evenly, each value holds n/65536 hashes, about 2 at 150,000 files,
// so the search compares about 150 pairs a hash, 23 million in all, where
// comparing every pair would take 11 billion. Hashes that crowd into a few
// values of a band cost more, up to every pair for hashes that all agree.
func Near(hashes []uint64, d int, pair func(i, j int)) {
	if len(hashes) < 2 || d < 0 {
		return
	}
	x := newIndex(hashes)
	seen := make([]int32, len(hashes)) // seen[j] == i+1: j was looked at for i
	for i, h := range hashes {
		x.candidates(h, d/bands, func(j int) {
			if j <= i || seen[j] == int32(i+1) {
				return
			}
			seen[j] = int32(i + 1)
			if bits.OnesCount64(h^hashes[j]) <= d {
				pair(i, j)
			}
		})
	}
}

// candidates calls fn for the position of every hash that agrees with h
// within r bits in some band; a hash may come more than once.
func (x *index) candidates(h uint64, r int, fn func(j int)) {
	for b := range bands {
		start, at := x.start[b], x.at[b]
		flips(band(h, b), min(r, bandBits), 0, func(v int) {
			for _, j := range at[start[v]:start[v+1]] {
				fn(int(j))
			}
		})
	}
}

// flips calls fn for v and every value that differs from it in at most r
// of the bits from bit from on, each once.
func flips(v, r, from int, fn func(int)) {
	fn(v)
	if r == 0 {
		return
	}
	for k := from; k < bandBits; k++ {
		flips(v^(1<<k), r-1, k+1, fn)
	}
}
