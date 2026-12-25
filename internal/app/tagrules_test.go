package app

import (
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// newRuleRig is the classifier's rig with a ready rule sure of its tag on
// every file, scored and merged once.
func newRuleRig(t *testing.T) (*classifyRig, *TagService, *Merge) {
	t.Helper()
	return newRuleRigOf(t, models.ReadyRule{Kind: c.TagCharacter, Name: "miku"})
}

// newRuleRigOf is newRuleRig sure of the tag the ready rule names.
func newRuleRigOf(t *testing.T, ready models.ReadyRule) (*classifyRig, *TagService, *Merge) {
	t.Helper()
	ready.Phrases, ready.Slope, ready.Bias = []string{"miku"}, 0.001, 4
	r := newClassifyRig(t)
	base, _ := r.k.Model()
	r.k.Model = func() (ClassifierModel, bool) {
		m := base
		m.Ready = []models.ReadyRule{ready}
		return m, true
	}
	r.pass(t)
	tags := r.tagService(t)
	mg := NewMerge(r.lib)
	mg.SetModels(classify.Trusts(classifyModel))
	tags.core.UseMerge(mg)
	must(t, mg.checkedPass(r.ctx))
	return r, tags, mg
}

// What a rule would do is what it then does; a run taken back is one step,
// and leaves nothing for the rule to say of again (board 262).
func TestARuleDoesWhatItSaidItWould(t *testing.T) {
	t.Parallel()
	r, tags, mg := newRuleRig(t)
	miku := int64(r.tag)

	would, err := tags.AutoWould(r.ctx, miku, 95, false, 3)
	must(t, err)
	if n := would.Counts[95-c.AutoMin]; len(would.Counts) != 50 || n != rigFiles || len(would.Files) != 3 || would.Scores[0] < 0.95 {
		t.Fatalf("would %+v", would)
	}
	if err := tags.SetAutoRule(api.AutoRule{Tag: miku, Percent: 49, On: true}); err == nil {
		t.Error("a rule at 49 per cent is stored")
	}
	must(t, tags.SetAutoRule(api.AutoRule{Tag: miku, Percent: 95, On: true}))
	must(t, mg.checkedPass(r.ctx))
	runs, err := tags.AutoRuns(miku)
	must(t, err)
	if len(runs) != 1 || runs[0].Files != rigFiles {
		t.Fatalf("runs %+v", runs)
	}
	must(t, tags.TakeBackAutoRun(miku, runs[0].AtMs))
	must(t, mg.checkedPass(r.ctx))
	runs, err = tags.AutoRuns(miku)
	must(t, err)
	would, err = tags.AutoWould(r.ctx, miku, 95, false, 3)
	must(t, err)
	if len(runs) != 0 || would.Counts[0] != 0 {
		t.Errorf("after taking it back: runs %+v, would tag %d", runs, would.Counts[0])
	}
}

func TestCountsFromEachPercentage(t *testing.T) {
	t.Parallel()
	got := countsFrom([]c.TagAssignment{{Confidence: 0.5}, {Confidence: 0.949}, {Confidence: 0.95}, {Confidence: 1}})
	for percent, want := range map[int]int{50: 4, 51: 3, 94: 3, 95: 2, 96: 1, 99: 1} {
		if n := got[percent-c.AutoMin]; n != want {
			t.Errorf("from %d per cent %d files, want %d", percent, n, want)
		}
	}
}

// With files hidden, neither what a rule would do nor what it did counts
// them; the rule tags them all the same.
func TestARuleCountsNothingHidden(t *testing.T) {
	t.Parallel()
	r, tags, mg := newRuleRig(t)
	miku := int64(r.tag)
	would, err := tags.AutoWould(r.ctx, miku, 95, false, 1)
	must(t, err)
	marked := would.Files[0].ID
	markNsfw(t, tags.core, c.FileID(marked))
	tags.core.ShowNsfw(false)
	would, err = tags.AutoWould(r.ctx, miku, 95, false, 1)
	must(t, err)
	if would.Counts[0] != rigFiles-1 || would.Files[0].ID == marked {
		t.Errorf("would tag %d, first %d", would.Counts[0], would.Files[0].ID)
	}
	must(t, tags.SetAutoRule(api.AutoRule{Tag: miku, Percent: 95, On: true}))
	must(t, mg.checkedPass(r.ctx))
	for shown, want := range map[bool]int{false: rigFiles - 1, true: rigFiles} {
		tags.core.ShowNsfw(shown)
		runs, err := tags.AutoRuns(miku)
		must(t, err)
		if len(runs) != 1 || runs[0].Files != want {
			t.Errorf("marked files shown %v: runs %+v, want %d files", shown, runs, want)
		}
	}
}

// A rule on the tag NSFW says the marks changed as marking by hand does:
// once for the pass, and not when it put nothing on.
func TestARuleOnNsfwSaysTheMarksChanged(t *testing.T) {
	t.Parallel()
	r, tags, mg := newRuleRigOf(t, models.ReadyRule{Kind: c.TagMeta, Name: c.NsfwName})
	mg.every = time.Hour
	ev := &events{}
	tags.core.UseEvents(ev.Add)
	t.Cleanup(tags.core.TagsChanged.Close)
	nsfw, err := r.lib.NsfwTag(r.ctx)
	must(t, err)
	must(t, tags.SetAutoRule(api.AutoRule{Tag: int64(nsfw), Percent: 95, On: true}))
	must(t, mg.checkedPass(r.ctx))
	marks, err := r.lib.NsfwOf(r.ctx, r.files)
	must(t, err)
	if len(marks) != rigFiles {
		t.Fatalf("the rule marked %d files, want %d", len(marks), rigFiles)
	}
	told := ev.Count(api.EvNsfwChanged)
	if told < 1 || told > 2 { // the first chunk, then the end
		t.Errorf("nsfw.changed sent %d times over a pass", told)
	}
	must(t, r.lib.MarkAllMergeDue(r.ctx))
	must(t, mg.checkedPass(r.ctx))
	if n := ev.Count(api.EvNsfwChanged); n != told {
		t.Errorf("a pass that marked nothing sent nsfw.changed %d times", n-told)
	}
}
