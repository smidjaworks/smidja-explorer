package tagkey

import (
	"testing"

	c "reflib/internal/contracts"
)

func TestSplitNamespace(t *testing.T) {
	cases := []struct {
		in, ns, rest string
		ok           bool
	}{
		{"artist:Shenhe", "artist", "Shenhe", true},
		{"ARTIST:  Shenhe ", "artist", "Shenhe", true},
		{"copyright:Genshin Impact", "copyright", "Genshin Impact", true},
		{"cosplayer:lee", "cosplayer", "lee", true},
		{"artist:re:zero", "artist", "re:zero", true},
		{"artist:", "", "", false},   // nothing after it: the text is the name
		{"artist:  ", "", "", false}, // the same
		{"re:zero", "", "", false},   // an unknown prefix is part of the name
		{"medium:photo", "", "", false},
		{"Shenhe", "", "", false},
	}
	for _, tc := range cases {
		ns, rest, ok := SplitNamespace(tc.in)
		if ns != tc.ns || rest != tc.rest || ok != tc.ok {
			t.Errorf("SplitNamespace(%q) = %q, %q, %v; want %q, %q, %v", tc.in, ns, rest, ok, tc.ns, tc.rest, tc.ok)
		}
	}
}

func TestNamespaceKind(t *testing.T) {
	want := map[string]c.TagType{
		"artist": c.TagArtist, "Character": c.TagCharacter, "copyright": c.TagSeries, "series": c.TagSeries,
		"cosplayer": c.TagPerson, "model": c.TagPerson, "person": c.TagPerson, "general": c.TagGeneral, "META": c.TagMeta,
	}
	for ns, kind := range want {
		if got, ok := NamespaceKind(ns); !ok || got != kind {
			t.Errorf("NamespaceKind(%q) = %q, %v; want %q", ns, got, ok, kind)
		}
	}
	for _, ns := range []string{"", "medium", "subject", "tag", "wip"} {
		if got, ok := NamespaceKind(ns); ok {
			t.Errorf("NamespaceKind(%q) = %q, want none", ns, got)
		}
	}
}
