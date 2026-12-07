package faces

import (
	"math"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

// The owner's marks (ADR 0065 §8): a face marked not a face is declined
// and never counts, a face drawn joins the picture's faces after the
// detector's, and the detector looks inside a box drawn.

var (
	leftBox  = c.FaceBox{X: 0.1, Y: 0.2, W: 0.2, H: 0.3}
	rightBox = c.FaceBox{X: 0.6, Y: 0.2, W: 0.2, H: 0.3}
	// leftAgain is the left face as another detector boxes it.
	leftAgain = c.FaceBox{X: 0.11, Y: 0.21, W: 0.2, H: 0.3}
)

func faceIn(b c.FaceBox) c.Face {
	return c.Face{X: b.X, Y: b.Y, W: b.W, H: b.H, Score: 0.9, Points: Centred(b)}
}

func TestAFaceMarkedNotAFaceIsDeclinedAndNeverCounts(t *testing.T) {
	ff := c.FileFaces{Width: 1000, Height: 1000, Faces: []c.Face{faceIn(leftBox), faceIn(rightBox)}}
	marks := []c.FaceMark{{Kind: c.FaceNotFace, Box: leftAgain}, {Kind: c.FaceDrawn, Box: rightBox}}
	got := Marked(ff, marks)
	if !got.Faces[0].Declined || got.Faces[1].Declined {
		t.Fatalf("declined: %v, %v; want the left face only", got.Faces[0].Declined, got.Faces[1].Declined)
	}
	if ff.Faces[0].Declined {
		t.Error("Marked changed the faces it was given")
	}
	if at := CountingAt(got.Faces, got.Width, got.Height, Stored()); !slices.Equal(at, []int{1}) {
		t.Errorf("the faces that count: %v; want [1], the right face", at)
	}
}

func TestAFaceDrawnWhoseMarkIsGoneIsDeclined(t *testing.T) {
	drawn := DrawnFace(c.FaceMark{Kind: c.FaceDrawn, Box: rightBox})
	ff := c.FileFaces{Width: 1000, Height: 1000, Faces: []c.Face{faceIn(leftBox), drawn}}
	if got := Marked(ff, nil); got.Faces[0].Declined || !got.Faces[1].Declined {
		t.Errorf("no mark: declined %v, %v; want the face drawn only", got.Faces[0].Declined, got.Faces[1].Declined)
	}
	kept := Marked(ff, []c.FaceMark{{Kind: c.FaceDrawn, Box: rightBox}})
	if kept.Faces[1].Declined {
		t.Error("a face drawn with its mark is declined")
	}
}

func TestTheFacesDrawnJoinAfterTheDetectorsAndLeaveWithTheirMarks(t *testing.T) {
	found := []c.Face{faceIn(leftBox)}
	pts := Centred(rightBox)
	pts[0].X += 0.01
	mark := c.FaceMark{Kind: c.FaceDrawn, Box: rightBox, Points: &pts}
	got, changed := WithDrawn(found, []c.FaceMark{mark, {Kind: c.FaceNotFace, Box: leftBox}})
	if !changed || len(got) != 2 || got[0] != found[0] || !got[1].Drawn || got[1].Points != pts || got[1].Score != 1 {
		t.Fatalf("with a face drawn: %+v, changed %v", got, changed)
	}
	if again, changed := WithDrawn(got, []c.FaceMark{mark}); changed || len(again) != 2 {
		t.Errorf("the same marks again: %d faces, changed %v; want no change", len(again), changed)
	}
	if gone, changed := WithDrawn(got, nil); !changed || len(gone) != 1 || gone[0] != found[0] {
		t.Errorf("the mark undone: %+v, changed %v; want the detector's face alone", gone, changed)
	}
	// A face the detector found in the same place stands for the one drawn.
	if same, changed := WithDrawn([]c.Face{faceIn(rightBox)}, []c.FaceMark{mark}); changed || len(same) != 1 {
		t.Errorf("drawn where a face was found: %+v, changed %v", same, changed)
	}
}

func TestAFaceDrawnWithNoPointsIsReadByItsBox(t *testing.T) {
	f := DrawnFace(c.FaceMark{Kind: c.FaceDrawn, Box: leftBox})
	for i, p := range f.Points {
		if p.X < leftBox.X || p.X > leftBox.X+leftBox.W || p.Y < leftBox.Y || p.Y > leftBox.Y+leftBox.H {
			t.Errorf("point %d %v is outside the box", i, p)
		}
	}
	if !(f.Points[0].X < f.Points[1].X) || !(f.Points[2].Y > f.Points[0].Y) || !(f.Points[3].Y > f.Points[2].Y) {
		t.Errorf("the points are not where a face has them: %v", f.Points)
	}
	if _, err := Align(f, 1000, 800, Template{{38.3, 51.7}, {73.5, 51.5}, {56, 71.7}, {41.5, 92.4}, {70.7, 92.2}}); err != nil {
		t.Errorf("the points of a face drawn give no matrix: %v", err)
	}
}

func close9(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestTheRegionOfABoxDrawnMapsBackToThePicture(t *testing.T) {
	const width, height, size = 1600, 900, 640
	box := c.FaceBox{X: 0.4, Y: 0.3, W: 0.05, H: 0.12}
	m := Region(box, width, height, size)
	// The box drawn, in the input's pixels, edges counted as Place counts.
	u0, v0 := m.Apply(box.X*width-0.5, box.Y*height-0.5)
	u1, v1 := m.Apply((box.X+box.W)*width-0.5, (box.Y+box.H)*height-0.5)
	in := Box{X: u0 + 0.5, Y: v0 + 0.5, W: u1 - u0, H: v1 - v0, Score: 0.4}
	for i, p := range Centred(box) {
		u, v := m.Apply(p.X*width-0.5, p.Y*height-0.5)
		in.Points[i] = [2]float64{u + 0.5, v + 0.5}
	}
	got, ok := PlaceIn(in, m, width, height)
	if !ok || !close9(got.X, box.X) || !close9(got.Y, box.Y) || !close9(got.W, box.W) || !close9(got.H, box.H) || got.Score != 0.4 {
		t.Fatalf("the box back: %+v, %v; want %+v", got, ok, box)
	}
	for i, p := range Centred(box) {
		if !close9(got.Points[i].X, p.X) || !close9(got.Points[i].Y, p.Y) {
			t.Errorf("point %d back: %v; want %v", i, got.Points[i], p)
		}
	}
	// The square round the box: its longer side, widened, fills the input.
	if side := (v1 - v0) * Widen; math.Abs(side-size) > 1e-6 {
		t.Errorf("the box's longer side widened is %v pixels of the input; want %d", side, size)
	}
}

func TestPlaceInRefusesWhatRegionDoesNotMake(t *testing.T) {
	b := Box{X: 10, Y: 10, W: 20, H: 20}
	for what, m := range map[string]Matrix{
		"a turn":     {0, 1, -1, 0, 0, 0},
		"no scale":   {0, 0, 0, 0, 0, 0},
		"not finite": {math.Inf(1), 0, 0, math.Inf(1), 0, 0},
	} {
		if _, ok := PlaceIn(b, m, 100, 100); ok {
			t.Errorf("%s: placed", what)
		}
	}
	if _, ok := PlaceIn(Box{X: -500, Y: -500, W: 10, H: 10}, Matrix{1, 0, 0, 1, 0, 0}, 100, 100); ok {
		t.Error("a box outside the picture: placed")
	}
}

func TestTheFaceInsideABoxDrawnIsTheOneItIsDrawnRound(t *testing.T) {
	drawn := c.FaceBox{X: 0.4, Y: 0.4, W: 0.2, H: 0.2}
	round := faceIn(c.FaceBox{X: 0.42, Y: 0.41, W: 0.17, H: 0.18})
	beside := faceIn(c.FaceBox{X: 0.55, Y: 0.35, W: 0.2, H: 0.2}) // its middle is outside
	small := faceIn(c.FaceBox{X: 0.45, Y: 0.45, W: 0.03, H: 0.03})
	got, ok := Inside([]c.Face{beside, small, round}, drawn)
	if !ok || got != round {
		t.Errorf("the face inside: %+v, %v; want %+v", got, ok, round)
	}
	if _, ok := Inside([]c.Face{beside}, drawn); ok {
		t.Error("a face whose middle is outside the box was taken")
	}
}

func FuzzPlaceIn(f *testing.F) {
	f.Add(0.4, 0.3, 0.05, 0.12, 10.0, 20.0, 30.0, 40.0)
	f.Fuzz(func(t *testing.T, bx, by, bw, bh, x, y, w, h float64) {
		box := c.FaceBox{X: bx, Y: by, W: bw, H: bh}
		if !box.Valid() {
			return
		}
		m := Region(box, 1000, 700, 640)
		face, ok := PlaceIn(Box{X: x, Y: y, W: w, H: h}, m, 1000, 700)
		if ok && !(face.X >= 0 && face.Y >= 0 && face.W > 0 && face.H > 0 && face.X+face.W <= 1+1e-9 && face.Y+face.H <= 1+1e-9) {
			t.Errorf("placed outside the picture: %+v", face)
		}
	})
}
