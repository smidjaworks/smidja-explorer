package app

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// refusal is the reason of an API error, or what the error was instead.
func refusal(err error) string {
	var e *api.APIError
	if !errors.As(err, &e) {
		return "not an API error: " + strconv.Quote(errString(err))
	}
	return e.Reason
}

func errString(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

// managed is the tag manager's list by ID.
func managed(t *testing.T, tags *TagService) map[int64]api.TagDTO {
	t.Helper()
	list, err := tags.Managed()
	if err != nil {
		t.Fatal(err)
	}
	out := map[int64]api.TagDTO{}
	for _, d := range list {
		out[d.ID] = d
	}
	return out
}

func TestRenamingOntoATakenNameOffersTheMerge(t *testing.T) {
	core, _, root := newCore(t)
	ev := &events{}
	core.UseEvents(ev.add)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	rim, _ := tags.AddNew([]int64{o.rows[0].ID}, "rim light")
	lite, _ := tags.AddNew([]int64{o.rows[1].ID}, "rim lite")
	eventually(t, "the adding is announced", func() bool { return ev.count(api.EvTagsChanged) == 1 })

	err := tags.Rename(lite.ID, " Rim  Light ")
	var e *api.APIError
	if !errors.As(err, &e) || e.Reason != api.ReasonTagNameTaken || e.Values["tag"] != strconv.FormatInt(rim.ID, 10) {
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
	eventually(t, "the rename is announced as a reset", func() bool { return ev.count(api.EvTagsChanged) == 2 })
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
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a, b := o.rows[0].ID, o.rows[1].ID
	rim, _ := tags.AddNew([]int64{b}, "rim light")
	lite, _ := tags.AddNew([]int64{a, b}, "rim lite")
	ctx := context.Background()
	if err := core.Lib.SetState(ctx, []c.FileID{c.FileID(a)}, c.TagID(rim.ID), c.TagRejected); err != nil {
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
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a := o.rows[0].ID
	rim, _ := tags.AddNew([]int64{a}, "rim light")
	hero, _ := tags.AddNew([]int64{a}, "hero")
	saga, _ := tags.AddNew([]int64{a}, "saga")

	if err := tags.AddAlias(rim.ID, " #Rim_Lighting "); err != nil {
		t.Fatal(err)
	}
	if err := tags.AddAlias(rim.ID, "rim lighting"); err != nil {
		t.Errorf("its own alias again: %v", err)
	}
	err := tags.AddAlias(hero.ID, "RIM LIGHTING")
	var e *api.APIError
	if !errors.As(err, &e) || e.Reason != api.ReasonAliasTaken || e.Values["tag"] != strconv.FormatInt(rim.ID, 10) {
		t.Errorf("another tag's alias: %v", err)
	}
	if got := refusal(tags.AddAlias(rim.ID, " # _ ")); got != api.ReasonAliasEmpty {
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

	if got := refusal(tags.SetSeries(hero.ID, saga.ID)); got != api.ReasonTagNotCharacter {
		t.Errorf("a general tag got a series: %s", got)
	}
	if err := tags.SetKind(hero.ID, "character"); err != nil {
		t.Fatal(err)
	}
	if got := refusal(tags.SetSeries(hero.ID, saga.ID)); got != api.ReasonTagNotSeries {
		t.Errorf("a general tag became a series: %s", got)
	}
	if err := tags.SetKind(saga.ID, "series"); err != nil {
		t.Fatal(err)
	}
	if err := tags.SetSeries(hero.ID, saga.ID); err != nil || managed(t, tags)[hero.ID].Parent != saga.ID {
		t.Errorf("the series: %v", err)
	}
	if err := tags.SetKind(saga.ID, "general"); err != nil || managed(t, tags)[hero.ID].Parent != 0 {
		t.Errorf("a series that is no longer one keeps its character: %v", err)
	}
}

func TestDeletingTagsLeavesTheFiles(t *testing.T) {
	core, _, root := newCore(t)
	ev := &events{}
	core.UseEvents(ev.add)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a := o.rows[0].ID
	wip, _ := tags.AddNew([]int64{a}, "wip")
	tmp, _ := tags.AddNew(nil, "tmp")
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
	n, err := tags.DeleteEmpty()
	if err != nil || n != 1 {
		t.Errorf("deleted %d empty tags, %v; want 1", n, err)
	}
	list := managed(t, tags)
	if len(list) != 1 || list[keep.ID].Count != 1 {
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
