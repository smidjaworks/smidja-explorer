package libtest

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The tag manager's store methods (ADR 0034).

// tagByID reads the vocabulary by ID.
func tagByID(t *testing.T, l Store) map[c.TagID]c.Tag {
	t.Helper()
	tags, err := l.Tags(ctx, "")
	testkit.Must(t, err)
	out := map[c.TagID]c.Tag{}
	for _, x := range tags {
		out[x.ID] = x
	}
	return out
}

// aliasesOf is every alias by text.
func aliasesOf(t *testing.T, l Store) map[string]c.TagID {
	t.Helper()
	as, err := l.Aliases(ctx)
	testkit.Must(t, err)
	out := map[string]c.TagID{}
	for _, a := range as {
		out[a.Text] = a.Tag
	}
	return out
}

func testRenamingOntoATakenName(t *testing.T, l Store) {
	rim, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	lite, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim lite"})
	art, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagArtist, Name: "Rim Light"})
	if _, err := l.PutTag(ctx, 0, c.Tag{ID: lite, Type: c.TagGeneral, Name: "Rim Light"}); !errors.Is(err, c.ErrTagTaken) {
		t.Errorf("renamed onto a taken name: %v", err)
	}
	if _, err := l.PutTag(ctx, 0, c.Tag{ID: art, Type: c.TagGeneral, Name: "Rim Light"}); !errors.Is(err, c.ErrTagTaken) {
		t.Errorf("retyped onto a taken name: %v", err)
	}
	if _, err := l.PutTag(ctx, 0, c.Tag{ID: rim, Type: c.TagGeneral, Name: "Rim light"}); err != nil {
		t.Errorf("a tag's own name in another case: %v", err)
	}
	if got := tagByID(t, l)[lite].Name; got != "rim lite" {
		t.Errorf("the refused rename changed the name to %q", got)
	}
}

func testAliasesAreAddedAndRemoved(t *testing.T, l Store) {
	rim, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "rimlight", Tag: rim}))
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "rim lighting", Tag: rim}))
	testkit.Must(t, l.DeleteAlias(ctx, 0, "rimlight"))
	if got, want := aliasesOf(t, l), map[string]c.TagID{"rim lighting": rim}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if err := l.DeleteAlias(ctx, 0, "rimlight"); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("removed an alias twice: %v", err)
	}
}

// noSeeds deletes the medium tags a new library is seeded with, for a
// test that counts every tag (ownTags).
func noSeeds(t *testing.T, l Store) {
	t.Helper()
	_, err := l.DeleteEmptyTags(ctx, 0, nil)
	testkit.Must(t, err)
}

// ownTags is tagByID without the tags that come with the app.
func ownTags(t *testing.T, l Store) map[c.TagID]c.Tag {
	t.Helper()
	out := tagByID(t, l)
	maps.DeleteFunc(out, func(_ c.TagID, x c.Tag) bool { return x.Builtin != "" })
	return out
}

func testDeletingATag(t *testing.T, l Store) {
	noSeeds(t, l)
	a, b, _ := fill(t, l)
	series, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagSeries, Name: "saga"})
	hero, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagCharacter, Name: "hero"})
	testkit.Must(t, l.SetSeries(ctx, 0, hero, []c.TagID{series}))
	wip, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "wip"})
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "draft", Tag: wip}))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a, b}, wip, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, series, c.TagConfirmed))

	testkit.Must(t, l.DeleteTag(ctx, 0, wip))
	testkit.Must(t, l.DeleteTag(ctx, 0, series))
	tags := ownTags(t, l)
	if _, ok := tags[wip]; ok || len(tags) != 1 || tags[hero].Series != nil {
		t.Errorf("after deleting: %v; the character keeps no series", tags)
	}
	if got := aliasesOf(t, l); len(got) != 0 {
		t.Errorf("aliases left: %v", got)
	}
	if got := states(t, l, a); len(got) != 0 {
		t.Errorf("a still carries %v", got)
	}
	if ids := query(t, l, c.Query{}); len(ids) != 3 {
		t.Errorf("the files were touched: %v", ids)
	}
	if err := l.DeleteTag(ctx, 0, wip); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("deleted twice: %v", err)
	}
}

