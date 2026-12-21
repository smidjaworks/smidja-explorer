package userguide

import "testing"

func TestReleasesAreTheVersionsSections(t *testing.T) {
	t.Parallel()
	got := Releases([]byte("# What is new\n\nLead.\n\n## Verze 0.2.0\n\n- Two\n\n## Version 0.1.0\n\nFirst.\n\n- One\n\n## Related\n\n- [x](x.md)\n"))
	if len(got) != 2 {
		t.Fatalf("%d releases, want 2: %+v", len(got), got)
	}
	if got[0].Version != "0.2.0" || got[0].Heading != "Verze 0.2.0" || string(got[0].Notes) != "- Two\n" {
		t.Errorf("the first: %+v", got[0])
	}
	if got[1].Version != "0.1.0" || string(got[1].Notes) != "First.\n\n- One\n" {
		t.Errorf("the second: %q", got[1].Notes)
	}
}
