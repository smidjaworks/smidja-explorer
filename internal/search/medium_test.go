package search

import "testing"

func TestMediumGroupOf(t *testing.T) {
	for key, names := range map[string]int{"photo": 1, "Art": 4, " ai ": 1, "SCREENSHOT": 1} {
		g, ok := MediumGroupOf(key)
		if !ok || len(g.Names) != names {
			t.Errorf("%q: %v %v, want a group of %d", key, g, ok, names)
		}
	}
	for _, tag := range []string{"sketch", "AI-generated", "", "illustration"} {
		if g, ok := MediumGroupOf(tag); ok {
			t.Errorf("%q names a tag, not the group %v", tag, g)
		}
	}
	if k, ok := MediumKindOf(" Video "); !ok || k != "video" {
		t.Errorf("medium:video names the kind: %q %v", k, ok)
	}
	if _, ok := MediumKindOf("art"); ok {
		t.Error("art is a group of tags, not a kind")
	}
	if len(MediumGroups) != 4 || MediumGroups[1].Key != "art" {
		t.Errorf("the groups are photo, art, ai, screenshot in that order: %v", MediumGroups)
	}
}
