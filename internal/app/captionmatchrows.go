package app

import (
	"bytes"
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"time"

	"reflib/internal/tagtext"

	c "reflib/internal/contracts"
)

// One file's caption_match evidence (board 111): a row of the tags nearest
// its description by the text model's vectors, "vectors:" and the model,
// and a row of the tags whose words it has, "words". Each entry is a tag,
// its score in thousandths and the hash of the tag's description.

// captionMatchModel is the text model of a caption_match row's model, ""
// for the words' row.
func captionMatchModel(model string) string {
	id, _ := strings.CutPrefix(model, c.CaptionMatchVectors)
	if model == c.CaptionMatchWords {
		return ""
	}
	return id
}

// fileMatch is a file's description, as the text model read it and as
// its words.
type fileMatch struct {
	file  c.FileID
	model string
	vec   []float32
	text  string
}

// scoreEntry is a tag's entry in a row.
type scoreEntry struct {
	score uint16
	desc  uint32
}

// rows are the file's rows to put and the rows to drop: the rows of the
// two kinds made again, the entries of the tags not redone kept; a row of
// another text model dropped. A row that does not change is left.
func (f fileMatch) rows(have []c.Evidence, tags *matchTags, pool []c.TagVector, m CaptionModel, redone func(c.TagID) bool) ([]c.Evidence, []c.EvidenceDrop) {
	vectorModel := c.CaptionMatchVectors + f.model
	var put []c.Evidence
	var drop []c.EvidenceDrop
	for _, e := range have {
		if e.Producer == c.ProducerCaptionMatch && e.Model != vectorModel && e.Model != c.CaptionMatchWords {
			drop = append(drop, c.EvidenceDrop{File: f.file, Producer: e.Producer, Model: e.Model})
		}
	}
	fresh := map[string]map[c.TagID]scoreEntry{
		vectorModel:         f.vectorEntries(tags, pool, m),
		c.CaptionMatchWords: f.wordEntries(tags, redone),
	}
	for _, model := range []string{vectorModel, c.CaptionMatchWords} {
		old, stored := storedEntries(have, model)
		next := keptEntries(old, tags, redone)
		maps.Copy(next, fresh[model])
		if model == vectorModel {
			next = best(next, captionMatchKeep)
		}
		p, d := f.change(model, old, stored, next)
		put, drop = append(put, p...), append(drop, d...)
	}
	return put, drop
}

// vectorEntries are the tags of the pool nearest the description, at
// least c.CaptionMatchFloor by the model's estimate.
func (f fileMatch) vectorEntries(tags *matchTags, pool []c.TagVector, m CaptionModel) map[c.TagID]scoreEntry {
	out := map[c.TagID]scoreEntry{}
	if f.vec == nil {
		return out
	}
	for _, s := range tagtext.Rank(f.vec, pool, captionMatchKeep, c.CaptionMatchFloor, m.estimate) {
		out[s.Tag] = scoreEntry{score: thousandths(float32(s.Estimate)), desc: tags.descs[s.Tag]}
	}
	return out
}

// wordEntries are the tags redone whose words the description has.
func (f fileMatch) wordEntries(tags *matchTags, redone func(c.TagID) bool) map[c.TagID]scoreEntry {
	out := map[c.TagID]scoreEntry{}
	if strings.TrimSpace(f.text) == "" {
		return out
	}
	for _, tag := range tags.words.Tags(f.text) {
		if redone == nil || redone(tag) {
			out[tag] = scoreEntry{score: 1000, desc: tags.descs[tag]}
		}
	}
	return out
}

// storedEntries reads the file's row of the model; stored is false when it
// has none.
func storedEntries(have []c.Evidence, model string) (map[c.TagID]scoreEntry, bool) {
	out := map[c.TagID]scoreEntry{}
	for _, e := range have {
		if e.Producer != c.ProducerCaptionMatch || e.Model != model || e.Kind != c.EvidenceTagScores {
			continue
		}
		var ts c.TagScores
		if json.Unmarshal(e.Payload, &ts) == nil && len(ts.Tags) == len(ts.Scores) && len(ts.Descs) == len(ts.Tags) {
			for i, tag := range ts.Tags {
				out[tag] = scoreEntry{score: ts.Scores[i], desc: ts.Descs[i]}
			}
		}
		return out, true
	}
	return out, false
}

// keptEntries are the old entries of the tags still matched and not
// redone: every tag redone for nil keeps none.
func keptEntries(old map[c.TagID]scoreEntry, tags *matchTags, redone func(c.TagID) bool) map[c.TagID]scoreEntry {
	out := map[c.TagID]scoreEntry{}
	if redone == nil {
		return out
	}
	for tag, e := range old {
		if _, still := tags.hashes[tag]; still && !redone(tag) {
			out[tag] = e
		}
	}
	return out
}

// best are the n entries of the highest score, the lower ID first of two alike.
func best(entries map[c.TagID]scoreEntry, n int) map[c.TagID]scoreEntry {
	if len(entries) <= n {
		return entries
	}
	ids := slices.Collect(maps.Keys(entries))
	slices.SortFunc(ids, func(a, b c.TagID) int {
		return cmp.Or(cmp.Compare(entries[b].score, entries[a].score), cmp.Compare(a, b))
	})
	out := make(map[c.TagID]scoreEntry, n)
	for _, id := range ids[:n] {
		out[id] = entries[id]
	}
	return out
}

// change is how a row goes from old to next: put when it differs, dropped
// when it empties, nothing when it is the same.
func (f fileMatch) change(model string, old map[c.TagID]scoreEntry, stored bool, next map[c.TagID]scoreEntry) ([]c.Evidence, []c.EvidenceDrop) {
	switch {
	case len(next) == 0 && stored:
		return nil, []c.EvidenceDrop{{File: f.file, Producer: c.ProducerCaptionMatch, Model: model}}
	case len(next) == 0, stored && bytes.Equal(entriesPayload(old), entriesPayload(next)):
		return nil, nil
	}
	return []c.Evidence{{
		File: f.file, View: c.ViewRef{Kind: c.ViewText}, Producer: c.ProducerCaptionMatch, Model: model,
		Kind: c.EvidenceTagScores, Payload: entriesPayload(next), CreatedAt: time.Now(),
	}}, nil
}

// entriesPayload is a row's TagScores, by tag ID.
func entriesPayload(entries map[c.TagID]scoreEntry) json.RawMessage {
	ts := c.TagScores{Tags: slices.Sorted(maps.Keys(entries))}
	for _, tag := range ts.Tags {
		ts.Scores, ts.Descs = append(ts.Scores, entries[tag].score), append(ts.Descs, entries[tag].desc)
	}
	return mustJSON(ts)
}
