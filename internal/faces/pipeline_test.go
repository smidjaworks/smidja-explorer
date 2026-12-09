package faces

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"

	c "reflib/internal/contracts"
)

func TestStepSpecReadsANameOrAnObjectAndWritesItBack(t *testing.T) {
	var specs []StepSpec
	if err := json.Unmarshal([]byte(`["whole", {"tiles": {"max": 4}}]`), &specs); err != nil {
		t.Fatal(err)
	}
	if specs[0].Name != "whole" || specs[1].Name != "tiles" || string(specs[1].Settings) != `{"max": 4}` {
		t.Fatalf("read %+v", specs)
	}
	back, err := json.Marshal(specs)
	if err != nil || string(back) != `["whole",{"tiles":{"max":4}}]` {
		t.Fatalf("written %s, %v", back, err)
	}
	var bad StepSpec
	if err := json.Unmarshal([]byte(`{"a": 1, "b": 2}`), &bad); err == nil {
		t.Fatal("an object of two names was read")
	}
}

func TestPlannersKeepTheDefaultsAndRefuseWhatTheyDoNotKnow(t *testing.T) {
	got, err := Planners(nil)
	if err != nil || len(got) != 1 || got[0].Key() != "whole/1" {
		t.Fatalf("no views: %v, %v", got, err)
	}
	var specs []StepSpec
	_ = json.Unmarshal([]byte(`["whole", {"tiles": {"max": 4}}, "turns"]`), &specs)
	got, err = Planners(specs)
	if err != nil || Signature(got) != "whole/1+tiles/1(4,0.25,16)+turns/1" {
		t.Fatalf("read %s, %v", Signature(got), err)
	}
	for _, js := range []string{`["tiles"]`, `["whole", "zoom"]`, `["whole", {"tiles": {"size": 4}}]`} {
		_ = json.Unmarshal([]byte(js), &specs)
		if _, err := Planners(specs); err == nil {
			t.Errorf("%s was read", js)
		}
	}
}

func TestFiltersAndEmbedViewsKeepTheDefaults(t *testing.T) {
	f, err := Filters(nil, 0.6)
	if err != nil || Signature(f) != "score/1(0.6)" {
		t.Fatalf("filters %s, %v", Signature(f), err)
	}
	var specs []StepSpec
	_ = json.Unmarshal([]byte(`[{"score": {"least": 0.8}}, "shape", {"score": {"least": 0.7}}]`), &specs)
	f, err = Filters(specs, 0.6)
	if err != nil || LeastScore(f, 0.6) != 0.7 {
		t.Fatalf("filters %s, %v", Signature(f), err)
	}
	if LeastScore([]Filter{Shape{}}, 0.6) != 0.6 {
		t.Fatal("no score filter reads from the entry's least")
	}
	e, err := EmbedViews(nil)
	if err != nil || Signature(e) != "aligned/1" {
		t.Fatalf("embed views %s, %v", Signature(e), err)
	}
}

func TestTilesCoverALargePictureAndNoneASmallOne(t *testing.T) {
	tl := DefaultTiles
	if v := tl.Views(1000, 800, 640); v != nil {
		t.Fatalf("a picture the whole look reads gets %d tiles", len(v))
	}
	views := tl.Views(6000, 4000, 640)
	if len(views) < 2 || len(views) > tl.Max {
		t.Fatalf("%d tiles", len(views))
	}
	// Every point of the picture is in a tile, and the outer edges are not inner.
	for _, p := range [][2]float64{{0, 0}, {5999, 3999}, {3000, 2000}, {5999, 0}} {
		if !inSomeTile(views, p[0], p[1], 640) {
			t.Errorf("%v is in no tile", p)
		}
	}
	first, last := views[0], views[len(views)-1]
	if first.Inner[0] || first.Inner[1] || !first.Inner[2] || last.Inner[2] || last.Inner[3] {
		t.Fatalf("edges %v, %v", first.Inner, last.Inner)
	}
}

func inSomeTile(views []View, x, y float64, size int) bool {
	for _, v := range views {
		u, w := v.M.Apply(x, y)
		if u >= -0.5 && w >= -0.5 && u <= float64(size)-0.5 && w <= float64(size)-0.5 {
			return true
		}
	}
	return false
}

