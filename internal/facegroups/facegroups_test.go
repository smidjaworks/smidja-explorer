package facegroups

import (
	"context"
	"errors"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

const (
	testDim = 48
	testCut = 0.5
)

// face is picture n's first face.
func face(n int) c.FaceRef { return c.FaceRef{File: c.FileID(n), Face: 1} }

// gauss is a vector of dim normal numbers.
func gauss(rng *rand.Rand, dim int) []float32 {
	out := make([]float32, dim)
	for j := range out {
		out[j] = float32(rng.NormFloat64())
	}
	return out
}

// near is a vector about centre: two of one centre have a cosine of about
// 1/(1+spread²·dim) of their lengths, 0.7 at the spread of person.
func near(rng *rand.Rand, centre []float32, spread float64) []float32 {
	out := gauss(rng, len(centre))
	norm := 0.0
	for _, f := range centre {
		norm += float64(f) * float64(f)
	}
	norm = math.Sqrt(norm)
	for j := range out {
		out[j] = centre[j]/float32(norm) + float32(spread)*out[j]
	}
	return out
}

// person is the spread of one person's faces.
var person = math.Sqrt(0.43 / testDim)

// crowd is people with each faces, then loners alone, as vectors; who[i]
// is the person of vector i, -1 for a loner.
func crowd(rng *rand.Rand, people, each, loners int) (vecs [][]float32, who []int) {
	for p := range people {
		centre := gauss(rng, testDim)
		for range each {
			vecs, who = append(vecs, near(rng, centre, person)), append(who, p)
		}
	}
	for range loners {
		vecs, who = append(vecs, gauss(rng, testDim)), append(who, -1)
	}
	return vecs, who
}

// built is the state of vectors, vector i as picture i+1's face.
func built(t testing.TB, vecs [][]float32) *State {
	t.Helper()
	p := &Points{}
	for i, v := range vecs {
		if !p.Put(face(i+1), v) {
			t.Fatalf("vector %d was not taken", i)
		}
	}
	s, err := Build(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// groupOf is the group a face is in.
func groupOf(groups []c.FaceGroup, f c.FaceRef) (c.FaceGroup, bool) {
	for _, g := range groups {
		if slices.Contains(g.Members, f) {
			return g, true
		}
	}
	return c.FaceGroup{}, false
}

func TestPeopleAreGroupedAndLonersAreNot(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	vecs, who := crowd(rng, 6, 9, 30)
	groups := built(t, vecs).Groups(Options{Cut: testCut})
	if len(groups) != 6 {
		t.Fatalf("%d groups, want 6", len(groups))
	}
	for _, g := range groups {
		if g.Size != 9 || len(g.Members) != 9 || !slices.Contains(g.Members, g.Face) {
			t.Errorf("group %+v", g)
		}
		if g.Alike < testCut || g.Alike >= 1 {
			t.Errorf("alike %v", g.Alike)
		}
		for _, m := range g.Members {
			if who[m.File-1] != who[g.Face.File-1] || who[m.File-1] < 0 {
				t.Errorf("face %v of person %d with %d", m, who[m.File-1], who[g.Face.File-1])
			}
		}
	}
}

func TestGroupsAreLargestFirstThenByRepresentative(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	var vecs [][]float32
	for _, each := range []int{4, 7, 4, 5} {
		centre := gauss(rng, testDim)
		for range each {
			vecs = append(vecs, near(rng, centre, person))
		}
	}
	groups := built(t, vecs).Groups(Options{Cut: testCut})
	var sizes []int
	for _, g := range groups {
		sizes = append(sizes, g.Size)
	}
	if !slices.Equal(sizes, []int{7, 5, 4, 4}) || groups[2].Face.Compare(groups[3].Face) >= 0 {
		t.Fatalf("sizes %v, representatives %v then %v", sizes, groups[2].Face, groups[3].Face)
	}
	for _, g := range groups {
		if !slices.IsSortedFunc(g.Members, c.FaceRef.Compare) {
			t.Errorf("members not in order: %v", g.Members)
		}
	}
}

func TestFewerThanMinSizeIsNoGroup(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	vecs, _ := crowd(rng, 4, MinSize-1, 5)
	if groups := built(t, vecs).Groups(Options{Cut: testCut}); len(groups) != 0 {
		t.Fatalf("groups of %d faces: %+v", MinSize-1, groups)
	}
	vecs, _ = crowd(rng, 1, MinSize, 0)
	if groups := built(t, vecs).Groups(Options{Cut: testCut}); len(groups) != 1 {
		t.Fatalf("%d faces alike make %d groups", MinSize, len(groups))
	}
}

func TestWithoutACutNothingIsGrouped(t *testing.T) {
	vecs, _ := crowd(rand.New(rand.NewPCG(7, 8)), 3, 6, 0)
	s := built(t, vecs)
	for _, cut := range []float32{0, -1} {
		if groups := s.Groups(Options{Cut: cut}); groups == nil || len(groups) != 0 {
			t.Fatalf("cut %v: %+v", cut, groups)
		}
	}
	if groups := New().Groups(Options{Cut: testCut}); groups == nil || len(groups) != 0 {
		t.Fatalf("no faces: %+v", groups)
	}
}

// A face of someone else that got into a person's group leaves it at the
// owner's answer, and the group is otherwise as it was.
func TestAFaceSaidApartLeavesTheGroupAndTheOthersStay(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 10))
	centre := gauss(rng, testDim)
	var vecs [][]float32
	for range 8 {
		vecs = append(vecs, near(rng, centre, person))
	}
	vecs = append(vecs, near(rng, centre, 1.5*person))
	more, _ := crowd(rng, 1, 8, 0)
	s := built(t, append(vecs, more...))
	before := s.Groups(Options{Cut: testCut})
	g, in := groupOf(before, face(9))
	if !in || g.Size != 9 || len(before) != 2 || g.Face == face(9) {
		t.Fatalf("before the answer: %+v", before)
	}
	after := s.Groups(Options{Cut: testCut, Apart: []c.FacePair{{A: face(9), B: g.Face}}})
	if _, in := groupOf(after, face(9)); in {
		t.Fatalf("the face said apart is still in a group")
	}
	rest, ok := groupOf(after, g.Face)
	if !ok || !slices.Equal(rest.Members, g.Members[:8]) {
		t.Fatalf("the group it left: %+v", rest)
	}
	other := before[1]
	if got, _ := groupOf(after, other.Face); !reflect.DeepEqual(got, other) {
		t.Fatalf("the other group changed: %+v", got)
	}
	swapped := s.Groups(Options{Cut: testCut, Apart: []c.FacePair{{A: g.Face, B: face(9)}}})
	if !reflect.DeepEqual(swapped, after) {
		t.Fatalf("a pair the other way round gives other groups")
	}
}

// Two people so alike that their faces make one group are two groups once
// the owner says a face of one is not a face of the other: each of the
// other faces goes with the side it is more like.
func TestTwoPeopleSaidApartAreTwoGroups(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 12))
	first := gauss(rng, testDim)
	second := near(rng, first, 0.6*person)
	var vecs [][]float32
	for _, centre := range [][]float32{first, second} {
		for range 8 {
			vecs = append(vecs, near(rng, centre, 0.5*person))
		}
	}
	s := built(t, vecs)
	if one := s.Groups(Options{Cut: testCut}); len(one) != 1 || one[0].Size != 16 {
		t.Fatalf("before the answer: %+v", one)
	}
	two := s.Groups(Options{Cut: testCut, Apart: []c.FacePair{{A: face(1), B: face(9)}}})
	if len(two) != 2 || two[0].Size+two[1].Size != 16 {
		t.Fatalf("after the answer: %+v", two)
	}
	a, _ := groupOf(two, face(1))
	if slices.Contains(a.Members, face(9)) {
		t.Fatalf("the two faces said apart are in one group")
	}
}

