package app

import (
	"fmt"
	"math"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/models/modeltest"

	c "reflib/internal/contracts"
)

func TestCaptionFitIsDueOnEnoughAnswersAndAgainAfterATenth(t *testing.T) {
	t.Parallel()
	fitted := captionFit{Model: textModel, Scale: classify.Scale{Logit: 10, Bias: -3}, FittedOn: 100, Answers: 100}
	cases := []struct {
		name string
		fit  captionFit
		n    int
		want bool
	}{
		{"too few, none fitted", captionFit{}, classify.MinScaleAnswers - 1, false},
		{"enough, none fitted", captionFit{}, classify.MinScaleAnswers, true},
		{"fewer than a tenth more", fitted, 109, false},
		{"a tenth more", fitted, 110, true},
		{"a tenth fewer", fitted, 90, true},
		{"another model", captionFit{Model: "other", Scale: fitted.Scale, FittedOn: 100}, 100, true},
		{"too few now: the fit goes", fitted, 10, true},
	}
	for _, tc := range cases {
		if got := tc.fit.due(textModel, tc.n); got != tc.want {
			t.Errorf("%s: due %v, want %v", tc.name, got, tc.want)
		}
	}
}

// answerFog adds n described files whose description vectors lean towards
// fog's tag vector, from away to all the way; the match suggested fog on
// each, and the owner confirmed it on the closer half and rejected it on
// the rest.
func (r *captionRig) answerFog(t *testing.T, n int) {
	t.Helper()
	dir, err := r.lib.EnsureDir(tctx, "/lib/answered")
	must(t, err)
	entries := make([]c.ScanEntry, n)
	for i := range entries {
		entries[i] = c.ScanEntry{Name: fmt.Sprintf("a%03d.png", i), Kind: c.KindImage, Size: int64(i + 1)}
	}
	must(t, r.lib.UpsertScan(tctx, "/lib/answered", entries))
	files, err := r.lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{dir.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	tagVecs, err := r.texts.TagVectors(tctx, textModel)
	must(t, err)
	var fog []float32
	for _, v := range tagVecs {
		if v.Tag == r.fog {
			fog = v.Vec
		}
	}
	for i, f := range files {
		lean := float64(i) / float64(n-1)
		must(t, r.texts.PutVector(tctx, textModel, f, c.ViewRef{Kind: c.ViewText}, leaning(fog, modeltest.Vector(fmt.Sprint(i), 64), lean)))
		_, err := r.lib.SaveMerges(tctx, []c.MergeOutput{{File: f, Result: c.MergeResult{Assignments: []c.TagAssignment{
			{File: f, Tag: r.fog, State: c.TagSuggested, Confidence: 0.5, Producers: []string{c.ProducerCaptionMatch}},
		}}}})
		must(t, err)
		state := c.TagRejected
		if lean > 0.5 {
			state = c.TagConfirmed
		}
		must(t, r.lib.SetState(tctx, 0, []c.FileID{f}, r.fog, state))
	}
}

// leaning is toward×lean + away×(1−lean), normalised.
func leaning(toward, away []float32, lean float64) []float32 {
	out := make([]float32, len(toward))
	var sum float64
	for i := range out {
		v := float64(toward[i])*lean + float64(away[i])*(1-lean)
		out[i], sum = float32(v), sum+v*v
	}
	for i := range out {
		out[i] = float32(float64(out[i]) / math.Sqrt(sum))
	}
	return out
}

func TestCaptionMatchScoresByTheOwnersAnswersOnceThereAreEnough(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	now := time.Unix(1_000_000, 0)
	r.k.clock = func() time.Time { return now }
	must(t, r.k.pass(tctx))
	before, err := r.k.Calibration(tctx)
	must(t, err)
	if before.Using != api.CalibratedByCosine || before.Answers != 0 || before.Needed != classify.MinScaleAnswers {
		t.Fatalf("before any answer: %+v, want the cosine, 0 of %d", before, classify.MinScaleAnswers)
	}
	r.answerFog(t, 60)
	must(t, r.k.pass(tctx)) // within captionFitEvery of the first look: not counted yet
	if got, _ := r.k.Calibration(tctx); got.Using != api.CalibratedByCosine {
		t.Fatalf("counted before captionFitEvery passed: %+v", got)
	}
	now = now.Add(captionFitEvery)
	must(t, r.k.pass(tctx))
	got, err := r.k.Calibration(tctx)
	must(t, err)
	if got.Using != api.CalibratedByAnswers || got.FittedOn != 60 || got.Answers != 60 || got.FittedMs != now.UnixMilli() {
		t.Fatalf("after 60 answers: %+v, want fitted on 60 now", got)
	}
	st, err := readSetting[captionState](tctx, r.lib, settingCaptionMatch)
	must(t, err)
	fit, err := readSetting[captionFit](tctx, r.lib, settingCaptionFit)
	must(t, err)
	if st.Fit != fit.Scale || st.redoing() {
		t.Errorf("the matching scored by %+v (redoing %v), want the fit %+v, every description matched again", st.Fit, st.redoing(), fit.Scale)
	}
}
