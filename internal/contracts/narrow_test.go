package contracts_test

import (
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

// Each field of a query is told apart: a new one fails here until
// NarrowedBy knows it, or it is named as one that narrows nothing.
func TestEveryFieldOfAQueryIsToldApart(t *testing.T) {
	want := map[string]c.Narrow{
		"Dirs": c.ByPlace, "NotUnder": c.ByPlace, "Collection": c.ByPlace, "Site": c.ByPlace, "Batch": c.ByPlace,
		"AllTags": c.ByTags, "AnyTags": c.ByTags, "NoTags": c.ByTags, "TagSets": c.ByTags, "SuggestedTags": c.ByTags,
		"Media": c.ByTags, "NoMedia": c.ByTags, "MediaKinds": c.ByTags, "NoMediaKinds": c.ByTags,
		"People": c.ByTags, "NoPeople": c.ByTags, "FaceUnsure": c.ByTags,
		"Text": c.BySearch, "Words": c.BySearch, "Colours": c.BySearch, "Sizes": c.BySearch, "Unsized": c.BySearch,
		"Sequences": c.BySearch, "SimilarTo": c.BySearch, "Only": c.BySearch,
		"Missing": c.ByState, "Unprobed": c.ByState, "NeedsReview": c.ByState, "Kinds": c.ByState, "Exts": c.ByState,
		"Recursive": 0, "InLibrary": 0, "WholeLibrary": 0, "ShowHidden": 0, "AppFiles": 0, "Semantic": 0,
		"TagStates": 0, "OwnersOnly": 0, "FoldSequences": 0, "FoldGroups": 0, "Nsfw": 0, "Order": 0,
	}
	fields := reflect.TypeFor[c.Query]()
	for i := range fields.NumField() {
		name := fields.Field(i).Name
		by, known := want[name]
		if !known {
			t.Errorf("Query.%s: say in NarrowedBy, and here, whether it narrows a list", name)
			continue
		}
		var q c.Query
		setAny(t, reflect.ValueOf(&q).Elem().Field(i))
		if got := q.NarrowedBy(); got != by {
			t.Errorf("a query with %s is narrowed by %b, want %b", name, got, by)
		}
	}
}

// setAny gives a field a value that is not its zero one.
func setAny(t *testing.T, v reflect.Value) {
	t.Helper()
	switch {
	case v.Kind() == reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
	case v.Kind() == reflect.Bool:
		v.SetBool(true)
	case v.Kind() == reflect.String:
		v.SetString("x")
	case v.CanInt():
		v.SetInt(1)
	case v.CanUint():
		v.SetUint(1)
	default:
		t.Fatalf("a field of kind %s: give it a value here", v.Kind())
	}
}
