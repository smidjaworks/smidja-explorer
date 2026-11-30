package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

// Why a file has what waits on it (ADR 0045 §7): the merge's candidates,
// worked out again from the stored evidence when shown.

// explained is a file's candidates by tag and by the key of a new name.
type explained struct {
	all     []merge.Candidate
	ignored []merge.Candidate // the names the merge drops as ignored
	byTag   map[c.TagID]merge.Candidate
	byKey   map[string]merge.Candidate
}

// explain works out the candidates of a file's evidence.
func (s *ReviewService) explain(ctx context.Context, file c.FileID) (explained, error) {
	inputs, err := s.core.Lib.MergeInputs(ctx, []c.FileID{file})
	if err != nil {
		return explained{}, storeError(err, errFileUnknown())
	}
	v, err := readVocabulary(ctx, s.core.Lib)
	if err != nil {
		return explained{}, tagError(err)
	}
	e := explained{byTag: map[c.TagID]merge.Candidate{}, byKey: map[string]merge.Candidate{}}
	if len(inputs) == 1 {
		e.all = merge.Candidates(inputs[0].Evidence, v, s.core.mergeRules())
		e.ignored = merge.Ignored(inputs[0].Evidence, v, s.core.mergeRules())
	}
	for _, cand := range e.all {
		if cand.Tag != 0 {
			e.byTag[cand.Tag] = cand
		} else {
			e.byKey[cand.Key] = cand
		}
	}
	return e, nil
}

// reviewIgnored is the kind of the entry of an ignored name on a file.
const reviewIgnored = "ignored"

// ignoredEntry is a name of the file's evidence the merge drops as
// ignored, with its evidence.
func ignoredEntry(cand merge.Candidate) api.ReviewEntryDTO {
	return api.ReviewEntryDTO{
		Kind: reviewIgnored, Key: cand.Key, Type: string(cand.Type), Name: cand.Name,
		Candidates: []api.CandidateDTO{{Evidence: evidenceDTOs(cand.Pieces)}}, Disagreed: []api.CandidateDTO{},
	}
}

// suggestion is a suggested tag with its evidence.
func (e explained) suggestion(a c.TagAssignment) api.ReviewEntryDTO {
	cand := e.byTag[a.Tag]
	return api.ReviewEntryDTO{
		Kind: string(c.ReviewSuggested), Key: c.ReviewKey([]c.TagID{a.Tag}), Type: string(cand.Type),
		Score: share(float64(a.Confidence)), Candidates: []api.CandidateDTO{e.tagCandidate(a)},
		Disagreed: e.disagreed(a.Tag, cand.Type),
	}
}

// item is a review item with the evidence of its candidates.
func (e explained) item(item c.ReviewItem) api.ReviewEntryDTO {
	out := api.ReviewEntryDTO{
		Kind: string(item.Kind), Key: item.Key, Item: int64(item.ID), Type: string(item.Type),
		Score: share(float64(item.Score)), Candidates: []api.CandidateDTO{}, Disagreed: []api.CandidateDTO{},
	}
	if item.Proposed != nil {
		out.Name = item.Proposed.Name
	}
	if item.Kind == c.ReviewUnresolved {
		cand := e.byKey[item.Key]
		out.Candidates = append(out.Candidates, api.CandidateDTO{Score: out.Score, Evidence: evidenceDTOs(cand.Pieces)})
		return out
	}
	for _, a := range item.Candidates {
		out.Candidates = append(out.Candidates, e.tagCandidate(a))
	}
	if item.Kind == c.ReviewUnsure && len(item.Candidates) == 1 {
		out.Disagreed = e.disagreed(item.Candidates[0].Tag, item.Type)
	}
	return out
}

// tagCandidate is a tag with its confidence and the evidence for it.
func (e explained) tagCandidate(a c.TagAssignment) api.CandidateDTO {
	return api.CandidateDTO{Tag: int64(a.Tag), Score: share(float64(a.Confidence)), Evidence: evidenceDTOs(e.byTag[a.Tag].Pieces)}
}

// disagreed are the other candidates of a single-valued kind: the rows
// that disagreed with the one proposed.
func (e explained) disagreed(tag c.TagID, kind c.TagType) []api.CandidateDTO {
	out := []api.CandidateDTO{}
	if !merge.SingleValued(kind) {
		return out
	}
	for _, cand := range e.all {
		if cand.Tag != 0 && cand.Tag != tag && cand.Type == kind {
			out = append(out, api.CandidateDTO{Tag: int64(cand.Tag), Score: share(cand.Confidence), Evidence: evidenceDTOs(cand.Pieces)})
		}
	}
	return out
}

func evidenceDTOs(pieces []merge.Piece) []api.EvidenceDTO {
	return mapSlice(pieces, func(p merge.Piece) api.EvidenceDTO {
		return api.EvidenceDTO{Producer: p.Producer, Format: p.Format, From: p.From, Text: p.Text, Score: share(p.P)}
	})
}
