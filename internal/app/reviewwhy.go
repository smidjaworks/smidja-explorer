package app

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/conv"
	"reflib/internal/merge"
	"reflib/internal/tags/tagkey"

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
	rules   map[ruleRef]c.ClassifierRule // the classifier's rules behind its pieces, and the match by face's
	rows    []c.Evidence                 // the file's evidence, for the face behind a match by face
	series  func(key string) []string    // the series a tagger proposes for a new character
}

// ruleRef names a classifier rule: its tag and embedding model.
type ruleRef struct {
	tag   c.TagID
	model string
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
	e := explained{
		byTag: map[c.TagID]merge.Candidate{}, byKey: map[string]merge.Candidate{},
		series: s.core.seriesProposer(),
	}
	if len(inputs) == 1 {
		e.rows = inputs[0].Evidence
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
	e.rules, err = classifierRulesOf(ctx, s.core.Lib, e.all)
	return e, storeError(err, errFileUnknown())
}

// ruled says whether a producer's evidence is a fitted rule's: the
// classifier's, or the match by face's.
func ruled(producer string) bool {
	return producer == c.ProducerClassifier || producer == c.ProducerFaceMatch
}

// classifierRulesOf are the rules of the models the candidates' pieces
// of a rule name (an embedding model, a face recogniser), by tag and
// model.
func classifierRulesOf(ctx context.Context, lib c.ClassifierStore, cands []merge.Candidate) (map[ruleRef]c.ClassifierRule, error) {
	out := map[ruleRef]c.ClassifierRule{}
	read := map[string]bool{}
	for _, cand := range cands {
		for _, p := range cand.Pieces {
			_, model, ok := classify.ParseEvidenceModel(p.Model)
			if !ruled(p.Producer) || !ok || read[model] {
				continue
			}
			read[model] = true
			rules, err := lib.ClassifierRules(ctx, model)
			if err != nil {
				return nil, err
			}
			for _, r := range rules {
				out[ruleRef{r.Tag, model}] = r
			}
		}
	}
	return out, nil
}

// reviewIgnored is the kind of the entry of an ignored name on a file.
const reviewIgnored = "ignored"

// ignoredEntry is a name of the file's evidence the merge drops as
// ignored, with its evidence.
func (e explained) ignoredEntry(cand merge.Candidate) api.ReviewEntry {
	return api.ReviewEntry{
		Kind: reviewIgnored, Key: cand.Key, Type: string(cand.Type), Name: cand.Name,
		Candidates: []api.Candidate{{Evidence: e.evidence(0, cand.Pieces)}}, Disagreed: []api.Candidate{},
		Series: []string{},
	}
}

// suggestion is a suggested tag with its evidence.
func (e explained) suggestion(a c.TagAssignment) api.ReviewEntry {
	cand := e.byTag[a.Tag]
	return api.ReviewEntry{
		Kind: string(c.ReviewSuggested), Key: c.ReviewKey([]c.TagID{a.Tag}), Type: string(cand.Type),
		Score: share(float64(a.Confidence)), Candidates: []api.Candidate{e.tagCandidate(a)},
		Disagreed: e.disagreed(a.Tag, cand.Type), Series: []string{},
	}
}

// item is a review item with the evidence of its candidates.
func (e explained) item(item c.ReviewItem) api.ReviewEntry {
	out := api.ReviewEntry{
		Kind: string(item.Kind), Key: item.Key, Item: int64(item.ID), Type: string(item.Type),
		Score: share(float64(item.Score)), Candidates: []api.Candidate{}, Disagreed: []api.Candidate{},
		Series: []string{},
	}
	if item.Proposed != nil {
		out.Name = item.Proposed.Name
	}
	if item.Kind == c.ReviewUnresolved {
		cand := e.byKey[item.Key]
		out.Candidates = append(out.Candidates, api.Candidate{Score: out.Score, Evidence: e.evidence(0, cand.Pieces)})
		if item.Type == c.TagCharacter {
			out.Series = e.series(item.Key)
		}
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
func (e explained) tagCandidate(a c.TagAssignment) api.Candidate {
	return api.Candidate{Tag: int64(a.Tag), Score: share(float64(a.Confidence)), Evidence: e.evidence(a.Tag, e.byTag[a.Tag].Pieces)}
}

// disagreed are the other candidates of a single-valued kind: the rows
// that disagreed with the one proposed.
func (e explained) disagreed(tag c.TagID, kind c.TagType) []api.Candidate {
	out := []api.Candidate{}
	if !merge.SingleValued(kind) {
		return out
	}
	for _, cand := range e.all {
		if cand.Tag != 0 && cand.Tag != tag && cand.Type == kind {
			out = append(out, api.Candidate{Tag: int64(cand.Tag), Score: share(cand.Confidence), Evidence: e.evidence(cand.Tag, cand.Pieces)})
		}
	}
	return out
}

// evidence is the pieces behind a candidate of the tag (0 for a new name),
// a model's with its ID and own score, the classifier's with its rule,
// the match by face's with its rule and the box of the face.
func (e explained) evidence(tag c.TagID, pieces []merge.Piece) []api.Evidence {
	return conv.Map(pieces, func(p merge.Piece) api.Evidence {
		out := api.Evidence{
			Producer: p.Producer, Format: p.Format, From: p.From, Text: p.Text, Score: share(p.P),
			Model: p.Model, Raw: share(p.Raw), Source: p.Source,
		}
		if kind, model, ok := classify.ParseEvidenceModel(p.Model); ok && ruled(p.Producer) {
			r := e.rules[ruleRef{tag, model}]
			out.Model, out.Rule, out.Positives, out.Negatives = model, string(kind), r.Positives, r.Negatives
			if p.Producer == c.ProducerFaceMatch {
				out.Face = api.FaceBox(classify.MatchedFaces(e.rows, model)[tag].Box)
			}
		}
		if p.Producer == c.ProducerCaptionMatch {
			out.Model = captionMatchModel(p.Model) // the text model's ID; "" for the words
		}
		return out
	})
}

// seriesProposer gives, for a new character name's key, the series the
// active taggers' labels give it; none when no label has the name.
func (k *Core) seriesProposer() func(key string) []string {
	var index map[string][]string
	return func(key string) []string {
		if index == nil {
			index = k.taggerSeries()
		}
		return append([]string{}, index[key]...)
	}
}

// taggerSeries is every active tagger's labels with a series, by the key
// of the label's name.
func (k *Core) taggerSeries() map[string][]string {
	out := map[string][]string{}
	if k.Models == nil {
		return out
	}
	for _, role := range k.Models.Registry().Taggers(c.KindImage) {
		for _, l := range role.Info().Vocabulary.Labels {
			key := tagkey.Alias(l.Name)
			for _, s := range l.Series {
				if !slices.Contains(out[key], s) {
					out[key] = append(out[key], s)
				}
			}
		}
	}
	return out
}
