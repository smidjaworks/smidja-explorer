//go:build windows

package windows

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The icon of a type comes in the size of the list asked for, with pixels
// that show; a program's own icon comes from its path.
func TestFileIcon(t *testing.T) {
	p := theDisk
	for _, tc := range []struct {
		name string
		size int
		want []int // the sizes the answer may have
	}{
		{".txt", 16, []int{16}},
		{".txt", 20, []int{32}},
		{".zip", 48, []int{48}},
		{".pdf", 100, []int{256, 48}}, // a type without a large icon gets its 48 pixel one
	} {
		data, err := p.Icon(context.Background(), tc.name, tc.size)
		if err != nil {
			t.Fatalf("%s at %d: %v", tc.name, tc.size, err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: not a PNG: %v", tc.name, err)
		}
		w := img.Bounds().Dx()
		if !slices.Contains(tc.want, w) {
			t.Errorf("%s at %d: %d pixels wide, want one of %v", tc.name, tc.size, w, tc.want)
		}
		if !shows(img) {
			t.Errorf("%s: every pixel is transparent", tc.name)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Icon(context.Background(), filepath.Clean(exe), 32); err != nil {
		t.Errorf("the icon of a program: %v", err)
	}
	if _, err := p.Icon(context.Background(), "psd", 32); err == nil {
		t.Error("a name that is neither a type nor a path gave an icon")
	}
}

func shows(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				return true
			}
		}
	}
	return false
}

func TestABitmapWithoutPixelsIsNoIcon(t *testing.T) {
	for _, size := range [][2]int{{0, 0}, {0, 16}, {16, 0}} {
		if _, err := bitmapBits(0, size[0], size[1]); !errors.Is(err, errNoIconForThis) {
			t.Errorf("%d by %d: %v, want errNoIconForThis", size[0], size[1], err)
		}
	}
}
