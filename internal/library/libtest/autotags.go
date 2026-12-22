package libtest

import (
	"errors"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The owner's rules that put a tag on by the classifier's score (ADR 0085).
var autoTagTests = map[string]func(*testing.T, Store){
	"AutoRulesAreKeptByTag":            testAutoRulesAreKeptByTag,
	"ARuleTagsAFileOnce":               testARuleTagsAFileOnce,
	"ARulesTagIsNoAnswerOfTheOwners":   testARulesTagIsNoAnswerOfTheOwners,
	"WhatARuleHasStillToSayOf":         testWhatARuleHasStillToSayOf,
	"TheOwnersMediumGoesBeforeARules":  testTheOwnersMediumGoesBeforeARules,
	"TakingBackARunLeavesTheOwnersOwn": testTakingBackARunLeavesTheOwnersOwn,
}

// sureOf is the tag as the classifier would have a rule put it on.
func sureOf(file c.FileID, tag c.TagID) c.TagAssignment {
	return c.TagAssignment{File: file, Tag: tag, Confidence: 0.97, Producers: []string{c.ProducerClassifier}}
}

func testAutoRulesAreKeptByTag(t *testing.T, l Store) {
	files, tags := libFiles(t, l, 2), makeTags(t, l, "coat", "hat")
	testkit.Must(t, saveMerge(l, files[1], c.MergeResult{Assignments: []c.TagAssignment{{Tag: tags[1], Confidence: 0.7}}}))
	for _, tk := range must(l.MergeDue(ctx, 100))(t) {
		_, err := l.SaveMerges(ctx, []c.MergeOutput{{File: tk.File, Mark: tk.Mark, Result: c.MergeResult{
			Assignments: must(l.Assignments(ctx, tk.File))(t),
		}}})
		testkit.Must(t, err)
	}
	testkit.Must(t, l.PutAutoRule(ctx, c.AutoRule{Tag: tags[1], Percent: 95}))
	testkit.Same(t, "due for a rule that is off", len(mergeDueFiles(t, l)), 0)
	testkit.Must(t, l.PutAutoRule(ctx, c.AutoRule{Tag: tags[1], Percent: 90, On: true, Sure: true}))
	testkit.Same(t, "due once it is on", mergeDueFiles(t, l), files[1:])
	testkit.Must(t, l.PutAutoRule(ctx, c.AutoRule{Tag: tags[0], Percent: 99}))
	testkit.Same(t, "the rules", must(l.AutoRules(ctx))(t), []c.AutoRule{{Tag: tags[0], Percent: 99}, {Tag: tags[1], Percent: 90, On: true, Sure: true}})
	if err := l.PutAutoRule(ctx, c.AutoRule{Tag: 9999, Percent: 90}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a rule of an unknown tag: %v", err)
	}
	if err := l.PutAutoRule(ctx, c.AutoRule{Tag: tags[0], Percent: 100}); !errors.Is(err, c.ErrBadAutoRule) {
		t.Errorf("a rule at 100 per cent: %v", err)
	}
	testkit.Must(t, l.DeleteAutoRule(ctx, tags[0]))
	testkit.Must(t, l.DeleteTag(ctx, 0, tags[1]))
	testkit.Same(t, "the rules left", len(must(l.AutoRules(ctx))(t)), 0)
}

// byID is the files in the order of their IDs.
func byID(files []c.FileID) []c.FileID {
	slices.Sort(files)
	return files
}

// must is a value or the test's end.
func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		testkit.Must(t, err)
		return v
	}
}

func testARuleTagsAFileOnce(t *testing.T, l Store) {
	files, tags := libFiles(t, l, 3), makeTags(t, l, "coat")
	coat, run := tags[0], t0.Add(time.Hour)
	testkit.Must(t, l.SetState(ctx, 0, files[1:2], coat, c.TagRejected))
	all := []c.TagAssignment{sureOf(files[0], coat), sureOf(files[1], coat), sureOf(files[2], coat), sureOf(9999, coat)}
	tagged := must(l.AutoTag(ctx, run, all))(t)
	testkit.Same(t, "tagged, but not where the owner said no", tagged, []c.FileID{files[0], files[2]})
	got := must(l.Assignments(ctx, files[0]))(t)
	if len(got) != 1 || !c.RuleMade(got[0]) || got[0].Confidence != 0.97 {
		t.Errorf("the tag a rule put on: %+v", got)
	}
	taken := must(l.TakeBackAutoRun(ctx, 0, coat, run))(t)
	testkit.Same(t, "taken back", taken, tagged)
	testkit.Same(t, "tagged again", len(must(l.AutoTag(ctx, run.Add(time.Hour), all))(t)), 0)
	testkit.Same(t, "tags left", len(must(l.Assignments(ctx, files[0]))(t)), 0)
}

