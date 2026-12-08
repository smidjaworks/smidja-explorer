package app

import (
	"errors"
	"testing"

	"reflib/internal/api"
)

// The one spacing of the grids (board 154): Comfortable until changed,
// kept between starts, left alone by Set, refused when not offered, and the
// default when what is stored is not offered or does not parse.
func TestTheGridSpacingIsKeptAndChecked(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	got, err := set.get()
	if err != nil || got.GridSpacing != api.SpacingComfortable {
		t.Fatalf("before any change: %q, %v", got.GridSpacing, err)
	}
	must(t, set.SaveGridSpacing(api.SpacingCompact))
	must(t, set.Set(got)) // carries the old spacing, which Set leaves
	if back, err := NewSettingsService(core).get(); err != nil || back.GridSpacing != api.SpacingCompact {
		t.Errorf("read back: %q, %v", back.GridSpacing, err)
	}
	var apiErr *api.APIError
	if err := set.SaveGridSpacing("roomy"); !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonGridSpacing {
		t.Errorf("a spacing not offered: %v", err)
	}
	for _, stored := range []string{"\"roomy\"", "12"} {
		must(t, core.Lib.PutSetting(tctx, keyGridSpacing, stored))
		if got, err := NewSettingsService(core).get(); err != nil || got.GridSpacing != api.SpacingComfortable {
			t.Errorf("stored %s: %q, %v", stored, got.GridSpacing, err)
		}
	}
}
