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
	return c.FaceBox{X: a.X, Y: a.Y, W: a.W, H: a.H}.Overlap(c.FaceBox{X: b.X, Y: b.Y, W: b.W, H: b.H})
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
	b.Points = movedPoints(b, func(u, v float64) (float64, float64) { return u*k - left, v*k - top })
	return cropped(b, b.X*k-left, b.Y*k-top, (b.X+b.W)*k-left, (b.Y+b.H)*k-top, width, height)
}

// movedPoints are the box's points, each taken by to.
func movedPoints(b Box, to func(u, v float64) (x, y float64)) [c.FacePoints][2]float64 {
	var out [c.FacePoints][2]float64
	for i, p := range b.Points {
		out[i][0], out[i][1] = to(p[0], p[1])
	}
	return out
}

// cropped is the face between two corners in a picture's pixels, as
// fractions of the picture of width by height and cut to it, with b's
// score and points, the points in the picture's pixels too; ok is false
// when nothing of it is inside.
func cropped(b Box, x0, y0, x1, y1 float64, width, height int) (face c.Face, ok bool) {
	w, h := float64(width), float64(height)
	x0, y0, x1, y1 = max(x0, 0), max(y0, 0), min(x1, w), min(y1, h)
	if !(x1 > x0) || !(y1 > y0) {
		return c.Face{}, false
	}
	face = c.Face{X: x0 / w, Y: y0 / h, W: (x1 - x0) / w, H: (y1 - y0) / h, Score: b.Score}
	for i, p := range b.Points {
		face.Points[i] = c.FacePoint{X: p[0] / w, Y: p[1] / h}
	}
	return face, true
}

// Limits say which faces count (ADR 0065 §3).
type Limits struct {
	Score   float64 // the detector's score, at least
	Side    float64 // the box's shorter side in the picture's pixels, at least
	Largest int     // of a picture, at most this many, the largest
}

// LeastSide and MostFaces are the limits of ADR 0065 §3 that Go keeps: the
// least shorter side of a face's box, in pixels of the picture the worker
// read, and the most faces of one picture that count. The least score is
// the detector's own: it keeps no face under its entry's.
const (
	LeastSide = 40
	MostFaces = 20
)

// Stored are the limits for faces a detector's runner kept: every one has
// the detector's least score already.
func Stored() Limits { return Limits{Side: LeastSide, Largest: MostFaces} }

// Counting are the faces of a picture, width by height pixels, that
// count: scoring enough and large enough, the largest first, at most
// Largest. A face the owner said is not a face (Declined) never counts.
// The order of equal areas is the order given.
func Counting(faces []c.Face, width, height int, lim Limits) []c.Face {
	at := CountingAt(faces, width, height, lim)
	out := make([]c.Face, len(at))
	for i, n := range at {
		out[i] = faces[n]
	}
	return out
}

// CountingAt are the places in faces of those Counting gives, in its
// order: a face's place plus one is its number in the store.
func CountingAt(faces []c.Face, width, height int, lim Limits) []int {
	var out []int
	for i, f := range faces {
		if !f.Declined && f.Score >= lim.Score && min(f.W*float64(width), f.H*float64(height)) >= lim.Side {
			out = append(out, i)
		}
	}
	area := func(i int) float64 { return faces[i].W * faces[i].H }
	slices.SortStableFunc(out, func(a, b int) int { return cmp.Compare(area(b), area(a)) })
	return out[:min(len(out), max(lim.Largest, 0))]
}
