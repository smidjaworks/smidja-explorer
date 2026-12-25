package app

import (
	"reflect"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"

	c "reflib/internal/contracts"
)

// Board 74: several tags merged into one, as one step of undo.

// threeRaidens is a library of four files with three character tags: raiden
// shogun on three, raiden ei on two (one shared), baal on one with a
// description; each of a series.
func threeRaidens(t *testing.T) (r *identityRig, shogun, ei, baal c.TagID) {
	t.Helper()
	r = newIdentityRig(t, 4)
	shogun = r.tag(t, c.TagCharacter, "raiden shogun")
	ei = r.tag(t, c.TagCharacter, "raiden ei")
	baal = r.tag(t, c.TagCharacter, "baal")
	genshin := r.tag(t, c.TagSeries, "genshin impact")
	honkai := r.tag(t, c.TagSeries, "honkai impact")
	must(t, r.lib.SetState(tctx, 0, r.files[:3], shogun, c.TagConfirmed))
	must(t, r.lib.SetState(tctx, 0, r.files[2:4], ei, c.TagConfirmed))
	must(t, r.lib.SetState(tctx, 0, r.files[3:4], baal, c.TagSuggested))
	must(t, r.lib.SetSeries(tctx, 0, shogun, []c.TagID{genshin}))
	must(t, r.lib.SetSeries(tctx, 0, ei, []c.TagID{honkai}))
	must(t, r.lib.SetTagDescription(tctx, 0, ei, "A woman with a braid."))
	must(t, r.lib.SetTagDescription(tctx, 0, baal, "A god."))
	must(t, r.lib.PutAlias(tctx, 0, c.Alias{Text: "ei", Tag: ei}))
	return r, shogun, ei, baal
}

func TestMergeManyFoldsEveryTagIntoOneAsOneStep(t *testing.T) {
	t.Parallel()
	r, shogun, ei, baal := threeRaidens(t)
	before := r.count(t)
	must(t, r.tags.MergeMany([]int64{int64(baal), int64(ei), int64(shogun)}, int64(shogun), ""))
	list := managed(t, r.tags)
	got := list[int64(shogun)]
	if _, ok := list[int64(ei)]; ok || r.count(t) != before-2 {
		t.Fatalf("the tags folded in are still there: %d tags", r.count(t))
	}
	eventually(t, "the files of the three, counted again", func() bool {
		got := managed(t, r.tags)[int64(shogun)]
		return got.Count == 4 && got.Suggested == 0
	})
	aliases := slices.Sorted(slices.Values(got.Aliases))
	if !reflect.DeepEqual(aliases, []string{"baal", "ei", "raiden ei"}) {
		t.Errorf("the other names %v", aliases)
	}
	if len(got.Series) != 2 {
		t.Errorf("a character keeps every series: %v", got.Series)
	}
	if got.Description != "A woman with a braid." {
		t.Errorf("the description of the next tag on most files: %q", got.Description)
	}
	history, err := newUndo(r.core).History(1)
	must(t, err)
	if top := history.Steps[0]; top.Action != "tag.mergeMany" || top.Args["into"] != "raiden shogun" || top.Args["tags"] != "3" {
		t.Errorf("one line in History: %+v", top)
	}
	_, err = newUndo(r.core).Undo()
	must(t, err)
	if r.count(t) != before {
		t.Errorf("one undo brings all three back: %d tags", r.count(t))
	}
	eventually(t, "the files of each, counted again", func() bool {
		list := managed(t, r.tags)
		return list[int64(ei)].Count == 2 && list[int64(shogun)].Count == 3 && list[int64(baal)].Suggested == 1
	})
}

