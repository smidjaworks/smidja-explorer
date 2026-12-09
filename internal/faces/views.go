package faces

import (
	"fmt"
	"math"

	c "reflib/internal/contracts"
)

// A view is a part of a picture a detector looks at (ADR 0074 §2): the
// model's own fit of the whole picture, or a warp of the picture into the
// model's square input by a matrix.

// View is one look of a detector.
type View struct {
	// Fit is the model's own fit of the whole picture, its image input:
	// the picture padded to a square and resized (Place puts its boxes
	// back). Else M warps the picture into the input (PlaceBy).
	Fit bool
	M   Matrix
	// Inner are the input's edges that lie inside the picture, left, top,
	// right, bottom: a box that touches one is cut by it, and another
	// view holds the face whole.
	Inner [4]bool
}

// Planner gives the views of one kind for a picture of width by height
// pixels and a detector's input of size pixels a side.
type Planner interface {
	Step
	Views(width, height, size int) []View
	// IfNone says the views are looked through only when those before
	// found no face.
	IfNone() bool
}

// Whole is the whole picture in the model's own fit; always the first view.
type Whole struct{}

func (Whole) Key() string { return key("whole/1") }

// Views is the one fit.
func (Whole) Views(int, int, int) []View { return []View{{Fit: true}} }

func (Whole) IfNone() bool { return false }

// Tiles covers a large picture with overlapping squares, each shrunk less
// than the whole picture is, so a small face stays large enough for the
// model. A picture whose whole fit already shows a face of LeastSide at
// Face pixels gets none.
type Tiles struct {
	Max     int     `json:"max"`     // the most tiles of a picture
	Overlap float64 `json:"overlap"` // the share of a tile's side its neighbour shares
	Face    float64 `json:"face"`    // the pixels of the input a face of LeastSide should have
}

// DefaultTiles are the tiles' settings an entry does not give.
var DefaultTiles = Tiles{Max: 6, Overlap: 0.25, Face: 16}

func (t Tiles) Key() string { return key("tiles/1", float64(t.Max), t.Overlap, t.Face) }

func (Tiles) IfNone() bool { return false }

// Views are the tiles: squares of the side whose scale gives a face of
// LeastSide Face pixels, or the smallest side with no more than Max tiles,
// spread evenly over the picture.
func (t Tiles) Views(width, height, size int) []View {
	if width <= 0 || height <= 0 || size <= 0 || t.Max < 2 || !(t.Face > 0) {
		return nil
	}
	long := float64(max(width, height))
	if float64(size)/long*LeastSide >= t.Face {
		return nil
	}
	side, nx, ny := t.grid(float64(width), float64(height), float64(size))
	if nx*ny < 2 {
		return nil
	}
	views := make([]View, 0, nx*ny)
	for _, y0 := range spread(float64(height), side, ny) {
		for _, x0 := range spread(float64(width), side, nx) {
			views = append(views, tile(x0, y0, side, float64(width), float64(height), size))
		}
	}
	return views
}

// grid is the tiles' side and how many there are across and down: the
// side that gives a face of LeastSide Face pixels, made larger a step at a
// time until the tiles are no more than Max.
func (t Tiles) grid(w, h, size float64) (side float64, nx, ny int) {
	side = size / t.Face * LeastSide
	for {
		nx, ny = across(w, side, t.Overlap), across(h, side, t.Overlap)
		if nx*ny <= t.Max {
			return side, nx, ny
		}
		side *= 1.1
	}
}

// across is how many tiles of a side, overlapping by a share of it, cover
// a length.
func across(length, side, overlap float64) int {
	if length <= side {
		return 1
	}
	step := side * (1 - min(max(overlap, 0), 0.9))
	return 1 + int(math.Ceil((length-side)/step))
}

// spread are n starts of tiles of a side spread evenly over a length,
// the first at 0 and the last ending at the length.
func spread(length, side float64, n int) []float64 {
	if n <= 1 {
		return []float64{0}
	}
	out := make([]float64, n)
	for i := range out {
		out[i] = (length - side) * float64(i) / float64(n-1)
	}
	return out
}

// tile is the view of the square of a side at x0, y0 in a picture of w by
// h pixels, warped into an input of size pixels; as Region's, the matrix
// counts from the centre of the top left pixel on both sides.
func tile(x0, y0, side, w, h float64, size int) View {
	k := float64(size) / side
	const edge = 0.5 // a tile reaching within half a pixel of the edge ends there
	return View{
		M:     Matrix{k, 0, 0, k, k*(0.5-x0) - 0.5, k*(0.5-y0) - 0.5},
		Inner: [4]bool{x0 > edge, y0 > edge, x0+side < w-edge, y0+side < h-edge},
	}
}