func TestPlaceByUndoesATileAndATurn(t *testing.T) {
	const width, height, size = 4000, 3000, 640
	views := append(DefaultTiles.Views(width, height, size), Turns{}.Views(width, height, size)...)
	face := c.Face{X: 0.4, Y: 0.5, W: 0.02, H: 0.03}
	for i, v := range views {
		// The face's corners in the view's input, and its box there.
		x0, y0 := v.M.Apply(face.X*width-0.5, face.Y*height-0.5)
		x1, y1 := v.M.Apply((face.X+face.W)*width-0.5, (face.Y+face.H)*height-0.5)
		b := Box{X: min(x0, x1) + 0.5, Y: min(y0, y1) + 0.5, W: math.Abs(x1 - x0), H: math.Abs(y1 - y0), Score: 0.9}
		got, ok := PlaceBy(b, v.M, width, height)
		if !inSomeTile([]View{v}, face.X*width, face.Y*height, size) {
			continue
		}
		if !ok || math.Abs(got.X-face.X) > 1e-6 || math.Abs(got.Y-face.Y) > 1e-6 || math.Abs(got.W-face.W) > 1e-6 || math.Abs(got.H-face.H) > 1e-6 {
			t.Errorf("view %d: %+v, %v", i, got, ok)
		}
	}
	if _, ok := PlaceBy(Box{W: 1, H: 1}, Matrix{1, 2, 2, 4, 0, 0}, width, height); ok {
		t.Fatal("a matrix that cannot be undone placed a box")
	}
}

func TestATileCutsABoxAtAnInnerEdgeOnly(t *testing.T) {
	v := View{Inner: [4]bool{false, true, true, false}}
	if v.Cut(Box{X: 0, Y: 100, W: 30, H: 30}, 640) {
		t.Fatal("cut at the picture's own edge")
	}
	if !v.Cut(Box{X: 100, Y: 1, W: 30, H: 30}, 640) || !v.Cut(Box{X: 620, Y: 100, W: 19, H: 30}, 640) {
		t.Fatal("not cut at an inner edge")
	}
}

// upright is a face turned to the camera in a picture of 1000 pixels a side.
func upright() c.Face {
	f := c.Face{X: 0.4, Y: 0.4, W: 0.1, H: 0.12, Score: 0.9}
	for i, p := range [c.FacePoints][2]float64{{430, 440}, {470, 440}, {450, 465}, {435, 490}, {465, 490}} {
		f.Points[i] = c.FacePoint{X: p[0] / 1000, Y: p[1] / 1000}
	}
	return f
}

func TestShapeKeepsAFaceInAnyTurnAndDropsAJumble(t *testing.T) {
	f := upright()
	if !(Shape{}).Keep(f, 1000, 1000) {
		t.Fatal("an upright face dropped")
	}
	turned := f
	for i, p := range f.Points { // a quarter turn about the box's middle
		turned.Points[i] = c.FacePoint{X: 0.45 - (p.Y - 0.46), Y: 0.46 + (p.X - 0.45)}
	}
	turned.W, turned.H = f.H, f.W
	turned.X, turned.Y = 0.45-turned.W/2, 0.46-turned.H/2
	if !(Shape{}).Keep(turned, 1000, 1000) {
		t.Fatal("a turned face dropped")
	}
	jumble := f
	jumble.Points[3], jumble.Points[4] = f.Points[4], f.Points[3] // the mouth's corners crossed
	if (Shape{}).Keep(jumble, 1000, 1000) {
		t.Fatal("a crossed mouth kept")
	}
	flat := f
	for i := range flat.Points {
		flat.Points[i].Y = 0.44 // every point on the eyes' line
	}
	if (Shape{}).Keep(flat, 1000, 1000) {
		t.Fatal("a mouth on the eyes kept")
	}
	far := f
	far.Points[2] = c.FacePoint{X: 0.9, Y: 0.9}
	if (Shape{}).Keep(far, 1000, 1000) {
		t.Fatal("a nose outside the box kept")
	}
}

