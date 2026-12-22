package app

import (
	"cmp"
	"context"
	"errors"
	"math"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

// The owner's rules that put a tag on by themselves (ADR 0085, board 262),
// as the tag manager calls them; merge.go carries them out.

const (
	stepTakeBack = "tag.takeBack"

	autoRunsShown  = 20
	autoSampleFew  = 6
	autoSampleMost = 1000
	// autoWouldChunk is how many files are merged between two looks at
	// whether the caller still waits.
	autoWouldChunk = 256
)

// AutoRules lists the owner's rules.
func (s *TagService) AutoRules() ([]api.AutoRule, error) {
	rules, err := s.core.Lib.AutoRules(context.Background())
	return conv.Map(rules, func(r c.AutoRule) api.AutoRule {
		return api.AutoRule{Tag: int64(r.Tag), Percent: r.Percent, On: r.On, Sure: r.Sure}
	}), storeError(err, errTagUnknown())
}

// SetAutoRule stores a tag's rule and has it carried out.
func (s *TagService) SetAutoRule(rule api.AutoRule) error {
	err := s.core.Lib.PutAutoRule(context.Background(), c.AutoRule{Tag: c.TagID(rule.Tag), Percent: rule.Percent, On: rule.On, Sure: rule.Sure})
	if errors.Is(err, c.ErrBadAutoRule) {
		return fail(api.APIInvalid, "", err.Error(), nil)
	}
	if err != nil {
		return tagError(err)
	}
	s.core.MergeDue()
	return nil
}

// AutoRuns lists the runs of a tag's rule with files left.
func (s *TagService) AutoRuns(tag int64) ([]api.AutoRun, error) {
	runs, err := s.core.Lib.AutoRuns(context.Background(), c.TagID(tag), autoRunsShown, s.core.Nsfw())
	return conv.Map(runs, func(r c.AutoRun) api.AutoRun {
		return api.AutoRun{AtMs: r.At.UnixMilli(), Files: r.Files}
	}), storeError(err, errTagUnknown())
}

// TakeBackAutoRun takes a run's tags off again, as one step.
func (s *TagService) TakeBackAutoRun(tag, atMs int64) error {
	ctx, id, at := context.Background(), c.TagID(tag), time.UnixMilli(atMs)
	runs, err := s.core.Lib.AutoRuns(ctx, id, -1, s.core.Nsfw())
	if err != nil {
		return tagError(err)
	}
	i := slices.IndexFunc(runs, func(r c.AutoRun) bool { return r.At.Equal(at) })
	if i < 0 {
		return nil // nothing of it is left: no step
	}
	var files []c.FileID
	err = s.core.InStep(ctx, s.core.tagStep(ctx, stepTakeBack, runs[i].Files, tagArg{api.ValueTag, id}), func(step c.StepID) error {
		files, err = s.core.Lib.TakeBackAutoRun(ctx, step, id, at)
		return tagError(err)
	})
	if err != nil {
		return err
	}
	s.core.TagsChanged.Add(conv.Plain(files)...)
	s.core.nsfwTagged(ctx, id)
	s.core.MergeDue()
	return nil
}

// AutoWould says what a rule of the tag would do now.
func (s *TagService) AutoWould(ctx context.Context, tag int64, percent int, sure bool, limit int) (api.AutoWould, error) {
	t, err := s.core.knownTag(ctx, tag)
	if err != nil {
		return api.AutoWould{}, err
	}
	would, err := s.core.autoWould(ctx, t.ID, sure)
	if err != nil {
		return api.AutoWould{}, storeError(err, errTagUnknown())
	}
	out := api.AutoWould{Counts: countsFrom(would)}
	out.Files, out.Scores, err = s.core.autoSample(ctx, would, percent, conv.Limit(limit, autoSampleFew, autoSampleMost))
	return out, storeError(err, errTagUnknown())
}

// autoWould are the tags a rule of the tag would put on now from the least
// percentage there is, the least sure first: the merge's own reading of each
// file (merge.Automatic), so the count is what the rule then does. Files
// hidden now are neither counted nor shown; the rule tags them all the same.
func (k *Core) autoWould(ctx context.Context, tag c.TagID, sure bool) ([]c.TagAssignment, error) {
	files, err := k.Lib.AutoOpen(ctx, tag)
	if err != nil {
		return nil, err
	}
	hidden, err := k.WithHidden(ctx, map[c.FileID]bool{})
	if err != nil {
		return nil, err
	}
	files = slices.DeleteFunc(files, func(id c.FileID) bool { return hidden[id] })
	rule, rules := []c.AutoRule{{Tag: tag, Percent: c.AutoMin, On: true, Sure: sure}}, k.mergeRules()
	var out []c.TagAssignment
	for part := range slices.Chunk(files, autoWouldChunk) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		inputs, err := k.Lib.MergeInputs(ctx, part)
		if err != nil {
			return nil, err
		}
		v, err := k.hintedVocabulary(ctx, inputs)
		if err != nil {
			return nil, err
		}
		for _, in := range inputs {
			out = append(out, merge.Automatic(in, v, rules, rule)...)
		}
	}
	slices.SortFunc(out, func(a, b c.TagAssignment) int {
		return cmp.Or(cmp.Compare(a.Confidence, b.Confidence), cmp.Compare(a.File, b.File))
	})
	return out, nil
}

// percentOf is the highest percentage a rule may ask for and still take the
// tag; the confidence is of thousandths, a hair off as a float32.
func percentOf(a c.TagAssignment) int { return int(math.Floor(float64(a.Confidence)*100 + 1e-3)) }

// countsFrom is how many of the tags a rule takes from each percentage.
func countsFrom(would []c.TagAssignment) []int {
	counts := make([]int, c.AutoMax-c.AutoMin+1)
	for _, a := range would {
		if p := percentOf(a); p >= c.AutoMin {
			counts[min(p, c.AutoMax)-c.AutoMin]++
		}
	}
	for i := len(counts) - 2; i >= 0; i-- {
		counts[i] += counts[i+1]
	}
	return counts
}

// autoSample is the first files a rule would tag from the percentage, with
// their scores.
func (k *Core) autoSample(ctx context.Context, would []c.TagAssignment, percent, limit int) ([]api.FileRow, []float64, error) {
	var ids []c.FileID
	score := map[c.FileID]float64{}
	for _, a := range would {
		if percentOf(a) >= percent && len(ids) < limit {
			ids = append(ids, a.File)
			score[a.File] = float64(a.Confidence)
		}
	}
	return rowsWith(ctx, k, ids, score)
}
