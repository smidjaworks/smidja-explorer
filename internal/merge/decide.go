package merge

import (
	"cmp"
	"slices"

	c "reflib/internal/contracts"
)

// Merge is the merge of one file: its suggestions and review items, from
// its evidence, the vocabulary and the rules (ADR 0045 §1, §2). A tag the
// owner confirmed or rejected on the file gets nothing, nor does a
// single-valued kind (medium) with a confirmed tag, nor a tag for other
// files than the file is (ADR 0053).
func Merge(in c.MergeInput, v *Vocabulary, r Rules) c.MergeResult {
	out := c.MergeResult{Assignments: []c.TagAssignment{}, Review: []c.ReviewItem{}}
	cands := forKind(open(candidates(in.Evidence, in.Decided, v, r), in.Decided, v, r), in.Kind, v)
	var known []Candidate
	for _, cand := range cands {
		if cand.Tag == 0 {
			out.Review = append(out.Review, newName(cand))
		} else {
			known = append(known, cand)
		}
	}
	known, conflicts := settleSingle(known, r)
	out.Review = append(out.Review, conflicts...)
	for _, cand := range known {
		if cand.Confidence >= r.Suggest {
			out.Assignments = append(out.Assignments, cand.assignment())
		} else {
			out.Review = append(out.Review, unsure(cand))
		}
	}
	slices.SortFunc(out.Assignments, func(a, b c.TagAssignment) int { return cmp.Compare(a.Tag, b.Tag) })
	slices.SortFunc(out.Review, func(a, b c.ReviewItem) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Key, b.Key))
	})
	return out
}

// open keeps the candidates the merge may propose: at least the unsure
// threshold, not decided by the owner, not of a single-valued kind the
// owner confirmed a tag of.
func open(cands []Candidate, decided []c.TagAssignment, v *Vocabulary, r Rules) []Candidate {
	owned := map[c.TagID]bool{}
	fixed := map[c.TagType]bool{}
	for _, a := range decided {
		owned[a.Tag] = true
		if t, ok := v.Tag(a.Tag); ok && a.State == c.TagConfirmed && singleValued[t.Type] {
			fixed[t.Type] = true
		}
	}
	return slices.DeleteFunc(cands, func(cand Candidate) bool {
		return cand.Confidence < r.Unsure || owned[cand.Tag] || fixed[cand.Type]
	})
}

// settleSingle keeps one candidate of each single-valued kind: the best,
// unless the runner-up reaches the conflict threshold; then the kind is a
// conflict of every candidate and none is kept. cands are sorted, the most
// confident first.
func settleSingle(cands []Candidate, r Rules) (kept []Candidate, conflicts []c.ReviewItem) {
	byKind := map[c.TagType][]Candidate{}
	for _, cand := range cands {
		if singleValued[cand.Type] {
			byKind[cand.Type] = append(byKind[cand.Type], cand)
		}
	}
	for _, cand := range cands {
		same := byKind[cand.Type]
		switch {
		case !singleValued[cand.Type]:
			kept = append(kept, cand)
		case len(same) > 1 && same[1].Confidence >= r.Conflict:
			if cand.Tag == same[0].Tag {
				conflicts = append(conflicts, conflict(same))
			}
		case cand.Tag == same[0].Tag:
			kept = append(kept, cand)
		}
	}
	return kept, conflicts
}

// conflict is the review item of a single-valued kind's candidates.
func conflict(same []Candidate) c.ReviewItem {
	item := c.ReviewItem{Kind: c.ReviewConflict, Type: same[0].Type, Score: float32(same[0].Confidence)}
	tags := make([]c.TagID, len(same))
	for i, cand := range same {
		tags[i] = cand.Tag
		item.Candidates = append(item.Candidates, cand.assignment())
	}
	slices.Sort(tags)
	item.Key = c.ReviewKey(tags)
	return item
}

// unsure is the review item of a candidate under the suggestion threshold.
func unsure(cand Candidate) c.ReviewItem {
	return c.ReviewItem{
		Kind: c.ReviewUnsure, Type: cand.Type, Key: c.ReviewKey([]c.TagID{cand.Tag}),
		Score: float32(cand.Confidence), Candidates: []c.TagAssignment{cand.assignment()},
	}
}

// newName is the review item of a name no tag or alias of its kind has: a
// proposed tag of the stated or guessed kind, a character with its series.
func newName(cand Candidate) c.ReviewItem {
	a := cand.assignment()
	a.State = ""
	return c.ReviewItem{
		Kind: c.ReviewUnresolved, Type: cand.Type, Key: cand.Key, Score: float32(cand.Confidence),
		Candidates: []c.TagAssignment{a}, Raw: cand.Raw, KindSource: cand.KindSource,
		Proposed: &c.Tag{Type: cand.Type, Name: cand.Name, Series: cand.Series},
	}
}

// forKind drops the known tags that are not for a file of this kind: a
// tag for images on a video, a tag for videos on an image (ADR 0053).
func forKind(cands []Candidate, kind c.MediaKind, v *Vocabulary) []Candidate {
	return slices.DeleteFunc(cands, func(cand Candidate) bool {
		t, ok := v.Tag(cand.Tag)
		return cand.Tag != 0 && ok && !t.Media.Fits(kind)
	})
}
