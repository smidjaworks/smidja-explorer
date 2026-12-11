package layout

import (
	"image"
	"image/color"
)

// GreysOf is the 32 by 32 grey picture of a decoded picture as the worker
// makes it (worker/src/vips_shim.c, write_grey): transparent parts on
// white, the brightness of each pixel, squeezed to 32 by 32 whatever its
// shape, each grey pixel the mean of the pixels it covers. The files read
// before layouts were kept get theirs this way from their thumbnail.
func GreysOf(img image.Image) Greys {
	b := img.Bounds()
	var sums [GreySide * GreySide]float64
	var counts [GreySide * GreySide]int
	w, h := b.Dx(), b.Dy()
	var out Greys
	if w == 0 || h == 0 {
		return out
	}
	for y := range h {
		gy := y * GreySide / h
		for x := range w {
			at := gy*GreySide + x*GreySide/w
			sums[at] += brightness(img.At(b.Min.X+x, b.Min.Y+y))
			counts[at]++
		}
	}
	for i := range out {
		if counts[i] > 0 {
			out[i] = byte(sums[i]/float64(counts[i]) + 0.5)
		}
	}
	return out
}

// brightness is a pixel's grey from 0 to 255 on white: the weights of
// Rec. 601 on the alpha-premultiplied colour, white filling what is
// transparent.
func brightness(c color.Color) float64 {
	r, g, b, a := c.RGBA()
	white := float64(0xffff - a)
	grey := 0.299*(float64(r)+white) + 0.587*(float64(g)+white) + 0.114*(float64(b)+white)
	return grey / 0xffff * 255
}
