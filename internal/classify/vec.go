package classify

import (
	"math"

	"reflib/internal/vectors"
)

// dot is the dot product of two vectors of one length, in four running
// sums so the loop is not one long chain.
func dot(a, b []float32) float64 {
	b = b[:len(a)]
	var s0, s1, s2, s3 float32
	i := 0
	for ; i+4 <= len(a); i += 4 {
		s0 += a[i] * b[i]
		s1 += a[i+1] * b[i+1]
		s2 += a[i+2] * b[i+2]
		s3 += a[i+3] * b[i+3]
	}
	for ; i < len(a); i++ {
		s0 += a[i] * b[i]
	}
	return float64(s0 + s1 + s2 + s3)
}

// addScaled adds f times v to sum.
func addScaled(sum []float64, v []float32, f float64) {
	for i, x := range v {
		sum[i] += f * float64(x)
	}
}

// unit is v scaled to length 1, as float32; nil for a zero vector.
func unit(v []float64) []float32 {
	n := 0.0
	for _, x := range v {
		n += x * x
	}
	if n == 0 {
		return nil
	}
	n = math.Sqrt(n)
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = float32(x / n)
	}
	return out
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
