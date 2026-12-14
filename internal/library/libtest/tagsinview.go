package libtest

import (
	"reflect"
	"slices"
	"testing"

	"reflib/internal/testkit"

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
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, red, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, blue, c.TagRejected))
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
	testkit.Must(t, err)
	return [3]c.FileID{a, b, cc}, red, blue
}

func testCountingTagUses(t *testing.T, l Store) {
	_, red, blue := inViewFixture(t, l)
	got, err := l.CountTagUsesIn(ctx, c.Query{})
	testkit.Must(t, err)
	want := map[c.TagID]c.TagUse{red: {Confirmed: 1, Suggested: 2}, blue: {Suggested: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("in the library: got %v, want %v", got, want)
	}
	top, _ := l.EnsureDir(ctx, p("/lib/a"))
	got, err = l.CountTagUsesIn(ctx, c.Query{Dirs: []c.DirID{top.ID}})
	testkit.Must(t, err)
	if want := map[c.TagID]c.TagUse{red: {Confirmed: 1, Suggested: 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("in a folder, a rejected tag left out: got %v, want %v", got, want)
	}
}

// Query.Only keeps the files named of those the rest matches, for the
// listing and for every count over a query (ADR 0059 §5).
func testOnlyKeepsTheFilesNamed(t *testing.T, l Store) {
	files, red, blue := inViewFixture(t, l)
	a, b, cc := files[0], files[1], files[2]
	got := query(t, l, c.Query{Only: []c.FileID{cc, a}})
	slices.Sort(got)
	if want := []c.FileID{a, cc}; !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
	if got := query(t, l, c.Query{Only: []c.FileID{a, b}, SuggestedTags: []c.TagID{blue}}); len(got) != 0 {
		t.Errorf("the other filters still apply: %v", got)
	}
	uses, err := l.CountTagUsesIn(ctx, c.Query{Only: []c.FileID{b}})
	testkit.Must(t, err)
	if want := map[c.TagID]c.TagUse{red: {Suggested: 1}}; !reflect.DeepEqual(uses, want) {
		t.Errorf("uses over one file: got %v, want %v", uses, want)
	}
	counts, err := l.CountTagsIn(ctx, c.Query{Only: []c.FileID{b, cc}})
	testkit.Must(t, err)
	if len(counts) != 0 {
		t.Errorf("confirmed counts over files with none confirmed: %v", counts)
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

// The counts over the whole library, or every file, leave out the files the
// query does: missing ones, and those outside the library folders.
func testCountingTagsLeavesFilesOut(t *testing.T, l Store) {
	files, red, blue := inViewFixture(t, l)
	green := makeTags(t, l, "green")[0]
	testkit.Must(t, l.SetState(ctx, 0, files[:], green, c.TagConfirmed))
	testkit.Must(t, l.MarkMissing(ctx, files[:1]))
	counts, err := l.CountTagsIn(ctx, c.Query{})
	testkit.Must(t, err)
	if want := map[c.TagID]int{green: 2}; !reflect.DeepEqual(counts, want) {
		t.Errorf("confirmed, a missing file left out: got %v, want %v", counts, want)
	}
	uses, err := l.CountTagUsesIn(ctx, c.Query{})
	testkit.Must(t, err)
	want := map[c.TagID]c.TagUse{red: {Suggested: 2}, blue: {Suggested: 1}, green: {Confirmed: 2}}
	if !reflect.DeepEqual(uses, want) {
		t.Errorf("uses, a missing file left out: got %v, want %v", uses, want)
	}
	deep, _ := l.EnsureDir(ctx, p("/lib/a/deep"))
	testkit.Must(t, l.SetLibrary(ctx, deep.ID, true))
	uses, err = l.CountTagUsesIn(ctx, c.Query{WholeLibrary: true})
	testkit.Must(t, err)
	want = map[c.TagID]c.TagUse{red: {Suggested: 1}, blue: {Suggested: 1}, green: {Confirmed: 1}}
	if !reflect.DeepEqual(uses, want) {
		t.Errorf("uses in the library, the files outside it left out: got %v, want %v", uses, want)
	}
	counts, err = l.CountTagsIn(ctx, c.Query{WholeLibrary: true})
	testkit.Must(t, err)
	if want := map[c.TagID]int{green: 1}; !reflect.DeepEqual(counts, want) {
		t.Errorf("confirmed in the library: got %v, want %v", counts, want)
	}
}
