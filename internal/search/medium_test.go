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
	if len(MediumGroups) != 4 || MediumGroups[1].Key != "art" {
		t.Errorf("the groups are photo, art, ai, screenshot in that order: %v", MediumGroups)
	}
}
