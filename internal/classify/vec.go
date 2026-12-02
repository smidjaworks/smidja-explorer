package classify

import (
	"math"

	"reflib/internal/vectors"
)

// dot is the dot product of two vectors of one length, as float64.
func dot(a, b []float32) float64 { return float64(vectors.Dot32(a, b)) }

// addScaled adds f times v to sum.
func addScaled(sum []float64, v []float32, f float64) {
	for i, x := range v {
		sum[i] += f * float64(x)
	}
}

// sumOf is the sum of vectors of length dim.
func sumOf(vecs [][]float32, dim int) []float64 {
	sum := make([]float64, dim)
	for _, v := range vecs {
		addScaled(sum, v, 1)
	}
	return sum
}

// sigmoid is 1 / (1 + e^-x), without overflow at either end.
func sigmoid(x float64) float64 {
	if x >= 0 {
		return 1 / (1 + math.Exp(-x))
	}
	e := math.Exp(x)
	return e / (1 + e)
}

// halves widens every half once: a vector held as halves is read through
// it, 65,536 numbers looked up rather than each one worked out.
var halves = func() []float32 {
	out := make([]float32, 1<<16)
	for i := range out {
		out[i] = vectors.FromHalf(uint16(i))
	}
	return out
}()

// widen writes the halves into out as float32 numbers.
func widen(out []float32, h []uint16) {
	for i, x := range h {
		out[i] = halves[x]
	}
}
