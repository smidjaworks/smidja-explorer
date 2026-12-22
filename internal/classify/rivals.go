package classify

import (
	"math"

	c "reflib/internal/contracts"
)

// rivalry is how a medium's example rule is fitted among the media (ADR
// 0047 §8). The media compete in one softmax, so the examples adjust the
// medium's phrase logit, not replace it, and Platt scaling fits the
// medium's share of that softmax, not its probability alone: each sample's
// logit is offset by the other media's phrase logits' log-sum-exp less its
// own phrase logit, and the rule keeps its phrase folded in (fold), at a
// weight learned next to the examples (platt), so a noisy description
// holds back less of what they teach. What the examples add to the phrase
// is learned; what they leave out the phrase still says. And a broad
// medium's background is full of its own images, which as negatives would
// pull its calibration far down, so a background vector counts as of the
// medium by the phrases' share on it (a soft sample). The zero value is a
// tag that is not a medium: no offset, the background all weak negatives.
// The phrase rules are rules of words, linear every one, which fold needs.
type rivalry struct {
	others []c.ClassifierRule
	own    *c.ClassifierRule
	medium bool
	// trained is the medium's part of the trained rule, in the phrases'
	// place (ADR 0085); nil for the phrases.
	trained *TrainedClass
}

// newRivalry is the tag's rivalry among the media's phrase rules, its own
// among them when it has one, or by the trained rule; neither is a tag that
// is not a medium.
func newRivalry(tag c.TagID, ex Examples) rivalry {
	if ex.Trained != nil {
		return rivalry{medium: true, trained: ex.Trained}
	}
	phrases := ex.Rivals
	r := rivalry{medium: phrases != nil}
	for i, p := range phrases {
		if p.Tag == tag {
			r.own = &phrases[i]
		} else {
			r.others = append(r.others, p)
		}
	}
	return r
}

// parts are what the examples' logit meets at v: offset, the other
// media's log-sum-exp logit (0 without them, a medium alone facing its own
// sigmoid's rest) less the medium's own phrase logit, and that phrase
// logit (0 without one), whose weight Platt scaling learns (learnsPhrase).
func (r rivalry) parts(v []float32) (offset, phrase float64) {
	if !r.medium {
		return 0, 0
	}
	if r.trained != nil {
		if r.trained.Class < 0 {
			return 0, 0 // the trained classes make up the whole beside it
		}
		p := r.trained.Rule.head.score(v).p[r.trained.Class]
		return logRest(p) - p, p
	}
	if r.own != nil {
		phrase = linearLogit(*r.own, v)
	}
	return logSumExp(r.others, v) - phrase, phrase
}

// learnsPhrase says whether the rule has a phrase, or a class of the
// trained rule, of its own to weigh
// next to its examples.
func (r rivalry) learnsPhrase() bool {
	return r.own != nil || r.trained != nil && r.trained.Class >= 0
}

// sample is an example's score at v as a Platt sample: a confirm (pos) or
// a rejection, at full weight.
func (r rivalry) sample(v []float32, score float64, pos bool) sample {
	offset, phrase := r.parts(v)
	return sample{score: score, pos: pos, weight: 1, offset: offset, phrase: phrase}
}

// backgroundSample is a background vector's score at v as a Platt sample.
// A tag's background is weak negatives at BackgroundWeight. A medium with
// a phrase counts it as of the medium by the phrase's share on it (soft),
// so the background keeps the library's share of the medium and its fit
// starts from the phrase; Platt scaling takes that share at the phrase's
// fitted weight.
func (r rivalry) backgroundSample(v []float32, score float64) sample {
	offset, phrase := r.parts(v)
	return sample{score: score, weight: BackgroundWeight, offset: offset, phrase: phrase, soft: r.learnsPhrase()}
}

// logSumExp is log Σ e^logit of the rules at v; 0 for none.
func logSumExp(rules []c.ClassifierRule, v []float32) float64 {
	if len(rules) == 0 {
		return 0
	}
	z := make([]float64, len(rules))
	most := math.Inf(-1)
	for i, o := range rules {
		z[i] = linearLogit(o, v)
		most = max(most, z[i])
	}
	sum := 0.0
	for _, x := range z {
		sum += math.Exp(x - most)
	}
	return most + math.Log(sum)
}

// fold puts the medium's phrase logit, at the weight Platt scaling gave
// it, into the rule: the rule's logit becomes the weighted phrase's plus
// the examples', one linear function of the vector, so it is stored and
// scored as any rule.
func (r rivalry) fold(rule c.ClassifierRule, phraseWeight float64) c.ClassifierRule {
	if r.trained != nil && r.trained.Class >= 0 {
		return taught(rule, phraseWeight, *r.trained)
	}
	if r.own == nil {
		return rule
	}
	own := *r.own
	scale := phraseWeight * own.CalibA
	w := make([]float32, len(rule.Weights))
	for i := range w {
		w[i] = float32(rule.CalibA*float64(rule.Weights[i]) + scale*float64(own.Weights[i]))
	}
	rule.CalibB += rule.CalibA*rule.Bias + scale*own.Bias + phraseWeight*own.CalibB
	rule.Weights, rule.Bias, rule.CalibA = w, 0, 1
	return rule
}
