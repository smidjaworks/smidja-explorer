package classify

import (
	"math"

	c "reflib/internal/contracts"
)

// Set is the rules scored together. The medium tags' rules compete (ADR
// 0047 §8): a medium's phrase rule gives its share of a softmax, across
// the media's phrase rules, of the model's scale times its cosine; a
// medium with an example rule gives that rule's probability in place of
// its share. Every other rule scores alone.
type Set struct {
	Rules  []c.ClassifierRule
	medium []bool
}

// NewSet is a set of the rules, medium saying which tags are media.
func NewSet(rules []c.ClassifierRule, medium func(c.TagID) bool) Set {
	s := Set{Rules: rules, medium: make([]bool, len(rules))}
	for i, r := range rules {
		s.medium[i] = medium(r.Tag)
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
	most := math.Inf(-1)
	for i, r := range s.Rules {
		if s.softmax(i) {
			p[i] = r.CalibA * (dot(r.Weights, v) + r.Bias)
			most = max(most, p[i])
			continue
		}
		p[i] = Score(r, v)
	}
	sum := 0.0
	for i := range s.Rules {
		if s.softmax(i) {
			p[i] = math.Exp(p[i] - most)
			sum += p[i]
		}
	}
	for i := range s.Rules {
		if s.softmax(i) {
			p[i] /= sum
		}
	}
}

// softmax says whether rule i takes part in the media's softmax.
func (s Set) softmax(i int) bool { return s.medium[i] && s.Rules[i].Kind == c.RulePhrase }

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
