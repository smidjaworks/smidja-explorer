package palette

import (
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

func hex(t *testing.T, text string) c.Lab {
	t.Helper()
	v, ok := FromHex(text)
	if !ok {
		t.Fatalf("%q is not a colour", text)
	}
	return v
}

func TestHexCodesReadAndWriteBack(t *testing.T) {
	for _, text := range []string{"#ff0000", "00a0ff", "#ABCDEF", "#fff", "123"} {
		v := hex(t, text)
		back := hex(t, Hex(v))
		if Dist2(v, back) > 2 {
			t.Errorf("%s read back as %s", text, Hex(v))
		}
	}
	if got := Hex(hex(t, "#fff")); got != "#ffffff" {
		t.Errorf("#fff is %s", got)
	}
	for _, bad := range []string{"", "#", "#ff00", "#gg0000", "ff00000", "red", "#ff 000"} {
		if _, ok := FromHex(bad); ok {
			t.Errorf("%q was read as a colour", bad)
		}
	}
}

// The thresholds on named colours: red's near shades match it, the next
// hue and the dark shade do not.
func TestAColourMatchesItsShadesNotTheNextHue(t *testing.T) {
	red := hex(t, "#ff0000")
	for name, other := range map[string]string{"crimson": "#dc143c", "light red": "#ff6060"} {
		if Dist2(red, hex(t, other)) > MatchNear*MatchNear {
			t.Errorf("red does not match %s", name)
		}
	}
	for name, other := range map[string]string{"orange": "#ff8000", "dark red": "#8b0000", "magenta": "#ff00ff"} {
		if Dist2(red, hex(t, other)) <= MatchNear*MatchNear {
			t.Errorf("red matches %s", name)
		}
	}
}

func TestAColourMatchesOnlyWhenItCoversEnough(t *testing.T) {
	red, blue := hex(t, "#ff0000"), hex(t, "#0000ff")
	p := c.Palette{Swatches: []c.Swatch{{Lab: blue, Share: 960}, {Lab: red, Share: MinShare - 10}}}
	if ColourMatch(red).In(p) {
		t.Error("a speck of red matched")
	}
	p.Swatches[1].Share = MinShare
	if !ColourMatch(red).In(p) || !ColourMatch(blue).In(p) {
		t.Error("the palette's colours did not match")
	}
}

// Every colour within near of v is in one of Cells(v, near).
func TestTheCellsHoldEveryNearColour(t *testing.T) {
	for _, v := range []c.Lab{hex(t, "#ff0000"), hex(t, "#000000"), hex(t, "#ffffff"), hex(t, "#0000ff"), {L: 500, A: 0, B: 0}} {
		cells := Cells(v, MatchNear)
		for dl := -MatchNear; dl <= MatchNear; dl += 20 {
			for da := -MatchNear; da <= MatchNear; da += 20 {
				for db := -MatchNear; db <= MatchNear; db += 20 {
					near := c.Lab{L: v.L + dl, A: v.A + da, B: v.B + db}
					if Dist2(v, near) <= MatchNear*MatchNear && !slices.Contains(cells, Cell(near)) {
						t.Fatalf("%+v near %+v is in cell %d, not among %v", near, v, Cell(near), cells)
					}
				}
			}
		}
	}
}

func TestPalettesAreRankedByHowAlikeTheyAre(t *testing.T) {
	red, blue, white := hex(t, "#ff0000"), hex(t, "#0000ff"), hex(t, "#ffffff")
	p := c.Palette{Swatches: []c.Swatch{{Lab: red, Share: 700}, {Lab: white, Share: 300}}}
	files := map[c.FileID]c.Palette{
		1: {Swatches: []c.Swatch{{Lab: blue, Share: 1000}}},
		2: p,
		3: {Swatches: []c.Swatch{{Lab: red, Share: 1000}}},
		4: {Swatches: []c.Swatch{{Lab: red, Share: 500}, {Lab: white, Share: 500}}},
		5: {},
		6: {Swatches: []c.Swatch{{Lab: white, Share: 300}, {Lab: red, Share: 700}}},
	}
	got := Rank(p, files, 4)
	ids := make([]c.FileID, len(got))
	for i, h := range got {
		ids[i] = h.File
	}
	if want := []c.FileID{2, 6, 4, 3}; !slices.Equal(ids, want) {
		t.Errorf("ranked %v (%+v), want %v", ids, got, want)
	}
	if got[0].Distance != 0 {
		t.Errorf("the same palette is %d away", got[0].Distance)
	}
	if Distance(p, files[5]) <= Distance(p, files[1]) {
		t.Error("a palette with no colour is nearer than another colour")
	}
}
