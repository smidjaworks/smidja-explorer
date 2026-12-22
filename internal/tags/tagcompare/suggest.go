package tagcompare

import (
	"encoding/json"

	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

// Rules are the merge's rules for one tagger alone (rule 4): the merge's
// thresholds, and only that tagger counted, at its own trust.
func Rules(base merge.Rules, info c.ModelInfo) merge.Rules {
	r := base
	r.Models = []merge.ModelTrust{{Producer: info.Producer, Model: info.ID, Trust: info.Trust, Vocabulary: info.Vocabulary}}
	return r
}

// Suggested are the known tags a tagger's evidence of a file would have
// suggested: the merge of that evidence alone, as if the owner had
// answered nothing, so the answers can be checked against it.
func Suggested(evidence []c.Evidence, v *merge.Vocabulary, r merge.Rules) []c.TagID {
	res := merge.Merge(c.MergeInput{Evidence: evidence}, v, r)
	out := make([]c.TagID, 0, len(res.Assignments))
	for _, a := range res.Assignments {
		out = append(out, a.Tag)
	}
	return out
}

// Knowing is what a tagger knows of the library's tags: each of its labels
// read through the merge as if it scored them all, and the kinds its
// namespaces give. A tagger without labels knows everything.
func Knowing(info c.ModelInfo, v *merge.Vocabulary, base merge.Rules) Tagger {
	labels := info.Vocabulary.Labels
	if len(labels) == 0 {
		return Tagger{}
	}
	all := c.LabelScores{Labels: make([]int32, len(labels)), Scores: make([]uint16, len(labels))}
	for i := range labels {
		all.Labels[i], all.Scores[i] = int32(i), 1000
	}
	payload, _ := json.Marshal(all)
	e := c.Evidence{Producer: info.Producer, Model: info.ID, Kind: c.EvidenceLabelScores, Payload: payload}
	t := Tagger{Knows: map[c.TagID]bool{}, Gives: givenKinds(info.Vocabulary)}
	for _, cand := range merge.Candidates([]c.Evidence{e}, v, Rules(base, info)) {
		if cand.Tag != 0 {
			t.Knows[cand.Tag] = true
		}
	}
	return t
}

// givenKinds are the kinds a vocabulary's labels give: each namespace's
// kind, series for a label with series; a namespace of no kind gives them
// all (nil).
func givenKinds(v c.Vocabulary) map[c.TagType]bool {
	out := map[c.TagType]bool{}
	for _, l := range v.Labels {
		kind, ok := v.Namespaces[l.NS]
		switch {
		case isIgnored(v, l.NS):
		case !ok || kind == "":
			return nil
		default:
			out[kind] = true
		}
		if len(l.Series) > 0 {
			out[c.TagSeries] = true
		}
	}
	return out
}

func isIgnored(v c.Vocabulary, ns string) bool {
	for _, n := range v.Ignored {
		if n == ns {
			return true
		}
	}
	return false
}
