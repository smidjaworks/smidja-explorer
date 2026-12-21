// Package vectors holds what the VectorStore implementations share: the
// stored form of a vector and of a neighbour list, Memory, the store for
// tests, and Loader, a model's vectors held in memory on first use. The
// SQLite store is in sqlitevec; the tests both must pass are in vectest.
//
// half.go is the stored form of a vector, neighbours.go of a neighbour list.
// Memory is memory.go, with the cells, neighbour lists and groups of the
// look-alikes in memlook.go and the tags' vectors in memtags.go. Loader is
// loader.go; watch.go keeps what it holds in step with the writes of a
// store. Each (each.go) is the loop shared out over the cores.
//
// A vector is stored at half precision (ADR 0017, 0031): each number as an
// IEEE 754 binary16, two bytes, little endian. A half keeps 11 significant
// bits, so a number between 6.1e-5 and 65504 in size comes back within one
// part in 2048 of what it was; the numbers of a unit vector are off by at
// most 0.00025 each.
//
// Find similar's exact scan over the vectors in memory is similar.go (ADR
// 0047 §5). Each serves the look-alike build and the faces'
// neighbours. faces.go holds the faces of the pictures
// in memory and how a face's points are stored (ADR 0065 §5). sqlitevec is
// also opened as textvectors.db for the descriptions' vectors (ADR 0027),
// and keeps the faces' neighbour lists and groups of ADR 0070
// (facegroups.go). memlayouts.go is the pictures' layouts in memory (ADR
// 0077); sqlitevec keeps them in the table layouts.
package vectors

import (
	"encoding/binary"
	"fmt"
	"math"
)

// BytesPerDim is the stored size of one number of a vector.
const BytesPerDim = 2

// The layout of a float32 and of a half: sign, exponent, fraction.
const (
	f32FracBits = 23
	f32ExpMask  = 0xff
	f32FracMask = 1<<f32FracBits - 1
	f32Bias     = 127

	halfFracBits = 10
	halfExpMask  = 0x1f
	halfFracMask = 1<<halfFracBits - 1
	halfBias     = 15
	halfSign     = 0x8000
	halfInf      = 0x7c00
	halfQuietNaN = 0x7e00

	// A float32 exponent field in [expNormal, expTooBig) fits a normal half;
	// in [expTiny, expNormal) it fits one without its leading 1 (subnormal).
	expTooBig  = f32Bias + halfBias + 1                     // 143
	expNormal  = f32Bias - halfBias + 1                     // 113
	expTiny    = expNormal - halfFracBits - 1               // 102
	expRebias  = f32Bias - halfBias                         // 112
	fracShift  = f32FracBits - halfFracBits                 // 13
	halfLowest = 1.0 / (1 << (halfBias - 1 + halfFracBits)) // 2^-24, the smallest half above zero
)

// ToHalf rounds a float32 to the nearest half, ties to even, as IEEE 754
// says. A number too large becomes an infinity; one too small becomes zero.
func ToHalf(f float32) uint16 {
	bits := math.Float32bits(f)
	sign := uint16(bits>>16) & halfSign
	exp := int(bits>>f32FracBits) & f32ExpMask
	frac := bits & f32FracMask
	switch {
	case exp == f32ExpMask && frac != 0:
		return sign | halfQuietNaN | uint16(frac>>fracShift)
	case exp >= expTooBig: // includes the infinities
		return sign | halfInf
	case exp >= expNormal:
		// A carry out of the fraction lands in the exponent, which is right,
		// up to and including the step to infinity.
		return sign | uint16(roundShift(uint32(exp-expRebias)<<f32FracBits|frac, fracShift))
	case exp >= expTiny:
		return sign | uint16(roundShift(frac|1<<f32FracBits, uint(expNormal-exp)+fracShift))
	}
	return sign
}

// roundShift is v >> shift, rounded to the nearest whole number, with a tie
// going to the even one.
func roundShift(v uint32, shift uint) uint32 {
	out := v >> shift
	rest, half := v&(1<<shift-1), uint32(1)<<(shift-1)
	if rest > half || (rest == half && out&1 == 1) {
		out++
	}
	return out
}

// FromHalf widens a half to a float32. Every half has an exact float32.
func FromHalf(h uint16) float32 {
	sign := uint32(h&halfSign) << 16
	exp := uint32(h>>halfFracBits) & halfExpMask
	frac := uint32(h & halfFracMask)
	switch {
	case exp == halfExpMask: // infinity or not a number
		return math.Float32frombits(sign | f32ExpMask<<f32FracBits | frac<<fracShift)
	case exp != 0:
		return math.Float32frombits(sign | (exp+expRebias)<<f32FracBits | frac<<fracShift)
	}
	// Zero or a subnormal: the fraction counts steps of the smallest half.
	return math.Float32frombits(sign | math.Float32bits(float32(frac)*halfLowest))
}

// Encode returns the stored form of a vector. It never returns nil.
func Encode(vec []float32) []byte {
	out := make([]byte, len(vec)*BytesPerDim)
	for i, f := range vec {
		binary.LittleEndian.PutUint16(out[i*BytesPerDim:], ToHalf(f))
	}
	return out
}

// Decode returns the vector a stored form holds, in a new slice.
func Decode(stored []byte) ([]float32, error) {
	if len(stored)%BytesPerDim != 0 {
		return nil, fmt.Errorf("a stored vector of %d bytes is not a whole number of halves", len(stored))
	}
	out := make([]float32, len(stored)/BytesPerDim)
	for i := range out {
		out[i] = FromHalf(binary.LittleEndian.Uint16(stored[i*BytesPerDim:]))
	}
	return out, nil
}

// Rounded returns the vector as it comes back from a store: each number
// rounded to half precision.
func Rounded(vec []float32) []float32 {
	out := make([]float32, len(vec))
	for i, f := range vec {
		out[i] = FromHalf(ToHalf(f))
	}
	return out
}
