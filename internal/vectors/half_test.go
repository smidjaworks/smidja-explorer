package vectors

import (
	"math"
	"math/rand"
	"testing"
)

func TestKnownHalves(t *testing.T) {
	inf := float32(math.Inf(1))
	cases := []struct {
		f float32
		h uint16
	}{
		{0, 0x0000},
		{float32(math.Copysign(0, -1)), 0x8000},
		{1, 0x3c00},
		{-2, 0xc000},
		{0.5, 0x3800},
		{65504, 0x7bff},            // the largest half
		{6.103515625e-05, 0x0400},  // 2^-14, the smallest normal half
		{5.9604644775e-08, 0x0001}, // 2^-24, the smallest half above zero
		{inf, 0x7c00},
		{-inf, 0xfc00},
		{1e6, 0x7c00},   // too large: infinity
		{1e-9, 0x0000},  // too small: zero
		{-1e-9, 0x8000}, // and keeps its sign
		{0.1, 0x2e66},
		{1.0 / 3, 0x3555},
	}
	for _, tc := range cases {
		if got := ToHalf(tc.f); got != tc.h {
			t.Errorf("ToHalf(%g) = %#04x, want %#04x", tc.f, got, tc.h)
		}
	}
}

func TestTiesGoToEven(t *testing.T) {
	const step = 1.0 / 1024 // one half-precision step just above 1
	cases := []struct {
		f float32
		h uint16
	}{
		{1 + step/2, 0x3c00},           // halfway between 0x3c00 and 0x3c01: down to even
		{1 + step + step/2, 0x3c02},    // halfway between 0x3c01 and 0x3c02: up to even
		{1 + step/2 + step/64, 0x3c01}, // just above halfway: up
		{65520, 0x7c00},                // halfway between the largest half and 2^16: up, to infinity
		{65519, 0x7bff},
		{float32(math.Ldexp(1, -25)), 0x0000},      // halfway between zero and the smallest half
		{float32(math.Ldexp(1.5, -25)), 0x0001},    // above halfway
		{float32(math.Ldexp(3, -25)), 0x0002},      // halfway between 1 and 2 steps: to even
		{float32(math.Ldexp(1023.5, -24)), 0x0400}, // the largest subnormal rounds up into the normals
	}
	for _, tc := range cases {
		if got := ToHalf(tc.f); got != tc.h {
			t.Errorf("ToHalf(%g) = %#04x, want %#04x", tc.f, got, tc.h)
		}
	}
}

// Every one of the 65,536 halves widens to a float32 that rounds back to it.
func TestEveryHalfRoundTrips(t *testing.T) {
	for i := 0; i <= math.MaxUint16; i++ {
		h := uint16(i)
		f := FromHalf(h)
		if h&halfInf == halfInf && h&halfFracMask != 0 {
			if !math.IsNaN(float64(f)) || !math.IsNaN(float64(FromHalf(ToHalf(f)))) {
				t.Fatalf("%#04x is not a number and did not stay one", h)
			}
			continue
		}
		if got := ToHalf(f); got != h {
			t.Fatalf("%#04x -> %g -> %#04x", h, f, got)
		}
	}
}

// FromHalf agrees with the definition, computed in float64.
func TestFromHalfMatchesTheDefinition(t *testing.T) {
	for i := 0; i < halfInf; i++ {
		exp, frac := i>>halfFracBits, float64(i&halfFracMask)
		want := math.Ldexp(1+frac/1024, exp-halfBias)
		if exp == 0 {
			want = math.Ldexp(frac/1024, 1-halfBias)
		}
		if got := float64(FromHalf(uint16(i))); got != want {
			t.Fatalf("FromHalf(%#04x) = %g, want %g", i, got, want)
		}
		if got := float64(FromHalf(uint16(i) | halfSign)); got != -want {
			t.Fatalf("FromHalf(%#04x) = %g, want %g", i|halfSign, got, -want)
		}
	}
}

