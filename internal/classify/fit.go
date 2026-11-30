package classify

import (
	"time"

	c "reflib/internal/contracts"
)

// Examples are what a tag's rule is fitted on, as unit vectors of one
// embedding model.
type Examples struct {
	Positives [][]float32 // the images confirmed for the tag
	Negatives [][]float32 // the images rejected for it
	// Background are library images not confirmed for it, weak negatives:
	// most are true negatives (Background picks them).
	Background [][]float32
	// Phrase is the text vector of the tag's description, or of a
	// category's phrase; nil when it has none.
	Phrase []float32
}

// Fitting is what a rule is fitted for: the tag, the embedding model with
// its scale, and the time stored with it.
type Fitting struct {
	Tag   c.TagID
	Model string
	Scale Scale
	At    time.Time
}

// Fit fits a tag's rule (ADR 0044): linear with enough negatives, a
// centroid from MinPositives positives, the phrase without them; ok is
// false for a tag with neither examples enough nor a phrase, which is not
// scored.
func Fit(f Fitting, ex Examples) (c.ClassifierRule, bool) {
	rule := c.ClassifierRule{
		Tag: f.Tag, Model: f.Model, Positives: len(ex.Positives), Negatives: len(ex.Negatives),
		Version: Version, FittedAt: f.At,
	}
	switch {
	case len(ex.Positives) >= MinPositives && linearReady(len(ex.Positives), len(ex.Negatives)):
		rule.Kind = c.RuleLinear
		rule.Weights, rule.Bias, rule.CalibA, rule.CalibB = fitLinear(ex)
	case len(ex.Positives) >= MinPositives:
		rule.Kind = c.RuleCentroid
		rule.Weights, rule.CalibA, rule.CalibB = fitCentroid(ex)
	case len(ex.Phrase) > 0:
		rule.Kind = c.RulePhrase
		rule.Weights = unit(sumOf([][]float32{ex.Phrase}, len(ex.Phrase)))
		rule.CalibA, rule.CalibB = f.Scale.Logit, f.Scale.Bias
	default:
		return c.ClassifierRule{}, false
	}
	return rule, rule.Weights != nil
}

// linearReady says whether there are negatives enough for the linear rule.
func linearReady(positives, negatives int) bool {
	return negatives >= MinNegatives && negatives*NegativeShare >= positives
}

// Score is the rule's probability for a unit vector of its model.
func Score(r c.ClassifierRule, v []float32) float64 {
	return sigmoid(r.CalibA*(dot(r.Weights, v)+r.Bias) + r.CalibB)
}

// fitCentroid is the positives' normalised mean, calibrated by Platt
// scaling (ADR 0047 §8): each positive's cosine to the mean of the others
// as the positive class, the background's and the rejections' cosines to
// the mean as the negative one, the background at BackgroundWeight.
func fitCentroid(ex Examples) (weights []float32, a, b float64) {
	dim := len(ex.Positives[0])
	sum := sumOf(ex.Positives, dim)
	centre := unit(sum)
	samples := make([]sample, 0, len(ex.Positives)+len(ex.Negatives)+len(ex.Background))
	for _, p := range ex.Positives {
		addScaled(sum, p, -1)
		if others := unit(sum); others != nil {
			samples = append(samples, sample{score: dot(others, p), pos: true, weight: 1})
		}
		addScaled(sum, p, 1)
	}
	samples = appendScored(samples, centre, 0, ex.Negatives, false, 1)
	samples = appendScored(samples, centre, 0, ex.Background, false, BackgroundWeight)
	a, b = platt(samples)
	return centre, a, b
}

// appendScored adds each vector's score under weights and bias as a sample
// of the class.
func appendScored(out []sample, weights []float32, bias float64, vecs [][]float32, pos bool, weight float64) []sample {
	for _, v := range vecs {
		out = append(out, sample{score: dot(weights, v) + bias, pos: pos, weight: weight})
	}
	return out
}
