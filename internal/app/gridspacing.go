package app

import (
	"reflib/internal/api"
)

// GridSpacings are the spacings of the grids that write names under their
// pictures (board 154): the space under a tile's last line, Comfortable
// (today's) or Compact. The first is the default.
var GridSpacings = []string{api.SpacingComfortable, api.SpacingCompact}

const keyGridSpacing = "gridSpacing"

// SaveGridSpacing stores the one spacing of the grids, which comes back in
// Settings.GridSpacing. It has a call of its own like the tile size, so
// Set never writes an older one; a spacing not offered is refused.
func (s *SettingsService) SaveGridSpacing(spacing string) error {
	return s.saveOffered(keyGridSpacing, spacing, GridSpacings,
		fail(api.APIInvalid, api.ReasonGridSpacing, "The grids do not offer this spacing",
			map[string]string{"spacing": spacing}))
}
