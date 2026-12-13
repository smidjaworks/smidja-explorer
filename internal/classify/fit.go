package classify

import (
	"context"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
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
	// Rivals are, for a medium, the phrase rules of the media (its own
	// among them when it has a description): an example rule is calibrated
	// in their softmax (ADR 0047 §8). nil for another tag.
	Rivals []c.ClassifierRule
}

// Fitting is what a rule is fitted for: the tag, the embedding model with
// its scale, and the time stored with it.
type Fitting struct {
	Tag   c.TagID
	Model string
	Scale Scale
	At    time.Time
	// Centres is when a rule on faces has several centres (FitFace); the
	// zero value is one.
	Centres Centres
	// MeasuredWith is, for a rule on faces, how many example faces the
	// recogniser's Scale was measured with: a rule of more is brought to
	// their scale (centreOf). Zero leaves the mean as it is.
	MeasuredWith int
}

// Fit fits a tag's rule (ADR 0044): linear with enough negatives, a
// centroid from MinPositives positives, the phrase without them; ok is
// false for a tag with neither examples enough nor a phrase, which is not
// scored. It stops with ctx's error when ctx ends.
func Fit(ctx context.Context, f Fitting, ex Examples) (c.ClassifierRule, bool, error) {
	if err := ctx.Err(); err != nil {
		return c.ClassifierRule{}, false, err
	}
	rule := c.ClassifierRule{
		Tag: f.Tag, Model: f.Model, Positives: len(ex.Positives), Negatives: len(ex.Negatives),
		Version: Version, FittedAt: f.At,
	}
	r := newRivalry(f.Tag, ex.Rivals)
	var k calibration
	var err error
	switch {
	case len(ex.Positives) >= MinPositives && linearReady(len(ex.Positives), len(ex.Negatives)):
		rule.Kind = c.RuleLinear
		rule.Weights, rule.Bias, k, err = fitLinear(ctx, ex, r)
	case len(ex.Positives) >= MinPositives:
		rule.Kind = c.RuleCentroid
		rule.Weights, k = fitCentroid(ex, r)
	case len(ex.Phrase) > 0:
		rule.Kind = c.RulePhrase
		rule.Weights, _ = vectors.Normalised(ex.Phrase)
		rule.CalibA, rule.CalibB = f.Scale.Logit, f.Scale.Bias
	default:
		return c.ClassifierRule{}, false, nil
	}
	if err != nil || rule.Weights == nil {
		return c.ClassifierRule{}, false, err
	}
	if rule.Kind != c.RulePhrase {
		rule.CalibA, rule.CalibB = k.a, k.b
		rule = r.fold(rule, k.w)
	}
	return rule, true, nil
}

// linearReady says whether there are negatives enough for the linear rule.
func linearReady(positives, negatives int) bool {
	return negatives >= MinNegatives && negatives*NegativeShare >= positives
}

// Score is the rule's probability for a unit vector of its model.
func Score(r c.ClassifierRule, v []float32) float64 {
	return sigmoid(Logit(r, v))
}

// Logit is the rule's log-odds for a unit vector of its model: what Score
// turns into a probability, and what a medium brings to the media's
// softmax.
func Logit(r c.ClassifierRule, v []float32) float64 {
	return r.CalibA*(dot(r.Weights, v)+r.Bias) + r.CalibB
}

// fitCentroid is the positives' normalised mean, calibrated by Platt
// scaling (ADR 0047 §8): each positive's cosine to the mean of the others
// as the positive class, the rejections' and the background's cosines to
// the mean as the negative one, the background at BackgroundWeight; for a
// medium, in its rivals' softmax, the background split by its phrase.
func fitCentroid(ex Examples, r rivalry) ([]float32, calibration) {
	dim := len(ex.Positives[0])
	sum := sumOf(ex.Positives, dim)
	centre, _ := vectors.Normalised(sum)
	samples := make([]sample, 0, len(ex.Positives)+len(ex.Negatives)+len(ex.Background))
	for _, p := range ex.Positives {
		addScaled(sum, p, -1)
		if others, ok := vectors.Normalised(sum); ok {
			samples = append(samples, r.sample(p, dot(others, p), true))
		}
		addScaled(sum, p, 1)
	}
	for _, v := range ex.Negatives {
		samples = append(samples, r.sample(v, dot(centre, v), false))
	}
	for _, v := range ex.Background {
		samples = append(samples, r.backgroundSample(v, dot(centre, v)))
	}
	return centre, platt(samples, r.learnsPhrase())
}
