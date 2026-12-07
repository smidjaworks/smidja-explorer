package thumbwork

import (
	"context"
	"slices"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"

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

// StoredTileSize is the size kept between starts, or the default when none
// is stored or what is stored is not offered.
func StoredTileSize(ctx context.Context, store c.SettingsStore) (int, error) {
	return setting.ReadOffered(ctx, store, keyTileSize, isTileSize, DefaultTileSize)
}

// SaveTileSize stores the one size of the tiles; a size the grids do not
// offer is refused.
func (k *Thumbwork) SaveTileSize(ctx context.Context, px int) error {
	if !isTileSize(px) {
		return errTileSize(px)
	}
	return k.Put(ctx, keyTileSize, px)
}

func errTileSize(px int) error {
	return apierr.New(api.APIInvalid, api.ReasonTileSize, "The grids do not offer this tile size",
		map[string]string{"size": strconv.Itoa(px)})
}
