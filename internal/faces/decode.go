// Package faces is the Go part of recognising a person by face (ADR 0065
// §4, ADR 0074): a detector's outputs read into boxes (decode.go), the
// boxes placed in the picture (place.go), the matrix that sets a face
// straight for the recogniser (align.go), the faces the owner drew or
// marked (drawn.go) and a tag's example faces (examples.go). The
// pipeline's steps, each named and versioned and chosen by a catalogue
// entry (steps.go): the views a detector looks through, whole, tiles and
// turns, and a box placed back from its view (views.go); the filters,
// score and shape, and the views a face is embedded through, aligned and
// mirrored (filters.go); a picture's detection over its views, joined and
// filtered (detection.go). Pure; the outputs are a model's, so no length
// or number in them is trusted.
//
// The names: Decode reads by the catalogue entry's layout, Keep drops, Place
// places, Counting, Align, and Pick, the examples of a tag with the owner's
// answer for a face first. A face drawn by hand and Not a face (drawn.go,
// ADR 0065 §8): Marked, WithDrawn, the detector inside a drawn box by
// Region, PlaceIn, Inside, Centred. Fuzzed. In internal/app: the two models
// on the scheduler (describefaces.go), the match in the classifier's pass
// (facematch.go, evidence face_match with the face's box), the tag panel's
// state (facescoring.go), the screens' calls (facesapi.go, facetaken.go),
// the gate of looking for faces (facesLookedFor in facecensus.go: only while
// a person tag has the switch on), the marks (facemarks.go) and the work
// made again when a face model's steps change (facesteps.go). The UI's
// calls are frontend/src/api/faces.ts; a face's cut-out is
// frontend/src/facecrop.ts.
package faces

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// Output is one of a detector's outputs as the worker returned it.
type Output struct {
	Name string
	Data []float32
}

// Layout says how a detector's outputs are read: a catalogue entry's part,
// never code (ADR 0065 §2). The outputs are one grid per stride, row by
// row, of Size/stride cells a side; an output's name is its prefix and the
// stride, as YuNet's cls_8.
type Layout struct {
	Size    int   // the side of the model's square input, in pixels
	Strides []int // each divides Size
	Cls     string
	Obj     string
	Box     string // four numbers a cell: the centre's offset in cells, the log of the size in cells
	Points  string // ten numbers a cell: five points' offsets in cells
}

// Box is a face in the model's input, in its pixels.
type Box struct {
	X, Y, W, H float64
	Score      float64
	Points     [5][2]float64
}

// ErrOutputs is a detector's outputs not being what its layout says.
var ErrOutputs = errors.New("faces: the outputs do not fit the layout")

// maxLog bounds the log of a box's size in cells: e^maxLog cells is wider
// than any input, and a larger number is noise that would overflow.
const maxLog = 12

// Decode reads the faces scoring least or more out of a detector's
// outputs, in the order of the layout's strides and of each grid. An
// output missing or of the wrong length is ErrOutputs; a cell with a
// number that is not finite is left out.
func Decode(outputs []Output, lay Layout, least float64) ([]Box, error) {
	if err := lay.valid(); err != nil {
		return nil, err
	}
	byName := make(map[string][]float32, len(outputs))
	for _, o := range outputs {
		byName[o.Name] = o.Data
	}
	var boxes []Box
	for _, stride := range lay.Strides {
		g, err := lay.grid(byName, stride)
		if err != nil {
			return nil, err
		}
		boxes = g.decode(boxes, least)
	}
	return boxes, nil
}

// valid says whether the layout can be read by.
func (l Layout) valid() error {
	if l.Size <= 0 || len(l.Strides) == 0 {
		return fmt.Errorf("%w: no size or strides", ErrOutputs)
	}
	for _, s := range l.Strides {
		if s <= 0 || l.Size%s != 0 {
			return fmt.Errorf("%w: stride %d", ErrOutputs, s)
		}
	}
	return nil
}

// grid is one stride's four outputs, their lengths checked.
type grid struct {
	stride, side          int
	cls, obj, box, points []float32
}

// grid takes a stride's outputs by their names.
func (l Layout) grid(byName map[string][]float32, stride int) (grid, error) {
	g := grid{stride: stride, side: l.Size / stride}
	cells := g.side * g.side
	parts := []struct {
		prefix string
		per    int
		into   *[]float32
	}{{l.Cls, 1, &g.cls}, {l.Obj, 1, &g.obj}, {l.Box, 4, &g.box}, {l.Points, 10, &g.points}}
	for _, p := range parts {
		name := p.prefix + strconv.Itoa(stride)
		data, ok := byName[name]
		if !ok || len(data) != cells*p.per {
			return grid{}, fmt.Errorf("%w: %s has %d numbers, not %d", ErrOutputs, name, len(data), cells*p.per)
		}
		*p.into = data
	}
	return g, nil
}

// decode adds the grid's faces scoring least or more.
func (g grid) decode(boxes []Box, least float64) []Box {
	for i := range g.cls {
		score := math.Sqrt(unit(g.cls[i]) * unit(g.obj[i]))
		if !(score >= least) {
			continue
		}
		if b, ok := g.cell(i, score); ok {
			boxes = append(boxes, b)
		}
	}
	return boxes
}

// unit is a score held to 0 to 1; a number that is not one is 0.
func unit(v float32) float64 {
	f := float64(v)
	if math.IsNaN(f) {
		return 0
	}
	return min(max(f, 0), 1)
}

// cell is the face of the grid's cell i, false when a number of it is not
// finite or its size is out of bounds.
func (g grid) cell(i int, score float64) (Box, bool) {
	col, row, s := float64(i%g.side), float64(i/g.side), float64(g.stride)
	b := g.box[i*4 : i*4+4]
	lw, lh := float64(b[2]), float64(b[3])
	if !finite(float64(b[0]), float64(b[1])) || !(math.Abs(lw) <= maxLog) || !(math.Abs(lh) <= maxLog) {
		return Box{}, false
	}
	w, h := math.Exp(lw)*s, math.Exp(lh)*s
	out := Box{X: (col+float64(b[0]))*s - w/2, Y: (row+float64(b[1]))*s - h/2, W: w, H: h, Score: score}
	p := g.points[i*10 : i*10+10]
	for n := range out.Points {
		x, y := float64(p[2*n]), float64(p[2*n+1])
		if !finite(x, y) {
			return Box{}, false
		}
		out.Points[n] = [2]float64{(x + col) * s, (y + row) * s}
	}
	return out, true
}

// finite says whether both numbers are.
func finite(a, b float64) bool {
	return !math.IsNaN(a) && !math.IsInf(a, 0) && !math.IsNaN(b) && !math.IsInf(b, 0)
}
