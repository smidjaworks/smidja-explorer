// Package phash computes the perceptual hash of an image from the 32 by 32
// grey pixels the worker returns (docs/worker.md, section 5). Stored hashes
// are compared with new ones, so this definition never changes.
package phash

import (
	"math"
	"sort"
)

// Side is the width and height of the grey image.
const Side = 32

// block is the side of the low-frequency corner the hash is made of.
const block = 8

// margin is how far above the median a coefficient must be to set its bit.
// Without it, the rounding left in the transform of a plain image (values
// near 1e-13 instead of 0) would set bits at random.
const margin = 1e-6

// basis[u][x] is cos(pi/32 * (x + 0.5) * u): the type II cosine transform,
// unscaled, for the eight lowest frequencies.
var basis = func() (b [block][Side]float64) {
	for u := range block {
		for x := range Side {
			b[u][x] = math.Cos(math.Pi / Side * (float64(x) + 0.5) * float64(u))
		}
	}
	return b
}()

// Hash returns the 64-bit hash of grey, row by row from the top. Bit i
// (from the most significant) is the coefficient at row i/8, column i%8 of
// the transform, set when it is above the median of the 63 coefficients
// after the first by more than margin. The first, the average brightness,
// is always 0.
func Hash(grey [Side * Side]byte) uint64 {
	coef := transform(grey)
	rest := make([]float64, 0, block*block-1)
	rest = append(rest, coef[1:]...)
	sort.Float64s(rest)
	median := rest[len(rest)/2]
	var h uint64
	for i := 1; i < block*block; i++ {
		if coef[i] > median+margin {
			h |= 1 << (block*block - 1 - i)
		}
	}
	return h
}

// transform is the corner of the two-dimensional transform, row by row:
// first along each row of pixels, then down the columns.
func transform(grey [Side * Side]byte) (out [block * block]float64) {
	var rows [Side][block]float64 // rows[y][v]: row y along x, frequency v
	for y := range Side {
		for v := range block {
			var sum float64
			for x := range Side {
				sum += float64(grey[y*Side+x]) * basis[v][x]
			}
			rows[y][v] = sum
		}
	}
	for u := range block {
		for v := range block {
			var sum float64
			for y := range Side {
				sum += rows[y][v] * basis[u][y]
			}
			out[u*block+v] = sum
		}
	}
	return out
}
