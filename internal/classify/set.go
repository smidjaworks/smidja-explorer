package classify

import (
	"math"
	"slices"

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
	// heads are the trained rules the set's media share, one but while two
	// versions meet; parts each rule's part of one, of a medium's alone.
	heads []head
	parts []setPart
	// untold are the classes of the first head that no rule of the set
	// speaks for: a tag deleted. Their share stays theirs.
	untold []int
}

// setPart is a rule's part of the set's head at its index, -1 for none.
type setPart struct {
	trainedPart
	head int
}

// NewSet is a set of the rules, medium saying which tags are media.
func NewSet(rules []c.ClassifierRule, medium func(c.TagID) bool) Set {
	s := Set{Rules: rules, medium: make([]bool, len(rules)), logit: make([]func(c.ClassifierRule, []float32) float64, len(rules))}
	for i, r := range rules {
		s.medium[i] = medium(r.Tag)
		s.logit[i] = methodOf(r.Kind).logit
	}
	s.share()
	return s
}

// share finds the media's trained parts, each pack read once.
func (s *Set) share() {
	s.parts = make([]setPart, len(s.Rules))
	var packs [][]float32
	told := map[int]bool{}
	for i, r := range s.Rules {
		s.parts[i].head = -1
		t, ok := partOf(r)
		if !ok || !s.medium[i] {
			continue
		}
		at := slices.IndexFunc(packs, func(p []float32) bool { return slices.Equal(p, t.pack) })
		if at < 0 {
			h, _ := unpack(t.pack)
			at, packs, s.heads = len(packs), append(packs, t.pack), append(s.heads, h)
		}
		s.parts[i] = setPart{trainedPart: t, head: at}
		told[t.class] = told[t.class] || at == 0
	}
	if len(s.heads) > 0 {
		for k := range s.heads[0].classes {
			if !told[k] {
				s.untold = append(s.untold, k)
			}
		}
	}
}

// Hit is a tag a file's evidence names, with the rule's kind and its
// probability.
type Hit struct {
	Tag  c.TagID
	Kind c.RuleKind
	P    float64
	// Least is, of a trained rule, the lesser probability of its two ways
	// to score, which a rule of the owner's may ask of too (board 263); 0
	// for any other.
	Least float64
}

// Probabilities writes each rule's probability for a unit vector into p,
// one per rule.
func (s Set) Probabilities(v []float32, p []float64) { s.score(v, p, nil) }

// score is Probabilities with each trained rule's Least into least, when
// there is room for it.
func (s Set) score(v []float32, p, least []float64) {
	outs := make([]outcome, len(s.heads))
	for i, h := range s.heads {
		outs[i] = h.score(v)
	}
	most, media := math.Inf(-1), 0
	for i, r := range s.Rules {
		if s.medium[i] {
			p[i] = s.mediumLogit(i, v, outs)
			most = max(most, p[i])
			media++
			continue
		}
		p[i] = sigmoid(s.logit[i](r, v))
	}
	s.leasts(outs, least)
	if media == 1 && len(outs) == 0 {
		s.alone(p)
		return
	}
	sum := 0.0
	for _, k := range s.untold {
		sum += math.Exp(outs[0].p[k] - most)
	}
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

// mediumLogit is a medium's logit in the media's softmax.
func (s Set) mediumLogit(i int, v []float32, outs []outcome) float64 {
	if part := s.parts[i]; part.head >= 0 {
		return part.logit(s.Rules[i], v, outs[part.head].p[part.class])
	}
	return s.logit[i](s.Rules[i], v)
}

// leasts writes each trained rule's lesser probability, 0 for the others.
func (s Set) leasts(outs []outcome, least []float64) {
	for i := range least {
		least[i] = 0
		if part := s.parts[i]; part.head >= 0 && part.examples == nil {
			least[i] = outs[part.head].least[part.class]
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
func (s Set) Hits(p []float64, out []Hit) []Hit { return s.hits(p, make([]float64, len(p)), out) }

// hits is Hits with the trained rules' lesser probabilities.
func (s Set) hits(p, least []float64, out []Hit) []Hit {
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
		out = append(out, Hit{Tag: s.Rules[top].Tag, Kind: s.Rules[top].Kind, P: p[top], Least: least[top]})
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
