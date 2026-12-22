package merge

import (
	"slices"

	c "reflib/internal/contracts"
)

// Automatic is what the owner's rules put on a file (ADR 0085): the tags the
// classifier is at least as sure of as their rule asks, by its own
// probability before the merge's trust, which says how far evidence counts
// beside other evidence, not how often it is right. Only what the merge
// would propose is put on, so a tag the owner answered for is not, nor one
// for other files; and of a single-valued kind nothing is, when anything
// else speaks for another tag of it.
func Automatic(in c.MergeInput, v *Vocabulary, r Rules, rules []c.AutoRule) []c.TagAssignment {
	sure := passing(in.Evidence, r, rules)
	if len(sure) == 0 {
		return nil
	}
	cands := forKind(open(candidates(in.Evidence, in.Decided, v, r), in.Decided, v, r), in.Kind, v)
	var out []c.TagAssignment
	for _, cand := range cands {
		p, ok := sure[cand.Tag]
		if !ok || disputed(cand, cands) {
			continue
		}
		a := cand.assignment()
		a.File, a.State, a.Confidence = in.File, c.TagConfirmed, float32(p)
		out = append(out, a)
	}
	return out
}

// passing are the tags whose rule is on and whose best probability by the
// classifier reaches it, with that probability; of a rule that is Sure, each
// way of a trained rule has to reach AutoSureLeast too.
func passing(evidence []c.Evidence, r Rules, rules []c.AutoRule) map[c.TagID]float64 {
	if !slices.ContainsFunc(rules, func(a c.AutoRule) bool { return a.On }) {
		return nil
	}
	best := map[c.TagID]observation{}
	for _, e := range evidence {
		if e.Producer != c.ProducerClassifier {
			continue
		}
		for _, o := range modelTags(e, r) {
			if o.Raw > best[o.tag].Raw {
				best[o.tag] = o
			}
		}
	}
	out := map[c.TagID]float64{}
	for _, a := range rules {
		o, ok := best[a.Tag]
		if !ok || !a.On || o.Raw < float64(a.Percent)/100 {
			continue
		}
		if a.Sure && o.Least > 0 && o.Least < c.AutoSureLeast/100. {
			continue
		}
		out[a.Tag] = o.Raw
	}
	return out
}

// disputed says whether another candidate of a single-valued kind stands
// beside this one.
func disputed(cand Candidate, cands []Candidate) bool {
	return singleValued[cand.Type] && slices.ContainsFunc(cands, func(o Candidate) bool {
		return o.Type == cand.Type && o.id() != cand.id()
	})
}
