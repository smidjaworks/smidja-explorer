package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"math/rand/v2"
)

// Bytes draws the file and encodes it. The same file gives the same bytes.
func (f File) Bytes() ([]byte, error) {
	r := rand.New(rand.NewPCG(f.seed[0], f.seed[1]^0xd1a3))
	if f.Kind == KindBroken {
		return broken(r), nil
	}
	img := picture(f.Width, f.Height, r, f.Kind == KindPNG)
	var b bytes.Buffer
	var err error
	if f.Kind == KindPNG {
		err = png.Encode(&b, img)
	} else {
		err = jpeg.Encode(&b, img, &jpeg.Options{Quality: 80})
	}
	return b.Bytes(), err
}

// broken is a JPEG's first marker followed by noise.
func broken(r *rand.Rand) []byte {
	data := make([]byte, 4096)
	for i := range data {
		data[i] = byte(r.UintN(256))
	}
	copy(data, []byte{0xff, 0xd8, 0xff, 0xe0})
	return data
}

// picture is a gradient with a few shapes on it. A posterised one has its
// colours in steps, as a flat illustration has.
func picture(w, h int, r *rand.Rand, poster bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	gradient(img, randColor(r), randColor(r), r.Float64()*2*math.Pi)
	for range 3 + r.IntN(6) {
		shape(img, r)
	}
	if poster {
		for i := range img.Pix {
			img.Pix[i] &= 0xe0
		}
	}
	return img
}

func randColor(r *rand.Rand) color.RGBA {
	return color.RGBA{uint8(r.UintN(256)), uint8(r.UintN(256)), uint8(r.UintN(256)), 255}
}

// gradient fills img from a to b along the angle.
func gradient(img *image.RGBA, a, b color.RGBA, angle float64) {
	bounds := img.Bounds()
	dx, dy := math.Cos(angle), math.Sin(angle)
	span := math.Abs(dx)*float64(bounds.Dx()) + math.Abs(dy)*float64(bounds.Dy())
	lo := math.Min(0, dx*float64(bounds.Dx())) + math.Min(0, dy*float64(bounds.Dy()))
	for y := range bounds.Dy() {
		for x := range bounds.Dx() {
			t := (dx*float64(x) + dy*float64(y) - lo) / span
			img.SetRGBA(x, y, mix(a, b, t))
		}
	}
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	at := func(p, q uint8) uint8 { return uint8(float64(p) + (float64(q)-float64(p))*t) }
	return color.RGBA{at(a.R, b.R), at(a.G, b.G), at(a.B, b.B), 255}
}

// shape lays a disc or a box of a colour over img, at two thirds strength.
func shape(img *image.RGBA, r *rand.Rand) {
	bounds := img.Bounds()
	c := randColor(r)
	cx, cy := r.IntN(bounds.Dx()), r.IntN(bounds.Dy())
	rad := 8 + r.IntN(max(bounds.Dx(), bounds.Dy())/3)
	disc := r.IntN(2) == 0
	box := image.Rect(cx-rad, cy-rad, cx+rad, cy+rad).Intersect(bounds)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			if disc && (x-cx)*(x-cx)+(y-cy)*(y-cy) > rad*rad {
				continue
			}
			img.SetRGBA(x, y, mix(img.RGBAAt(x, y), c, 0.66))
		}
	}
}
