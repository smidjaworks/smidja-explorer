package app

import (
	"errors"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
)

// The one size of the tiles (board 66): 168 until changed, kept between
// starts, left alone by Set, and refused when the grids do not offer it.
func TestTheTileSizeIsKeptAndChecked(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	set := NewSettingsService(core)
	got, err := set.get()
	if err != nil || got.TileSize != thumbwork.DefaultTileSize {
		t.Fatalf("before any change: %d, %v", got.TileSize, err)
	}
	must(t, set.SaveTileSize(640))
	must(t, set.Set(got)) // carries the old size, which Set leaves
	if back, err := NewSettingsService(core).get(); err != nil || back.TileSize != 640 {
		t.Errorf("read back: %d, %v", back.TileSize, err)
	}
	var apiErr *api.APIError
	if err := set.SaveTileSize(200); !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonTileSize {
		t.Errorf("a size not offered: %v", err)
	}
	if back, _ := set.get(); back.TileSize != 640 {
		t.Errorf("after the refusal: %d", back.TileSize)
	}
}

// A stored size the grids no longer offer, or one that does not parse, is
// the default.
func TestAStoredTileSizeNotOfferedIsTheDefault(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	for _, stored := range []string{"999", "\"big\""} {
		must(t, core.Lib.PutSetting(tctx, "tileSize", stored))
		if got, err := NewSettingsService(core).get(); err != nil || got.TileSize != thumbwork.DefaultTileSize {
			t.Errorf("stored %s: %d, %v", stored, got.TileSize, err)
		}
	}
}