func testARulesTagIsNoAnswerOfTheOwners(t *testing.T, l Store) {
	files, tags := libFiles(t, l, 2), makeTags(t, l, "coat")
	coat := tags[0]
	fitAll(t, l)
	must(l.AutoTag(ctx, t0, []c.TagAssignment{sureOf(files[0], coat), sureOf(files[1], coat)}))(t)
	due, _ := dueTags(t, l)
	testkit.Same(t, "due for a fit after a rule", due, nil)
	q := c.Query{AllTags: tags}
	testkit.Same(t, "files with the tag", byID(query(t, l, q)), files)
	q.OwnersOnly = true
	testkit.Same(t, "files the owner answered for", len(query(t, l, q)), 0)
	testkit.Same(t, "answers by the producer", len(must(l.AnsweredBy(ctx, c.ProducerClassifier))(t)), 0)

	testkit.Must(t, l.SetState(ctx, 0, files[:1], coat, c.TagConfirmed))
	due, _ = dueTags(t, l)
	testkit.Same(t, "due once the owner agrees", due, tags)
	testkit.Same(t, "files the owner answered for", query(t, l, q), files[:1])
	testkit.Same(t, "answers by the producer", len(must(l.AnsweredBy(ctx, c.ProducerClassifier))(t)), 1)
}

func testTakingBackARunLeavesTheOwnersOwn(t *testing.T, l Store) {
	files, tags := libFiles(t, l, 3), makeTags(t, l, "coat")
	coat, first, second := tags[0], t0.Add(time.Hour), t0.Add(2*time.Hour)
	must(l.AutoTag(ctx, first, []c.TagAssignment{sureOf(files[0], coat), sureOf(files[1], coat)}))(t)
	must(l.AutoTag(ctx, second, []c.TagAssignment{sureOf(files[2], coat)}))(t)
	testkit.Must(t, l.SetState(ctx, 0, files[:1], coat, c.TagConfirmed))
	runs := must(l.AutoRuns(ctx, coat, 10, c.NsfwAll))(t)
	if len(runs) != 2 || !runs[0].At.Equal(second) || runs[0].Files != 1 || !runs[1].At.Equal(first) || runs[1].Files != 1 {
		t.Errorf("runs %+v", runs)
	}
	testkit.Must(t, l.SetState(ctx, 0, files[2:], must(l.NsfwTag(ctx))(t), c.TagConfirmed))
	shown := must(l.AutoRuns(ctx, coat, 10, c.NsfwHide))(t)
	if len(shown) != 1 || !shown[0].At.Equal(first) {
		t.Errorf("runs with the marked file hidden: %+v", shown)
	}
	step := must(l.NewStep(ctx, c.StepInfo{Action: "autotag.takeback"}))(t)
	testkit.Same(t, "taken back", must(l.TakeBackAutoRun(ctx, step, coat, first))(t), files[1:2])
	testkit.Same(t, "with the tag", byID(query(t, l, c.Query{AllTags: tags})), []c.FileID{files[0], files[2]})
	must(l.UndoStep(ctx, step))(t)
	testkit.Same(t, "with the tag after the undo", byID(query(t, l, c.Query{AllTags: tags})), files)
	testkit.Same(t, "the rule's again", len(must(l.AutoRuns(ctx, coat, 10, c.NsfwAll))(t)), 2)
}

func testWhatARuleHasStillToSayOf(t *testing.T, l Store) {
	files, tags := libFiles(t, l, 4), makeTags(t, l, "coat")
	coat := tags[0]
	for _, f := range files[:3] {
		testkit.Must(t, saveMerge(l, f, c.MergeResult{Assignments: []c.TagAssignment{{Tag: coat, Confidence: 0.7}}}))
	}
	testkit.Must(t, l.SetState(ctx, 0, files[1:2], coat, c.TagRejected))
	testkit.Same(t, "suggested", must(l.AutoOpen(ctx, coat))(t), []c.FileID{files[0], files[2]})
	must(l.AutoTag(ctx, t0, []c.TagAssignment{sureOf(files[2], coat)}))(t)
	must(l.TakeBackAutoRun(ctx, 0, coat, t0))(t)
	testkit.Must(t, saveMerge(l, files[2], c.MergeResult{Assignments: []c.TagAssignment{{Tag: coat, Confidence: 0.7}}}))
	testkit.Same(t, "without the one taken back", must(l.AutoOpen(ctx, coat))(t), files[:1])
}

func testTheOwnersMediumGoesBeforeARules(t *testing.T, l Store) {
	files := libFiles(t, l, 3)
	medium := func(name string) c.TagID { return must(l.PutTag(ctx, 0, c.Tag{Type: c.TagMedium, Name: name}))(t) }
	drawn, shot, coat := medium("a rule's medium"), medium("the owner's medium"), makeTags(t, l, "coat")[0]
	must(l.AutoTag(ctx, t0, []c.TagAssignment{
		sureOf(files[0], drawn), sureOf(files[1], drawn), sureOf(files[2], drawn), sureOf(files[0], coat),
	}))(t)
	testkit.Must(t, l.SetState(ctx, 0, files[2:], drawn, c.TagConfirmed))
	step := must(l.NewStep(ctx, c.StepInfo{Action: "tags.add"}))(t)
	testkit.Must(t, l.SetState(ctx, step, files[:1], shot, c.TagConfirmed))
	testkit.Must(t, l.SettleTags(ctx, 0, files[1:], []c.TagDecision{{Tag: shot, State: c.TagConfirmed}}))
	with := func(tag c.TagID) []c.FileID { return byID(query(t, l, c.Query{AllTags: []c.TagID{tag}})) }
	testkit.Same(t, "the rule's medium, but where the owner agreed", with(drawn), files[2:])
	testkit.Same(t, "a rule's tag of another kind", with(coat), files[:1])
	must(l.UndoStep(ctx, step))(t)
	testkit.Same(t, "the rule's medium after the undo", with(drawn), []c.FileID{files[0], files[2]})
}
