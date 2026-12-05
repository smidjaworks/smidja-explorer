package faces

import (
	"cmp"
	"slices"

	c "reflib/internal/contracts"
)

// Keep drops the boxes that overlap a better one: by score, highest
// first, a box is kept unless its overlap with one already kept (the
// shared area over the joined area) is more than overlap. At most limit
// are kept. The order of equal scores is the order given.
func Keep(boxes []Box, overlap float64, limit int) []Box {
	sorted := slices.Clone(boxes)
	slices.SortStableFunc(sorted, func(a, b Box) int { return cmp.Compare(b.Score, a.Score) })
	var kept []Box
	for _, b := range sorted {
		if len(kept) >= limit {
			break
		}
		if !slices.ContainsFunc(kept, func(k Box) bool { return iou(k, b) > overlap }) {
			kept = append(kept, b)
		}
	}
	return kept
}

// iou is the shared area of two boxes over their joined area.
func iou(a, b Box) float64 {
	w := min(a.X+a.W, b.X+b.W) - max(a.X, b.X)
	h := min(a.Y+a.H, b.Y+b.H) - max(a.Y, b.Y)
	if w <= 0 || h <= 0 {
		return 0
	}
	shared := w * h
	return shared / (a.W*a.H + b.W*b.H - shared)
}

// Place puts a box of the model's input into the picture, as fractions of
// it. The worker made the input by padding the oriented picture, width by
// height pixels, to a centred square and resizing that to size (the pad
// fit, vips_shim.c); the square's margin is whole pixels, as libvips
// centres. The box is cut to the picture; ok is false when nothing of it
// is inside or the picture has no size.
func Place(b Box, size, width, height int) (c.Face, bool) {
	if size <= 0 || width <= 0 || height <= 0 {
		return c.Face{}, false
	}
	side := max(width, height)
	k := float64(side) / float64(size)
	left, top := float64((side-width)/2), float64((side-height)/2)
	w, h := float64(width), float64(height)
	x0, y0 := max(b.X*k-left, 0), max(b.Y*k-top, 0)
	x1, y1 := min((b.X+b.W)*k-left, w), min((b.Y+b.H)*k-top, h)
	if !(x1 > x0) || !(y1 > y0) {
		return c.Face{}, false
	}
	face := c.Face{X: x0 / w, Y: y0 / h, W: (x1 - x0) / w, H: (y1 - y0) / h, Score: b.Score}
	for i, p := range b.Points {
		face.Points[i] = c.FacePoint{X: (p[0]*k - left) / w, Y: (p[1]*k - top) / h}
	}
	return face, true
}

// Limits say which faces count (ADR 0065 §3).
type Limits struct {
	Score   float64 // the detector's score, at least
	Side    float64 // the box's shorter side in the picture's pixels, at least
	Largest int     // of a picture, at most this many, the largest
}

// Counting are the faces of a picture, width by height pixels, that
// count: scoring enough and large enough, the largest first, at most
// Largest. The order of equal areas is the order given.
func Counting(faces []c.Face, width, height int, lim Limits) []c.Face {
	var out []c.Face
	for _, f := range faces {
		if f.Score >= lim.Score && min(f.W*float64(width), f.H*float64(height)) >= lim.Side {
			out = append(out, f)
		}
	}
	slices.SortStableFunc(out, func(a, b c.Face) int { return cmp.Compare(b.W*b.H, a.W*a.H) })
	return out[:min(len(out), max(lim.Largest, 0))]
}
