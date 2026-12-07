package faces

import (
	"errors"
	"math"

	c "reflib/internal/contracts"
)

// Template is where a recogniser wants a face's five points, in the
// pixels of its square input: a catalogue entry's part.
type Template [c.FacePoints][2]float64

// Matrix is an affine map from the oriented picture's pixels to the
// recogniser's input: out = [A B; C D]·in + [TX TY], the six numbers the
// worker's warped input takes, in this order.
type Matrix [6]float64

// ErrNoMatrix is a face whose points cannot be set straight: they fall on
// one place, or a number is not finite.
var ErrNoMatrix = errors.New("faces: the points give no matrix")

// Align is the matrix that sets a face straight: the turn, the one scale
// and the shift (no mirroring, no shear) that bring the face's five
// points nearest the template's, by least squares. The face's points are
// fractions of the picture, width by height pixels, measured from its
// corner; the matrix, as the worker's warp and the template, counts from
// the centre of the top left pixel, half a pixel less.
func Align(face c.Face, width, height int, to Template) (Matrix, error) {
	var src [c.FacePoints][2]float64
	for i, p := range face.Points {
		src[i] = [2]float64{p.X*float64(width) - 0.5, p.Y*float64(height) - 0.5}
	}
	sm, dm := mean(src), mean(to)
	var dot, cross, spread float64
	for i := range src {
		sx, sy := src[i][0]-sm[0], src[i][1]-sm[1]
		dx, dy := to[i][0]-dm[0], to[i][1]-dm[1]
		dot += sx*dx + sy*dy
		cross += sx*dy - sy*dx
		spread += sx*sx + sy*sy
	}
	a, b := dot/spread, cross/spread
	m := Matrix{a, -b, b, a, dm[0] - (a*sm[0] - b*sm[1]), dm[1] - (b*sm[0] + a*sm[1])}
	if !(spread > 0) || !(a*a+b*b > 0) || !m.finite() {
		return Matrix{}, ErrNoMatrix
	}
	return m, nil
}

// mean is the middle of five points.
func mean(pts [c.FacePoints][2]float64) [2]float64 {
	var m [2]float64
	for _, p := range pts {
		m[0] += p[0] / c.FacePoints
		m[1] += p[1] / c.FacePoints
	}
	return m
}

// finite says whether every number of the matrix is.
func (m Matrix) finite() bool {
	for _, v := range m {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// Apply maps a place of the picture, in pixels, into the recogniser's
// input.
func (m Matrix) Apply(x, y float64) (float64, float64) {
	return m[0]*x + m[1]*y + m[4], m[2]*x + m[3]*y + m[5]
}