func testDeletingTheEmptyTags(t *testing.T, l Store) {
	noSeeds(t, l)
	a, b, _ := fill(t, l)
	used, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "used"})
	tmp, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "tmp"})
	off, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "taken off"})
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, used, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, off, c.TagRejected))

	kept, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "kept"})

	// Of the tags named, only those on no file go; none named is none.
	gone, err := l.DeleteEmptyTags(ctx, 0, []c.TagID{})
	if err != nil || len(gone) != 0 {
		t.Errorf("none named: %v, %v", gone, err)
	}
	gone, err = l.DeleteEmptyTags(ctx, 0, []c.TagID{kept, used, 9999})
	testkit.Must(t, err)
	if want := []c.TagID{kept}; !reflect.DeepEqual(gone, want) {
		t.Errorf("deleted %v of those named, want %v", gone, want)
	}
	gone, err = l.DeleteEmptyTags(ctx, 0, nil)
	testkit.Must(t, err)
	if want := []c.TagID{tmp, off}; !reflect.DeepEqual(gone, want) {
		t.Errorf("deleted %v, want %v", gone, want)
	}
	if tags := ownTags(t, l); len(tags) != 1 || tags[used].Name != "used" {
		t.Errorf("left: %v", tags)
	}
	if gone, err := l.DeleteEmptyTags(ctx, 0, nil); err != nil || len(gone) != 0 {
		t.Errorf("again: %v, %v", gone, err)
	}
}

func testMergingTags(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	rim, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	lite, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "Rim_Lite"})
	testkit.Must(t, l.SetTagDescription(ctx, 0, lite, "Light from behind."))
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "rimlite", Tag: lite}))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, rim, c.TagRejected))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a, b, cc}, lite, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, rim, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, lite, c.TagRejected))

	testkit.Must(t, l.MergeTags(ctx, 0, lite, rim))
	for f, want := range map[c.FileID]map[c.TagID]c.TagState{
		a:  {rim: c.TagConfirmed}, // confirmed on one, taken off the other: kept
		b:  {rim: c.TagConfirmed},
		cc: {rim: c.TagConfirmed},
	} {
		if got := states(t, l, f); !reflect.DeepEqual(got, want) {
			t.Errorf("file %d: got %v, want %v", f, got, want)
		}
	}
	tags := tagByID(t, l)
	if _, ok := tags[lite]; ok || tags[rim].Description != "Light from behind." {
		t.Errorf("after the merge: %v", tags)
	}
	if got, want := aliasesOf(t, l), map[string]c.TagID{"rim lite": rim, "rimlite": rim}; !reflect.DeepEqual(got, want) {
		t.Errorf("aliases: got %v, want %v", got, want)
	}
	if err := l.MergeTags(ctx, 0, lite, rim); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("merged a deleted tag: %v", err)
	}
}

func testMergingKeepsTheDescriptionAndMovesCharacters(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	old, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagSeries, Name: "saga"})
	saga, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagSeries, Name: "the saga"})
	hero, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagCharacter, Name: "hero"})
	testkit.Must(t, l.SetSeries(ctx, 0, hero, []c.TagID{old}))
	testkit.Must(t, l.SetTagDescription(ctx, 0, old, "old"))
	testkit.Must(t, l.SetTagDescription(ctx, 0, saga, "kept"))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, old, c.TagSuggested))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, saga, c.TagRejected))

	testkit.Must(t, l.MergeTags(ctx, 0, old, saga))
	tags := tagByID(t, l)
	if tags[saga].Description != "kept" || !slices.Equal(tags[hero].Series, []c.TagID{saga}) {
		t.Errorf("after the merge: %v", tags)
	}
	if got, want := states(t, l, a), map[c.TagID]c.TagState{saga: c.TagRejected}; !reflect.DeepEqual(got, want) {
		t.Errorf("a: got %v, want %v; a decision wins over a suggestion", got, want)
	}
}
