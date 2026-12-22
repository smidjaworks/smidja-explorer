package classify

import (
	"math"

	c "reflib/internal/contracts"
)

// Set is the rules scored together. The medium tags' rules compete (ADR
// 0047 §8): each medium gives its share of one softmax over the media's
// logits, a phrase rule's the model's own (scale times cosine, plus bias),
// an example rule's its Platt logit, which Fit calibrated in that softmax
// against the other media's phrases (Examples.Rivals). A medium alone has
// its own sigmoid. Every other rule scores alone.
type Set struct {
	Rules  []c.ClassifierRule
	medium []bool
	logit  []func(c.ClassifierRule, []float32) float64
}

// NewSet is a set of the rules, medium saying which tags are media.
func NewSet(rules []c.ClassifierRule, medium func(c.TagID) bool) Set {
	s := Set{Rules: rules, medium: make([]bool, len(rules)), logit: make([]func(c.ClassifierRule, []float32) float64, len(rules))}
	for i, r := range rules {
		s.medium[i] = medium(r.Tag)
		s.logit[i] = methodOf(r.Kind).logit
	}
	return s
}

// Hit is a tag a file's evidence names, with the rule's kind and its
// probability.
type Hit struct {
	Tag  c.TagID
	Kind c.RuleKind
	P    float64
}

// Probabilities writes each rule's probability for a unit vector into p,
// one per rule.
func (s Set) Probabilities(v []float32, p []float64) {
	most, media := math.Inf(-1), 0
	for i, r := range s.Rules {
		if s.medium[i] {
			p[i] = s.logit[i](r, v)
			most = max(most, p[i])
			media++
			continue
		}
		p[i] = sigmoid(s.logit[i](r, v))
	}
	if media == 1 {
		s.alone(p)
		return
	}
	sum := 0.0
	for i := range s.Rules {
		if s.medium[i] {
			p[i] = math.Exp(p[i] - most)
			sum += p[i]
		}
	}
	for i := range s.Rules {
		if s.medium[i] {
			p[i] /= sum
		}
	}
}

// alone turns the logit of the set's one medium into its sigmoid.
func (s Set) alone(p []float64) {
	for i := range s.Rules {
		if s.medium[i] {
			p[i] = sigmoid(p[i])
		}
	}
}

// Hits are what the probabilities write as evidence: each rule's from its
// kind's floor, and of the media only the one ranked first.
func (s Set) Hits(p []float64, out []Hit) []Hit {
	top := -1
	for i, r := range s.Rules {
		switch {
		case s.medium[i]:
			if top < 0 || p[i] > p[top] {
				top = i
			}
		case p[i] >= Floor(r.Kind):
			out = append(out, Hit{Tag: r.Tag, Kind: r.Kind, P: p[i]})
		}
	}
	if top >= 0 && p[top] >= Floor(s.Rules[top].Kind) {
		out = append(out, Hit{Tag: s.Rules[top].Tag, Kind: s.Rules[top].Kind, P: p[top]})
	}
	return out
}

// Index is the place of the tag's rule in the set, or -1.
func (s Set) Index(tag c.TagID) int {
	for i, r := range s.Rules {
		if r.Tag == tag {
			return i
		}
	}
	return -1
}
