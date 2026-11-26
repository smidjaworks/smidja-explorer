package dupes

import (
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

type pair struct{ i, j int }

func brute(hashes []uint64, d int) []pair {
	var out []pair
	for i := range hashes {
		for j := i + 1; j < len(hashes); j++ {
			if bits.OnesCount64(hashes[i]^hashes[j]) <= d {
				out = append(out, pair{i, j})
			}
		}
	}
	return out
}

func indexed(hashes []uint64, d int) []pair {
	var out []pair
	Near(hashes, d, func(i, j int) { out = append(out, pair{i, j}) })
	slices.SortFunc(out, func(a, b pair) int {
		if a.i != b.i {
			return a.i - b.i
		}
		return a.j - b.j
	})
	return out
}

// flip turns n distinct random bits of h.
func flip(r *rand.Rand, h uint64, n int) uint64 {
	for _, k := range r.Perm(64)[:n] {
		h ^= 1 << k
	}
	return h
}

// sample is random hashes, each with copies at every distance from 0 to
// 12, so pairs lie on both sides of every limit tried.
func sample(r *rand.Rand, n int) []uint64 {
	var out []uint64
	for range n {
		h := r.Uint64()
		out = append(out, h)
		for d := 0; d <= 12; d++ {
			out = append(out, flip(r, h, d))
		}
	}
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func TestNearFindsWhatComparingEveryPairFinds(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	hashes := sample(r, 300)
	for d := 0; d <= 12; d++ {
		want, got := brute(hashes, d), indexed(hashes, d)
		if !slices.Equal(got, want) {
			t.Errorf("within %d bits: %d pairs, want %d", d, len(got), len(want))
		}
	}
}

// Every distance at and just past the limit: the pair at NearDistance is
// found, the one a bit further is not, wherever the bits fall.
func TestNearAtTheLimit(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 2000 {
		h := r.Uint64()
		at, past := flip(r, h, NearDistance), flip(r, h, NearDistance+1)
		if got := indexed([]uint64{h, at, past}, NearDistance); !slices.Contains(got, pair{0, 1}) || slices.Contains(got, pair{0, 2}) {
			t.Fatalf("%016x, %016x at the limit and %016x past it: %v", h, at, past, got)
		}
	}
}

// Bits all in one band are found through the other three.
func TestNearWithEveryBitInOneBand(t *testing.T) {
	h := uint64(0x0123_4567_89ab_cdef)
	for b := range bands {
		near := h ^ uint64(0x3f)<<(b*bandBits) // six bits of band b
		far := h ^ uint64(0x7f)<<(b*bandBits)  // seven
		got := indexed([]uint64{h, near, far}, NearDistance)
		if want := []pair{{0, 1}, {1, 2}}; !slices.Equal(got, want) {
			t.Errorf("band %d: %v, want %v", b, got, want)
		}
	}
}

// Hashes that share bands, as pictures of one kind do, are each reported
// once.
func TestNearReportsAPairOnce(t *testing.T) {
	hashes := []uint64{0, 1, 3, 1 << 63, 0}
	if got, want := indexed(hashes, NearDistance), brute(hashes, NearDistance); !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
	Near(nil, NearDistance, func(int, int) { t.Error("a pair of nothing") })
	Near([]uint64{5}, NearDistance, func(int, int) { t.Error("a pair of one") })
}

func BenchmarkNear(b *testing.B) {
	r := rand.New(rand.NewPCG(5, 6))
	hashes := make([]uint64, 150_000)
	for i := range hashes {
		hashes[i] = r.Uint64()
	}
	for b.Loop() {
		Near(hashes, NearDistance, func(int, int) {})
	}
}
