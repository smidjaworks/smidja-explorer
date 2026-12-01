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
// own phrase logit, and the rule keeps its phrase folded in (fold). What
// the examples add to the phrase is learned; what they leave out the phrase
// still says. And a broad medium's background is full of its own images,
// which as negatives would pull its calibration far down, so a background
// vector counts as a negative by its chance of not being of the medium by
// the phrases, and as a positive by the rest. The zero value is a tag
// that is not a medium: no offset, the background all weak negatives.
type rivalry struct {
	others []c.ClassifierRule
	own    *c.ClassifierRule
	medium bool
}

// newRivalry is the tag's rivalry among the media's phrase rules, its own
// among them when it has one; nil phrases is a tag that is not a medium.
func newRivalry(tag c.TagID, phrases []c.ClassifierRule) rivalry {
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

// offset is what the examples' logit meets at v: the other media's
// log-sum-exp logit (0 without them, a medium alone facing its own
// sigmoid's rest), less the medium's own phrase logit.
func (r rivalry) offset(v []float32) float64 {
	if !r.medium {
		return 0
	}
	out := logSumExp(r.others, v)
	if r.own != nil {
		out -= Logit(*r.own, v)
	}
	return out
}

// logSumExp is log Σ e^logit of the rules at v; 0 for none.
func logSumExp(rules []c.ClassifierRule, v []float32) float64 {
	if len(rules) == 0 {
		return 0
	}
	z := make([]float64, len(rules))
	most := math.Inf(-1)
	for i, o := range rules {
		z[i] = Logit(o, v)
		most = max(most, z[i])
	}
	sum := 0.0
	for _, x := range z {
		sum += math.Exp(x - most)
	}
	return most + math.Log(sum)
}

// background is a background vector's offset and its weights as a
// negative and as a positive. A tag's background is weak negatives at
// BackgroundWeight; a medium with a phrase splits that weight by the
// phrases' chance of the vector being of it, sigmoid(−offset), so the
// background keeps the library's share of the medium and its fit starts
// from the phrase.
func (r rivalry) background(v []float32) (offset, neg, pos float64) {
	offset = r.offset(v)
	if r.own == nil {
		return offset, BackgroundWeight, 0
	}
	pos = BackgroundWeight * sigmoid(-offset)
	return offset, BackgroundWeight - pos, pos
}

// fold puts the medium's phrase logit into the rule: the rule's logit
// becomes the phrase's plus the examples', one linear function of the
// vector, so it is stored and scored as any rule.
func (r rivalry) fold(rule c.ClassifierRule) c.ClassifierRule {
	if r.own == nil {
		return rule
	}
	own := *r.own
	w := make([]float32, len(rule.Weights))
	for i := range w {
		w[i] = float32(rule.CalibA*float64(rule.Weights[i]) + own.CalibA*float64(own.Weights[i]))
	}
	rule.CalibB += rule.CalibA*rule.Bias + own.CalibA*own.Bias + own.CalibB
	rule.Weights, rule.Bias, rule.CalibA = w, 0, 1
	return rule
}