// A row of faces, each much like the next and the ends unlike, is not one
// group: the faces of two sets have to be alike on the whole.
func TestARowOfFacesIsNotOneGroup(t *testing.T) {
	var vecs [][]float32
	for i := range 40 {
		angle := float64(i) * 8 * math.Pi / 180
		v := make([]float32, testDim)
		v[0], v[1] = float32(math.Cos(angle)), float32(math.Sin(angle))
		vecs = append(vecs, v)
	}
	s := built(t, vecs)
	groups := s.Groups(Options{Cut: testCut})
	if len(groups) < 2 {
		t.Fatalf("%d groups of a row", len(groups))
	}
	for _, g := range groups {
		for _, m := range g.Members {
			if sim, _ := s.p.Similarity(m, g.Face); sim < testCut {
				t.Errorf("%v is in the group of %v at %v", m, g.Face, sim)
			}
		}
	}
}

func TestPointsTakeOnlyVectorsOfOneSizeWithALength(t *testing.T) {
	p := &Points{}
	if p.Put(face(1), make([]float32, 4)) || p.Len() != 0 {
		t.Fatal("a vector without a length was taken")
	}
	if !p.Put(face(1), []float32{2, 0, 0, 0}) || p.Put(face(2), []float32{1, 0}) || p.Len() != 1 {
		t.Fatal("a vector of another size was taken")
	}
	if !p.Put(face(2), []float32{0, 5, 0, 0}) || !p.Put(face(3), []float32{3, 0, 0, 0}) {
		t.Fatal("vectors not taken")
	}
	if sim, ok := p.Similarity(face(1), face(3)); !ok || sim != 1 {
		t.Fatalf("two of one direction: %v, %v", sim, ok)
	}
	if _, ok := p.Similarity(face(1), face(9)); ok {
		t.Fatal("a face not there has a similarity")
	}
	if !slices.Equal(p.Faces(), []c.FaceRef{face(1), face(2), face(3)}) || !p.Has(face(2)) || p.Has(face(4)) {
		t.Fatalf("faces %v", p.Faces())
	}
}

func TestBuildStopsWhenTheContextEnds(t *testing.T) {
	vecs, _ := crowd(rand.New(rand.NewPCG(13, 14)), 2, 5, 0)
	p := &Points{}
	for i, v := range vecs {
		p.Put(face(i+1), v)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Build(ctx, p); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
