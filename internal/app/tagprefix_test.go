package app

import (
	"reflect"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

func TestAddNewReadsEveryKindPrefix(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	noSeededTags(t, tags)
	a := []int64{o.rows[0].ID}
	cases := map[string]string{
		"character:Shenhe": "character", "series:Genshin": "series", "copyright:Honkai": "series",
		"person:Lee": "person", "artist:Xyz": "artist", "medium:Photo": "medium", "subject:Cosplay": "subject",
		"general:Coat": "general", "meta:Scan": "meta", "ARTIST:  Big   Brush ": "artist", `artist:"xyz art"`: "artist",
	}
	for text, kind := range cases {
		tag, err := tags.AddNew(a, text)
		if err != nil || tag.Type != kind || tag.Count != 1 {
			t.Errorf("AddNew(%q) = %+v, %v; want a %s tag", text, tag, err, kind)
		}
		again, err := tags.AddNew(a, text)
		if err != nil || again.ID != tag.ID {
			t.Errorf("AddNew(%q) again made another tag: %+v, %v", text, again, err)
		}
	}
	if tag, _ := tags.AddNew(a, "artist:Big Brush"); tag.Name != "Big Brush" {
		t.Errorf("the name after the prefix: %q", tag.Name)
	}
}

func TestAddNewNeverCrossesAStatedKind(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	noSeededTags(t, tags)
	a := []int64{o.rows[0].ID}
	shenhe, _ := tags.AddNew(a, "character:Shenhe")
	artist, err := tags.AddNew(a, "artist:shenhe")
	if err != nil || artist.ID == shenhe.ID || artist.Type != "artist" {
		t.Fatalf("a stated kind found the character: %+v, %v", artist, err)
	}
	if err := tags.AddAlias(shenhe.ID, "shen he", false); err != nil {
		t.Fatal(err)
	}
	if byAlias, _ := tags.AddNew(a, "character:Shen_He"); byAlias.ID != shenhe.ID {
		t.Errorf("the other name of a character: %+v", byAlias)
	}
	if other, _ := tags.AddNew(a, "person:shen he"); other.ID == shenhe.ID || other.Type != "person" {
		t.Errorf("another kind's other name was taken: %+v", other)
	}
	if bare, _ := tags.AddNew(a, "SHENHE"); bare.ID != shenhe.ID {
		t.Errorf("without a prefix, the tag of the name in any kind: %+v", bare)
	}
	if fresh, _ := tags.AddNew(a, "Kuro"); fresh.Type != "general" {
		t.Errorf("without a prefix, a new tag is General: %+v", fresh)
	}
}

func TestAddNewTakesAnUnknownPrefixAndAColonAsText(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	noSeededTags(t, tags)
	a := []int64{o.rows[0].ID}
	// In this order: once the series exists, a bare "Re:Zero" is that tag.
	for _, c := range []struct{ text, name, kind string }{
		{"wip:coat", "wip:coat", "general"},
		{"a:alpha", "a:alpha", "general"},
		{"Re:Zero", "Re:Zero", "general"},
		{"series:Re:Zero", "Re:Zero", "series"},
	} {
		tag, err := tags.AddNew(a, c.text)
		if err != nil || tag.Name != c.name || tag.Type != c.kind {
			t.Errorf("AddNew(%q) = %+v, %v; want %s %q", c.text, tag, err, c.kind, c.name)
		}
	}
	if _, err := tags.AddNew(a, "artist:  "); refusal(err) != api.ReasonTagNameEmpty {
		t.Errorf("a key with nothing after it: %v", err)
	}
}

func TestCompleteAnswersTheKindAndTheTagsFound(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	noSeededTags(t, tags)
	a := []int64{o.rows[0].ID}
	shenhe, _ := tags.AddNew(a, "character:Shenhe")
	shen, _ := tags.AddNew(a, "artist:Shen")
	ashen, _ := tags.AddNew(a, "artist:Ashen")
	brush, _ := tags.AddNew(a, "artist:Brush")
	if err := tags.AddAlias(brush.ID, "shen brush", false); err != nil {
		t.Fatal(err)
	}
	coat, _ := tags.AddNew(a, "wip:coat")
	cases := []struct {
		text string
		want api.TagCompletion
	}{
		{"shen", api.TagCompletion{Name: "shen", Tags: []int64{shen.ID, shenhe.ID, ashen.ID, brush.ID}, Match: shen.ID}},
		{"artist:Shen", api.TagCompletion{Kind: "artist", Name: "Shen", Tags: []int64{shen.ID, ashen.ID, brush.ID}, Match: shen.ID}},
		{"character:shen", api.TagCompletion{Kind: "character", Name: "shen", Tags: []int64{shenhe.ID}}},
		{"ARTIST:", api.TagCompletion{Kind: "artist", Tags: []int64{ashen.ID, brush.ID, shen.ID}}},
		{"person:Shen", api.TagCompletion{Kind: "person", Name: "Shen", Tags: []int64{}}},
		{"copyright:x", api.TagCompletion{Kind: "series", Name: "x", Tags: []int64{}}},
		{"wip:coat", api.TagCompletion{Name: "wip:coat", Tags: []int64{coat.ID}, Match: coat.ID}},
		{"", api.TagCompletion{Tags: []int64{}}},
	}
	for _, tc := range cases {
		got, err := tags.Complete(tc.text)
		tc.want.Choose = []int64{}
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Complete(%q) = %+v, %v; want %+v", tc.text, got, err, tc.want)
		}
	}
}

func TestAddNewFindsAnOtherNameWithoutAPrefix(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	noSeededTags(t, tags)
	a := []int64{o.rows[0].ID}
	shenhe, _ := tags.AddNew(a, "character:Shenhe")
	if err := tags.AddAlias(shenhe.ID, "シェンヘ", false); err != nil {
		t.Fatal(err)
	}
	got, err := tags.Complete("シェンヘ")
	if err != nil || got.Match != shenhe.ID || len(got.Tags) == 0 || got.Tags[0] != shenhe.ID {
		t.Errorf("Complete of an other name = %+v, %v; want Shenhe matched and first", got, err)
	}
	again, err := tags.AddNew(a, "シェンヘ")
	if err != nil || again.ID != shenhe.ID {
		t.Errorf("AddNew of an other name made %+v, %v; want Shenhe", again, err)
	}
	if mine, _ := tags.AddNew(a, "artist:シェンヘ"); mine.ID == shenhe.ID || mine.Type != "artist" {
		t.Errorf("with another kind's prefix, the other name was taken: %+v", mine)
	}
}

func TestAnOtherNameOfSeveralKindsIsAChoice(t *testing.T) {
	t.Parallel()
	l := tagLookup{
		tags:    []c.Tag{{ID: 1, Type: c.TagCharacter, Name: "Shenhe"}, {ID: 2, Type: c.TagArtist, Name: "xyz"}},
		aliases: map[c.TagID][]string{1: {"shen"}, 2: {"shen"}},
	}
	if id, choose := l.match("", "Shen"); id != 0 || !reflect.DeepEqual(choose, []c.TagID{1, 2}) {
		t.Errorf("match = %d, %v; want none and both to choose from", id, choose)
	}
	if id, choose := l.match(c.TagArtist, "Shen"); id != 2 || choose != nil {
		t.Errorf("with a kind, match = %d, %v; want the artist", id, choose)
	}
}