func TestMergeManyTakesAnotherNameAndKeepsTheOld(t *testing.T) {
	t.Parallel()
	r, shogun, ei, baal := threeRaidens(t)
	must(t, r.tags.MergeMany([]int64{int64(ei), int64(baal)}, int64(shogun), " raiden "))
	got := managed(t, r.tags)[int64(shogun)]
	aliases := slices.Sorted(slices.Values(got.Aliases))
	if got.Name != "raiden" || !reflect.DeepEqual(aliases, []string{"baal", "ei", "raiden ei", "raiden shogun"}) {
		t.Errorf("after the merge %q, other names %v", got.Name, aliases)
	}
	history, err := newUndo(r.core).History(1)
	must(t, err)
	if top := history.Steps[0]; top.Args["into"] != "raiden" {
		t.Errorf("the step names the tag by its new name: %+v", top)
	}
	_, err = newUndo(r.core).Undo()
	must(t, err)
	if got := managed(t, r.tags)[int64(shogun)]; got.Name != "raiden shogun" || len(got.Aliases) != 0 {
		t.Errorf("one undo takes back the merges and the rename: %+v", got)
	}
}

// The name of the tag that stays may be another name of one folded in: the
// merge gives it that other name anyway, so a third name is taken.
func TestMergeManyTakesAThirdNameWhenTheOldOneIsAPickedTagsOtherName(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	kept, folded := r.tag(t, c.TagCharacter, "raiden"), r.tag(t, c.TagCharacter, "raiden shogun")
	must(t, r.lib.PutAlias(tctx, 0, c.Alias{Text: "raiden", Tag: folded}))
	must(t, r.tags.MergeMany([]int64{int64(folded)}, int64(kept), "raiden ei"))
	got := managed(t, r.tags)[int64(kept)]
	aliases := slices.Sorted(slices.Values(got.Aliases))
	if got.Name != "raiden ei" || !reflect.DeepEqual(aliases, []string{"raiden", "raiden shogun"}) {
		t.Errorf("after the merge %q, other names %v", got.Name, aliases)
	}
	mustTurn(t, newUndo(r.core).Undo, api.StepUndone)
	if got := managed(t, r.tags); got[int64(kept)].Name != "raiden" || got[int64(folded)].Name != "raiden shogun" {
		t.Errorf("after the undo: %+v, %+v", got[int64(kept)], got[int64(folded)])
	}
}

func TestMergeManyUnderTheNameOfAnotherPickedKeepsThatTag(t *testing.T) {
	t.Parallel()
	r, shogun, ei, baal := threeRaidens(t)
	must(t, r.tags.MergeMany([]int64{int64(ei), int64(baal)}, int64(shogun), "Raiden Ei"))
	list := managed(t, r.tags)
	got, ok := list[int64(ei)]
	if !ok || got.Name != "Raiden Ei" {
		t.Fatalf("the tag of that name is kept: %+v", got)
	}
	eventually(t, "its files, counted again", func() bool { return managed(t, r.tags)[int64(ei)].Count == 4 })
	if _, ok := list[int64(shogun)]; ok {
		t.Error("raiden shogun was not folded in")
	}
}

func TestMergeManyIsRefusedBeforeAnythingChanges(t *testing.T) {
	t.Parallel()
	r, shogun, ei, baal := threeRaidens(t)
	artist := r.tag(t, c.TagArtist, "raiden")
	mei := r.tag(t, c.TagCharacter, "raiden mei")
	before := r.count(t)
	cases := []struct {
		name   string
		from   []int64
		into   int64
		rename string
		want   string
	}{
		{"two kinds", []int64{int64(ei), int64(artist)}, int64(shogun), "", api.ReasonTagMergeKind},
		{"a name the kind has", []int64{int64(ei)}, int64(shogun), "Raiden Mei", api.ReasonTagNameTaken},
		{"one tag", []int64{int64(shogun)}, int64(shogun), "", api.ReasonTagMergeSelf},
		{"an unknown tag", []int64{999}, int64(shogun), "", api.ReasonTagUnknown},
	}
	for _, tc := range cases {
		if err := r.tags.MergeMany(tc.from, tc.into, tc.rename); refusal(err) != tc.want {
			t.Errorf("%s: %v, want %s", tc.name, err, tc.want)
		}
	}
	err := r.tags.MergeMany([]int64{int64(baal)}, int64(shogun), "raiden mei")
	if apptest.Value(err, "tag") != itoa(mei) {
		t.Errorf("the refusal names the tag that has the name: %v", err)
	}
	if r.count(t) != before {
		t.Error("a refusal changed the tags")
	}
}
