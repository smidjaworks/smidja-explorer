package palette

import (
	"testing"

	c "reflib/internal/contracts"
)

func TestTheCoverIsTheLeastOfTheColoursSearched(t *testing.T) {
	p := c.Palette{Swatches: []c.Swatch{
		{Lab: hex(t, "#ff0000"), Share: 400},
		{Lab: hex(t, "#ffffff"), Share: 300},
		{Lab: hex(t, "#dc143c"), Share: 200},
		{Lab: hex(t, "#0000ff"), Share: 100},
	}}
	red := c.ColourTerm{Lab: hex(t, "#ff0000")}
	white := c.ColourTerm{Lab: hex(t, "#ffffff")}
	green := c.ColourTerm{Lab: hex(t, "#00ff00")}
	if got := Covered(p, []c.ColourTerm{red}); got != 600 {
		t.Errorf("red and crimson cover %d, want 600", got)
	}
	if got := Covered(p, []c.ColourTerm{red, white}); got != 300 {
		t.Errorf("red and white: %d, want the white's 300", got)
	}
	if got := Covered(p, []c.ColourTerm{red, green}); got != 0 {
		t.Errorf("a colour it has not: %d, want 0", got)
	}
	if got := Covered(p, []c.ColourTerm{{Lab: hex(t, "#ff0000"), Negated: true}}); got != 0 {
		t.Errorf("only a colour negated: %d, want 0", got)
	}
}

func TestAHexCodeIsWrittenAsTyped(t *testing.T) {
	for in, want := range map[string]string{"#B3402A": "#b3402a", "c33": "#cc3333", " #fff ": "#ffffff", "teal": "", "#12345": "", "+12345": ""} {
		got, ok := HexCode(in)
		if got != want || ok != (want != "") {
			t.Errorf("%q: %q, %v; want %q", in, got, ok, want)
		}
	}
}

func TestTheNearestBandIsMarked(t *testing.T) {
	p := c.Palette{Swatches: []c.Swatch{
		{Lab: hex(t, "#ffffff"), Share: 500},
		{Lab: hex(t, "#dc143c"), Share: 300},
		{Lab: hex(t, "#ff0000"), Share: 200},
	}}
	if got := Nearest(p, []c.ColourTerm{{Lab: hex(t, "#ff0000")}}); got != 2 {
		t.Errorf("red: %d, want 2", got)
	}
	if got := Nearest(p, []c.ColourTerm{{Lab: hex(t, "#00ff00")}, {Lab: hex(t, "#fff")}}); got != 0 {
		t.Errorf("green, then white: %d, want 0", got)
	}
	if got := Nearest(p, []c.ColourTerm{{Lab: hex(t, "#0000ff")}}); got != -1 {
		t.Errorf("blue: %d, want -1", got)
	}
}
