package app

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/merge"
	"reflib/internal/tags/tagcompare"

	c "reflib/internal/contracts"
)

// The run of a comparison: the sample, each tagger over it a batch at a
// time, the score, the report saved. Nothing here writes to the library.

// said is what one tagger would have suggested, by file; a file it could
// not read is not in it.
type said map[c.FileID][]c.TagID

// run compares the taggers over a sample of the kinds' answered files.
func (k *Comparison) run(ctx context.Context, taggers pair, kinds []c.TagType) error {
	sample, err := k.sample(ctx, kinds)
	if err != nil {
		return err
	}
	k.change(true, func(st *api.ComparisonProgress) { st.Files = len(sample) })
	vocab, err := readVocabulary(ctx, k.lib)
	if err != nil {
		return err
	}
	answers, err := k.answers(ctx, sample, vocab)
	if err != nil {
		return err
	}
	var got [2]said
	for t, tagger := range taggers {
		k.change(true, func(st *api.ComparisonProgress) { st.Reading = t })
		if got[t], err = k.read(ctx, t, tagger, sample, vocab); err != nil {
			return err
		}
	}
	return k.save(k.score(sample, answers, got, taggers, vocab, kinds))
}

// sample is the files compared: up to tagcompare.SampleSize, spread over
// the kinds, the same for the same answers.
func (k *Comparison) sample(ctx context.Context, kinds []c.TagType) ([]c.FileID, error) {
	answered := map[c.TagType][]c.FileID{}
	for _, kind := range kinds {
		files, err := k.lib.FilesAnswered(ctx, kind)
		if err != nil {
			return nil, err
		}
		answered[kind] = files
	}
	return tagcompare.Sample(answered, kinds, tagcompare.SampleSize, tagcompare.Seed), nil
}

// answers are the owner's answers on each sampled file, with their kinds.
func (k *Comparison) answers(ctx context.Context, sample []c.FileID, v *merge.Vocabulary) (map[c.FileID][]tagcompare.Answer, error) {
	out := make(map[c.FileID][]tagcompare.Answer, len(sample))
	for _, f := range sample {
		rows, err := k.lib.Assignments(ctx, f)
		if err != nil {
			return nil, err
		}
		for _, a := range rows {
			tag, ok := v.Tag(a.Tag)
			if ok && !c.RuleMade(a) && (a.State == c.TagConfirmed || a.State == c.TagRejected) {
				out[f] = append(out[f], tagcompare.Answer{Tag: a.Tag, Type: tag.Type, Confirmed: a.State == c.TagConfirmed})
			}
		}
	}
	return out, nil
}

// read has one tagger read the sample, a batch at a time, and merges each
// file's answer alone, at the tagger's own trust.
func (k *Comparison) read(ctx context.Context, t int, tagger c.Tagger, sample []c.FileID, v *merge.Vocabulary) (said, error) {
	info := tagger.Info()
	rules := tagcompare.Rules(k.rules(), info)
	labels := labelIndex(info.Vocabulary.Labels)
	out := said{}
	for start := 0; start < len(sample); start += describeBatch {
		files := sample[start:min(start+describeBatch, len(sample))]
		got, err := k.batch(ctx, tagger, files)
		if err != nil {
			return nil, err
		}
		for f, results := range got {
			out[f] = tagcompare.Suggested(evidenceOf(info, labels, results), v, rules)
		}
		k.change(false, func(st *api.ComparisonProgress) {
			if t == 0 {
				st.ActiveRead += len(files)
			} else {
				st.CandidateRead += len(files)
			}
		})
	}
	return out, nil
}

// batch has the tagger read some files, after any hold; a batch that fails
// as a whole is tried again a few times. A file that cannot be read, or
// with an error in any view, is left out.
func (k *Comparison) batch(ctx context.Context, tagger c.Tagger, files []c.FileID) (map[c.FileID][]c.TagResult, error) {
	inputs, release, err := k.inputs(ctx, files)
	defer release()
	if err != nil || len(inputs) == 0 {
		return nil, err
	}
	for try := 0; ; try++ {
		if !k.wait(ctx) {
			return nil, context.Canceled
		}
		k.busy.Store(true)
		res, err := tagger.Tag(ctx, inputs)
		k.busy.Store(false)
		switch {
		case err == nil:
			return byFile(res, inputs), nil
		case ctx.Err() != nil:
			return nil, context.Canceled
		case try >= compareRetries:
			return nil, err
		}
		if !sleep(ctx, compareHeldPoll) {
			return nil, context.Canceled
		}
	}
}

// inputs are the views of the files still in the library; release frees
// what made them, a stand-in's file (ADR 0056), once the tagger has read
// them.
func (k *Comparison) inputs(ctx context.Context, ids []c.FileID) (_ []c.Input, release func(), _ error) {
	var made []c.Extracted
	release = func() {
		for _, got := range made {
			got.Done()
		}
	}
	rows, err := k.lib.Files(ctx, ids)
	if err != nil {
		return nil, release, err
	}
	var out []c.Input
	for _, f := range rows {
		if f.Missing || !f.DeletedAt.IsZero() {
			continue
		}
		path, err := k.lib.Path(ctx, f.ID)
		if err != nil {
			continue
		}
		got, err := k.extract.Extract(ctx, path, f)
		if err != nil {
			continue
		}
		made = append(made, got)
		for _, v := range got.Views {
			out = append(out, c.Input{File: f.ID, View: v})
		}
	}
	return out, release, nil
}

