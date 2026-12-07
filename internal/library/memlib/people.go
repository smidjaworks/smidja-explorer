package memlib

import (
	"slices"

	c "reflib/internal/contracts"
)

// A person searched by name (board 159, ADR 0065 §7), as the SQLite store
// reads it: a file is the person's when one of the tags is confirmed on
// it, or suggested with the match by face among the producers.

// people says the file is each person the query asks for, none it leaves
// out, and has a Not sure item by face of FaceUnsure when it names some.
// The lock is held.
func (l *Library) people(f c.FileID, q c.Query) bool {
	for _, set := range q.People {
		if !l.isPerson(f, set) {
			return false
		}
	}
	if len(q.NoPeople) > 0 && l.isPerson(f, q.NoPeople) {
		return false
	}
	return len(q.FaceUnsure) == 0 || l.unsureByFace(f, q.FaceUnsure)
}

// isPerson says one of the tags is confirmed on the file, or suggested by
// the match by face.
func (l *Library) isPerson(f c.FileID, tags []c.TagID) bool {
	for _, t := range tags {
		a, ok := l.assigned[f][t]
		if ok && (a.State == c.TagConfirmed || (a.State == c.TagSuggested && byFace(a.Producers))) {
			return true
		}
	}
	return false
}

// byFace says the match by face is among the producers.
func byFace(producers []string) bool { return slices.Contains(producers, c.ProducerFaceMatch) }

// unsureByFace says the file has a Not sure item of one of the tags that
// the match by face supports.
func (l *Library) unsureByFace(f c.FileID, tags []c.TagID) bool {
	for _, r := range l.reviews {
		t, ok := unsureTag(r)
		if ok && r.File == f && slices.Contains(tags, t) && byFace(c.ItemProducers(r.Candidates)) {
			return true
		}
	}
	return false
}

// personScores are the scores Best match sorts a person's files by: those
// with a tag of the first person confirmed above the others, then by the
// confidence of its suggestion. The lock is held.
func (l *Library) personScores(hits []*c.File, people [][]c.TagID) map[c.FileID]float64 {
	out := map[c.FileID]float64{}
	if len(people) == 0 {
		return out
	}
	for _, f := range hits {
		score, best := 0.0, float32(0)
		for _, t := range people[0] {
			a, ok := l.assigned[f.ID][t]
			switch {
			case !ok:
			case a.State == c.TagConfirmed:
				score = 2
			case a.State == c.TagSuggested:
				best = max(best, a.Confidence)
			}
		}
		out[f.ID] = score + float64(best)
	}
	return out
}
