package faces

import (
	"errors"
	"math"
	"testing"

	c "reflib/internal/contracts"
)

// tiny is a layout of one 4 by 4 grid at stride 8 and one 2 by 2 at 16.
var tiny = Layout{Size: 32, Strides: []int{8, 16}, Cls: "cls_", Obj: "obj_", Box: "bbox_", Points: "kps_"}

// empty are the tiny layout's outputs with no face in them.
func empty() []Output {
	return []Output{
		{"cls_8", make([]float32, 16)},
		{"obj_8", make([]float32, 16)},
		{"bbox_8", make([]float32, 64)},
		{"kps_8", make([]float32, 160)},
		{"cls_16", make([]float32, 4)},
		{"obj_16", make([]float32, 4)},
		{"bbox_16", make([]float32, 16)},
		{"kps_16", make([]float32, 40)},
	}
}

// find is the output of a name.
func find(outs []Output, name string) []float32 {
	for _, o := range outs {
		if o.Name == name {
			return o.Data
		}
	}
	return nil
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestDecodeReadsACell(t *testing.T) {
	outs := empty()
	// Cell 6 of the stride 8 grid: column 2, row 1.
	find(outs, "cls_8")[6], find(outs, "obj_8")[6] = 0.81, 1.5
	copy(find(outs, "bbox_8")[24:], []float32{0.5, 0.25, float32(math.Log(2)), 0})
	copy(find(outs, "kps_8")[60:], []float32{0, 0, 1, 0, 0.5, 0.5, 0, 1, 1, 1})
	boxes, err := Decode(outs, tiny, 0.5)
	if err != nil || len(boxes) != 1 {
		t.Fatalf("got %v, %v", boxes, err)
	}
	b := boxes[0]
	// Centre (2.5, 1.25) cells = (20, 10) px; 16 by 8 px; the obj score held to 1.
	if !near(b.X, 12) || !near(b.Y, 6) || !near(b.W, 16) || !near(b.H, 8) || !near(b.Score, 0.9) {
		t.Errorf("box %+v", b)
	}
	if b.Points[0] != [2]float64{16, 8} || b.Points[4] != [2]float64{24, 16} || b.Points[2] != [2]float64{20, 12} {
		t.Errorf("points %v", b.Points)
	}
}

func TestDecodeLeavesOutWhatIsNotANumber(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for name, spoil := range map[string]func(outs []Output){
		"score":  func(o []Output) { find(o, "cls_16")[0] = nan },
		"centre": func(o []Output) { find(o, "bbox_16")[0] = inf },
		"size":   func(o []Output) { find(o, "bbox_16")[2] = 200 },
		"point":  func(o []Output) { find(o, "kps_16")[3] = nan },
	} {
		outs := empty()
		find(outs, "cls_16")[0], find(outs, "obj_16")[0] = 1, 1
		spoil(outs)
		if boxes, err := Decode(outs, tiny, 0.5); err != nil || len(boxes) != 0 {
			t.Errorf("%s: got %v, %v", name, boxes, err)
		}
	}
}

func TestDecodeRefusesOutputsThatDoNotFit(t *testing.T) {
	short := empty()
	short[2].Data = short[2].Data[:63]
	for name, outs := range map[string][]Output{"missing": empty()[1:], "short": short, "none": nil} {
		if _, err := Decode(outs, tiny, 0.5); !errors.Is(err, ErrOutputs) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, lay := range []Layout{{}, {Size: 32}, {Size: 32, Strides: []int{0}}, {Size: 32, Strides: []int{5}}} {
		if _, err := Decode(empty(), lay, 0.5); !errors.Is(err, ErrOutputs) {
			t.Errorf("%+v: %v", lay, err)
		}
	}
}

func TestKeepDropsTheOverlappingAndTheRest(t *testing.T) {
	boxes := []Box{
		{X: 0, Y: 0, W: 10, H: 10, Score: 0.7},
		{X: 1, Y: 1, W: 10, H: 10, Score: 0.9},   // overlaps the first, better
		{X: 50, Y: 50, W: 10, H: 10, Score: 0.6}, // apart
		{X: 80, Y: 80, W: 10, H: 10, Score: 0.5}, // apart, past the limit
	}
	kept := Keep(boxes, 0.3, 2)
	if len(kept) != 2 || kept[0].Score != 0.9 || kept[1].Score != 0.6 {
		t.Errorf("kept %v", kept)
	}
	if len(Keep(nil, 0.3, 5)) != 0 || len(Keep(boxes, 0.3, 0)) != 0 {
		t.Error("nothing in or none wanted gives none")
	}
}

func TestPlaceUndoesThePadding(t *testing.T) {
	// A 200 by 100 picture in a 100 px input: half size, 25 px of padding
	// above and below.
	b := Box{X: 25, Y: 30, W: 50, H: 40, Score: 0.8, Points: [5][2]float64{{50, 50}}}
	f, ok := Place(b, 100, 200, 100)
	if !ok || !near(f.X, 0.25) || !near(f.Y, 0.1) || !near(f.W, 0.5) || !near(f.H, 0.8) || f.Score != 0.8 {
		t.Errorf("face %+v %v", f, ok)
	}
	if !near(f.Points[0].X, 0.5) || !near(f.Points[0].Y, 0.5) {
		t.Errorf("point %+v", f.Points[0])
	}
	// A box reaching into the padding is cut to the picture.
	if f, ok := Place(Box{X: 0, Y: 0, W: 100, H: 100}, 100, 200, 100); !ok || f.Y != 0 || !near(f.H, 1) || !near(f.W, 1) {
		t.Errorf("cut %+v %v", f, ok)
	}
	// One wholly in the padding, or a picture without a size, is none.
	if _, ok := Place(Box{X: 10, Y: 0, W: 20, H: 20}, 100, 200, 100); ok {
		t.Error("a box in the padding was placed")
	}
	if _, ok := Place(b, 100, 0, 100); ok {
		t.Error("a picture without a width took a box")
	}
}

func TestCountingKeepsTheClearAndLargest(t *testing.T) {
	faces := []c.Face{
		{W: 0.1, H: 0.1, Score: 0.9},  // 100 by 50 px
		{W: 0.5, H: 0.5, Score: 0.5},  // too unsure
		{W: 0.02, H: 0.5, Score: 0.9}, // 20 px wide: too small
		{W: 0.3, H: 0.3, Score: 0.7},
		{W: 0.2, H: 0.2, Score: 0.8},
	}
	got := Counting(faces, 1000, 500, Limits{Score: 0.6, Side: 40, Largest: 2})
	if len(got) != 2 || got[0].W != 0.3 || got[1].W != 0.2 {
		t.Errorf("got %v", got)
	}
	if len(Counting(faces, 1000, 500, Limits{Score: 0.6, Side: 40})) != 0 {
		t.Error("none wanted gives none")
	}
}

// arcface is the template of the ArcFace family, 112 px.
var arcface = Template{{38.2946, 51.6963}, {73.5318, 51.5014}, {56.0252, 71.7366}, {41.5493, 92.3655}, {70.7299, 92.2041}}

func TestAlignFindsTheTurnScaleAndShift(t *testing.T) {
	// The template turned by 30 degrees, twice the size, moved to (300,
	// 200), in a 1000 by 800 picture: Align brings it back.
	sin, cos := math.Sincos(math.Pi / 6)
	var face c.Face
	for i, p := range arcface {
		x, y := 2*(cos*p[0]-sin*p[1])+300, 2*(sin*p[0]+cos*p[1])+200
		face.Points[i] = c.FacePoint{X: (x + 0.5) / 1000, Y: (y + 0.5) / 800}
	}
	m, err := Align(face, 1000, 800, arcface)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range face.Points {
		x, y := m.Apply(p.X*1000-0.5, p.Y*800-0.5)
		if math.Abs(x-arcface[i][0]) > 1e-6 || math.Abs(y-arcface[i][1]) > 1e-6 {
			t.Errorf("point %d at %v, %v", i, x, y)
		}
	}
	if scale := math.Hypot(m[0], m[2]); !near(scale, 0.5) {
		t.Errorf("scale %v", scale)
	}
	if m[0] != m[3] || m[1] != -m[2] {
		t.Errorf("not a turn and a scale: %v", m)
	}
}

func TestAlignRefusesPointsOnOnePlace(t *testing.T) {
	var onePlace c.Face
	for i := range onePlace.Points {
		onePlace.Points[i] = c.FacePoint{X: 0.5, Y: 0.5}
	}
	notANumber := onePlace
	notANumber.Points[1].X = math.NaN()
	for name, f := range map[string]c.Face{"one place": onePlace, "not a number": notANumber} {
		if _, err := Align(f, 100, 100, arcface); !errors.Is(err, ErrNoMatrix) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 250, 128, 0, 77}, 0.5)
	f.Fuzz(func(t *testing.T, raw []byte, least float64) {
		outs := empty()
		i := 0
		for _, o := range outs {
			for j := range o.Data {
				if len(raw) == 0 {
					break
				}
				// Bytes spread over large, small and not-a-number values.
				b := raw[i%len(raw)]
				i++
				o.Data[j] = float32(math.Float32frombits(uint32(b)<<24 | uint32(b)<<12 | uint32(j)))
			}
		}
		boxes, err := Decode(outs, tiny, least)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range Keep(boxes, 0.3, 20) {
			if !finite(b.X, b.Y) || !finite(b.W, b.H) || b.W <= 0 || b.H <= 0 {
				t.Fatalf("box %+v", b)
			}
			if face, ok := Place(b, tiny.Size, 640, 480); ok && (face.W <= 0 || face.W > 1 || face.H <= 0 || face.H > 1) {
				t.Fatalf("face %+v", face)
			}
		}
	})
}
