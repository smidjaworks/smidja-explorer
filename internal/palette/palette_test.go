package palette

import (
	"encoding/json"
	"flag"
	"image"
	"image/color"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

var update = flag.Bool("update", false, "write testdata/golden.json from what the palettes are now")

// The generated images, each 256 by 192 as a thumbnail is.
const (
	w = 256
	h = 192
)

func filled(fn func(x, y int) color.Color) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, fn(x, y))
		}
	}
	return img
}

var (
	red   = color.NRGBA{255, 0, 0, 255}
	blue  = color.NRGBA{0, 0, 255, 255}
	clear = color.NRGBA{0, 0, 0, 0}
)

func solid() image.Image { return filled(func(int, int) color.Color { return red }) }

func split() image.Image {
	return filled(func(x, _ int) color.Color {
		if x < w/2 {
			return red
		}
		return blue
	})
}

func gradient() image.Image {
	return filled(func(x, _ int) color.Color {
		v := uint8(x * 255 / (w - 1))
		return color.NRGBA{v, v, v, 255}
	})
}

func noise() image.Image {
	r := rand.New(rand.NewPCG(1, 2))
	return filled(func(int, int) color.Color {
		return color.NRGBA{uint8(r.IntN(256)), uint8(r.IntN(256)), uint8(r.IntN(256)), 255}
	})
}

// halfClear is red at the top and transparent below.
func halfClear() image.Image {
	return filled(func(_, y int) color.Color {
		if y < h/2 {
			return red
		}
		return clear
	})
}

func TestASolidImageIsOneColour(t *testing.T) {
	p := Of(solid())
	want := c.Palette{Version: Version, Swatches: []c.Swatch{{Lab: FromRGB(255, 0, 0), Share: 1000}}}
	if !reflect.DeepEqual(p, want) {
		t.Errorf("solid red: %+v, want %+v", p, want)
	}
	if got := Hex(p.Swatches[0].Lab); got != "#ff0000" {
		t.Errorf("the colour reads back as %s, want #ff0000", got)
	}
}

func TestTwoHalvesAreTwoColoursOfHalfEach(t *testing.T) {
	p := Of(split())
	if len(p.Swatches) != 2 {
		t.Fatalf("two halves: %+v", p)
	}
	for _, s := range p.Swatches {
		if s.Share != 500 {
			t.Errorf("a half covers %d thousandths, want 500", s.Share)
		}
	}
	got := map[c.Lab]bool{p.Swatches[0].Lab: true, p.Swatches[1].Lab: true}
	if !got[FromRGB(255, 0, 0)] || !got[FromRGB(0, 0, 255)] {
		t.Errorf("the halves are %v, want red and blue", got)
	}
}

func TestTransparentPixelsDoNotCount(t *testing.T) {
	p := Of(halfClear())
	if len(p.Swatches) != 1 || p.Swatches[0].Share != 1000 {
		t.Errorf("red over transparency: %+v, want red alone", p)
	}
	none := Of(filled(func(int, int) color.Color { return clear }))
	if len(none.Swatches) != 0 || none.Version != Version {
		t.Errorf("a transparent image: %+v, want no colour", none)
	}
}

func TestAGradientIsSpreadOverSeveralColours(t *testing.T) {
	p := Of(gradient())
	if len(p.Swatches) != Most {
		t.Fatalf("a gradient: %d colours, want %d", len(p.Swatches), Most)
	}
	sum := 0
	for _, s := range p.Swatches {
		sum += s.Share
		if s.Share < 100 || s.Share > 300 {
			t.Errorf("a part of the gradient covers %d thousandths", s.Share)
		}
	}
	if sum < 995 || sum > 1005 {
		t.Errorf("the shares add up to %d", sum)
	}
}

func TestTheSamePixelsGiveTheSamePalette(t *testing.T) {
	img := noise()
	first := Of(img)
	for range 3 {
		if again := Of(img); !reflect.DeepEqual(again, first) {
			t.Fatalf("noise gave %+v, then %+v", first, again)
		}
	}
}

// The palettes of the generated images are those of testdata/golden.json:
// a change of the extraction shows here, and needs a new Version.
func TestThePalettesAreTheGoldenOnes(t *testing.T) {
	got := map[string]c.Palette{
		"solid": Of(solid()), "split": Of(split()), "gradient": Of(gradient()), "noise": Of(noise()),
	}
	path := filepath.Join("testdata", "golden.json")
	if *update {
		b, err := json.MarshalIndent(got, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]c.Palette
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the palettes changed (go test -update to write them, with a new Version):\n got %+v\nwant %+v", got, want)
	}
}

func BenchmarkAThumbnail(b *testing.B) {
	img := noise()
	for b.Loop() {
		Of(img)
	}
}
