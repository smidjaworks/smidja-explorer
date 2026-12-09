// Package palette makes an image's palette, its few dominant colours with
// the share of the image each covers, and compares palettes and colours
// in OKLab (ADR 0057). It is pure: the caller decodes the thumbnail and
// stores what it gives. The same pixels always give the same palette.
//
// Median cut and k-means in OKLab, with Version; hex codes, the cells a
// colour is filed in, and the tests of a colour and of a palette like
// another. The job and its service are internal/app/feature/palettes.
package palette

import (
	"image"
	"math"

	c "reflib/internal/contracts"
)

// Version is the version of the extraction. A palette of another version
// is made again by the background job.
const Version = 1

// Most is how many colours a palette holds at most.
const Most = 5

// leastShare is the smallest share, in thousandths, a colour is kept
// with: a speck is not one of an image's colours.
const leastShare = 10

// Of is the palette of an image: at most Most colours, the largest share
// first, each covering at least 1% of its opaque pixels. An image with no
// opaque pixel has none.
func Of(img image.Image) c.Palette {
	px := pixels(img)
	out := c.Palette{Version: Version, Swatches: []c.Swatch{}}
	for _, cl := range clusters(px, Most) {
		share := int(math.Round(float64(cl.n) * 1000 / float64(len(px))))
		if share >= leastShare {
			out.Swatches = append(out.Swatches, c.Swatch{Lab: cl.mean.whole(), Share: share})
		}
	}
	return out
}
