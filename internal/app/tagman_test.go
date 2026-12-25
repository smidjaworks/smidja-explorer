package app

import (
	"maps"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"

	c "reflib/internal/contracts"
)

// managed is the tag manager's list by ID.
func managed(t *testing.T, tags *TagService) map[int64]api.Tag {
	t.Helper()
	list, err := tags.Managed()
	if err != nil {
		t.Fatal(err)
	}
	out := map[int64]api.Tag{}
	for _, d := range list {
		out[d.ID] = d
	}
	return out
}

func TestRenamingOntoATakenNameOffersTheMerge(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	ev := &events{}
	core.UseEvents(ev.Add)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	rim, _ := tags.AddNew([]int64{o.rows[0].ID}, "rim light")
	lite, _ := tags.AddNew([]int64{o.rows[1].ID}, "rim lite")
	eventually(t, "the adding is announced", func() bool { return ev.Count(api.EvTagsChanged) == 1 })

	err := tags.Rename(lite.ID, " Rim  Light ")
	if reason(err) != api.ReasonTagNameTaken || apptest.Value(err, "tag") != strconv.FormatInt(rim.ID, 10) {
		t.Fatalf("renamed onto a taken name: %v", err)
	}
	if got := refusal(tags.Rename(lite.ID, "  ")); got != api.ReasonTagNameEmpty {
		t.Errorf("an empty name: %s", got)
	}
	if got := refusal(tags.Rename(999, "x")); got != api.ReasonTagUnknown {
		t.Errorf("an unknown tag: %s", got)
	}
	if got := refusal(tags.SetKind(lite.ID, "colour")); got != api.ReasonTagKindUnknown {
		t.Errorf("an unknown kind: %s", got)
	}
	if err := tags.Rename(lite.ID, "Rim Lighting"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the rename is announced as a reset", func() bool { return ev.Count(api.EvTagsChanged) == 2 })
	if got := idEvents(ev, api.EvTagsChanged)[1]; !got.Reset {
		t.Errorf("a rename sent %+v, want a reset", got)
	}
	if err := tags.SetKind(lite.ID, "artist"); err != nil {
		t.Fatal(err)
	}
	if err := tags.Rename(lite.ID, "rim light"); err != nil {
		t.Errorf("a name taken in another kind only: %v", err)
	}
	if got := refusal(tags.SetKind(lite.ID, "general")); got != api.ReasonTagNameTaken {
		t.Errorf("retyped onto a taken name: %s", got)
	}
	if got := managed(t, tags)[lite.ID]; got.Name != "rim light" || got.Type != "artist" {
		t.Errorf("after the changes: %+v", got)
	}
}

func TestMergingKeepsAChoiceToKeep(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a, b := o.rows[0].ID, o.rows[1].ID
	rim, _ := tags.AddNew([]int64{b}, "rim light")
	lite, _ := tags.AddNew([]int64{a, b}, "rim lite")
	ctx := tctx
	if err := core.Lib.SetState(ctx, 0, []c.FileID{c.FileID(a)}, c.TagID(rim.ID), c.TagRejected); err != nil {
		t.Fatal(err)
	}
	if err := tags.SetDescription(lite.ID, "Light from behind."); err != nil {
		t.Fatal(err)
	}
	if got := refusal(tags.Merge(rim.ID, rim.ID)); got != api.ReasonTagMergeSelf {
		t.Errorf("merged into itself: %s", got)
	}
	if got := refusal(tags.Merge(999, rim.ID)); got != api.ReasonTagUnknown {
		t.Errorf("merged an unknown tag: %s", got)
	}

	if err := tags.Merge(lite.ID, rim.ID); err != nil {
		t.Fatal(err)
	}
	list := managed(t, tags)
	got := list[rim.ID]
	if _, ok := list[lite.ID]; ok || got.Count != 2 || got.Description != "Light from behind." {
		t.Errorf("after the merge: %+v of %v", got, list)
	}
	if !reflect.DeepEqual(got.Aliases, []string{"rim lite"}) {
		t.Errorf("aliases: %v; the merged name must still find the tag", got.Aliases)
	}
	as, _ := core.Lib.Assignments(ctx, c.FileID(a))
	if len(as) != 1 || as[0].State != c.TagConfirmed {
		t.Errorf("file a: %+v; confirmed on one, taken off the other, it keeps the tag", as)
	}
}

func TestAliasesAndSeries(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a := o.rows[0].ID
	rim, _ := tags.AddNew([]int64{a}, "rim light")
	hero, _ := tags.AddNew([]int64{a}, "hero")
	saga, _ := tags.AddNew([]int64{a}, "saga")

	if err := tags.AddAlias(rim.ID, " #Rim_Lighting ", false); err != nil {
		t.Fatal(err)
	}
	if err := tags.AddAlias(rim.ID, "rim lighting", false); err != nil {
		t.Errorf("its own alias again: %v", err)
	}
	err := tags.AddAlias(hero.ID, "RIM LIGHTING", false)
	if reason(err) != api.ReasonAliasTaken || apptest.Value(err, "tag") != strconv.FormatInt(rim.ID, 10) {
		t.Errorf("another tag's alias: %v", err)
	}
	if got := refusal(tags.AddAlias(rim.ID, " # _ ", false)); got != api.ReasonAliasEmpty {
		t.Errorf("an empty alias: %s", got)
	}
	if got := managed(t, tags)[rim.ID].Aliases; !reflect.DeepEqual(got, []string{"rim lighting"}) {
		t.Errorf("aliases: %v", got)
	}
	if err := tags.RemoveAlias(hero.ID, "rim lighting"); err != nil || len(managed(t, tags)[rim.ID].Aliases) != 1 {
		t.Errorf("another tag's alias was taken off: %v", err)
	}
	if err := tags.RemoveAlias(rim.ID, "Rim_Lighting"); err != nil || len(managed(t, tags)[rim.ID].Aliases) != 0 {
		t.Errorf("the alias stayed: %v", err)
	}

	if got := refusal(tags.SetSeries(hero.ID, []int64{saga.ID})); got != api.ReasonTagNotCharacter {
		t.Errorf("a general tag got a series: %s", got)
	}
	if err := tags.SetKind(hero.ID, "character"); err != nil {
		t.Fatal(err)
	}
	if got := refusal(tags.SetSeries(hero.ID, []int64{saga.ID})); got != api.ReasonTagNotSeries {
		t.Errorf("a general tag became a series: %s", got)
	}
	if err := tags.SetKind(saga.ID, "series"); err != nil {
		t.Fatal(err)
	}
	if err := tags.SetSeries(hero.ID, []int64{saga.ID}); err != nil || !reflect.DeepEqual(managed(t, tags)[hero.ID].Series, []int64{saga.ID}) {
		t.Errorf("the series: %v", err)
	}
	if err := tags.SetKind(saga.ID, "general"); err != nil || len(managed(t, tags)[hero.ID].Series) != 0 {
		t.Errorf("a series that is no longer one keeps its character: %v", err)
	}
}

func TestDeletingTagsLeavesTheFiles(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	ev := &events{}
	core.UseEvents(ev.Add)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	noSeededTags(t, tags)
	a := o.rows[0].ID
	wip, _ := tags.AddNew([]int64{a}, "wip")
	tmp, _ := tags.AddNew(nil, "tmp")
	unlisted, _ := tags.AddNew(nil, "unlisted")
	keep, _ := tags.AddNew([]int64{a}, "keep")
	if got := managed(t, tags)[tmp.ID]; got.Count != 0 {
		t.Errorf("a tag on no file: %+v", got)
	}

	if err := tags.Delete(wip.ID); err != nil {
		t.Fatal(err)
	}
	if got := refusal(tags.Delete(wip.ID)); got != api.ReasonTagUnknown {
		t.Errorf("deleted twice: %s", got)
	}
	if n, err := tags.DeleteEmpty(nil); err != nil || n != 0 {
		t.Errorf("deleted %d of no tags named, %v", n, err)
	}
	n, err := tags.DeleteEmpty([]int64{tmp.ID, keep.ID})
	if err != nil || n != 1 {
		t.Errorf("deleted %d empty tags, %v; want 1", n, err)
	}
	eventually(t, "the kept tag's count", func() bool { return managed(t, tags)[keep.ID].Count == 1 })
	list := managed(t, tags)
	if _, ok := list[unlisted.ID]; !ok {
		t.Error("a tag on no file that was not named went")
	}
	delete(list, unlisted.ID)
	if len(list) != 2 || list[keep.ID].Count != 1 { // and the built-in tag NSFW, which stays
		t.Errorf("left: %v", list)
	}
	if rows, _ := o.lib.Rows([]int64{a}); len(rows) != 1 || !reflect.DeepEqual(rows[0].Tags, []int64{keep.ID}) {
		t.Errorf("the file: %+v", rows)
	}
	eventually(t, "the deleting is announced as a reset", func() bool {
		events := idEvents(ev, api.EvTagsChanged)
		return len(events) > 0 && events[len(events)-1].Reset
	})
}

func TestDuplicatesAndNotTheSame(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	tags := NewTagService(core)
	miku, _ := tags.AddNew(nil, "ganyu")
	spaced, _ := tags.AddNew(nil, "hatsune miku x")
	dashed, _ := tags.AddNew(nil, "hatsune-miku-x")
	armour, _ := tags.AddNew(nil, "armour")
	armor, _ := tags.AddNew(nil, "armor")
	if err := tags.AddAlias(miku.ID, "ganyu_genshin", false); err != nil {
		t.Fatal(err)
	}
	// A tag named like another tag's other name, as an import or an older
	// library leaves it: AddNew would put on the tag of that other name.
	mikuID, err := core.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagGeneral, Name: "Ganyu Genshin"})
	if err != nil {
		t.Fatal(err)
	}
	mikuTag := api.Tag{ID: int64(mikuID)}
	got, err := tags.Duplicates()
	if err != nil {
		t.Fatal(err)
	}
	want := []api.TagPair{
		{A: spaced.ID, B: dashed.ID, Reason: "alike"},
		{A: mikuTag.ID, B: miku.ID, Reason: "alias"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pairs %+v, want %+v (armour %d and armor %d are too short)", got, want, armour.ID, armor.ID)
	}
	if err := tags.NotDuplicates(dashed.ID, spaced.ID); err != nil {
		t.Fatal(err)
	}
	if got := refusal(tags.NotDuplicates(dashed.ID, 999)); got != api.ReasonTagUnknown {
		t.Errorf("a pair with an unknown tag: %s", got)
	}
	if got, _ := tags.Duplicates(); len(got) != 1 || got[0].Reason != "alias" {
		t.Errorf("after Not the same: %+v", got)
	}
	// A merge of either tag forgets the answer: the pair is pointed out again.
	other, _ := tags.AddNew(nil, "hatsune miku y")
	if err := tags.Merge(other.ID, spaced.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := tags.Duplicates(); len(got) != 2 {
		t.Errorf("after a merge: %+v", got)
	}
}

// noSeededTags deletes the medium tags a new library is seeded with (ADR
// 0047 §8), for a test that counts every tag.
func noSeededTags(t *testing.T, tags *TagService) {
	t.Helper()
	if _, err := tags.DeleteEmpty(everyTag(t, tags)); err != nil {
		t.Fatal(err)
	}
}

// everyTag is the ID of every tag, on a file or not.
func everyTag(t *testing.T, tags *TagService) []int64 {
	t.Helper()
	return slices.Collect(maps.Keys(managed(t, tags)))
}

func TestDeleteEmptySparesASuggestedTag(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	noSeededTags(t, tags)
	rin, _ := tags.AddNew(nil, "kagamine rin")
	if _, err := tags.AddNew(nil, "tmp"); err != nil {
		t.Fatal(err)
	}
	a := c.FileID(o.rows[0].ID)
	if err := core.Lib.SetState(tctx, 0, []c.FileID{a}, c.TagID(rin.ID), c.TagSuggested); err != nil {
		t.Fatal(err)
	}
	if n, err := tags.DeleteEmpty(everyTag(t, tags)); err != nil || n != 1 {
		t.Errorf("deleted %d, %v; want tmp alone", n, err)
	}
	if _, ok := managed(t, tags)[rin.ID]; !ok {
		t.Error("the tag only suggested went")
	}
}

func TestIgnoredNamesSayWhichAreBuiltIn(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	review := NewReviewService(core)
	if _, err := review.NotATag([]string{"オリジナル", "1girl", " "}); err != nil {
		t.Fatal(err)
	}
	if err := review.StopIgnoring("absurdres"); err != nil {
		t.Fatal(err)
	}
	list, err := review.Ignored()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 3 || list[0] != (api.IgnoredName{Key: "1girl"}) || list[1] != (api.IgnoredName{Key: "オリジナル"}) {
		t.Fatalf("the owner's names come first: %+v", list)
	}
	for _, n := range list[2:] {
		if !n.BuiltIn || n.Key == "absurdres" {
			t.Errorf("a built-in name: %+v", n)
		}
	}
	if !slicesContain(list, api.IgnoredName{Key: "highres", BuiltIn: true}) {
		t.Errorf("highres is built in: %+v", list)
	}
}

func slicesContain[T comparable](list []T, x T) bool {
	for _, y := range list {
		if y == x {
			return true
		}
	}
	return false
}

// One text, one tag (ADR 0049 §3): a tag takes no name that is another
// tag's other name; one of its own becomes its name alone.
func TestRenamingOntoAnOtherName(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	miku, rin := r.tag(t, c.TagCharacter, "hatsune miku"), r.tag(t, c.TagCharacter, "rin")
	must(t, r.lib.PutAlias(tctx, 0, c.Alias{Text: "miku", Tag: miku}))
	for name, rename := range map[string]func(int64, string) error{"Rename": r.tags.Rename, "RenameKeeping": r.tags.RenameKeeping} {
		err := rename(int64(rin), "Miku")
		if refusal(err) != api.ReasonTagNameIsAlias || apptest.Value(err, "tag") != itoa(miku) {
			t.Errorf("%s onto another tag's other name: %v", name, err)
		}
	}
	if err := r.tags.MergeMany([]int64{int64(r.tag(t, c.TagCharacter, "len"))}, int64(rin), "Miku"); refusal(err) != api.ReasonTagNameIsAlias {
		t.Errorf("a merge under another tag's other name: %v", err)
	}
	must(t, r.tags.SetKind(int64(rin), "person")) // no new name: nothing to check
	must(t, r.tags.Rename(int64(miku), "Miku"))
	if got := managed(t, r.tags)[int64(miku)]; got.Name != "Miku" || len(got.Aliases) != 0 {
		t.Errorf("renamed to its own other name: %+v", got)
	}
	mustTurn(t, newUndo(r.core).Undo, api.StepUndone)
	if got := managed(t, r.tags)[int64(miku)]; got.Name != "hatsune miku" || !slices.Equal(got.Aliases, []string{"miku"}) {
		t.Errorf("after the undo: %+v", got)
	}
	must(t, r.tags.RenameKeeping(int64(miku), "Miku"))
	if got := managed(t, r.tags)[int64(miku)]; got.Name != "Miku" || !slices.Equal(got.Aliases, []string{"hatsune miku"}) {
		t.Errorf("the two names changed places: %+v", got)
	}
}

// A merge may take an other name of a tag folded in as the new name.
func TestMergeManyTakesAnOtherNameOfAPickedTag(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	kept, folded := r.tag(t, c.TagCharacter, "raiden"), r.tag(t, c.TagCharacter, "raiden shogun")
	must(t, r.lib.PutAlias(tctx, 0, c.Alias{Text: "ei", Tag: folded}))
	must(t, r.tags.MergeMany([]int64{int64(folded)}, int64(kept), "Ei"))
	got := managed(t, r.tags)[int64(kept)]
	if want := []string{"raiden", "raiden shogun"}; got.Name != "Ei" || !slices.Equal(slices.Sorted(slices.Values(got.Aliases)), want) {
		t.Errorf("after the merge %q, other names %v", got.Name, got.Aliases)
	}
}

// Names are told apart as the store does: a full-width name another tag has
// is refused naming that tag, before a merge changes anything.
func TestANameInAnotherCharacterFormIsTaken(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	abc, rin, second := r.tag(t, c.TagCharacter, "abc"), r.tag(t, c.TagCharacter, "rin"), r.tag(t, c.TagCharacter, "len")
	before := r.count(t)
	for what, err := range map[string]error{
		"Rename":    r.tags.Rename(int64(rin), "ＡＢＣ"),
		"MergeMany": r.tags.MergeMany([]int64{int64(second)}, int64(rin), "ＡＢＣ"),
	} {
		if refusal(err) != api.ReasonTagNameTaken || apptest.Value(err, "tag") != itoa(abc) {
			t.Errorf("%s onto a taken name: %v", what, err)
		}
	}
	if got := r.count(t); got != before {
		t.Errorf("%d tags after the refusals, %d before", got, before)
	}
	must(t, r.tags.MergeMany([]int64{int64(second)}, int64(rin), "ＲＩＮ")) // its own, written otherwise
}
