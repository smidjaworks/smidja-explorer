// Package layout is a picture's layout (ADR 0077, board 221): where its
// lines and edges are, colour left out. It is made from the same 32 by 32
// greys the perceptual hash reads (internal/phash): the edge strength at
// each grey pixel (Sobel), pooled to 16 by 16 cells, each cell set against
// the picture's own mean edge, so a pale sketch and a dark render of one
// drawing give the same map. A map is 256 bytes.
//
// layout.go makes a map and compares two; greys.go makes the greys of a
// decoded thumbnail, for the files read before layouts were kept; nearest.go
// is find similar by layout, an exact scan in Go. Stored maps are compared
// with new ones, so this definition never changes without a new Version.
package layout

import (
	"cmp"
	"math"
	"slices"
)

// Version is the definition of a map as stored: a new one is a new
// definition, and the maps of the old one are read again.
const Version = 1

// GreySide is the width and height of the grey picture a map is made of:
// the perceptual hash's.
const GreySide = 32

// Side is the width and height of a map in cells: 16, the finest that
// pools the greys 2 by 2 (board 221, D4).
const Side = 16

// Cells is how many cells a map has.
const Cells = Side * Side

// pool is how many grey pixels wide a cell is.
const pool = GreySide / Side

// Same is the score from which two layouts are called the same (board 221).
const Same = 0.8

// Marked is how many cells Why it is here outlines: those that differ most.
const Marked = 5

// Greys is the 32 by 32 grey picture, row by row from the top.
type Greys = [GreySide * GreySide]byte

// Map is a picture's layout, row by row from the top: each cell's edge
// strength against the picture's mean, 0 for none, 128 for the mean, up to
// 255. A picture with no edge at all has every cell 0.
type Map [Cells]byte

// Of is the layout of the greys.
func Of(grey Greys) Map {
	cells := pooled(edges(grey))
	var sum float64
	for _, v := range cells {
		sum += v
	}
	var m Map
	mean := sum / Cells
	if mean < 1e-9 {
		return m
	}
	for i, v := range cells {
		m[i] = byte(math.Round(255 * v / (v + mean)))
	}
	return m
}

// edges is the Sobel edge strength at each grey pixel, the edge pixels
// repeated past the border.
func edges(grey Greys) (out [GreySide * GreySide]float64) {
	at := func(x, y int) float64 {
		x, y = min(max(x, 0), GreySide-1), min(max(y, 0), GreySide-1)
		return float64(grey[y*GreySide+x])
	}
	for y := range GreySide {
		for x := range GreySide {
			gx := at(x+1, y-1) + 2*at(x+1, y) + at(x+1, y+1) - at(x-1, y-1) - 2*at(x-1, y) - at(x-1, y+1)
			gy := at(x-1, y+1) + 2*at(x, y+1) + at(x+1, y+1) - at(x-1, y-1) - 2*at(x, y-1) - at(x+1, y-1)
			out[y*GreySide+x] = math.Hypot(gx, gy)
		}
	}
	return out
}

// pooled is the mean edge strength of each cell.
func pooled(e [GreySide * GreySide]float64) (out [Cells]float64) {
	for y := range GreySide {
		for x := range GreySide {
			out[(y/pool)*Side+x/pool] += e[y*GreySide+x] / (pool * pool)
		}
	}
	return out
}

// Score is how alike two layouts are, from 0 to 1: 1 less twice the mean
// difference of their cells, so two unrelated pictures score about a half
// and the same picture 1.
func Score(a, b Map) float64 {
	var sum int
	for i := range a {
		sum += absDiff(a[i], b[i])
	}
	return max(0, 1-2*float64(sum)/(Cells*255))
}

func absDiff(a, b byte) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

// Differ lists the n cells where a and b differ most, by cell number, the
// most different first; ties by number.
func Differ(a, b Map, n int) []int {
	cells := make([]int, Cells)
	for i := range cells {
		cells[i] = i
	}
	slices.SortStableFunc(cells, func(i, j int) int {
		return cmp.Compare(absDiff(a[j], b[j]), absDiff(a[i], b[i]))
	})
	return cells[:min(n, Cells)]
}

// Mean is the cells' mean of the maps: the layout "Find images like these"
// looks for. ok is false with none.
func Mean(maps []Map) (m Map, ok bool) {
	if len(maps) == 0 {
		return m, false
	}
	for i := range m {
		var sum int
		for _, one := range maps {
			sum += int(one[i])
		}
		m[i] = byte((sum + len(maps)/2) / len(maps))
	}
	return m, true
}

// Shares is the map's cells from 0 to 1, as LayoutMap draws them.
func (m Map) Shares() []float64 {
	out := make([]float64, Cells)
	for i, v := range m {
		out[i] = float64(v) / 255
	}
	return out
}

// FromBytes is the map stored as bytes; ok is false for bytes of another
// length.
func FromBytes(b []byte) (m Map, ok bool) {
	if len(b) != Cells {
		return m, false
	}
	return Map(b), true
}
