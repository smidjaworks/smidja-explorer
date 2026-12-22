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
	// Phrases are the text vectors of the tag's description, one a phrase;
	// none when it has none.
	Phrases [][]float32
	// Ready is the rule ready made for the tag; nil for none.
	Ready *Ready
	// Trained is a medium's part of the model's trained rule, which then
	// stands in for its phrase and for its rivals; nil for none.
	Trained *TrainedClass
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

// Fit fits a tag's rule (ADR 0044) by the last of the methods its examples
// are enough for: linear with enough negatives, a centroid from MinPositives
// positives, without them the ready-made rule or the phrases; ok is false
// for a tag none of them takes, which is not scored. It stops with ctx's error when ctx ends.
func Fit(ctx context.Context, f Fitting, ex Examples) (c.ClassifierRule, bool, error) {
	if err := ctx.Err(); err != nil {
		return c.ClassifierRule{}, false, err
	}
	rule := c.ClassifierRule{
		Tag: f.Tag, Model: f.Model, Positives: len(ex.Positives), Negatives: len(ex.Negatives),
		Version: Version, FittedAt: f.At,
	}
	fits := false
	for i := len(methods) - 1; i >= 0 && !fits; i-- {
		if fits = methods[i].takes(ex); fits {
			rule.Kind = methods[i].kind
			if err := methods[i].fit(ctx, f, ex, &rule); err != nil {
				return c.ClassifierRule{}, false, err
			}
		}
	}
	if rule.Weights == nil {
		return c.ClassifierRule{}, false, nil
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
	return methodOf(r.Kind).logit(r, v)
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
