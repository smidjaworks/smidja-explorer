package search

import (
	"testing"

	c "reflib/internal/contracts"
)

func TestTagKindKnowsEveryKindAndNoShortForm(t *testing.T) {
	want := map[string]c.TagType{
		"character": c.TagCharacter, "series": c.TagSeries, "copyright": c.TagSeries, "person": c.TagPerson,
		"artist": c.TagArtist, "medium": c.TagMedium, "subject": c.TagSubject, "general": c.TagGeneral,
		"meta": c.TagMeta, "ARTIST": c.TagArtist, "Copyright": c.TagSeries,
		"cosplayer": c.TagPerson, "model": c.TagPerson, // the namespaces of tagkey
	}
	for key, kind := range want {
		if got, ok := TagKind(key); !ok || got != kind {
			t.Errorf("TagKind(%q) = %q, %v; want %q", key, got, ok, kind)
		}
	}
	for _, key := range []string{"tag", "a", "c", "wip", "site", "kind", ""} {
		if got, ok := TagKind(key); ok {
			t.Errorf("TagKind(%q) = %q, want none", key, got)
		}
	}
	for _, kind := range c.TagKinds {
		if got, ok := TagKind(string(kind)); !ok || got != kind {
			t.Errorf("the kind %q is not named by its own key", kind)
		}
	}
}

func TestSplitKind(t *testing.T) {
	cases := []struct {
		in   string
		kind c.TagType
		name string
	}{
		{"Shenhe", "", "Shenhe"},
		{"  rim light ", "", "rim light"},
		{"artist:Shenhe", c.TagArtist, "Shenhe"},
		{"ARTIST:  Shenhe ", c.TagArtist, "Shenhe"},
		{`artist:"xyz art"`, c.TagArtist, "xyz art"},
		{`artist:"xyz art`, c.TagArtist, "xyz art"},
		{"copyright:Genshin Impact", c.TagSeries, "Genshin Impact"},
		{"character:shenhe", c.TagCharacter, "shenhe"},
		{"series:x", c.TagSeries, "x"},
		{"person:lee", c.TagPerson, "lee"},
		{"medium:photo", c.TagMedium, "photo"},
		{"medium:AI-generated", c.TagMedium, "AI-generated"},
		{"subject:cosplay", c.TagSubject, "cosplay"},
		{"general:coat", c.TagGeneral, "coat"},
		{"meta:scan", c.TagMeta, "scan"},
		{"artist:", c.TagArtist, ""},
		{"artist:re:zero", c.TagArtist, "re:zero"},
		{"re:zero", "", "re:zero"},
		{"wip:coat", "", "wip:coat"},
		{"a:alpha", "", "a:alpha"},
		{"tag:coat", "", "tag:coat"},
		{"artist :x", "", "artist :x"},
	}
	for _, tc := range cases {
		if kind, name := SplitKind(tc.in); kind != tc.kind || name != tc.name {
			t.Errorf("SplitKind(%q) = %q, %q; want %q, %q", tc.in, kind, name, tc.kind, tc.name)
		}
	}
}
