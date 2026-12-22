package merge

import (
	"encoding/json"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// The models' evidence (ADR 0047 §3, §8): a tagger's label_scores, indexes
// into its labels, or raw_tags from a tagger without labels, and the
// classifier's raw tags. Each counts only while its model is counted, at
// that model's trust times the score.

// modelProducers are the producers whose evidence is a model's, read with
// the model's trust from Rules.Models.
var modelProducers = map[string]bool{c.ProducerTagger: true, c.ProducerClassifier: true, c.ProducerFaceMatch: true}

// seriesShare is what a character's series gets of the character's score:
// PixAI names a character's series in its labels file, not as a tag.
const seriesShare = 0.9

// modelTags are the tags of one row of a model's evidence, nothing when
// the model is not counted.
func modelTags(e c.Evidence, r Rules) []observation {
	m, ok := r.model(e.Producer, e.Model)
	if !ok {
		return nil
	}
	switch e.Kind {
	case c.EvidenceLabelScores:
		return labelTags(e, m)
	case c.EvidenceTagScores:
		return tagScores(e, m)
	case c.EvidenceRawTags:
		var tags []c.RawTag
		if json.Unmarshal(e.Payload, &tags) != nil {
			return nil
		}
		var out []observation
		for _, t := range tags {
			out = m.observe(out, e, t, "")
		}
		return out
	}
	return nil
}

// labelTags reads label_scores: each label's name and namespace at its
// score, and a character's series as a series at seriesShare of it. An
// index outside the labels is passed over.
func labelTags(e c.Evidence, m ModelTrust) []observation {
	var ls c.LabelScores
	if json.Unmarshal(e.Payload, &ls) != nil || len(ls.Scores) != len(ls.Labels) {
		return nil
	}
	labels := m.Vocabulary.Labels
	var out []observation
	for i, idx := range ls.Labels {
		if idx < 0 || int(idx) >= len(labels) {
			continue
		}
		l, score := labels[idx], float32(ls.Scores[i])/1000
		if o, ok := m.observation(e, c.RawTag{Text: l.Name, Namespace: l.NS, Score: score}, ""); ok {
			o.Series = l.Series
			out = append(out, o)
		}
		for _, s := range l.Series {
			out = m.observe(out, e, c.RawTag{Text: s, Namespace: "copyright", Score: score * seriesShare}, c.TagSeries)
		}
	}
	return out
}

// observe adds a model's raw tag, unless its namespace is ignored. Its kind
// is the one given, or the one the model's vocabulary gives its namespace,
// stated (ADR 0049 §5); a namespace the vocabulary does not name leaves the
// name bare.
func (m ModelTrust) observe(out []observation, e c.Evidence, t c.RawTag, kind c.TagType) []observation {
	if o, ok := m.observation(e, t, kind); ok {
		out = append(out, o)
	}
	return out
}

// observation is a model's raw tag as observe reads it; false when its
// namespace is ignored.
func (m ModelTrust) observation(e c.Evidence, t c.RawTag, kind c.TagType) (observation, bool) {
	ns := strings.ToLower(t.Namespace)
	if slices.Contains(m.Vocabulary.Ignored, ns) {
		return observation{}, false
	}
	if kind == "" {
		kind = m.Vocabulary.Namespaces[ns]
	}
	return observation{
		Piece: Piece{
			Producer: e.Producer, Model: e.Model, From: FromTag, Text: t.Text,
			P: m.Trust * float64(t.Score), Raw: float64(t.Score), Stated: kind,
		},
		kind: kind, raw: t,
	}, true
}

// tagScores reads the classifier's tag_scores: the library's tags by ID,
// each at its score.
func tagScores(e c.Evidence, m ModelTrust) []observation {
	var ts c.TagScores
	if json.Unmarshal(e.Payload, &ts) != nil || len(ts.Scores) != len(ts.Tags) {
		return nil
	}
	out := make([]observation, 0, len(ts.Tags))
	for i, tag := range ts.Tags {
		score := float64(ts.Scores[i]) / 1000
		o := observation{
			Piece: Piece{Producer: e.Producer, Model: e.Model, From: FromTag, P: m.Trust * score, Raw: score},
			tag:   tag,
		}
		if len(ts.Least) == len(ts.Tags) {
			o.Least = float64(ts.Least[i]) / 1000
		}
		out = append(out, o)
	}
	return out
}
