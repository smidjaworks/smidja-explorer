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

// addScaled32 adds f times v to sum, in place.
func addScaled32(sum, v []float32, f float32) {
	for i, x := range v {
		sum[i] += f * x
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
