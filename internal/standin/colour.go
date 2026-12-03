package standin

import (
	"encoding/binary"
	"math"
	"slices"
)

// How the merged image's channels become the stand-in's colours: the
// samples of each source row are summed per stand-in column (add), and
// each stand-in pixel is the mean of its box turned into RGB (emit). CMYK
// and Lab are turned into sRGB by their formulas, without the document's
// profile: close, not exact (phase4e-spike.md §6).

// converter is a colour mode's reading.
type converter struct {
	planes  int // colour channels in the file
	colours int // sums per pixel for the colour
	rgb     func(v []uint64) (r, g, b uint8)
}

// converters are the colour modes read, with the depths each may have.
var converters = map[int]struct {
	converter
	depths []int
}{
	modeBitmap:  {converter{1, 1, greyRGB}, []int{1}},
	modeGrey:    {converter{1, 1, greyRGB}, []int{8, 16, 32}},
	modeDuotone: {converter{1, 1, greyRGB}, []int{8, 16, 32}}, // its ink's tones, read as grey
	modeIndexed: {converter{1, 3, plainRGB}, []int{8}},
	modeRGB:     {converter{3, 3, plainRGB}, []int{8, 16, 32}},
	modeCMYK:    {converter{4, 4, cmykRGB}, []int{8, 16, 32}},
	modeLab:     {converter{3, 3, labRGB}, []int{8, 16, 32}},
}

// converterOf is the reading of the document's mode and depth; ok is false
// for a form not read here (multichannel, a depth the mode does not have,
// an indexed document without its palette).
func converterOf(f *psdFile) (converter, bool) {
	c, ok := converters[f.mode]
	if !ok || !slices.Contains(c.depths, f.depth) || (f.mode == modeIndexed && len(f.palette) != 768) {
		return converter{}, false
	}
	return c.converter, true
}

// channels is the number of sums per stand-in pixel.
func (c converter) channels(alpha bool) int {
	if alpha {
		return c.colours + 1
	}
	return c.colours
}

func greyRGB(v []uint64) (r, g, b uint8) { return uint8(v[0]), uint8(v[0]), uint8(v[0]) }

func plainRGB(v []uint64) (r, g, b uint8) { return uint8(v[0]), uint8(v[1]), uint8(v[2]) }

// cmykRGB is the naive formula. A PSD stores CMYK inverted: 255 is no ink.
func cmykRGB(v []uint64) (r, g, b uint8) {
	k := v[3]
	return uint8(v[0] * k / 255), uint8(v[1] * k / 255), uint8(v[2] * k / 255)
}

// labRGB turns CIE Lab (D50, L in 0..255, a and b offset by 128) into
// sRGB through XYZ and the Bradford-adapted matrix.
func labRGB(v []uint64) (r, g, b uint8) {
	fy := (float64(v[0])*100/255 + 16) / 116
	fx := fy + (float64(v[1])-128)/500
	fz := fy - (float64(v[2])-128)/200
	x, y, z := 0.9642*labInverse(fx), labInverse(fy), 0.8249*labInverse(fz)
	return encodeSRGB(3.1338561*x - 1.6168667*y - 0.4906146*z),
		encodeSRGB(-0.9787684*x + 1.9161415*y + 0.0334540*z),
		encodeSRGB(0.0719453*x - 0.2289914*y + 1.4052427*z)
}

// labInverse is the inverse of Lab's companding function.
func labInverse(t float64) float64 {
	if t3 := t * t * t; t3 > 216.0/24389 {
		return t3
	}
	return (116*t - 16) * 27 / 24389
}

// srgbSteps is the size of the table that encodes linear light as sRGB.
const srgbSteps = 4096

// srgbTable encodes linear light in srgbSteps steps as 8-bit sRGB.
var srgbTable = func() (t [srgbSteps]uint8) {
	for i := range t {
		v := float64(i) / (srgbSteps - 1)
		if v <= 0.0031308 {
			v *= 12.92
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		t[i] = uint8(math.Round(v * 255))
	}
	return t
}()

// encodeSRGB encodes linear light, clamped to 0..1, as 8-bit sRGB.
func encodeSRGB(v float64) uint8 {
	if !(v > 0) { // NaN too
		return 0
	}
	return srgbTable[int(math.Min(v, 1)*(srgbSteps-1)+0.5)]
}

// unit is a 32-bit sample clamped to 0..1.
func unit(row []byte, x int) float64 {
	v := float64(math.Float32frombits(binary.BigEndian.Uint32(row[4*x:])))
	if !(v > 0) {
		return 0
	}
	return math.Min(v, 1)
}

// sampler reads sample x of a row as 8 bits. A 32-bit document is linear
// light; its alpha is not encoded.
func (m *merged) sampler(alpha bool) func(row []byte, x int) uint64 {
	switch m.f.depth {
	case 1: // 1 is black
		return func(row []byte, x int) uint64 { return uint64(^row[x>>3]>>(7-x&7)&1) * 255 }
	case 16:
		return func(row []byte, x int) uint64 {
			return (uint64(binary.BigEndian.Uint16(row[2*x:]))*255 + 32767) / 65535
		}
	case 32:
		if alpha {
			return func(row []byte, x int) uint64 { return uint64(math.Round(unit(row, x) * 255)) }
		}
		return func(row []byte, x int) uint64 { return uint64(encodeSRGB(unit(row, x))) }
	}
	return func(row []byte, x int) uint64 { return uint64(row[x]) }
}

// add sums the row just read of channel c into the stand-in's columns.
func (m *merged) add(c int) {
	if m.f.mode == modeIndexed {
		m.addIndexed()
		return
	}
	sum, w := m.sums[c], m.f.width
	if m.f.depth == 8 { // the usual case, without a call per sample
		for ox := range sum {
			for x := ox * w / m.ow; x < (ox+1)*w/m.ow; x++ {
				sum[ox] += uint64(m.row[x])
			}
		}
		return
	}
	sample := m.sampler(c == m.conv.planes)
	for ox := range sum {
		for x := ox * w / m.ow; x < (ox+1)*w/m.ow; x++ {
			sum[ox] += sample(m.row, x)
		}
	}
}

// addIndexed sums an indexed row's colours, and its transparent colour
// as alpha.
func (m *merged) addIndexed() {
	pal, w := m.f.palette, m.f.width
	for ox := range m.ow {
		for x := ox * w / m.ow; x < (ox+1)*w/m.ow; x++ {
			i := int(m.row[x])
			m.sums[0][ox] += uint64(pal[i])
			m.sums[1][ox] += uint64(pal[256+i])
			m.sums[2][ox] += uint64(pal[512+i])
			if m.alpha && i != m.f.transIndex {
				m.sums[3][ox] += 255
			}
		}
	}
}

// emit writes stand-in row oy from the sums of rows source rows, and
// clears them.
func (m *merged) emit(oy, rows int) {
	w := m.f.width
	v := make([]uint64, len(m.sums))
	pix := m.out.Pix[oy*m.out.Stride:]
	for ox := range m.ow {
		n := uint64((ox+1)*w/m.ow-ox*w/m.ow) * uint64(rows)
		for i, sum := range m.sums {
			v[i] = (sum[ox] + n/2) / n
			sum[ox] = 0
		}
		p := pix[4*ox : 4*ox+4]
		p[0], p[1], p[2] = m.conv.rgb(v)
		p[3] = 255
		if m.alpha {
			p[3] = uint8(v[len(v)-1])
		}
	}
}
