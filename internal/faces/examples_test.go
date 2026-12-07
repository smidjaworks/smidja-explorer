package faces

import (
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

// Vectors of three people, far apart, and one between the first two.
var (
	mira    = []float32{1, 0, 0}
	kei     = []float32{0, 1, 0}
	other   = []float32{0, 0, 1}
	between = []float32{0.7071, 0.7071, 0}
)

// at is a face whose box starts at x, a tenth of the picture wide.
func at(x float64) c.Face { return c.Face{X: x, Y: 0.1, W: 0.1, H: 0.1, Score: 0.9} }

// one is a picture with one face.
func one(v []float32) Picture {
	return Picture{Faces: []c.Face{at(0.1)}, Vectors: [][]float32{v}}
}

// two is a picture with two faces, at 0.1 and 0.5.
func two(a, b []float32) Picture {
	return Picture{Faces: []c.Face{at(0.1), at(0.5)}, Vectors: [][]float32{a, b}}
}

func TestPickTakesTheOnlyFace(t *testing.T) {
	got := Pick([]Picture{one(mira), {}, {Faces: []c.Face{at(0.1)}, Vectors: [][]float32{nil}}})
	if !reflect.DeepEqual(got.Examples, []Taken{{0, 0}}) || !reflect.DeepEqual(got.Why, []Why{Gave, NoFace, NoFace}) {
		t.Errorf("got %+v", got)
	}
}

func TestPickGuessesOnlyFromEnoughExamples(t *testing.T) {
	few := Pick([]Picture{one(mira), one(mira), two(kei, mira)})
	if len(few.Examples) != 2 || few.Why[2] != Waiting {
		t.Errorf("few: %+v", few)
	}
	enough := Pick([]Picture{two(kei, mira), one(mira), one(mira), one(mira)})
	if !reflect.DeepEqual(enough.Examples, []Taken{{1, 0}, {2, 0}, {3, 0}, {0, 1}}) || enough.Why[0] != Gave {
		t.Errorf("enough: %+v", enough)
	}
}

func TestPickLeavesOutAPictureThatIsNotClear(t *testing.T) {
	// Both faces are as near the examples as each other.
	got := Pick([]Picture{one(mira), one(mira), one(mira), two(mira, mira), two(between, between)})
	if len(got.Examples) != 3 || got.Why[3] != Unclear || got.Why[4] != Unclear {
		t.Errorf("got %+v", got)
	}
}

func TestPickHeedsTheOwnersAnswerFirst(t *testing.T) {
	// The owner says the second face is the person, though it is the one
	// far from the examples; and says a lone face is not the person.
	said := two(mira, other)
	said.Yes = []c.Face{{X: 0.51, Y: 0.1, W: 0.1, H: 0.1}}
	not := one(kei)
	not.No = []c.Face{at(0.1)}
	// With one of two faces said not to be the person, the other is the
	// only one left.
	left := two(kei, mira)
	left.No = []c.Face{at(0.1)}
	got := Pick([]Picture{said, not, left})
	if !reflect.DeepEqual(got.Examples, []Taken{{0, 1}, {2, 1}}) {
		t.Errorf("examples %+v", got.Examples)
	}
	if !reflect.DeepEqual(got.Negatives, []Taken{{1, 0}, {2, 0}}) {
		t.Errorf("negatives %+v", got.Negatives)
	}
	if !reflect.DeepEqual(got.Why, []Why{Gave, NoFace, Gave}) {
		t.Errorf("why %+v", got.Why)
	}
}

func TestPickDoesNotDependOnTheOrder(t *testing.T) {
	a := Pick([]Picture{two(kei, mira), two(mira, other), one(mira), one(mira), one(mira)})
	b := Pick([]Picture{one(mira), one(mira), one(mira), two(mira, other), two(kei, mira)})
	if len(a.Examples) != 5 || len(b.Examples) != 5 {
		t.Errorf("a %+v, b %+v", a.Examples, b.Examples)
	}
}

func TestOverlap(t *testing.T) {
	if got := Overlap(at(0.1), at(0.1)); got != 1 {
		t.Errorf("the same box: %v", got)
	}
	if got := Overlap(at(0.1), at(0.5)); got != 0 {
		t.Errorf("boxes apart: %v", got)
	}
	if got := Overlap(at(0.1), at(0.15)); !(got > 0.3 && got < 0.34) {
		t.Errorf("half shared: %v", got)
	}
}
