package faces

import (
	"math"

	c "reflib/internal/contracts"
)

// The filters a detector's faces pass before they are stored (ADR 0074
// §2), in their order; a face one drops is not kept. The size and the
// count that make a face count stay Counting's, at read, so a face too
// small to be read is still shown.

// Filter keeps or drops a face of a picture of width by height pixels.
type Filter interface {
	Step
	Keep(f c.Face, width, height int) bool
}

// Score keeps the faces the detector scored Least or more.
type Score struct {
	Least float64 `json:"least"`
}

func (s Score) Key() string { return key("score/1", s.Least) }

func (s Score) Keep(f c.Face, _, _ int) bool { return f.Score >= s.Least }

// Shape keeps the faces whose five points could be a face's, in any turn
// of the picture: inside the box or near it, the mouth apart from the
// eyes, the eyes and the mouth's corners the same way round across the
// line from the eyes to the mouth, the nose
// between the eyes and the mouth, and the eyes not far wider apart than
// they are from the mouth. A pattern, a fold of cloth or a drawn shape
// the detector took for a face seldom has them so. A face seen from the
// side keeps its eyes near each other, which passes.
type Shape struct{}

func (Shape) Key() string { return key("shape/1") }

// The bounds of Shape, as shares: how far outside the box a point may lie,
// how near and far the mouth is from the eyes against the box's longer
// side, where the nose lies along the eyes to the mouth, and how much
// wider than that the eyes may be apart.
const (
	shapeOutside   = 0.25
	shapeMouthNear = 0.1
	shapeMouthFar  = 1.0
	shapeNoseFrom  = -0.3
	shapeNoseTo    = 1.3
	shapeEyesWide  = 2.5
)

func (Shape) Keep(f c.Face, width, height int) bool {
	w, h := float64(width), float64(height)
	if w <= 0 || h <= 0 {
		return false
	}
	var p [c.FacePoints][2]float64
	for i, pt := range f.Points {
		p[i] = [2]float64{pt.X * w, pt.Y * h}
	}
	bw, bh := f.W*w, f.H*h
	if !pointsNear(p, f.X*w, f.Y*h, bw, bh) {
		return false
	}
	eyes := sub(p[1], p[0])
	mouth := sub(p[4], p[3])
	middle := mid(p[0], p[1])
	down := sub(mid(p[3], p[4]), middle)
	length := math.Hypot(down[0], down[1])
	long := max(bw, bh)
	if length < shapeMouthNear*long || length > shapeMouthFar*long {
		return false
	}
	if cross(eyes, down)*cross(mouth, down) <= 0 {
		return false
	}
	along := dot2(sub(p[2], middle), down) / (length * length)
	return along >= shapeNoseFrom && along <= shapeNoseTo && math.Hypot(eyes[0], eyes[1]) <= shapeEyesWide*length
}

// pointsNear says whether every point lies in the box widened by
// shapeOutside of its sides.
func pointsNear(p [c.FacePoints][2]float64, x, y, w, h float64) bool {
	mx, my := shapeOutside*w, shapeOutside*h
	for _, q := range p {
		if math.IsNaN(q[0]) || math.IsNaN(q[1]) || q[0] < x-mx || q[0] > x+w+mx || q[1] < y-my || q[1] > y+h+my {
			return false
		}
	}
	return true
}

func sub(a, b [2]float64) [2]float64 { return [2]float64{a[0] - b[0], a[1] - b[1]} }
func mid(a, b [2]float64) [2]float64 { return [2]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2} }
func cross(a, b [2]float64) float64  { return a[0]*b[1] - a[1]*b[0] }
func dot2(a, b [2]float64) float64   { return a[0]*b[0] + a[1]*b[1] }

// Filters reads an entry's filters; none is Score at the entry's least
// alone, today's.
func Filters(specs []StepSpec, least float64) ([]Filter, error) {
	if len(specs) == 0 {
		return []Filter{Score{Least: least}}, nil
	}
	return known(specs, map[string]func(StepSpec) (Filter, error){
		"shape": func(StepSpec) (Filter, error) { return Shape{}, nil },
		"score": func(s StepSpec) (Filter, error) {
			sc := Score{Least: least}
			return sc, settingsOf(s, &sc)
		},
	})
}

// LeastScore is the lowest score the filters keep: what a detector's
// outputs are read from. With no Score among them, least.
func LeastScore(filters []Filter, least float64) float64 {
	lowest := math.Inf(1)
	for _, f := range filters {
		if s, ok := f.(Score); ok {
			lowest = min(lowest, s.Least)
		}
	}
	if math.IsInf(lowest, 1) {
		return least
	}
	return lowest
}

// EmbedView is a view of a face set straight that a recogniser reads: the
// matrix of the aligned face made into another.
type EmbedView interface {
	Step
	Of(aligned Matrix, size int) Matrix
}

// Aligned is the face as Align sets it: today's one view.
type Aligned struct{}

func (Aligned) Key() string                     { return key("aligned/1") }
func (Aligned) Of(aligned Matrix, _ int) Matrix { return aligned }

// Mirrored is the face set straight and flipped left to right: a face
// looks about the same mirrored, so the two vectors together are steadier
// than one.
type Mirrored struct{}

func (Mirrored) Key() string { return key("mirrored/1") }

// Of flips the aligned input across its middle column: as Align's, the
// matrix counts from the centre of the top left pixel, so the columns run
// from 0 to size-1.
func (Mirrored) Of(m Matrix, size int) Matrix {
	return Matrix{-m[0], -m[1], m[2], m[3], float64(size-1) - m[4], m[5]}
}

// EmbedViews reads an entry's embed views; none is Aligned alone.
func EmbedViews(specs []StepSpec) ([]EmbedView, error) {
	if len(specs) == 0 {
		return []EmbedView{Aligned{}}, nil
	}
	return known(specs, map[string]func(StepSpec) (EmbedView, error){
		"aligned":  func(StepSpec) (EmbedView, error) { return Aligned{}, nil },
		"mirrored": func(StepSpec) (EmbedView, error) { return Mirrored{}, nil },
	})
}
