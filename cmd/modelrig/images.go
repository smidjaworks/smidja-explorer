package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
)

// The photo-like images: landscapes of value noise (a sky, ridges, a
// ground, grain), each with two near copies (smaller and recompressed;
// cropped), so the classifier has candidates for "photo", find similar
// has known neighbours and look-alike groups have something to form.

const (
	photoCount = 24
	photoW     = 1024
	photoH     = 768
)

func runImages(_ context.Context, args []string) error {
	fs := flag.NewFlagSet("images", flag.ContinueOnError)
	out := fs.String("out", "", "the folder to write into (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return fmt.Errorf("-out is required")
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for i := range photoCount {
		if err := writeFamily(*out, i); err != nil {
			return err
		}
	}
	fmt.Printf("modelrig: %d photo-like images and %d near copies in %s\n", photoCount, 2*photoCount, *out)
	return nil
}

// writeFamily writes one image and its two near copies.
func writeFamily(dir string, i int) error {
	img := landscape(uint64(i) + 1)
	small := resize(img, photoW*7/10, photoH*7/10)
	crop := resize(img.SubImage(image.Rect(photoW/20, photoH/20, photoW*19/20, photoH*19/20)), photoW, photoH)
	for name, part := range map[string]struct {
		img     image.Image
		quality int
	}{
		fmt.Sprintf("photo_%02d.jpg", i):       {img, 90},
		fmt.Sprintf("photo_%02d_small.jpg", i): {small, 70},
		fmt.Sprintf("photo_%02d_crop.jpg", i):  {crop, 85},
	} {
		if err := writeJPEG(filepath.Join(dir, name), part.img, part.quality); err != nil {
			return err
		}
	}
	return nil
}

func writeJPEG(path string, img image.Image, quality int) error {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// resize scales src to w by h, bilinear.
func resize(src image.Image, w, h int) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		sy := float64(b.Min.Y) + (float64(y)+0.5)*float64(b.Dy())/float64(h) - 0.5
		for x := range w {
			sx := float64(b.Min.X) + (float64(x)+0.5)*float64(b.Dx())/float64(w) - 0.5
			dst.SetRGBA(x, y, sample(src, b, sx, sy))
		}
	}
	return dst
}

// sample is src's colour at (x, y) between its pixels.
func sample(src image.Image, b image.Rectangle, x, y float64) color.RGBA {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	at := func(px, py int) color.RGBA {
		px, py = min(max(px, b.Min.X), b.Max.X-1), min(max(py, b.Min.Y), b.Max.Y-1)
		c, _ := color.RGBAModel.Convert(src.At(px, py)).(color.RGBA)
		return c
	}
	top := mix(at(x0, y0), at(x0+1, y0), fx)
	bottom := mix(at(x0, y0+1), at(x0+1, y0+1), fx)
	return mix(top, bottom, fy)
}

// scene is one landscape's colours, noise and shapes: each scene picks
// its own palette, its scale of detail and what stands in it, so the
// scenes differ as much as photographs of different places do.
type scene struct {
	r            *rand.Rand
	noise        *valueNoise
	skyTop, sky  color.RGBA
	far, near    color.RGBA
	ground       color.RGBA
	horizon, sun float64
	detail       float64
	lake         bool
	blocks       []image.Rectangle // buildings or rocks, in pixels
	blockColour  color.RGBA
}

func newScene(seed uint64) scene {
	r := rand.New(rand.NewPCG(seed, seed*7919))
	s := scene{
		r: r, noise: newValueNoise(r),
		skyTop: randomColour(r), sky: randomColour(r), far: randomColour(r), near: randomColour(r),
		ground: randomColour(r), blockColour: randomColour(r),
		horizon: 0.3 + 0.4*r.Float64(), sun: r.Float64(), detail: 0.5 + 2*r.Float64(), lake: r.IntN(2) == 0,
	}
	for range r.IntN(12) {
		w, h := 20+r.IntN(160), 40+r.IntN(300)
		x, base := r.IntN(photoW), int(s.horizon*photoH)+20+r.IntN(80)
		s.blocks = append(s.blocks, image.Rect(x, base-h, x+w, base))
	}
	return s
}