// Turns looks again at the whole picture turned a quarter each way when
// the views before found no face: a face lying down, or a photo saved on
// its side.
type Turns struct{}

func (Turns) Key() string { return key("turns/1") }

func (Turns) IfNone() bool { return true }

// Views are the picture turned clockwise and counter-clockwise, each
// fitted into the input as the model's fit does, centred.
func (Turns) Views(width, height, size int) []View {
	if width <= 0 || height <= 0 || size <= 0 {
		return nil
	}
	w, h, s := float64(width), float64(height), float64(size)
	k := s / max(w, h)
	// The turned picture is h wide and w tall; its margins in the input.
	left, top := (s-k*h)/2, (s-k*w)/2
	clockwise := Matrix{0, -k, k, 0, k*h - k/2 + left - 0.5, k/2 + top - 0.5}
	counter := Matrix{0, k, -k, 0, k/2 + left - 0.5, k*w - k/2 + top - 0.5}
	return []View{{M: clockwise}, {M: counter}}
}

// Planners reads an entry's views; none is Whole alone. The first must be
// Whole: its look gives the picture's size the others are planned by.
func Planners(specs []StepSpec) ([]Planner, error) {
	if len(specs) == 0 {
		return []Planner{Whole{}}, nil
	}
	out, err := known(specs, map[string]func(StepSpec) (Planner, error){
		"whole": func(StepSpec) (Planner, error) { return Whole{}, nil },
		"turns": func(StepSpec) (Planner, error) { return Turns{}, nil },
		"tiles": func(s StepSpec) (Planner, error) {
			t := DefaultTiles
			return t, settingsOf(s, &t)
		},
	})
	if err != nil {
		return nil, err
	}
	if _, ok := out[0].(Whole); !ok {
		return nil, fmt.Errorf("faces: the first view is whole, not %s", out[0].Key())
	}
	return out, nil
}

// Inverse is the matrix that undoes m; ok is false for one that cannot be
// undone.
func (m Matrix) Inverse() (Matrix, bool) {
	det := m[0]*m[3] - m[1]*m[2]
	if det == 0 || !m.finite() {
		return Matrix{}, false
	}
	a, b, cc, d := m[3]/det, -m[1]/det, -m[2]/det, m[0]/det
	inv := Matrix{a, b, cc, d, -(a*m[4] + b*m[5]), -(cc*m[4] + d*m[5])}
	return inv, inv.finite()
}

// PlaceBy puts a box of a detector's input, made by the matrix m, back in
// the picture of width by height pixels, as fractions of it: its corners
// taken back, the box round them, cut to the picture as Place cuts; the
// points taken back one by one. ok is false when nothing of it is inside,
// the picture has no size, or m cannot be undone.
func PlaceBy(b Box, m Matrix, width, height int) (c.Face, bool) {
	inv, ok := m.Inverse()
	if !ok || width <= 0 || height <= 0 {
		return c.Face{}, false
	}
	// An edge of the input at u is at inv(u - 0.5) + 0.5 of the picture.
	back := func(u, v float64) (float64, float64) {
		x, y := inv.Apply(u-0.5, v-0.5)
		return x + 0.5, y + 0.5
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range [4][2]float64{{b.X, b.Y}, {b.X + b.W, b.Y}, {b.X, b.Y + b.H}, {b.X + b.W, b.Y + b.H}} {
		x, y := back(p[0], p[1])
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	w, h := float64(width), float64(height)
	x0, y0, x1, y1 = max(x0, 0), max(y0, 0), min(x1, w), min(y1, h)
	if !(x1 > x0) || !(y1 > y0) {
		return c.Face{}, false
	}
	face := c.Face{X: x0 / w, Y: y0 / h, W: (x1 - x0) / w, H: (y1 - y0) / h, Score: b.Score}
	for i, p := range b.Points {
		x, y := back(p[0], p[1])
		face.Points[i] = c.FacePoint{X: x / w, Y: y / h}
	}
	return face, true
}

// cutMargin is how near, in the input's pixels, a box may come to an
// inner edge of a view before it is taken as cut by it.
const cutMargin = 2

// Cut says whether a box of the view's input touches an edge of it that
// lies inside the picture: the face goes on past it, and another view
// holds it whole.
func (v View) Cut(b Box, size int) bool {
	s := float64(size)
	return (v.Inner[0] && b.X <= cutMargin) || (v.Inner[1] && b.Y <= cutMargin) ||
		(v.Inner[2] && b.X+b.W >= s-cutMargin) || (v.Inner[3] && b.Y+b.H >= s-cutMargin)
}
