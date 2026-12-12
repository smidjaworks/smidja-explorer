package app

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/api"
)

func TestTagsAddedByHandAreConfirmedAndCounted(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	noSeededTags(t, tags)
	a, b := o.rows[0].ID, o.rows[1].ID

	red, err := tags.AddNew([]int64{a, b}, "  rim   light ")
	if err != nil || red.Name != "rim light" || red.Type != "general" || red.Count != 2 {
		t.Fatalf("new tag: %+v, %v", red, err)
	}
	again, err := tags.AddNew([]int64{b}, "rim light")
	if err != nil || again.ID != red.ID {
		t.Errorf("the same name made another tag: %+v, %v", again, err)
	}
	blue, _ := tags.AddNew([]int64{a}, "blue")
	counts, _ := tags.Counts([]int64{a, b})
	if want := []api.TagCount{{Tag: red.ID, Count: 2}, {Tag: blue.ID, Count: 1}}; !reflect.DeepEqual(counts, want) {
		t.Errorf("counts: got %v, want %v", counts, want)
	}
	list, _ := tags.Tags()
	list = slices.DeleteFunc(list, func(t api.Tag) bool { return t.Builtin != "" }) // NSFW, in every library
	if len(list) != 2 || list[0].ID != red.ID || list[1].ID != blue.ID {
		t.Errorf("most used first: %+v", list)
	}
	detail, _ := o.lib.Detail(a)
	if len(detail.Tags) != 2 || detail.Tags[0].Name != "blue" || detail.Tags[1].Name != "rim light" {
		t.Errorf("the viewer's tags: %+v", detail.Tags)
	}

	if err := tags.TakeOff([]int64{a}, red.ID); err != nil {
		t.Fatal(err)
	}
	detail, _ = o.lib.Detail(a)
	if len(detail.Tags) != 1 || detail.Tags[0].Tag != blue.ID {
		t.Errorf("after taking one off: %+v", detail.Tags)
	}
}

func TestATagNeedsANameAndMustExist(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	var e *api.APIError
	if _, err := tags.AddNew([]int64{o.rows[0].ID}, "   "); !errors.As(err, &e) || e.Reason != api.ReasonTagNameEmpty {
		t.Errorf("an empty name: %v", err)
	}
	if err := tags.Add([]int64{o.rows[0].ID}, 999); !errors.As(err, &e) || e.Reason != api.ReasonTagUnknown {
		t.Errorf("an unknown tag: %v", err)
	}
}

func TestTheTagsOfAViewOfRowsAndADescription(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a, b := o.rows[0].ID, o.rows[1].ID
	red, _ := tags.AddNew([]int64{a, b}, "red")
	blue, _ := tags.AddNew([]int64{a}, "blue")

	view := api.Filter{Dirs: []int64{o.loc.Dir.ID}, AllTags: []int64{blue.ID}}
	counts, err := tags.InView(view)
	want := []api.TagInView{{Tag: red.ID, Kind: "general", Count: 2}, {Tag: blue.ID, Kind: "general", Count: 1}}
	if err != nil || !reflect.DeepEqual(counts, want) {
		t.Errorf("in view, its own tag filter left out: got %v, %v; want %v", counts, err, want)
	}
	rows, _ := o.lib.Rows([]int64{a, b, o.rows[2].ID})
	if len(rows) != 3 || len(rows[0].Tags) != 2 || !reflect.DeepEqual(rows[1].Tags, []int64{red.ID}) || rows[2].Tags == nil || len(rows[2].Tags) != 0 {
		t.Errorf("rows' tags: %v / %v / %v", rows[0].Tags, rows[1].Tags, rows[2].Tags)
	}
	if err := tags.SetDescription(red.ID, "  The colour of a stop sign. "); err != nil {
		t.Fatal(err)
	}
	list, _ := tags.Tags()
	if list[0].ID != red.ID || list[0].Description != "The colour of a stop sign." {
		t.Errorf("description: %+v", list[0])
	}
}