// byFile groups the results by file, leaving out a file with an error or
// a view without an answer.
func byFile(res []c.TagResult, inputs []c.Input) map[c.FileID][]c.TagResult {
	views := map[c.FileID]int{}
	for _, in := range inputs {
		views[in.File]++
	}
	out := map[c.FileID][]c.TagResult{}
	bad := map[c.FileID]bool{}
	for _, r := range res {
		if r.Err != nil {
			bad[r.File] = true
		}
		out[r.File] = append(out[r.File], r)
	}
	for f, rs := range out {
		if bad[f] || len(rs) < views[f] {
			delete(out, f)
		}
	}
	return out
}

// evidenceOf is a file's answers as the evidence rows the describe job
// would write, kept in memory.
func evidenceOf(info c.ModelInfo, labels map[labelKey]int32, results []c.TagResult) []c.Evidence {
	out := make([]c.Evidence, 0, len(results))
	for _, r := range results {
		kind, payload := tagPayload(r.Tags, labels)
		out = append(out, c.Evidence{
			File: r.File, View: r.Ref, Producer: info.Producer, Model: info.ID, Kind: kind, Payload: payload,
		})
	}
	return out
}

// score tallies the files both taggers read.
func (k *Comparison) score(sample []c.FileID, answers map[c.FileID][]tagcompare.Answer, got [2]said,
	taggers pair, v *merge.Vocabulary, kinds []c.TagType,
) api.TaggerComparison {
	var files []tagcompare.File
	skipped := 0
	for _, f := range sample {
		a, okA := got[0][f]
		b, okB := got[1][f]
		if !okA || !okB {
			skipped++
			continue
		}
		files = append(files, tagcompare.File{ID: f, Answers: answers[f], Suggested: [2][]c.TagID{a, b}})
	}
	base := k.rules()
	knowing := [2]tagcompare.Tagger{
		tagcompare.Knowing(taggers[0].Info(), v, base), tagcompare.Knowing(taggers[1].Info(), v, base),
	}
	rep := comparisonOf(tagcompare.Tally(files, kinds, knowing), taggers)
	rep.Files, rep.Skipped = len(files), skipped
	return rep
}

// save writes the report over the last one.
func (k *Comparison) save(rep api.TaggerComparison) error {
	rep.AtMs = time.Now().UnixMilli()
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return writeReplace(k.dataDir, k.report, data)
}

// Report is the last report saved; AtMs is 0 when there is none. A report
// saved before the field was named atMs has it as at.
func (k *Comparison) Report() (api.TaggerComparison, error) {
	none := api.TaggerComparison{Kinds: []api.ComparisonRow{}, Groups: []api.ComparisonGroup{}}
	data, err := os.ReadFile(k.report)
	if errors.Is(err, fs.ErrNotExist) {
		return none, nil
	}
	if err != nil {
		return none, err
	}
	var rep struct {
		api.TaggerComparison
		At int64 `json:"at"`
	}
	if err := json.Unmarshal(data, &rep); err != nil {
		return none, err
	}
	if rep.AtMs == 0 {
		rep.AtMs = rep.At
	}
	return rep.TaggerComparison, nil
}

// comparisonOf is the report as the UI reads it.
func comparisonOf(r tagcompare.Report, taggers pair) api.TaggerComparison {
	out := api.TaggerComparison{
		Active: taggerOf(taggers[0]), Candidate: taggerOf(taggers[1]), Seed: int64(tagcompare.Seed),
		Kinds: conv.Map(r.Rows, rowOf), All: rowOf(r.All), Groups: conv.Map(r.Groups, groupOf),
	}
	return out
}

func taggerOf(t c.Tagger) api.ComparedTagger {
	info := t.Info()
	return api.ComparedTagger{ID: info.ID, Name: info.Name}
}

func rowOf(r tagcompare.Row) api.ComparisonRow {
	return api.ComparisonRow{
		Kind: string(r.Kind), Confirmed: r.Confirmed, Rejected: r.Rejected, Unknown: r.Unknown,
		Active: scoreOf(r.Scores[0]), Candidate: scoreOf(r.Scores[1]),
	}
}

func scoreOf(s tagcompare.Score) api.ComparisonScore {
	return api.ComparisonScore{Right: s.Right, Wrong: s.Wrong, Given: s.Given}
}

func groupOf(g tagcompare.Group) api.ComparisonGroup {
	whose := "active"
	if g.Tagger == 1 {
		whose = "candidate"
	}
	return api.ComparisonGroup{Kind: string(g.Kind), What: g.What, Tagger: whose, Count: g.Count, Files: conv.Plain(g.Files)}
}
