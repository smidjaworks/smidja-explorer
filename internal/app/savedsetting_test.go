package app

import (
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
)

// savedSetting is one of the settings with a save of their own: its
// default until changed, kept between starts, left alone by Set, refused
// when not offered, and the default when what is stored is not offered or
// does not parse.
type savedSetting[T comparable] struct {
	key    string                          // the stored setting
	read   func(api.Settings) T            // the value in the settings
	save   func(*SettingsService, T) error // its own save
	def    T                               // until changed
	other  T                               // an offered value not the default
	bad    T                               // a value not offered
	reason string                          // the refusal of bad
	stored []string                        // stored values read as the default
}

// checkSavedSetting runs the checks every saved setting passes.
func checkSavedSetting[T comparable](t *testing.T, s savedSetting[T]) {
	t.Helper()
	core := newBareCore(t)
	set := NewSettingsService(core)
	got, err := set.get()
	if err != nil || s.read(got) != s.def {
		t.Fatalf("before any change: %v, %v", s.read(got), err)
	}
	must(t, s.save(set, s.other))
	must(t, set.Set(got)) // carries the old value, which Set leaves
	if back, err := NewSettingsService(core).get(); err != nil || s.read(back) != s.other {
		t.Errorf("read back: %v, %v", s.read(back), err)
	}
	if err := s.save(set, s.bad); reason(err) != s.reason {
		t.Errorf("%v, not offered: %v", s.bad, err)
	}
	if back, _ := set.get(); s.read(back) != s.other {
		t.Errorf("after the refusal: %v", s.read(back))
	}
	for _, stored := range s.stored {
		must(t, core.Lib.PutSetting(tctx, s.key, stored))
		if got, err := NewSettingsService(core).get(); err != nil || s.read(got) != s.def {
			t.Errorf("stored %s: %v, %v", stored, s.read(got), err)
		}
	}
}

// The one size of the tiles (board 66).
func TestTheTileSizeIsKeptAndChecked(t *testing.T) {
	t.Parallel()
	checkSavedSetting(t, savedSetting[int]{
		key: "tileSize", read: func(s api.Settings) int { return s.TileSize },
		save: (*SettingsService).SaveTileSize,
		def:  thumbwork.DefaultTileSize, other: 640, bad: 200, reason: api.ReasonTileSize,
		stored: []string{"999", "\"big\""},
	})
}

// The one spacing of the grids (board 154).
func TestTheGridSpacingIsKeptAndChecked(t *testing.T) {
	t.Parallel()
	checkSavedSetting(t, savedSetting[string]{
		key: keyGridSpacing, read: func(s api.Settings) string { return s.GridSpacing },
		save: (*SettingsService).SaveGridSpacing,
		def:  api.SpacingComfortable, other: api.SpacingCompact, bad: "roomy", reason: api.ReasonGridSpacing,
		stored: []string{"\"roomy\"", "12"},
	})
}

// The Descriptions tab's view (board 239).
func TestTheDescriptionsViewIsKeptAndChecked(t *testing.T) {
	t.Parallel()
	checkSavedSetting(t, savedSetting[string]{
		key: keyDescriptionsView, read: func(s api.Settings) string { return s.DescriptionsView },
		save: (*SettingsService).SaveDescriptionsView,
		def:  api.DescriptionsCards, other: api.DescriptionsLines, bad: "reading", reason: api.ReasonDescriptionsView,
		stored: []string{"\"rows\"", "12"},
	})
}