func randomColour(r *rand.Rand) color.RGBA {
	return color.RGBA{uint8(r.IntN(256)), uint8(r.IntN(256)), uint8(r.IntN(256)), 255}
}

// landscape draws one scene.
func landscape(seed uint64) *image.RGBA {
	s := newScene(seed)
	img := image.NewRGBA(image.Rect(0, 0, photoW, photoH))
	for y := range photoH {
		for x := range photoW {
			c := s.pixel(float64(x)/photoW, float64(y)/photoH)
			if s.inBlock(x, y) {
				c = mix(s.blockColour, c, 0.25*s.noise.fbm(float64(x)/9, float64(y)/9, 3))
			}
			img.SetRGBA(x, y, grain(c, s.r))
		}
	}
	return img
}

func (s scene) inBlock(x, y int) bool {
	p := image.Pt(x, y)
	for _, b := range s.blocks {
		if p.In(b) {
			return true
		}
	}
	return false
}

// pixel is the scene's colour at (u, v), each from 0 to 1.
func (s scene) pixel(u, v float64) color.RGBA {
	d := s.detail
	farRidge := s.horizon - 0.18*s.noise.fbm(u*3*d, 1.5, 5)
	nearRidge := s.horizon + 0.08 - 0.12*s.noise.fbm(u*5*d, 7.5, 5)
	switch {
	case v < farRidge:
		c := mix(s.skyTop, s.sky, v/max(farRidge, 0.01))
		c = mix(c, color.RGBA{255, 255, 255, 255}, 0.6*math.Max(0, s.noise.fbm(u*4, v*8, 5)-0.55)*2)
		dist := math.Hypot(u-s.sun, v-0.15)
		return mix(c, color.RGBA{255, 245, 220, 255}, math.Max(0, 1-dist*6))
	case v < nearRidge:
		return mix(s.far, s.sky, 0.35*s.noise.fbm(u*20*d, v*20*d, 4))
	case v < s.horizon+0.12:
		return mix(s.near, s.far, 0.5*s.noise.fbm(u*30*d, v*30*d, 4))
	case s.lake && v < s.horizon+0.3:
		mirror := s.pixel(u, 2*(s.horizon+0.12)-v)
		return mix(mirror, s.skyTop, 0.3+0.2*s.noise.fbm(u*80, v*10, 3))
	default:
		t := s.noise.fbm(u*40*d, v*60*d, 5)
		return mix(s.ground, s.near, t)
	}
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	f := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// grain adds a camera's noise.
func grain(c color.RGBA, r *rand.Rand) color.RGBA {
	n := int(r.NormFloat64() * 5)
	f := func(x uint8) uint8 { return uint8(min(255, max(0, int(x)+n))) }
	return color.RGBA{f(c.R), f(c.G), f(c.B), 255}
}

// valueNoise is smooth noise on a lattice of random values.
type valueNoise struct {
	grid [256]float64
	perm [512]int
}

func newValueNoise(r *rand.Rand) *valueNoise {
	n := &valueNoise{}
	for i := range n.grid {
		n.grid[i] = r.Float64()
	}
	p := r.Perm(256)
	for i := range n.perm {
		n.perm[i] = p[i%256]
	}
	return n
}

func (n *valueNoise) at(x, y int) float64 {
	return n.grid[n.perm[(n.perm[x&255]+y)&255]]
}

func (n *valueNoise) smooth(x, y float64) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	ix, iy := int(x0), int(y0)
	top := n.at(ix, iy)*(1-fx) + n.at(ix+1, iy)*fx
	bottom := n.at(ix, iy+1)*(1-fx) + n.at(ix+1, iy+1)*fx
	return top*(1-fy) + bottom*fy
}

// fbm is octaves of noise added, from 0 to 1.
func (n *valueNoise) fbm(x, y float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for range octaves {
		sum += amp * n.smooth(x, y)
		norm += amp
		amp /= 2
		x, y = x*2, y*2
	}
	return sum / norm
}
