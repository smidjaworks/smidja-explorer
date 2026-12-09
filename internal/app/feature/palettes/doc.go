// Package palettes is the images' colour palettes (ADR 0057, 0069 step 14):
// the job that makes them from the thumbnails (palettes.go), PaletteService
// over the base and the extensions the worker draws, handed by the shell
// (paletteapi.go), and the colours last searched by (recentcolours.go). The
// wiring beside the thumbnails and the Settings service's save of a recent
// colour are internal/app/palettesuse.go. The palette itself is
// internal/palette.
package palettes

import "reflib/internal/applog"

var logger = applog.For("palettes")
