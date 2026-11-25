package app

import (
	"testing"
)

func TestTheThemeIsStoredAndAnUnknownOneFollowsTheSystem(t *testing.T) {
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	got, err := set.Get()
	if err != nil || got.Theme != "system" {
		t.Fatalf("before any choice: %q, %v", got.Theme, err)
	}
	for _, c := range []struct{ asked, kept string }{{"graphite", "graphite"}, {"paper", "paper"}, {"neon", "system"}} {
		got.Theme = c.asked
		if err := set.Set(got); err != nil {
			t.Fatal(err)
		}
		back, err := set.Get()
		if err != nil || back.Theme != c.kept {
			t.Errorf("asked %q: kept %q, %v", c.asked, back.Theme, err)
		}
	}
}
