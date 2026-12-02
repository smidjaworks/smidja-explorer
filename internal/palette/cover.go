package palette

import c "reflib/internal/contracts"

// What a search by colour shows of each file (ADR 0057, boards 78 and
// 80): how much of the image the colours searched cover, for "Best match";
// which band of a tile's strip to mark; and how alike two palettes are, in
// words the screens choose by a code.

// Cover is how much of the image the colours of p near the match's colour
// cover together, in thousandths: the shares of the colours within Near,
// added up. 0 when none is near.
func (m Match) Cover(p c.Palette) int {
	total := 0
	for _, s := range p.Swatches {
		if Dist2(s.Lab, m.Lab) <= m.Near*m.Near {
			total += s.Share
		}
	}
	return total
}

// Covered is how well a palette answers the colours a search names, for
// "Best match": the least Cover of the colours not negated, so the images
// where every colour searched covers most come first. 0 when no colour is
// searched or one has nothing near it.
func Covered(p c.Palette, terms []c.ColourTerm) int {
	least, seen := 0, false
	for _, t := range terms {
		if t.Negated {
			continue
		}
		cover := ColourMatch(t.Lab).Cover(p)
		if !seen || cover < least {
			least, seen = cover, true
		}
	}
	return least
}

// Nearest is the place in p of the colour nearest the first colour
// searched that p has (as ColourMatch tests it): the band a tile's strip
// marks. -1 when p has none of them.
func Nearest(p c.Palette, terms []c.ColourTerm) int {
	for _, t := range terms {
		if t.Negated {
			continue
		}
		if at := nearestTo(p, ColourMatch(t.Lab)); at >= 0 {
			return at
		}
	}
	return -1
}

// nearestTo is the place of the colour of p nearest m's that passes m; -1
// for none.
func nearestTo(p c.Palette, m Match) int {
	best, at := m.Near*m.Near+1, -1
	for i, s := range p.Swatches {
		if d := Dist2(s.Lab, m.Lab); d < best && s.Share >= m.Share {
			best, at = d, i
		}
	}
	return at
}

// The closeness of two palettes by their Distance (board 80): under
// VeryClose very close, under Close close, beyond somewhat alike. The
// limits move with the extraction.
const (
	VeryClose = 50
	Close     = 120
)
