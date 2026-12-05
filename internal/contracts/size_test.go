package contracts_test

import (
	"testing"

	c "reflib/internal/contracts"
)

func at(v float64) c.Bound   { return c.Bound{Value: v, Set: true} }
func open(v float64) c.Bound { return c.Bound{Value: v, Set: true, Open: true} }

func TestSizeTermHoldsASizeInItsRange(t *testing.T) {
	cases := []struct {
		name string
		term c.SizeTerm
		w, h int
		want bool
	}{
		{"no bound holds anything", c.SizeTerm{Key: c.SizeWidth}, 1, 1, true},
		{"width at the low bound", c.SizeTerm{Key: c.SizeWidth, Low: at(1920)}, 1920, 10, true},
		{"width under the low bound", c.SizeTerm{Key: c.SizeWidth, Low: at(1920)}, 1919, 5000, false},
		{"width at the high bound", c.SizeTerm{Key: c.SizeWidth, High: at(1920)}, 1920, 10, true},
		{"width over the high bound", c.SizeTerm{Key: c.SizeWidth, High: at(1920)}, 1921, 10, false},
		{"width between both", c.SizeTerm{Key: c.SizeWidth, Low: at(100), High: at(200)}, 150, 9, true},
		{"width at an open low bound", c.SizeTerm{Key: c.SizeWidth, Low: open(100)}, 100, 9, false},
		{"width at an open high bound", c.SizeTerm{Key: c.SizeWidth, High: open(100)}, 100, 9, false},
		{"height reads the height", c.SizeTerm{Key: c.SizeHeight, Low: at(1080)}, 10, 1080, true},
		{"height not the width", c.SizeTerm{Key: c.SizeHeight, Low: at(1080)}, 4000, 1079, false},
		{"long is the width of a wide picture", c.SizeTerm{Key: c.SizeLong, Low: at(2000)}, 2000, 500, true},
		{"long is the height of a tall one", c.SizeTerm{Key: c.SizeLong, Low: at(2000)}, 500, 2000, true},
		{"long over the high bound", c.SizeTerm{Key: c.SizeLong, High: at(2000)}, 500, 2001, false},
		{"ratio at the bound", c.SizeTerm{Key: c.SizeRatio, Low: at(1.5), High: at(1.5)}, 3000, 2000, true},
		{"ratio under the low bound", c.SizeTerm{Key: c.SizeRatio, Low: at(1.5)}, 2999, 2000, false},
		{"ratio over the high bound", c.SizeTerm{Key: c.SizeRatio, High: at(1.5)}, 3001, 2000, false},
		{"ratio at an open low bound: landscape", c.SizeTerm{Key: c.SizeRatio, Low: open(1 + c.SquareBand)}, 101, 100, false},
		{"ratio over an open low bound", c.SizeTerm{Key: c.SizeRatio, Low: open(1 + c.SquareBand)}, 102, 100, true},
		{"ratio under an open high bound: portrait", c.SizeTerm{Key: c.SizeRatio, High: open(1 - c.SquareBand)}, 98, 100, true},
		{"ratio at an open high bound", c.SizeTerm{Key: c.SizeRatio, High: open(1 - c.SquareBand)}, 99, 100, false},
		{"the minus is the store's", c.SizeTerm{Key: c.SizeWidth, Low: at(100), Negated: true}, 150, 9, true},
	}
	for _, tc := range cases {
		if got := tc.term.Holds(tc.w, tc.h); got != tc.want {
			t.Errorf("%s: Holds(%d, %d) = %v, want %v", tc.name, tc.w, tc.h, got, tc.want)
		}
	}
}

func TestShownSizeIsTheSizeAfterTheOwnersTurns(t *testing.T) {
	cases := []struct {
		name string
		f    c.File
		w, h int
		ok   bool
	}{
		{"as read", c.File{Width: 300, Height: 200, Kind: c.KindImage}, 300, 200, true},
		{"a quarter turn", c.File{Width: 300, Height: 200, Turn: 1, Kind: c.KindImage}, 200, 300, true},
		{"a half turn", c.File{Width: 300, Height: 200, Turn: 2, Kind: c.KindImage}, 300, 200, true},
		{"three quarters", c.File{Width: 300, Height: 200, Turn: 3, Kind: c.KindImage}, 200, 300, true},
		{"not read yet", c.File{Kind: c.KindImage}, 0, 0, false},
		{"one side unknown", c.File{Width: 300, Kind: c.KindImage}, 0, 0, false},
		{"a video", c.File{Width: 300, Height: 200, Kind: c.KindVideo}, 0, 0, false},
	}
	for _, tc := range cases {
		w, h, ok := c.ShownSize(tc.f)
		if w != tc.w || h != tc.h || ok != tc.ok {
			t.Errorf("%s: ShownSize = %d, %d, %v, want %d, %d, %v", tc.name, w, h, ok, tc.w, tc.h, tc.ok)
		}
	}
	if n, ok := c.Pixels(c.File{Width: 100000, Height: 100000, Kind: c.KindImage}); n != 10_000_000_000 || !ok {
		t.Errorf("Pixels = %d, %v", n, ok)
	}
	if _, ok := c.Pixels(c.File{Kind: c.KindImage}); ok {
		t.Error("Pixels of a file not read are known")
	}
}
