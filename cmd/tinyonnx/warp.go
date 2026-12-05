package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
)

// gridSide is the edge of grid.png, the picture the warps are made from.
const gridSide = 32

// gridPixel is grid.png's colour at x, y: red grows to the right, green
// downwards, blue along the diagonal, so a turned or mirrored warp shows.
func gridPixel(x, y int) [3]float64 {
	return [3]float64{float64(x * 8), float64(y * 8), float64((x + y) * 4)}
}

func gridPNG() ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, gridSide, gridSide))
	for y := range gridSide {
		for x := range gridSide {
			p := gridPixel(x, y)
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(p[0]), G: uint8(p[1]), B: uint8(p[2]), A: 255})
		}
	}
	var b bytes.Buffer
	err := png.Encode(&b, img)
	return b.Bytes(), err
}

// turnedJPEG is turned.jpg: stored 32 by 16 with the orientation tag 6
// (turn a quarter clockwise to show), so upright it is 16 by 32.
func turnedJPEG() ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, 32, 16))
	for y := range 16 {
		for x := range 32 {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 8), G: uint8(y * 16), B: 128, A: 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	plain := b.Bytes()
	out := append([]byte{}, plain[:2]...) // the start-of-image marker
	out = append(out, exifOrientation(6)...)
	return append(out, plain[2:]...), nil
}

// exifOrientation is a JPEG APP1 segment holding an EXIF block with the
// orientation tag alone.
func exifOrientation(tag uint16) []byte {
	tiff := []byte{'I', 'I', 0x2A, 0, 8, 0, 0, 0} // little endian, the first directory at 8
	tiff = binary.LittleEndian.AppendUint16(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, 0x0112) // Orientation
	tiff = binary.LittleEndian.AppendUint16(tiff, 3)      // a 16-bit number
	tiff = binary.LittleEndian.AppendUint32(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, tag)
	tiff = append(tiff, 0, 0, 0, 0, 0, 0) // the value's padding, no next directory
	body := append([]byte("Exif\x00\x00"), tiff...)
	seg := binary.BigEndian.AppendUint16([]byte{0xFF, 0xE1}, uint16(len(body)+2))
	return append(seg, body...)
}

// warpCase is one affine map of grid.png and the embedding it must give.
type warpCase struct {
	Name   string     `json:"name"`
	Exact  bool       `json:"exact"` // every output pixel is read at a whole input pixel
	Matrix [6]float64 `json:"matrix"`
	Vector []float64  `json:"vector"`
}

// warps are the maps the worker's warp is checked with: three that read
// whole pixels (half size, a quarter turn of the middle, a shift that leaves
// a white border) and one between pixels (a turn of 30 degrees at 0.8,
// about the centre, inside the picture).
func warps() []warpCase {
	sin, cos := math.Sincos(math.Pi / 6)
	a, b := 0.8*cos, -0.8*sin
	c, d := 0.8*sin, 0.8*cos
	const from, to = (gridSide - 1) / 2.0, (side - 1) / 2.0
	cases := []warpCase{
		{Name: "half", Exact: true, Matrix: [6]float64{0.5, 0, 0, 0.5, 0, 0}},
		{Name: "quarter turn", Exact: true, Matrix: [6]float64{0, -1, 1, 0, 23, -8}},
		{Name: "shifted", Exact: true, Matrix: [6]float64{1, 0, 0, 1, 4, 4}},
		{Name: "turned 30 degrees", Matrix: [6]float64{a, b, c, d, to - (a+b)*from, to - (c+d)*from}},
	}
	for i := range cases {
		cases[i].Vector = warpVector(cases[i].Matrix)
	}
	return cases
}

// warpVector is the embedder's output for grid.png moved by m.
func warpVector(m [6]float64) []float64 {
	det := m[0]*m[3] - m[1]*m[2]
	row := make([]float64, outputs)
	for j := range row {
		row[j] = float64(bias(j))
	}
	for y := range side {
		for x := range side {
			// Where the output pixel is read from: the inverse map.
			u, v := float64(x)-m[4], float64(y)-m[5]
			px := gridSample((m[3]*u-m[1]*v)/det, (m[0]*v-m[2]*u)/det)
			for ch := range 3 {
				in := math.Round(px[ch])/127.5 - 1
				for j := range row {
					row[j] += in * float64(weight(ch*side*side+y*side+x, j))
				}
			}
		}
	}
	return unit(row)
}

// gridSample reads grid.png at a point between pixels, bilinear; outside
// the picture it is white.
func gridSample(x, y float64) [3]float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	var out [3]float64
	for _, k := range [4]struct{ dx, dy, w float64 }{
		{0, 0, (1 - fx) * (1 - fy)}, {1, 0, fx * (1 - fy)}, {0, 1, (1 - fx) * fy}, {1, 1, fx * fy},
	} {
		p := [3]float64{255, 255, 255}
		if xi, yi := int(x0+k.dx), int(y0+k.dy); xi >= 0 && yi >= 0 && xi < gridSide && yi < gridSide {
			p = gridPixel(xi, yi)
		}
		for ch := range out {
			out[ch] += k.w * p[ch]
		}
	}
	return out
}

// unit is row scaled to length 1.
func unit(row []float64) []float64 {
	var norm float64
	for _, v := range row {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	for j := range row {
		row[j] /= norm
	}
	return row
}