// The promise in the package comment: within the range of normal halves a
// number comes back within one part in 2^11 of itself (half a step of the
// ten fraction bits), and no nearer half exists.
func TestRoundTripErrorBounds(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 2_000_000; i++ {
		// magnitudes spread evenly over the exponents 2^-14 .. 2^14
		f := float32(math.Ldexp(1+rng.Float64(), rng.Intn(29)-14))
		if rng.Intn(2) == 0 {
			f = -f
		}
		h := ToHalf(f)
		back := float64(FromHalf(h))
		diff := math.Abs(back - float64(f))
		if rel := diff / math.Abs(float64(f)); rel > 1.0/2048 {
			t.Fatalf("%g came back as %g: off by %g of itself", f, back, rel)
		}
		for _, near := range []uint16{h - 1, h + 1} { // the halves on either side
			if other := math.Abs(float64(FromHalf(near)) - float64(f)); other < diff {
				t.Fatalf("%g rounded to %#04x (%g), but %#04x is nearer", f, h, back, near)
			}
		}
	}
}

func unit(rng *rand.Rand, dim int) []float32 {
	vec := make([]float32, dim)
	var sum float64
	for i := range vec {
		vec[i] = float32(rng.NormFloat64())
		sum += float64(vec[i]) * float64(vec[i])
	}
	for i := range vec {
		vec[i] /= float32(math.Sqrt(sum))
	}
	return vec
}

func dot(a, b []float32) float64 {
	var sum float64
	for i := range a {
		sum += float64(a[i]) * float64(b[i])
	}
	return sum
}

// What search cares about: the cosine similarity of two stored unit vectors
// is the one of the originals to well under a thousandth.
func TestSimilarityOfUnitVectorsSurvives(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	var worstNumber, worstCosine float64
	for _, dim := range []int{768, 1152} {
		for range 200 {
			a, b := unit(rng, dim), unit(rng, dim)
			if rng.Intn(2) == 0 { // half of the pairs are near neighbours
				for i := range b {
					b[i] = a[i] + b[i]/8
				}
			}
			ra, rb := Rounded(a), Rounded(b)
			for i := range a {
				worstNumber = math.Max(worstNumber, math.Abs(float64(ra[i])-float64(a[i])))
			}
			worstCosine = math.Max(worstCosine, math.Abs(dot(ra, rb)-dot(a, b)))
		}
	}
	t.Logf("worst error of one number %.2e, of a dot product %.2e", worstNumber, worstCosine)
	if worstNumber > 1.0/4096 {
		t.Errorf("a number of a unit vector moved by %g, more than 2^-12", worstNumber)
	}
	if worstCosine > 1e-4 {
		t.Errorf("a dot product moved by %g", worstCosine)
	}
}

func TestEncodeAndDecode(t *testing.T) {
	vec := []float32{1, -2, 0.5, 0}
	stored := Encode(vec)
	want := []byte{0x00, 0x3c, 0x00, 0xc0, 0x00, 0x38, 0x00, 0x00} // little endian
	if string(stored) != string(want) {
		t.Errorf("stored as % x, want % x", stored, want)
	}
	back, err := Decode(stored)
	if err != nil || len(back) != len(vec) {
		t.Fatalf("decoded %v, %v", back, err)
	}
	for i := range vec {
		if back[i] != vec[i] {
			t.Errorf("number %d: %g, want %g", i, back[i], vec[i])
		}
	}
	if got := Encode(nil); got == nil || len(got) != 0 {
		t.Errorf("no vector is stored as %v, want no bytes and not nil", got)
	}
	if _, err := Decode([]byte{1, 2, 3}); err == nil {
		t.Errorf("three bytes were taken for a vector")
	}
}

func BenchmarkDecode768(b *testing.B) {
	stored := Encode(unit(rand.New(rand.NewSource(3)), 768))
	b.SetBytes(int64(len(stored)))
	for b.Loop() {
		if _, err := Decode(stored); err != nil {
			b.Fatal(err)
		}
	}
}

// The table gives each half as FromHalf works it out, one at a time or a
// vector at once.
func TestWideningByTheTableIsFromHalf(t *testing.T) {
	h := []uint16{0x0000, 0x3c00, 0xc000, 0x7bff, 0x0001, 0x7c00}
	all := WidenAll(h)
	for i, x := range h {
		if want := FromHalf(x); all[i] != want || Widen(x) != want {
			t.Errorf("%#04x: WidenAll %v, Widen %v, want %v", x, all[i], Widen(x), want)
		}
	}
}
