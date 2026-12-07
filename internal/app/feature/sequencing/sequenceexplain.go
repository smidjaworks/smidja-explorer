package sequencing

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/sequences"

	c "reflib/internal/contracts"
)

// The owner's own questions to the sequence finder (ADR 0061 §2, boards
// 126 to 128): a look at one folder at the lower confidence, why two
// pictures are or are not a sequence, and the sequences a picture could
// be added to.

// explainMost is how many pictures Explain reads: each with the next.
const explainMost = c.MaxSequenceSteps

// LookHere looks at a library folder again at the table's Candidate: what
// it finds below sure is suggested as Maybe.
func (s *SequenceService) LookHere(dir int64) (api.SequenceLook, error) {
	if s.core.Sequences == nil {
		return api.SequenceLook{}, nil
	}
	suggested, maybe, err := s.core.Sequences.Look(context.Background(), c.DirID(dir))
	if err != nil {
		return api.SequenceLook{}, apierr.Store(err, apierr.FileUnknown())
	}
	return api.SequenceLook{Suggested: suggested, Maybe: maybe}, nil
}

// Explain says what the rules read between each of the pictures and the
// next, in the order given.
func (s *SequenceService) Explain(files []int64) (api.SequenceExplain, error) {
	ctx := context.Background()
	ids := conv.Typed[c.FileID](files)
	if len(ids) < 2 || len(ids) > explainMost {
		return api.SequenceExplain{}, apierr.New(api.APIInvalid, api.ReasonSequenceBad, "Choose 2 to 50 pictures", nil)
	}
	rules := s.core.sequenceRules()
	w := rules.InUse()
	pics, err := s.core.sequencePicturesOf(ctx, ids)
	if err != nil {
		return api.SequenceExplain{}, apierr.Store(err, apierr.FileUnknown())
	}
	rows, err := s.core.Rows(ctx, ids)
	if err != nil {
		return api.SequenceExplain{}, err
	}
	byID := conv.Keyed(rows, func(r api.FileRow) c.FileID { return c.FileID(r.ID) })
	stored, err := s.core.Lib.Files(ctx, ids)
	if err != nil {
		return api.SequenceExplain{}, apierr.Store(err, apierr.FileUnknown())
	}
	dirs := map[c.FileID]c.DirID{}
	for _, f := range stored {
		dirs[f.ID] = f.Dir
	}
	out := api.SequenceExplain{Pairs: []api.SequencePair{}, Sure: w.Sure, Candidate: w.Candidate, Fitted: w != sequences.Default}
	for i := range ids[1:] {
		a, b := ids[i], ids[i+1]
		pa, okA := pics[a]
		pb, okB := pics[b]
		pair := api.SequencePair{A: byID[a], B: byID[b], Clues: []api.SequenceClue{}, Cosine: -1, Layout: -1, Palette: -1, Gap: -1}
		if !okA || !okB || dirs[a] != dirs[b] {
			pair.Never = api.NeverFolders
		} else {
			pair = explainPair(pair, rules.Explain(pa, pb), w)
		}
		out.Pairs = append(out.Pairs, pair)
	}
	return out, nil
}

// explainPair fills a pair with what the rules read of it: each clue
// with its weight and part, the sum, the confidence, and why it is never
// one when a hard rule says so.
func explainPair(p api.SequencePair, r sequences.PairRecord, w sequences.Weights) api.SequencePair {
	p.Bias, p.Total = w.Bias, w.Bias
	for i, v := range r.Features {
		part := w.W[i] * v
		p.Clues = append(p.Clues, api.SequenceClue{Code: sequences.FeatureNames[i], Value: v, Weight: w.W[i], Part: part})
		p.Total += part
	}
	p.Cosine, p.Layout, p.Palette, p.Gap = r.Cosine, r.Layout, r.Palette, r.Gap
	switch {
	case r.Copy:
		p.Never = api.NeverCopy
	case r.Generic && r.Features[sequences.FeaturePost] == 0:
		p.Never = api.NeverGeneric
	}
	var f sequences.Features
	copy(f[:], r.Features)
	p.Confidence = w.Score(f)
	p.Linked = p.Never == "" && p.Confidence >= w.Sure
	return p
}

// InFolder lists the sequences with a step in the file's folder, by name;
// the maybes are left out, as everywhere but the Sequences tab.
func (s *SequenceService) InFolder(file int64) ([]api.SequenceBrief, error) {
	ctx := context.Background()
	got, err := s.core.Lib.Files(ctx, []c.FileID{c.FileID(file)})
	if err != nil || len(got) == 0 {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	seqs, err := s.core.Lib.SequencesIn(ctx, got[0].Dir)
	if err != nil {
		return nil, sequenceError(err)
	}
	out := make([]api.SequenceBrief, 0, len(seqs))
	for _, q := range seqs {
		if q.State == c.SequenceSuggested && q.Maybe {
			continue
		}
		out = append(out, api.SequenceBrief{ID: int64(q.ID), Name: q.Name, State: string(q.State), Steps: len(q.Steps)})
	}
	slices.SortFunc(out, func(a, b api.SequenceBrief) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}
