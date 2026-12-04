package classify

// A model's scale fitted on the owner's answers (ADR 0036, board 134): the
// tags a text model's match suggested from a description, confirmed or
// rejected, each with its cosine, give the sigmoid that says how likely
// such a cosine is right, in place of the catalogue's scale or the bare
// cosine.

// The least answers, and of each kind, a scale is fitted on.
const (
	MinScaleAnswers = 50
	MinScaleEach    = 5
)

// Answer is one of the owner's answers on a match: its cosine and whether
// the tag was confirmed.
type Answer struct {
	Cosine float64
	Yes    bool
}

// FitScale is the Scale whose Estimate best predicts the answers (Platt
// scaling, the classes' targets pulled in by their counts); false with
// fewer than MinScaleAnswers, fewer than MinScaleEach of either kind, or a
// fit that does not rise with the cosine, which no scale should do.
func FitScale(answers []Answer) (Scale, bool) {
	if len(answers) < MinScaleAnswers {
		return Scale{}, false
	}
	samples := make([]sample, len(answers))
	yes := 0
	for i, a := range answers {
		samples[i] = sample{score: a.Cosine, pos: a.Yes, weight: 1}
		if a.Yes {
			yes++
		}
	}
	if yes < MinScaleEach || len(answers)-yes < MinScaleEach {
		return Scale{}, false
	}
	k := plattAt(samples, 1)
	if k.a <= 0 {
		return Scale{}, false
	}
	return Scale{Logit: k.a, Bias: k.b}, true
}
