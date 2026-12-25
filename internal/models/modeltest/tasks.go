package modeltest

import (
	"context"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

// The description model's other tasks (ADR 0012 step 3, 0036): a fake
// resolver and a fake matcher, and the conformance tests every resolver
// and matcher passes.

// FakeResolver is a resolver that chooses each leftover's first candidate,
// none for one without; a key in No is answered none.
type FakeResolver struct {
	info c.ModelInfo
	// No are the keys answered none.
	No map[string]bool
	// Fail is the error of an input, by its first leftover's key.
	Fail map[string]error
	// Err fails every batch when set: the server is down.
	Err error

	batches [][]c.ResolveInput
}

var _ c.LeftoverResolver = (*FakeResolver)(nil)

// NewFakeResolver is a fake resolver of info.
func NewFakeResolver(info c.ModelInfo) *FakeResolver {
	return &FakeResolver{info: info, No: map[string]bool{}, Fail: map[string]error{}}
}

func (f *FakeResolver) Info() c.ModelInfo { return f.info }

// Batches are the batches answered so far.
func (f *FakeResolver) Batches() [][]c.ResolveInput { return slices.Clone(f.batches) }

func (f *FakeResolver) Resolve(ctx context.Context, in []c.ResolveInput) ([]c.ResolveResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if f.Err != nil {
		return nil, f.Err
	}
	f.batches = append(f.batches, slices.Clone(in))
	out := make([]c.ResolveResult, len(in))
	for i, input := range in {
		out[i] = c.ResolveResult{File: input.File, Answers: []c.LeftoverAnswer{}}
		if len(input.Leftovers) > 0 && f.Fail[input.Leftovers[0].Key] != nil {
			out[i].Err = f.Fail[input.Leftovers[0].Key]
			continue
		}
		for _, l := range input.Leftovers {
			a := c.LeftoverAnswer{Key: l.Key}
			if len(l.Candidates) > 0 && !f.No[l.Key] {
				a.Tag = l.Candidates[0].ID
			}
			out[i].Answers = append(out[i].Answers, a)
		}
	}
	return out, nil
}

// FakeMatcher is a matcher on which every tag applies but those in No;
// an image that is not there fails alone.
type FakeMatcher struct {
	fake
	// No are the tags that do not apply.
	No map[c.TagID]bool
	// Err fails every batch when set: the server is down.
	Err error
}

var _ c.Matcher = (*FakeMatcher)(nil)

// NewFakeMatcher is a fake matcher of info.
func NewFakeMatcher(info c.ModelInfo) *FakeMatcher {
	return &FakeMatcher{fake: fake{info: info, Fail: map[string]error{}}, No: map[c.TagID]bool{}}
}

func (f *FakeMatcher) Match(ctx context.Context, in []c.MatchInput) ([]c.MatchResult, error) {
	if f.Err != nil && ctx.Err() == nil {
		return nil, f.Err
	}
	inputs := make([]c.Input, len(in))
	for i, m := range in {
		inputs[i] = m.Input
	}
	next := 0 // answer calls one for each input in order, skipping a bad one
	applies, errs, err := answer(ctx, &f.fake, inputs, func(input c.Input, _ string) []c.TagID {
		for next < len(in) && in[next].View.ImagePath != input.View.ImagePath {
			next++
		}
		out := []c.TagID{}
		if next < len(in) {
			for _, tc := range in[next].Tags {
				if !f.No[tc.Tag] {
					out = append(out, tc.Tag)
				}
			}
			next++ // the next input may be of the same image
		}
		return out
	})
	if err != nil {
		return nil, err
	}
	out := make([]c.MatchResult, len(in))
	for i, m := range in {
		out[i] = c.MatchResult{File: m.File, Ref: m.View.Ref, Applies: applies[i], Err: errs[i]}
	}
	return out, nil
}

// CheckTags are the tags RunMatcher asks about on each image.
var CheckTags = []c.TagCheck{
	{Tag: 7, Name: "rim light", Description: "A bright edge of light along the outline of the subject."},
	{Tag: 9, Name: "red", Description: "Mostly red."},
}

// RunMatcher runs the conformance tests of a matcher: runModel's, with
// CheckTags asked on each image and the answers only among them, and an
// image with nothing to check answered without a tag.
func RunMatcher(t *testing.T, newMatcher func() c.Matcher) {
	withTags := func(in []c.Input) []c.MatchInput {
		out := make([]c.MatchInput, len(in))
		for i, input := range in {
			out[i] = c.MatchInput{Input: input, Tags: CheckTags}
		}
		return out
	}
	runModel(t, c.ProducerMatcher, func() model[c.MatchResult] {
		m := newMatcher()
		return model[c.MatchResult]{info: m.Info(), run: func(ctx context.Context, in []c.Input) ([]c.MatchResult, error) {
			return m.Match(ctx, withTags(in))
		}}
	}, func(r c.MatchResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err },
		func(t *testing.T, i int, r c.MatchResult, _ c.ModelInfo) {
			for _, tag := range r.Applies {
				if !slices.ContainsFunc(CheckTags, func(tc c.TagCheck) bool { return tc.Tag == tag }) {
					t.Errorf("input %d: tag %d was not asked about", i, tag)
				}
			}
		})
	t.Run("NothingToCheck", func(t *testing.T) {
		m := newMatcher()
		in := withTags(Inputs(t, m.Info(), false)[:1])
		in[0].Tags = nil
		res, err := m.Match(context.Background(), in)
		if err != nil || len(res) != 1 || res[0].Err != nil || len(res[0].Applies) != 0 {
			t.Errorf("an image with no tags: %+v, %v", res, err)
		}
	})
}

// ResolveInputs are three files' leftovers: one with candidates, one with
// none, one with two leftovers; with bad, a leftover holding Refuse comes
// second, file 4.
func ResolveInputs(bad bool) []c.ResolveInput {
	rim := c.Tag{ID: 7, Type: c.TagGeneral, Name: "rim light"}
	back := c.Tag{ID: 8, Type: c.TagGeneral, Name: "backlighting"}
	in := []c.ResolveInput{
		{File: 1, Leftovers: []c.Leftover{{Key: "rim lighting", Name: "rim lighting", Kind: c.TagGeneral, Candidates: []c.Tag{rim, back}}}},
		{File: 2, Leftovers: []c.Leftover{{Key: "xyz", Name: "xyz", Kind: c.TagGeneral}}},
		{File: 3, Leftovers: []c.Leftover{
			{Key: "back light", Name: "back light", Kind: c.TagGeneral, Candidates: []c.Tag{back}},
			{Key: "rim", Name: "rim", Kind: c.TagGeneral, Candidates: []c.Tag{rim}},
		}, Captions: []c.Caption{{Text: "A fox lit from behind."}}},
	}
	if bad {
		refused := c.ResolveInput{File: 4, Leftovers: []c.Leftover{{Key: Refuse, Name: Refuse, Kind: c.TagGeneral, Candidates: []c.Tag{rim}}}}
		in = slices.Insert(in, BadIndex, refused)
	}
	return in
}

// RunResolver runs the conformance tests of a resolver: its Info; one
// result per input in order, an answer per leftover in its order, each
// one of its candidates or none; a leftover without candidates answered
// none; a bad input failing alone; a cancelled context stopping before
// the batch; an empty batch answered with nothing.
func RunResolver(t *testing.T, newResolver func() c.LeftoverResolver) {
	t.Run("Info", func(t *testing.T) { checkInfo(t, newResolver().Info(), c.ProducerResolver) })
	t.Run("AnAnswerPerLeftoverFromItsCandidates", func(t *testing.T) {
		in := ResolveInputs(false)
		res, err := newResolver().Resolve(context.Background(), in)
		if err != nil || len(res) != len(in) {
			t.Fatalf("%d results, %v", len(res), err)
		}
		for i, r := range res {
			checkAnswers(t, in[i], r)
		}
	})
	t.Run("ABadInputFailsAlone", func(t *testing.T) {
		in := ResolveInputs(true)
		res, err := newResolver().Resolve(context.Background(), in)
		if err != nil || len(res) != len(in) {
			t.Fatalf("%d results, %v", len(res), err)
		}
		for i, r := range res {
			if (i == BadIndex) != (r.Err != nil) || r.File != in[i].File {
				t.Errorf("result %d: file %d, %v", i, r.File, r.Err)
			}
		}
	})
	t.Run("ACancelledContextStops", func(t *testing.T) {
		res, err := newResolver().Resolve(cancelled(), ResolveInputs(false))
		checkCancelled(t, len(res), err)
	})
	t.Run("AnEmptyBatch", func(t *testing.T) {
		res, err := newResolver().Resolve(context.Background(), nil)
		if err != nil || len(res) != 0 {
			t.Errorf("an empty batch: %d results, %v", len(res), err)
		}
	})
}

// checkAnswers checks one file's answers: of its file, one per leftover
// in order, each a candidate or none.
func checkAnswers(t *testing.T, in c.ResolveInput, r c.ResolveResult) {
	t.Helper()
	if r.File != in.File || r.Err != nil || len(r.Answers) != len(in.Leftovers) {
		t.Fatalf("file %d: %+v", in.File, r)
	}
	for j, a := range r.Answers {
		l := in.Leftovers[j]
		ok := a.Tag == 0 || slices.ContainsFunc(l.Candidates, func(t c.Tag) bool { return t.ID == a.Tag })
		if a.Key != l.Key || !ok {
			t.Errorf("file %d, leftover %q: %+v", in.File, l.Key, a)
		}
		if len(l.Candidates) == 0 && a.Tag != 0 {
			t.Errorf("file %d: a tag for %q, which has no candidates", in.File, l.Key)
		}
	}
}
