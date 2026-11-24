package app

import (
	"errors"
	"reflect"
	"testing"

	"reflib/internal/api"
)

func TestTagsAddedByHandAreConfirmedAndCounted(t *testing.T) {
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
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
	if len(detail.Tags) != 1 || detail.Tags[0].TagID != blue.ID {
		t.Errorf("after taking one off: %+v", detail.Tags)
	}
}

func TestATagNeedsANameAndMustExist(t *testing.T) {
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
