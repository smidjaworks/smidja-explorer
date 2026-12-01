package libtest

import (
	"reflect"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

// inViewFixture gives three files red and blue in every state (board 53):
// red confirmed on a, suggested on b, Not sure on cc; blue rejected on a
// with a Not sure item there too, and suggested on cc.
func inViewFixture(t *testing.T, l Store) (files [3]c.FileID, red, blue c.TagID) {
	t.Helper()
	a, b, cc := fill(t, l)
	tags := makeTags(t, l, "red", "blue")
	red, blue = tags[0], tags[1]
	must(t, l.SetState(ctx, 0, []c.FileID{a}, red, c.TagConfirmed))
	must(t, l.SetState(ctx, 0, []c.FileID{a}, blue, c.TagRejected))
	unsure := func(tag c.TagID) c.ReviewItem {
		return c.ReviewItem{
			Kind: c.ReviewUnsure, Type: c.TagGeneral, Key: c.ReviewKey([]c.TagID{tag}), Score: 0.4,
			Candidates: []c.TagAssignment{suggestion(tag, 0.4)},
		}
	}
	_, err := l.SaveMerges(ctx, []c.MergeOutput{
		{File: a, Result: c.MergeResult{Assignments: []c.TagAssignment{}, Review: []c.ReviewItem{unsure(blue)}}},
		{File: b, Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(red, 0.9)}, Review: []c.ReviewItem{}}},
		{File: cc, Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(blue, 0.8)}, Review: []c.ReviewItem{unsure(red)}}},
	})
	must(t, err)
	return [3]c.FileID{a, b, cc}, red, blue
}

func testCountingTagUses(t *testing.T, l Store) {
	_, red, blue := inViewFixture(t, l)
	got, err := l.CountTagUsesIn(ctx, c.Query{})
	must(t, err)
	want := map[c.TagID]c.TagUse{red: {Confirmed: 1, Suggested: 2}, blue: {Suggested: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("in the library: got %v, want %v", got, want)
	}
	top, _ := l.EnsureDir(ctx, p("/lib/a"))
	got, err = l.CountTagUsesIn(ctx, c.Query{Dirs: []c.DirID{top.ID}})
	must(t, err)
	if want := map[c.TagID]c.TagUse{red: {Confirmed: 1, Suggested: 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("in a folder, a rejected tag left out: got %v, want %v", got, want)
	}
}

func testFilteringOnSuggestedTags(t *testing.T, l Store) {
	files, red, blue := inViewFixture(t, l)
	a, b, cc := files[0], files[1], files[2]
	check := func(what string, q c.Query, want ...c.FileID) {
		t.Helper()
		got := query(t, l, q)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", what, got, want)
		}
	}
	check("red, suggested too", c.Query{SuggestedTags: []c.TagID{red}}, a, b, cc)
	check("blue, suggested too: not where rejected", c.Query{SuggestedTags: []c.TagID{blue}}, cc)
	check("red confirmed only", c.Query{AllTags: []c.TagID{red}}, a)
	check("both", c.Query{SuggestedTags: []c.TagID{red, blue}}, cc)
	check("confirmed and suggested together", c.Query{AllTags: []c.TagID{red}, SuggestedTags: []c.TagID{blue}})
}
