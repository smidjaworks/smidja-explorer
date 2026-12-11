package layout

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

const drawn = 256

// figure says whether a point is in the drawing of a knight's shape: a
// body, a head, and a shield on the right, the same in the sketch and
// the render.
type figure struct{ shiftX, shiftY float64 }

func (f figure) body(x, y float64) bool {
	x, y = x-f.shiftX, y-f.shiftY
	return x > 90 && x < 150 && y > 100 && y < 230
}

func (f figure) head(x, y float64) bool {
	x, y = x-f.shiftX, y-f.shiftY
	return math.Hypot(x-120, y-60) < 30
}

func (f figure) shield(x, y float64) bool {
	x, y = x-f.shiftX, y-f.shiftY
	return x > 170 && x < 220 && y > 120 && y < 190
}

func (f figure) inside(x, y float64) bool { return f.body(x, y) || f.head(x, y) || f.shield(x, y) }

// sketch draws the figure's outlines in black on white.
func sketch(f figure) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, drawn, drawn))
	for y := range drawn {
		for x := range drawn {
			fx, fy := float64(x), float64(y)
			edge := f.inside(fx, fy) != f.inside(fx+3, fy) || f.inside(fx, fy) != f.inside(fx, fy+3)
			v := uint8(255)
			if edge {
				v = 20
			}
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	return img
}

// render paints the figure in colour on a dark ground, with a little grain.
func render(f figure) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, drawn, drawn))
	for y := range drawn {
		for x := range drawn {
			fx, fy := float64(x), float64(y)
			grain := uint8((x*37 + y*11) % 9)
			p := color.RGBA{60 + grain, 40 + grain, 35 + grain, 255}
			switch {
			case f.head(fx, fy):
				p = color.RGBA{220, 170, 140, 255}
			case f.shield(fx, fy):
				p = color.RGBA{200, 160, 40, 255}
			case f.body(fx, fy):
				p = color.RGBA{60, 90, 170, 255}
			}
			img.Set(x, y, p)
		}
	}
	return img
}

func mapOf(img image.Image) Map { return Of(GreysOf(img)) }

func TestASketchAndItsRenderShareALayout(t *testing.T) {
	here := figure{}
	elsewhere := figure{shiftX: -80, shiftY: 20}
	s, r, other := mapOf(sketch(here)), mapOf(render(here)), mapOf(render(elsewhere))
	same := Score(s, r)
	if same < Same {
		t.Errorf("a sketch and its render score %.2f; want %.2f or more", same, Same)
	}
	if apart := Score(s, other); apart >= Same || apart >= same {
		t.Errorf("a sketch and another composition score %.2f (its own render %.2f); want under %.2f", apart, same, Same)
	}
}

func TestColourAndBrightnessAreLeftOut(t *testing.T) {
	g := GreysOf(render(figure{}))
	var inverted Greys
	for i, v := range g {
		inverted[i] = 255 - v
	}
	if Of(g) != Of(inverted) {
		t.Error("the inverted greys give another map; the edges are the same")
	}
	if s := Score(Of(g), Of(g)); s != 1 {
		t.Errorf("a map against itself scores %v; want 1", s)
	}
}

func TestAPlainPictureHasNoEdge(t *testing.T) {
	var flat Greys
	for i := range flat {
		flat[i] = 90
	}
	if m := Of(flat); m != (Map{}) {
		t.Errorf("a plain picture's map has cells: %v", m[:8])
	}
}

func TestGreysAreSqueezedAndOnWhite(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 32)) // twice as wide: squeezed
	for x := range 32 {
		for y := range 32 {
			img.Set(x, y, color.NRGBA{0, 0, 0, 255})
		}
	}
	g := GreysOf(img) // the right half is transparent: white
	if g[0] != 0 || g[15] != 0 || g[16] != 255 || g[GreySide*GreySide-1] != 255 {
		t.Errorf("greys: %d %d %d %d; want the left half black, the right white", g[0], g[15], g[16], g[GreySide*GreySide-1])
	}
}

func TestDifferListsTheCellsApartMost(t *testing.T) {
	var a, b Map
	b[200], b[7], b[100] = 50, 200, 200
	if got := Differ(a, b, 3); !slices.Equal(got, []int{7, 100, 200}) {
		t.Errorf("differ: %v; want 7 and 100 (ties by number), then 200", got)
	}
}

func TestMeanOfMaps(t *testing.T) {
	var a, b Map
	a[0], b[0], a[1] = 10, 21, 255
	m, ok := Mean([]Map{a, b})
	if !ok || m[0] != 16 || m[1] != 128 {
		t.Errorf("mean: %v %d %d", ok, m[0], m[1])
	}
	if _, ok := Mean(nil); ok {
		t.Error("the mean of none is ok")
	}
}

func TestNearestKeepsTheMostAlikeInScope(t *testing.T) {
	var q, near, far Map
	for i := range q {
		q[i], near[i], far[i] = 100, 110, 250
	}
	n := NewNearest(q, 2, func(f c.FileID) bool { return f != 9 })
	for _, offer := range []struct {
		file c.FileID
		m    Map
	}{{4, far}, {3, near}, {9, q}, {5, near}} {
		if err := n.Offer(offer.file, offer.m[:]); err != nil {
			t.Fatal(err)
		}
	}
	if err := n.Offer(6, []byte{1, 2}); err != nil {
		t.Fatal(err)
	}
	hits, read := n.Found()
	if read != 3 || len(hits) != 2 || hits[0].File != 3 || hits[1].File != 5 || hits[0].Similarity <= 0.9 {
		t.Errorf("found %+v, %d read; want 3 then 5, 3 read (9 out of scope, 6 not a map)", hits, read)
	}
}
