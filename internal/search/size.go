package search

import (
	"regexp"
	"strconv"
	"strings"

	c "reflib/internal/contracts"
)

// Size terms (board 114, ADR 0045 §8):
//
//	width:1920          exactly 1,920 pixels wide, as shown
//	width:>=1920        at least; also >, <= and <
//	width:1000..2000    from 1,000 to 2,000, both included; 1000.. and
//	                    ..2000 leave a side open
//	height:<800         the same for the height
//	long:>=2000         the longer side, whichever it is
//	ratio:16:9          width to height within 1%; 16/9 and 1.78 are the
//	                    same; the comparisons and ranges take it as a number
//	orientation:square  landscape (wider than tall), portrait (taller than
//	                    wide) or square (the sides within 1%)
//
// A minus leaves the range out; a file whose size is not known matches no
// size term, with or without it. A bad value is named back with its code.

// The codes of a bad size term (BadSize.Code): the UI words them.
const (
	BadPixels      = "size"
	BadRatio       = "ratio"
	BadOrientation = "orientation"
)

// BadSize is a size term whose value cannot be read, as typed.
type BadSize struct {
	Code  string // BadPixels, BadRatio or BadOrientation
	Value string
}

// sizeKeys are the keys of size terms, each with how its value is read;
// orientation bounds the ratio.
var sizeKeys = map[string]func(value string) (c.SizeTerm, string){
	"width":       pixelTerm(c.SizeWidth),
	"height":      pixelTerm(c.SizeHeight),
	"long":        pixelTerm(c.SizeLong),
	"ratio":       ratioTerm,
	"orientation": func(value string) (c.SizeTerm, string) { return orientation(strings.ToLower(value)) },
}

// isSizeKey says a key is one of a size term.
func isSizeKey(key string) bool {
	_, ok := sizeKeys[key]
	return ok
}

var (
	pixelsText = regexp.MustCompile(`^[0-9]{1,9}$`)
	numberText = regexp.MustCompile(`^[0-9]{1,9}(\.[0-9]{1,6})?$`)
)

// addSize reads a size term; an empty value is no term, as for kind:.
func (p *Parsed) addSize(t term) {
	value := strings.TrimSpace(t.value)
	if value == "" {
		return
	}
	size, code := sizeKeys[t.key](value)
	if code != "" {
		p.BadSizes = append(p.BadSizes, BadSize{Code: code, Value: value})
		return
	}
	size.Negated = t.negated
	p.Sizes = append(p.Sizes, size)
}

// pixelTerm reads the value of a key of pixels; the code says why it
// cannot.
func pixelTerm(key c.SizeKey) func(string) (c.SizeTerm, string) {
	return func(value string) (c.SizeTerm, string) {
		low, high, ok := readRange(value, pixelsOf, false)
		if !ok {
			return c.SizeTerm{}, BadPixels
		}
		return c.SizeTerm{Key: key, Low: wholeLow(low), High: wholeHigh(high)}, ""
	}
}

// ratioTerm reads the value of ratio:.
func ratioTerm(value string) (c.SizeTerm, string) {
	low, high, ok := readRange(value, ratioOf, true)
	if !ok {
		return c.SizeTerm{}, BadRatio
	}
	return c.SizeTerm{Key: c.SizeRatio, Low: low, High: high}, ""
}

// orientation is the range of ratios an orientation names.
func orientation(value string) (c.SizeTerm, string) {
	term := c.SizeTerm{Key: c.SizeRatio}
	switch value {
	case "landscape":
		term.Low = c.Bound{Value: 1 + c.SquareBand, Open: true, Set: true}
	case "portrait":
		term.High = c.Bound{Value: 1 - c.SquareBand, Open: true, Set: true}
	case "square":
		term.Low = c.Bound{Value: 1 - c.SquareBand, Set: true}
		term.High = c.Bound{Value: 1 + c.SquareBand, Set: true}
	default:
		return c.SizeTerm{}, BadOrientation
	}
	return term, ""
}

// readRange reads a value alone, a comparison or a range a..b, each number
// read by number. Alone, a ratio is a band of 1% around it.
func readRange(value string, number func(string) (float64, bool), band bool) (low, high c.Bound, ok bool) {
	if from, to, isRange := strings.Cut(value, ".."); isRange {
		return between(from, to, number)
	}
	for _, op := range []string{">=", "<=", ">", "<"} {
		if rest, found := strings.CutPrefix(value, op); found {
			return compared(op, rest, number)
		}
	}
	v, ok := number(value)
	if !ok {
		return low, high, false
	}
	if band {
		return c.Bound{Value: v * (1 - c.SquareBand), Set: true}, c.Bound{Value: v * (1 + c.SquareBand), Set: true}, true
	}
	return c.Bound{Value: v, Set: true}, c.Bound{Value: v, Set: true}, true
}

// between reads a..b; either side may be left out, not both, and a is not
// over b.
func between(from, to string, number func(string) (float64, bool)) (low, high c.Bound, ok bool) {
	if from == "" && to == "" {
		return low, high, false
	}
	if from != "" {
		v, ok := number(from)
		if !ok {
			return low, high, false
		}
		low = c.Bound{Value: v, Set: true}
	}
	if to != "" {
		v, ok := number(to)
		if !ok {
			return low, high, false
		}
		high = c.Bound{Value: v, Set: true}
	}
	return low, high, !low.Set || !high.Set || low.Value <= high.Value
}

// compared reads a comparison: >, >=, < or <= and a number.
func compared(op, rest string, number func(string) (float64, bool)) (low, high c.Bound, ok bool) {
	v, ok := number(rest)
	if !ok {
		return low, high, false
	}
	b := c.Bound{Value: v, Open: len(op) == 1, Set: true}
	if op[0] == '>' {
		return b, high, true
	}
	return low, b, true
}

// pixelsOf reads a whole number of pixels: digits only.
func pixelsOf(text string) (float64, bool) {
	if !pixelsText.MatchString(text) {
		return 0, false
	}
	v, err := strconv.Atoi(text)
	return float64(v), err == nil
}

// ratioOf reads a ratio: 16:9, 16/9 or 1.78; over 0.
func ratioOf(text string) (float64, bool) {
	sep := strings.IndexAny(text, ":/")
	if sep < 0 {
		return positive(text)
	}
	w, okW := positive(text[:sep])
	h, okH := positive(text[sep+1:])
	return w / h, okW && okH
}

// positive reads a number over 0, digits with an optional fraction.
func positive(text string) (float64, bool) {
	if !numberText.MatchString(text) {
		return 0, false
	}
	v, err := strconv.ParseFloat(text, 64)
	return v, err == nil && v > 0
}

// wholeLow is a lower bound in pixels, closed: >1920 is >=1921.
func wholeLow(b c.Bound) c.Bound {
	if b.Open {
		return c.Bound{Value: b.Value + 1, Set: true}
	}
	return b
}

// wholeHigh is an upper bound in pixels, closed: <800 is <=799.
func wholeHigh(b c.Bound) c.Bound {
	if b.Open {
		return c.Bound{Value: b.Value - 1, Set: true}
	}
	return b
}
