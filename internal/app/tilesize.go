package app

import (
	"context"
	"slices"
	"strconv"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// TileSizes are the sizes of the tiles of every grid of pictures (board
// 66): the height of a tile's picture in CSS pixels. DefaultTileSize is the
// design system's tile token, the size until the owner changes it.
var TileSizes = []int{120, 168, 240, 320, 480, 640}

const (
	DefaultTileSize = 168
	keyTileSize     = "tileSize"
)

// isTileSize says whether the grids offer a size.
func isTileSize(px int) bool { return slices.Contains(TileSizes, px) }

// storedTileSize is the size kept between starts, or the default when none
// is stored or what is stored is not offered.
func storedTileSize(ctx context.Context, store c.SettingsStore) (int, error) {
	return readOffered(ctx, store, keyTileSize, isTileSize, DefaultTileSize)
}

// SaveTileSize stores the one size of the tiles, which comes back in
// SettingsDTO.TileSize. It has a call of its own like the folds, since the
// slider and Ctrl+ and Ctrl- change it often; a size the grids do not offer
// is refused.
func (s *SettingsService) SaveTileSize(px int) error {
	if !isTileSize(px) {
		return errTileSize(px)
	}
	return s.core.put(context.Background(), keyTileSize, px)
}

func errTileSize(px int) error {
	return fail(api.APIInvalid, api.ReasonTileSize, "The grids do not offer this tile size",
		map[string]string{"size": strconv.Itoa(px)})
}
