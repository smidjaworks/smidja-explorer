package contracts

// Search by a picture's size (ADR 0045 §8, board 114): width:, height:,
// long:, ratio: and orientation: in the search line. Sizes are as the
// picture is shown: after its own orientation, which the probe applies,
// and after the owner's quarter turns in the viewer (ADR 0042).

// SizeKey is what a size term bounds.
type SizeKey string

const (
	SizeWidth  SizeKey = "width"
	SizeHeight SizeKey = "height"
	SizeLong   SizeKey = "long"  // the longer side, whichever it is
	SizeRatio  SizeKey = "ratio" // width divided by height; orientation: is a range of it
)

// SortPixels orders by the pixels of a picture, width times height, the
// largest first unless Ascending; a file whose size is not known sorts
// last either way.
const SortPixels SortKey = "pixels"

// SquareBand is how far from 1 a ratio may be for the sides to count as
// equal, and how far from an exact ratio a picture's may be: 1%.
const SquareBand = 0.01

// Bound is one side of a size term's range; Set false leaves it open.
// Open leaves the value itself out (> or <), for a ratio: a size in
// pixels is a whole number, so its strict bounds are moved by one.
type Bound struct {
	Value float64
	Open  bool
	Set   bool
}

// SizeTerm is one size term: the files whose size of Key lies in Low to
// High. With Negated, the files whose size of Key is known and lies
// outside it. A file whose size is not known matches neither.
type SizeTerm struct {
	Key       SizeKey
	Low, High Bound
	Negated   bool
}

// ShownSize is a file's width and height as shown, after the owner's
// quarter turns; ok is false when its size is not known: not read yet,
// not readable, or a video or another file with no picture.
func ShownSize(f File) (width, height int, ok bool) {
	if f.Width <= 0 || f.Height <= 0 || f.Kind == KindVideo {
		return 0, 0, false
	}
	if f.Turn%2 == 1 {
		return f.Height, f.Width, true
	}
	return f.Width, f.Height, true
}

// Holds says a picture shown width by height lies in the term's range,
// minus or not: the store applies the minus. For a ratio, width is
// compared with height times the bound, without a division, as SQL does.
func (t SizeTerm) Holds(width, height int) bool {
	w, h := float64(width), float64(height)
	var v float64
	switch t.Key {
	case SizeWidth:
		v, h = w, 1
	case SizeHeight:
		v, h = h, 1
	case SizeLong:
		v, h = max(w, h), 1
	default:
		v = w
	}
	return t.Low.below(v, h) && t.High.above(v, h)
}

// below says v is at or over the bound (times scale), or over it when it
// is open; an unset bound holds anything.
func (b Bound) below(v, scale float64) bool {
	switch {
	case !b.Set:
		return true
	case b.Open:
		return v > scale*b.Value
	}
	return v >= scale*b.Value
}

// above says v is at or under the bound (times scale), or under it when
// it is open.
func (b Bound) above(v, scale float64) bool {
	switch {
	case !b.Set:
		return true
	case b.Open:
		return v < scale*b.Value
	}
	return v <= scale*b.Value
}

// Sized says whether the query names a size term: the files whose size is
// not known are left out, and the tiles say their sizes.
func (q Query) Sized() bool { return len(q.Sizes) > 0 }

// Pixels is a file's width times height, and whether its size is known.
func Pixels(f File) (int64, bool) {
	w, h, ok := ShownSize(f)
	return int64(w) * int64(h), ok
}
