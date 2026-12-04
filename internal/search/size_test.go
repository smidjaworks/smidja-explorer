package search

import (
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

func at(v float64) c.Bound     { return c.Bound{Value: v, Set: true} }
func beyond(v float64) c.Bound { return c.Bound{Value: v, Open: true, Set: true} }

func band(v float64) (c.Bound, c.Bound) { return at(v * 0.99), at(v * 1.01) }

func TestParseSizes(t *testing.T) {
	r169lo, r169hi := band(16.0 / 9)
	r15lo, r15hi := band(1.5)
	cases := []struct {
		in   string
		want []c.SizeTerm
	}{
		{"width:1920", []c.SizeTerm{{Key: c.SizeWidth, Low: at(1920), High: at(1920)}}},
		{"WIDTH:>=1920", []c.SizeTerm{{Key: c.SizeWidth, Low: at(1920)}}},
		{"width:>1920", []c.SizeTerm{{Key: c.SizeWidth, Low: at(1921)}}},
		{"height:<800", []c.SizeTerm{{Key: c.SizeHeight, High: at(799)}}},
		{"height:<=800", []c.SizeTerm{{Key: c.SizeHeight, High: at(800)}}},
		{"width:1000..2000", []c.SizeTerm{{Key: c.SizeWidth, Low: at(1000), High: at(2000)}}},
		{"width:1000..", []c.SizeTerm{{Key: c.SizeWidth, Low: at(1000)}}},
		{"long:..2000", []c.SizeTerm{{Key: c.SizeLong, High: at(2000)}}},
		{"-width:<1000", []c.SizeTerm{{Key: c.SizeWidth, High: at(999), Negated: true}}},
		{"width:>=1000 width:<2000", []c.SizeTerm{
			{Key: c.SizeWidth, Low: at(1000)}, {Key: c.SizeWidth, High: at(1999)},
		}},
		{"ratio:16:9", []c.SizeTerm{{Key: c.SizeRatio, Low: r169lo, High: r169hi}}},
		{"ratio:16/9", []c.SizeTerm{{Key: c.SizeRatio, Low: r169lo, High: r169hi}}},
		{"ratio:1.5", []c.SizeTerm{{Key: c.SizeRatio, Low: r15lo, High: r15hi}}},
		{"ratio:3:2", []c.SizeTerm{{Key: c.SizeRatio, Low: r15lo, High: r15hi}}},
		{"ratio:>1.5", []c.SizeTerm{{Key: c.SizeRatio, Low: beyond(1.5)}}},
		{"ratio:<=4:3", []c.SizeTerm{{Key: c.SizeRatio, High: at(4.0 / 3)}}},
		{"ratio:1.2..1.8", []c.SizeTerm{{Key: c.SizeRatio, Low: at(1.2), High: at(1.8)}}},
		{"orientation:landscape", []c.SizeTerm{{Key: c.SizeRatio, Low: beyond(1.01)}}},
		{"Orientation:PORTRAIT", []c.SizeTerm{{Key: c.SizeRatio, High: beyond(0.99)}}},
		{"-orientation:square", []c.SizeTerm{{Key: c.SizeRatio, Low: at(0.99), High: at(1.01), Negated: true}}},
		{"width: ratio:", nil},
	}
	for _, tc := range cases {
		got := Parse(tc.in)
		if !reflect.DeepEqual(got.Sizes, tc.want) || len(got.BadSizes) != 0 || len(got.Words) != 0 {
			t.Errorf("Parse(%q) = %+v, want sizes %+v", tc.in, got, tc.want)
		}
	}
}

func TestParseBadSizes(t *testing.T) {
	cases := []struct {
		in   string
		want []BadSize
	}{
		{"width:big", []BadSize{{BadPixels, "big"}}},
		{"width:1,920 height:2k long:19.5", []BadSize{{BadPixels, "1,920"}, {BadPixels, "2k"}, {BadPixels, "19.5"}}},
		{"width:2000..1000 width:.. width:>=", []BadSize{{BadPixels, "2000..1000"}, {BadPixels, ".."}, {BadPixels, ">="}}},
		{"width:-5 width:1e3", []BadSize{{BadPixels, "-5"}, {BadPixels, "1e3"}}},
		{"ratio:wide ratio:16:0 ratio:0 ratio:NaN", []BadSize{
			{BadRatio, "wide"}, {BadRatio, "16:0"}, {BadRatio, "0"}, {BadRatio, "NaN"},
		}},
		{"orientation:tall", []BadSize{{BadOrientation, "tall"}}},
	}
	for _, tc := range cases {
		got := Parse(tc.in)
		if !reflect.DeepEqual(got.BadSizes, tc.want) || len(got.Sizes) != 0 {
			t.Errorf("Parse(%q) = %+v, want bad %+v", tc.in, got, tc.want)
		}
		if got.Empty() {
			t.Errorf("Parse(%q) is empty: a bad size finds nothing", tc.in)
		}
	}
}

func TestSizeKeysStayWords(t *testing.T) {
	got := Parse("widths:10 size:big")
	if len(got.Sizes) != 0 || len(got.Words) != 2 {
		t.Errorf("a key the syntax does not know is a word: %+v", got)
	}
}

func TestSizeHolds(t *testing.T) {
	cases := []struct {
		in   string
		w, h int
		want bool
	}{
		{"ratio:16:9", 1920, 1080, true},
		{"ratio:16:9", 1366, 768, true},
		{"ratio:16:9", 1600, 1200, false},
		{"orientation:square", 1000, 1009, true},
		{"orientation:square", 1000, 1020, false},
		{"orientation:portrait", 1000, 1020, true},
		{"orientation:landscape", 1009, 1000, false},
		{"orientation:landscape", 1020, 1000, true},
		{"long:>=2000", 1200, 2000, true},
		{"long:>=2000", 1999, 1999, false},
		{"width:1000..2000", 2000, 10, true},
		{"width:1000..2000", 2001, 10, false},
		{"ratio:>1.5", 1500, 1000, false},
		{"ratio:>=1.5", 1500, 1000, true},
	}
	for _, tc := range cases {
		term := Parse(tc.in).Sizes[0]
		if got := term.Holds(tc.w, tc.h); got != tc.want {
			t.Errorf("%s on %d × %d = %v, want %v", tc.in, tc.w, tc.h, got, tc.want)
		}
	}
}

func TestShownSize(t *testing.T) {
	f := c.File{ScanEntry: c.ScanEntry{Kind: c.KindImage}, ProbeInfo: c.ProbeInfo{Width: 300, Height: 200}}
	if w, h, ok := c.ShownSize(f); !ok || w != 300 || h != 200 {
		t.Errorf("as read: %d × %d %v", w, h, ok)
	}
	f.Turn = 1
	if w, h, _ := c.ShownSize(f); w != 200 || h != 300 {
		t.Errorf("a quarter turn swaps the sides: %d × %d", w, h)
	}
	f.Kind = c.KindVideo
	if _, _, ok := c.ShownSize(f); ok {
		t.Error("a video's size is not searched")
	}
	f.Kind, f.Width = c.KindImage, 0
	if _, _, ok := c.ShownSize(f); ok {
		t.Error("a size not read is not known")
	}
}
