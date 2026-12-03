package palette

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	c "reflib/internal/contracts"
)

// OKLab (Björn Ottosson, 2020): a perceptual colour space in which a
// straight distance follows how different two colours look. The matrices
// are the published ones.

// lab is a colour in OKLab as fractions, for the clustering.
type lab struct{ l, a, b float64 }

// linear is the sRGB value of each byte without its gamma.
var linear = func() (t [256]float64) {
	for i := range t {
		s := float64(i) / 255
		if s <= 0.04045 {
			t[i] = s / 12.92
		} else {
			t[i] = math.Pow((s+0.055)/1.055, 2.4)
		}
	}
	return t
}()

// fromLinear is OKLab from linear sRGB.
func fromLinear(r, g, b float64) lab {
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return lab{
		l: 0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		a: 1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		b: 0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

// toLinear is linear sRGB from OKLab, outside 0 to 1 for a colour sRGB
// cannot show.
func toLinear(x lab) (r, g, b float64) {
	l := cube(x.l + 0.3963377774*x.a + 0.2158037573*x.b)
	m := cube(x.l - 0.1055613458*x.a - 0.0638541728*x.b)
	s := cube(x.l - 0.0894841775*x.a - 1.2914855480*x.b)
	r = 4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	g = -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	b = -0.0041960863*l - 0.7034186147*m + 1.7076147010*s
	return r, g, b
}

func cube(x float64) float64 { return x * x * x }

// toByte is the sRGB byte of a linear value, held to 0 to 255.
func toByte(v float64) uint8 {
	v = min(max(v, 0), 1)
	var s float64
	if v <= 0.0031308 {
		s = 12.92 * v
	} else {
		s = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(math.Round(s * 255))
}

// whole is the colour in thousandths, as it is stored.
func (x lab) whole() c.Lab {
	return c.Lab{L: thousandths(x.l), A: thousandths(x.a), B: thousandths(x.b)}
}

func thousandths(v float64) int { return int(math.Round(v * 1000)) }

// fraction is a stored colour as fractions.
func fraction(v c.Lab) lab {
	return lab{l: float64(v.L) / 1000, a: float64(v.A) / 1000, b: float64(v.B) / 1000}
}

// FromRGB is the colour of sRGB bytes in OKLab.
func FromRGB(r, g, b uint8) c.Lab {
	return fromLinear(linear[r], linear[g], linear[b]).whole()
}

// ToRGB is the sRGB bytes nearest the colour.
func ToRGB(v c.Lab) (r, g, b uint8) {
	lr, lg, lb := toLinear(fraction(v))
	return toByte(lr), toByte(lg), toByte(lb)
}

// Hex is the colour as "#rrggbb", in lower case.
func Hex(v c.Lab) string {
	r, g, b := ToRGB(v)
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// FromHex reads "#rrggbb", "rrggbb", "#rgb" or "rgb", in any case; ok is
// false for anything else.
func FromHex(text string) (v c.Lab, ok bool) {
	h := strings.TrimPrefix(strings.TrimSpace(text), "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return c.Lab{}, false
	}
	n, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return c.Lab{}, false
	}
	return FromRGB(uint8(n>>16), uint8(n>>8), uint8(n)), true
}