func TestTheAnsweredFilesAreCountedByTagType(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a, b := o.rows[0].ID, o.rows[1].ID
	if _, err := tags.AddNew([]int64{a, b}, "red"); err != nil {
		t.Fatal(err)
	}
	got, err := tags.AnsweredFiles()
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]int{"general": 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSeveralTagsAreAddedAsOneStepOfUndo(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags, undo := NewTagService(core), newUndo(core)
	a, b, other := o.rows[0].ID, o.rows[1].ID, o.rows[2].ID
	red, _ := tags.AddNew([]int64{other}, "red")
	blue, _ := tags.AddNew([]int64{other}, "blue")
	counts := func() []api.TagCount {
		t.Helper()
		got, err := tags.Counts([]int64{a, b})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	var e *api.APIError
	if err := tags.AddMany([]int64{a, b}, []int64{red.ID, 999}); !errors.As(err, &e) || e.Reason != api.ReasonTagUnknown || len(counts()) != 0 {
		t.Fatalf("an unknown tag among them: %v, then %v", err, counts())
	}
	if err := tags.AddMany([]int64{a, b}, []int64{blue.ID, red.ID, blue.ID}); err != nil {
		t.Fatal(err)
	}
	added := []api.TagCount{{Tag: red.ID, Count: 2}, {Tag: blue.ID, Count: 2}}
	if got := counts(); !reflect.DeepEqual(got, added) {
		t.Errorf("after adding: %v; want %v", got, added)
	}
	hist, err := undo.History(10)
	if err != nil || hist.Undo.Action != "tags.addMany" || hist.Undo.Files != 2 ||
		hist.Undo.Args["tag"] != "blue" || hist.Undo.Args["second"] != "red" || hist.Undo.Args["tags"] != "2" {
		t.Fatalf("the step: %+v, %v", hist.Undo, err)
	}
	if res, err := undo.Undo(); err != nil || res.State != api.StepUndone {
		t.Fatalf("undo: %+v, %v", res, err)
	}
	if got := counts(); len(got) != 0 {
		t.Errorf("one undo left %v", got)
	}
	if res, err := undo.Redo(); err != nil || res.State != api.StepDone {
		t.Fatalf("redo: %+v, %v", res, err)
	}
	if got := counts(); !reflect.DeepEqual(got, added) {
		t.Errorf("after redo: %v; want %v", got, added)
	}

	green, _ := tags.AddNew([]int64{other}, "green")
	if err := tags.AddMany([]int64{a}, []int64{green.ID, green.ID}); err != nil {
		t.Fatal(err)
	}
	if hist, _ := undo.History(10); hist.Undo.Action != "tags.add" || hist.Undo.Args["tag"] != "green" || hist.Undo.Files != 1 {
		t.Errorf("one tag is Add's step: %+v", hist.Undo)
	}
	if err := tags.AddMany([]int64{a}, nil); err != nil {
		t.Errorf("no tag: %v", err)
	}
}

// Applies to (ADR 0053): one step, refused for an unknown media or tag,
// and nothing written when it is already so.
func TestATagSaysWhichFilesItIsFor(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	red, _ := tags.AddNew([]int64{o.rows[0].ID}, "red")
	if red.Media != "any" {
		t.Errorf("a new tag is for %q, want any", red.Media)
	}
	if got := refusal(tags.SetMedia(red.ID, "sound")); got != api.ReasonTagMediaUnknown {
		t.Errorf("an unknown media: %s", got)
	}
	if got := refusal(tags.SetMedia(999, "image")); got != api.ReasonTagUnknown {
		t.Errorf("an unknown tag: %s", got)
	}
	media := func() string {
		list, err := tags.Tags()
		if err != nil || list[0].ID != red.ID {
			t.Fatalf("tags %+v, %v", list, err)
		}
		return list[0].Media
	}
	must(t, tags.SetMedia(red.ID, "image"))
	must(t, tags.SetMedia(red.ID, "image")) // already so: no step
	if got := media(); got != "image" {
		t.Errorf("set to images: %q", got)
	}
	undo := newUndo(core)
	mustTurn(t, undo.Undo, api.StepUndone)
	if got := media(); got != "any" {
		t.Errorf("undone: %q, want any", got)
	}
	mustTurn(t, undo.Redo, api.StepDone)
	if got := media(); got != "image" {
		t.Errorf("done again: %q", got)
	}
}
