// Package classtest holds the generated data the classifier's starting
// values are chosen on (ADR 0047 §8), and the tests that report its
// precision and recall on it. The data is seeded: the same seed gives the
// same vectors.
//
// The shape follows what an image embedding looks like: every vector
// shares a common direction (images are alike next to random vectors),
// the library falls into many loose topics, a tag is a cluster around a
// centre with a spread from tight (mean cosine 0.8 to the centre, one
// character in one style) to scattered (0.55, many styles), and two
// look-alike tags have centres at cosine 0.9. A text vector lies apart
// from the images, as SigLIP's do (the modality gap): its cosine to a
// matching image is small, about 0.15 to 0.2, and its model's scale and
// bias turn that into a probability.
package classtest

import (
	"math"
	"math/rand/v2"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// Dim is the length of SigLIP 2 So400m's vectors.
const Dim = 1152

// SigLIP is a scale and bias of SigLIP's kind: a probability of a half at
// a cosine of about 0.11.
var SigLIP = struct{ Logit, Bias float64 }{Logit: 117.33, Bias: -12.93}

// The generator's shape.
const (
	commonShare = 0.4  // how much of every image is the common direction
	topicSpread = 0.45 // a library image's cosine to its topic's centre
	textShare   = 0.25 // how much of a text vector is its images' centre
	jitter      = 0.05 // how far a member's cosine strays from the spread
)

// Gen makes the vectors.
type Gen struct {
	rng    *rand.Rand
	common []float64
	text   []float64
	topics [][]float32
}

// New is a generator with a seed and topics loose clusters in the library.
func New(seed uint64, topics int) *Gen {
	g := &Gen{rng: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))}
	g.common = g.direction()
	g.text = g.direction()
	for range topics {
		g.topics = append(g.topics, g.Centre())
	}
	return g
}

// direction is a random unit vector, as float64.
func (g *Gen) direction() []float64 {
	v := make([]float64, Dim)
	for i := range v {
		v[i] = g.rng.NormFloat64()
	}
	return normalised(v)
}

// normalised scales v to length 1 in place.
func normalised(v []float64) []float64 {
	n := 0.0
	for _, x := range v {
		n += x * x
	}
	n = math.Sqrt(n)
	for i := range v {
		v[i] /= n
	}
	return v
}

// blend is a×x + b×y, normalised, as float32.
func blend(a float64, x []float64, b float64, y []float64) []float32 {
	v := make([]float64, Dim)
	for i := range v {
		v[i] = a*x[i] + b*y[i]
	}
	return narrow(normalised(v))
}

func narrow(v []float64) []float32 {
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = float32(x)
	}
	return out
}

func widen(v []float32) []float64 {
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = float64(x)
	}
	return out
}

// Centre is a new tag's centre: an image direction sharing the common one.
func (g *Gen) Centre() []float32 {
	return blend(commonShare, g.common, 1, g.direction())
}

// Twin is a centre at cosine cos to another: a look-alike tag.
func (g *Gen) Twin(centre []float32, cos float64) []float32 {
	return g.At(centre, cos)
}

// At is a unit vector at exactly cosine cos to a unit centre.
func (g *Gen) At(centre []float32, cos float64) []float32 {
	ctr := widen(centre)
	u := g.direction()
	d := 0.0
	for i := range u {
		d += u[i] * ctr[i]
	}
	for i := range u {
		u[i] -= d * ctr[i]
	}
	return blend(cos, ctr, math.Sqrt(1-cos*cos), normalised(u))
}

// Members are n images of a tag: each at the spread's cosine to the
// centre, give or take the jitter.
func (g *Gen) Members(centre []float32, spread float64, n int) [][]float32 {
	out := make([][]float32, n)
	for i := range out {
		cos := min(0.99, spread+jitter*(2*g.rng.Float64()-1))
		out[i] = g.At(centre, cos)
	}
	return out
}

// Image is one library image: a member of a random topic.
func (g *Gen) Image() []float32 {
	return g.At(g.topics[g.rng.IntN(len(g.topics))], topicSpread)
}

// Phrase is the text vector of a description of the images around a
// centre.
func (g *Gen) Phrase(centre []float32) []float32 {
	return blend(textShare, widen(centre), math.Sqrt(1-textShare*textShare), g.text)
}

// Pick is n of the vectors at random, without repeats.
func (g *Gen) Pick(vecs [][]float32, n int) [][]float32 {
	out := make([][]float32, 0, n)
	for _, i := range g.rng.Perm(len(vecs))[:min(n, len(vecs))] {
		out = append(out, vecs[i])
	}
	return out
}

// Mislabel swaps a share of the examples for library images: the owner's
// wrong answers.
func (g *Gen) Mislabel(vecs [][]float32, share float64) [][]float32 {
	out := make([][]float32, len(vecs))
	for i, v := range vecs {
		out[i] = v
		if g.rng.Float64() < share {
			out[i] = g.Image()
		}
	}
	return out
}

// Library is n library images held as halves, as vectors.Loader holds
// them, file IDs from first.
func (g *Gen) Library(model string, first c.FileID, n int) *vectors.Loaded {
	l := &vectors.Loaded{Model: model, Dim: Dim}
	for i := range n {
		Append(l, first+c.FileID(i), g.Image())
	}
	return l
}

// Append adds a file's one image vector to what is held.
func Append(l *vectors.Loaded, file c.FileID, vec []float32) {
	l.Files = append(l.Files, file)
	l.Views = append(l.Views, c.ViewRef{Kind: c.ViewImage})
	for _, f := range vec {
		l.Halves = append(l.Halves, vectors.ToHalf(f))
	}
}
