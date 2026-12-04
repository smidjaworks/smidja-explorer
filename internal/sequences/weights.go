package sequences

import (
	"encoding/binary"
	"hash/fnv"
	"math"
)

// Feature is one clue of a pair (ADR 0061 §2), a value from 0 to 1: 0 is
// the clue absent or not known, 1 the clue at its strongest. The order is
// the order of Weights.W and of the features a labelled pair records; a
// new feature goes at the end.
type Feature int

const (
	FeaturePost       Feature = iota // the same post, another page
	FeatureStem                      // the same stem, not generic, other step tokens
	FeatureNumber                    // both numbered steps of the stem, close: 1 a step apart, falling to 0 past maxGap
	FeatureRole                      // both role words of the stem, of other ranks
	FeatureNoName                    // neither the post nor the stem links them
	FeatureSameSize                  // the same width and height
	FeatureSameShape                 // the same width to height, within sameShape
	FeatureOtherShape                // another width to height
	FeatureLikeness                  // the image vectors' cosine, from likenessFrom up to Likeness
	FeatureUnlike                    // the image vectors' cosine below likenessFrom, down to unlikeAt
	FeatureLayout                    // the perceptual hashes' closeness, from layoutFar bits down to the copy's
	FeaturePalette                   // the palettes' closeness, from paletteFar down to the same palette
	FeatureBytes                     // the smaller file's size over the larger's
	FeatureBatch                     // in one batch
	FeatureTime                      // saved close, outside a batch: 1 at once, 0 at Window
	featureCount
)

// FeatureNames name the features in their order, as a labelled pair
// records them.
var FeatureNames = [featureCount]string{
	"post", "stem", "number", "role", "noName", "sameSize", "sameShape", "otherShape",
	"likeness", "unlike", "layout", "palette", "bytes", "batch", "time",
}

// Features are a pair's feature values, in their order.
type Features [featureCount]float64

// Weights is the one table of the rules (ADR 0061 §2): each feature's
// weight, the bias, and the thresholds. A pair's confidence is the
// logistic of the bias plus each feature times its weight; two pictures
// are linked when it reaches Sure. A later fitting on the owner's answers
// replaces the table; the finder's version changes with it.
type Weights struct {
	W    Features
	Bias float64
	// Sure is the confidence a pair needs to be linked, and a chain to be
	// suggested: contracts.SequenceSureAt.
	Sure float64
	// Candidate is the lower confidence a pass the owner asks for links
	// at ("Look for sequences here"); the background never uses it.
	Candidate float64
	// CoverageFloor is what a chain's confidence keeps however little of
	// its post or stem it holds; a chain holding 1-CoverageFloor of it or
	// more keeps all.
	CoverageFloor float64
}

// Default is the table set by hand on the fixtures (fixtures_test.go).
var Default = Weights{
	W: Features{
		FeaturePost:       3,
		FeatureStem:       2.5,
		FeatureNumber:     3,
		FeatureRole:       5.5,
		FeatureNoName:     -6,
		FeatureSameSize:   1.5,
		FeatureSameShape:  1,
		FeatureOtherShape: -6,
		FeatureLikeness:   2.5,
		FeatureUnlike:     -4,
		FeatureLayout:     2,
		FeaturePalette:    1,
		FeatureBytes:      0.3,
		FeatureBatch:      0.3,
		FeatureTime:       0.3,
	},
	Bias:          -6,
	Sure:          0.75,
	Candidate:     0.5,
	CoverageFloor: 0.4,
}

// Score is the pair's confidence, 0 to 1.
func (w Weights) Score(f Features) float64 {
	z := w.Bias
	for i, x := range f {
		z += w.W[i] * x
	}
	return 1 / (1 + math.Exp(-z))
}

// Hash is a number for the table, the same for the same values: the
// finder's version holds it, so a new table looks at every folder again.
func (w Weights) Hash() uint32 {
	h := fnv.New32a()
	var b [8]byte
	for _, x := range append(w.W[:], w.Bias, w.Sure, w.Candidate, w.CoverageFloor) {
		binary.LittleEndian.PutUint64(b[:], math.Float64bits(x))
		_, _ = h.Write(b[:]) // an fnv hash never fails to write
	}
	return h.Sum32()
}