func TestMirroredFlipsTheAlignedFace(t *testing.T) {
	m := Matrix{2, 0.5, -0.5, 2, 10, 20}
	got := Mirrored{}.Of(m, 112)
	x, y := m.Apply(30, 40)
	u, v := got.Apply(30, 40)
	if math.Abs(u-(111-x)) > 1e-9 || v != y {
		t.Fatalf("(%v, %v) mirrored to (%v, %v)", x, y, u, v)
	}
	if (Aligned{}).Of(m, 112) != m {
		t.Fatal("aligned changed the matrix")
	}
}

func TestDetectionJoinsTheViewsAndLooksAgainOnlyWhenNoneWasFound(t *testing.T) {
	d := Detection{Views: []Planner{Whole{}, Turns{}}, Filters: []Filter{Score{Least: 0.5}}, Overlap: 0.3, Most: 64}
	var looks int
	look := func(found []c.Face) Look {
		return func(_ context.Context, v View) ([]c.Face, int, int, error) {
			looks++
			if v.Fit {
				return found, 1000, 1000, nil
			}
			return []c.Face{{X: 0.1, Y: 0.1, W: 0.1, H: 0.1, Score: 0.7}}, 1000, 1000, nil
		}
	}
	got, w, h, err := d.Detect(context.Background(), 640, look([]c.Face{upright()}))
	if err != nil || len(got) != 1 || looks != 1 || w != 1000 || h != 1000 {
		t.Fatalf("a face found: %d faces, %d looks, %v", len(got), looks, err)
	}
	looks = 0
	got, _, _, err = d.Detect(context.Background(), 640, look([]c.Face{{X: 0.5, Y: 0.5, W: 0.1, H: 0.1, Score: 0.2}}))
	if err != nil || len(got) != 1 || looks != 3 || got[0].Score != 0.7 {
		t.Fatalf("none found: %+v, %d looks, %v", got, looks, err)
	}
	if _, _, _, err := (Detection{Views: []Planner{Turns{}}}).Detect(context.Background(), 640, look(nil)); !errors.Is(err, ErrNoWhole) {
		t.Fatalf("no whole: %v", err)
	}
}

func TestKeepFacesDropsTheWorseOfAnOverlap(t *testing.T) {
	a := c.Face{X: 0.1, Y: 0.1, W: 0.2, H: 0.2, Score: 0.6}
	b := c.Face{X: 0.11, Y: 0.1, W: 0.2, H: 0.2, Score: 0.9}
	far := c.Face{X: 0.7, Y: 0.7, W: 0.1, H: 0.1, Score: 0.5}
	got := KeepFaces([]c.Face{a, b, far}, 0.3, 10)
	if len(got) != 2 || got[0] != b || got[1] != far {
		t.Fatalf("kept %+v", got)
	}
}

func FuzzPlaceBy(f *testing.F) {
	f.Add(10.0, 20.0, 30.0, 40.0, 0.0, -2.0, 2.0, 0.0, 5.0, 6.0, 100, 80)
	f.Fuzz(func(t *testing.T, x, y, w, h, a, b, cc, d, tx, ty float64, width, height int) {
		face, ok := PlaceBy(Box{X: x, Y: y, W: w, H: h}, Matrix{a, b, cc, d, tx, ty}, width, height)
		if ok && !face.Box().Valid() {
			t.Fatalf("placed a box outside the picture: %+v", face)
		}
	})
}

func FuzzShape(f *testing.F) {
	f.Add(0.4, 0.4, 0.1, 0.1, 0.43, 0.44, 0.47, 0.44, 0.45, 0.46, 0.43, 0.49, 0.46)
	f.Fuzz(func(t *testing.T, x, y, w, h, p0, p1, p2, p3, p4, p5, p6, p7, p8 float64) {
		face := c.Face{X: x, Y: y, W: w, H: h}
		pts := []float64{p0, p1, p2, p3, p4, p5, p6, p7, p8, p0}
		for i := range face.Points {
			face.Points[i] = c.FacePoint{X: pts[2*i], Y: pts[2*i+1]}
		}
		_ = Shape{}.Keep(face, 640, 480)
	})
}
