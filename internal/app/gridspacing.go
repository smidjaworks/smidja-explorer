package app

import (
	"context"
	"slices"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// GridSpacings are the spacings of the grids that write names under their
// pictures (board 154): the space under a tile's last line, Comfortable
// (today's) or Compact. The first is the default.
var GridSpacings = []string{api.SpacingComfortable, api.SpacingCompact}

const keyGridSpacing = "gridSpacing"

// isGridSpacing says whether the settings offer a spacing.
func isGridSpacing(v string) bool { return slices.Contains(GridSpacings, v) }

// storedGridSpacing is the spacing kept between starts, or the default
// when none is stored or what is stored is not offered.
func storedGridSpacing(ctx context.Context, store c.SettingsStore) (string, error) {
	return readOffered(ctx, store, keyGridSpacing, isGridSpacing, GridSpacings[0])
}

// SaveGridSpacing stores the one spacing of the grids, which comes back in
// Settings.GridSpacing. It has a call of its own like the tile size, so
// Set never writes an older one; a spacing not offered is refused.
func (s *SettingsService) SaveGridSpacing(spacing string) error {
	if !isGridSpacing(spacing) {
		return fail(api.APIInvalid, api.ReasonGridSpacing, "The grids do not offer this spacing",
			map[string]string{"spacing": spacing})
	}
	return s.core.Put(context.Background(), keyGridSpacing, spacing)
}
