package palette

import (
	"cmp"
	"math"
	"slices"

	c "reflib/internal/contracts"
)

// The comparisons, in thousandths of OKLab (ADR 0057). The numbers were
// chosen on named colours (compare_test.go): MatchNear takes a colour's
// near shades and its next neighbours on the wheel, not the next hue (red
// #ff0000 finds crimson #dc143c at 78 and a light red #ff6060 at 96, not
// orange #ff8000 at 155 nor a dark red #8b0000 at 247; mid grey finds the
// greys a step lighter and darker, 106 and 111); MinShare leaves out a
// colour only a corner of the image has.
const (
	// MatchNear is how near a colour of a palette is to a colour searched
	// for to match it.
	MatchNear = 120
	// MinShare is how much of the image, in thousandths, a colour must
	// cover to match.
	MinShare = 50
)

// cellSide is the side, in thousandths, of the cells of OKLab a colour is
// filed in, so a search reads only the cells near the colour it looks for.
// Cells is the number of them on each side: L 0 to 1000, A and B -500 to
// 500.
const (
	cellSide = 100
	cellsOn  = 1000/cellSide + 1
)

// cellOn is the cell of a value on one side, from its low end.
func cellOn(v, low int) int {
	return min(max((v-low)/cellSide, 0), cellsOn-1)
}

// Cell is the cell of OKLab a colour is filed in.
func Cell(v c.Lab) int {
	return (cellOn(v.L, 0)*cellsOn+cellOn(v.A, -500))*cellsOn + cellOn(v.B, -500)
}

// Cells are the cells that may hold a colour within near of v, in order.
func Cells(v c.Lab, near int) []int {
	var out []int
	for l := cellOn(v.L-near, 0); l <= cellOn(v.L+near, 0); l++ {
		for a := cellOn(v.A-near, -500); a <= cellOn(v.A+near, -500); a++ {
			for b := cellOn(v.B-near, -500); b <= cellOn(v.B+near, -500); b++ {
				out = append(out, (l*cellsOn+a)*cellsOn+b)
			}
		}
	}
	return out
}

// Dist2 is the square of the distance of two colours, in thousandths.
func Dist2(x, y c.Lab) int {
	dl, da, db := x.L-y.L, x.A-y.A, x.B-y.B
	return dl*dl + da*da + db*db
}

// Match is the test of a palette for one colour: it has a colour within
// Near of Lab covering at least Share of the image. The stores' queries
// ask the same.
type Match struct {
	Lab   c.Lab
	Near  int
	Share int
}

// ColourMatch is the test of a color: term.
func ColourMatch(v c.Lab) Match { return Match{Lab: v, Near: MatchNear, Share: MinShare} }

// LikeMatch is the test of the files "like this palette" looks at: they
// have p's first colour, covering at least half its share. A file with
// less of it is far in Distance anyway, and leaving it out keeps the
// palettes read to a few thousand at 150,000 files. ok is false for a
// palette with no colour.
func LikeMatch(p c.Palette) (m Match, ok bool) {
	if len(p.Swatches) == 0 {
		return Match{}, false
	}
	first := p.Swatches[0]
	return Match{Lab: first.Lab, Near: MatchNear, Share: max(MinShare, first.Share/2)}, true
}

// In says whether the palette passes the test.
func (m Match) In(p c.Palette) bool {
	for _, s := range p.Swatches {
		if s.Share >= m.Share && Dist2(s.Lab, m.Lab) <= m.Near*m.Near {
			return true
		}
	}
	return false
}

// Distance is how unlike two palettes are, in thousandths of OKLab: the
// work of moving one palette's shares onto the other's colours, the
// nearest pairs first (a greedy earth mover's distance), each palette's
// shares taken as a whole image. 0 is the same palette, its colours in
// the same shares; a palette with no colour is as far as can be from any
// other.
func Distance(x, y c.Palette) int {
	mx, my := masses(x), masses(y)
	if mx == nil || my == nil {
		return math.MaxInt32
	}
	cost := 0.0
	for _, pr := range pairs(x, y) {
		flow := min(mx[pr.i], my[pr.j])
		if flow <= 0 {
			continue
		}
		mx[pr.i] -= flow
		my[pr.j] -= flow
		cost += flow * pr.d
	}
	return int(math.Round(cost))
}

// masses are a palette's shares as parts of 1; nil when it has none.
func masses(p c.Palette) []float64 {
	total := 0
	for _, s := range p.Swatches {
		total += s.Share
	}
	if total <= 0 {
		return nil
	}
	out := make([]float64, len(p.Swatches))
	for i, s := range p.Swatches {
		out[i] = float64(s.Share) / float64(total)
	}
	return out
}

// pair is a colour of each palette and their distance.
type pair struct {
	i, j int
	d    float64
}

// pairs is every pair of colours, the nearest first, then in order.
func pairs(x, y c.Palette) []pair {
	out := make([]pair, 0, len(x.Swatches)*len(y.Swatches))
	for i, s := range x.Swatches {
		for j, t := range y.Swatches {
			out = append(out, pair{i: i, j: j, d: math.Sqrt(float64(Dist2(s.Lab, t.Lab)))})
		}
	}
	slices.SortStableFunc(out, func(a, b pair) int { return cmp.Compare(a.d, b.d) })
	return out
}

// Rank orders the files by how like p their palettes are, the most alike
// first, then by ID; at most limit. The stores rank with it.
func Rank(p c.Palette, files map[c.FileID]c.Palette, limit int) []c.PaletteHit {
	out := make([]c.PaletteHit, 0, len(files))
	for f, other := range files {
		out = append(out, c.PaletteHit{File: f, Distance: Distance(p, other)})
	}
	slices.SortFunc(out, func(x, y c.PaletteHit) int {
		return cmp.Or(cmp.Compare(x.Distance, y.Distance), cmp.Compare(x.File, y.File))
	})
	if limit >= 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
