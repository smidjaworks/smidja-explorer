package classify

import (
	"encoding/json"
	"maps"
	"math"
	"slices"

	c "reflib/internal/contracts"
)

// Rewrite is how a file's classifier evidence changes: the rows to put
// and the models (EvidenceModel) whose row goes, as it names no tag now.
type Rewrite struct {
	Put  []c.Evidence
	Drop []string
}

// Empty says whether nothing changes.
func (r Rewrite) Empty() bool { return len(r.Put) == 0 && len(r.Drop) == 0 }

// Update is how a file's classifier evidence on an embedding model
// changes when the rules of some tags scored it again: their entries are
// taken out of the stored rows (have, the file's evidence of any
// producer), and the hits put in, one row per rule kind. redone says which
// tags were scored again; nil is every tag.
func Update(have []c.Evidence, file c.FileID, embedding string, hits []Hit, redone func(c.TagID) bool) Rewrite {
	var out Rewrite
	for _, kind := range Kinds {
		model := EvidenceModel(kind, embedding)
		old, had := storedScores(have, model)
		next := map[c.TagID]stored{}
		for tag, s := range old {
			if redone != nil && !redone(tag) {
				next[tag] = s
			}
		}
		for _, h := range hits {
			if h.Kind == kind {
				next[h.Tag] = stored{thousandths(h.P), thousandths(h.Least)}
			}
		}
		switch {
		case maps.Equal(old, next):
		case len(next) == 0 && had:
			out.Drop = append(out.Drop, model)
		case len(next) > 0:
			out.Put = append(out.Put, row(file, model, next))
		}
	}
	return out
}

// StoredScores reads the tag_scores row a producer wrote for a file with a
// model; stored is false when it has none. A row that cannot be read has
// no scores and is stored all the same, so the next update writes or
// drops it.
func StoredScores(have []c.Evidence, producer, model string) (scores c.TagScores, stored bool) {
	for _, e := range have {
		if e.Producer != producer || e.Model != model || e.Kind != c.EvidenceTagScores {
			continue
		}
		var ts c.TagScores
		if json.Unmarshal(e.Payload, &ts) != nil || len(ts.Tags) != len(ts.Scores) {
			return c.TagScores{}, true
		}
		return ts, true
	}
	return c.TagScores{}, false
}

// storedScores reads the file's row of the model; stored is false when it
// has none.
func storedScores(have []c.Evidence, model string) (map[c.TagID]stored, bool) {
	ts, had := StoredScores(have, c.ProducerClassifier, model)
	out := map[c.TagID]stored{}
	for i, tag := range ts.Tags {
		s := stored{p: ts.Scores[i]}
		if len(ts.Least) == len(ts.Tags) {
			s.least = ts.Least[i]
		}
		out[tag] = s
	}
	return out, had
}

// stored is a hit as the evidence keeps it, in thousandths.
type stored struct{ p, least uint16 }

// row is the evidence row of a model's scores, by tag ID.
func row(file c.FileID, model string, scores map[c.TagID]stored) c.Evidence {
	ts := c.TagScores{Tags: slices.Sorted(maps.Keys(scores))}
	for _, tag := range ts.Tags {
		ts.Scores = append(ts.Scores, scores[tag].p)
		ts.Least = append(ts.Least, scores[tag].least)
	}
	if !slices.ContainsFunc(ts.Least, func(l uint16) bool { return l > 0 }) {
		ts.Least = nil
	}
	payload, _ := json.Marshal(ts) // a struct of slices of numbers always marshals
	return c.Evidence{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerClassifier,
		Model: model, Kind: c.EvidenceTagScores, Payload: payload,
	}
}

// thousandths is a probability as the evidence keeps it.
func thousandths(p float64) uint16 {
	return uint16(math.Round(min(max(p, 0), 1) * 1000))
}
