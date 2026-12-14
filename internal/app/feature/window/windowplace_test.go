package window

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheWindowPlaceIsSavedAndReadBack(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, ok := LoadWindowPlace(dir); ok {
		t.Fatal("a place was read where none was saved")
	}
	want := WindowPlace{Bounds: Area{X: -1200, Y: 40, Width: 1100, Height: 700}, Maximised: true}
	if err := want.Save(dir); err != nil {
		t.Fatal(err)
	}
	if got, ok := LoadWindowPlace(dir); !ok || got != want {
		t.Errorf("read %+v, %v; want %+v", got, ok, want)
	}
	if err := os.WriteFile(filepath.Join(dir, WindowPlaceName), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadWindowPlace(dir); ok {
		t.Error("a damaged file gave a place")
	}
}

func TestAPlaceOnAScreenThatIsGoneIsNotUsed(t *testing.T) {
	t.Parallel()
	screens := []Area{{X: 0, Y: 0, Width: 1920, Height: 1040}, {X: 1920, Y: 0, Width: 2560, Height: 1400}}
	cases := []struct {
		name   string
		bounds Area
		want   bool
	}{
		{"on the first", Area{X: 100, Y: 100, Width: 1280, Height: 800}, true},
		{"on the second", Area{X: 2500, Y: 300, Width: 1280, Height: 800}, true},
		{"across both", Area{X: 1500, Y: 0, Width: 1280, Height: 800}, true},
		{"on a screen to the left that is gone", Area{X: -1500, Y: 100, Width: 1280, Height: 800}, false},
		{"only its right edge showing", Area{X: -1250, Y: 100, Width: 1280, Height: 800}, false},
		{"its top above every screen", Area{X: 100, Y: -790, Width: 1280, Height: 800}, false},
	}
	for _, c := range cases {
		if got := (WindowPlace{Bounds: c.bounds}).OnScreen(screens); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
