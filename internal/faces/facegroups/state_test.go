package facegroups

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

// same fails unless the state's lists and groups are those of a build
// from nothing of the same faces.
func same(t *testing.T, s *State, vecs map[c.FaceRef][]float32, o Options) {
	t.Helper()
	p := &Points{}
	for _, f := range slices.SortedFunc(mapKeys(vecs), c.FaceRef.Compare) {
		p.Put(f, vecs[f])
	}
	want, err := Build(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s.Lists(), want.Lists()) {
		t.Fatalf("the lists are not those of a build: %d faces", p.Len())
	}
	if !reflect.DeepEqual(s.Groups(o), want.Groups(o)) {
		t.Fatalf("the groups are not those of a build")
	}
}

func mapKeys(m map[c.FaceRef][]float32) func(func(c.FaceRef) bool) {
	return func(yield func(c.FaceRef) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// Faces put, put again with another vector and removed in any order leave
// the lists and the groups a build from nothing makes.
func TestTheStateStaysWhatABuildMakes(t *testing.T) {
	for seed := range uint64(6) {
		rng := rand.New(rand.NewPCG(seed, 99))
		vecs, _ := crowd(rng, 5, 7, 12)
		s, now := New(), map[c.FaceRef][]float32{}
		for step := range 160 {
			f := c.FaceRef{File: c.FileID(1 + rng.IntN(len(vecs)/2)), Face: 1 + rng.IntN(2)}
			if _, has := now[f]; has && rng.IntN(3) == 0 {
				s.Remove(f)
				delete(now, f)
			} else {
				now[f] = vecs[rng.IntN(len(vecs))]
				s.Put(f, now[f])
			}
			if step%20 == 19 {
				same(t, s, now, Options{Cut: testCut})
			}
		}
		if s.Len() != len(now) {
			t.Fatalf("%d faces, want %d", s.Len(), len(now))
		}
	}
}

func TestRemovingSeveralAtOnceIsRemovingEach(t *testing.T) {
	vecs, _ := crowd(rand.New(rand.NewPCG(21, 22)), 4, 8, 6)
	s, now := built(t, vecs), map[c.FaceRef][]float32{}
	for i, v := range vecs {
		now[face(i+1)] = v
	}
	group := s.Groups(Options{Cut: testCut})[0]
	s.Remove(group.Members...)
	s.Remove(face(999))
	for _, m := range group.Members {
		delete(now, m)
		if s.Has(m) {
			t.Fatalf("%v is still there", m)
		}
	}
	same(t, s, now, Options{Cut: testCut})
	if !slices.Equal(s.Gone(), group.Members) {
		t.Fatalf("gone %v, want %v", s.Gone(), group.Members)
	}
}

// The lists stored for other faces than those there now are brought up
// to date: a face gone leaves them, a new face gets one.
func TestRestoreBringsStoredListsUpToDate(t *testing.T) {
	vecs, _ := crowd(rand.New(rand.NewPCG(23, 24)), 4, 8, 6)
	stored := built(t, vecs[:30]).Lists()
	p, now := &Points{}, map[c.FaceRef][]float32{}
	for i := 5; i < len(vecs); i++ {
		p.Put(face(i+1), vecs[i])
		now[face(i+1)] = vecs[i]
	}
	s := Restore(p, stored)
	same(t, s, now, Options{Cut: testCut})
	if want := []c.FaceRef{face(1), face(2), face(3), face(4), face(5)}; !slices.Equal(s.Gone(), want) {
		t.Fatalf("gone %v", s.Gone())
	}
	whole := Restore(p, s.Lists())
	if len(whole.Changed()) != 0 || len(whole.Gone()) != 0 {
		t.Fatalf("lists up to date were changed: %d, %d", len(whole.Changed()), len(whole.Gone()))
	}
}

// A face read again since the lists were stored has another vector and no
// list: the others' lists that name it are made again, not trusted.
func TestRestorePlacesAFaceReadAgainAnew(t *testing.T) {
	vecs, _ := crowd(rand.New(rand.NewPCG(25, 26)), 4, 8, 6)
	again := face(1)
	stored := slices.DeleteFunc(built(t, vecs).Lists(), func(n c.FaceNeighbours) bool { return n.Face == again })
	p, now := &Points{}, map[c.FaceRef][]float32{}
	for i, v := range vecs {
		now[face(i+1)] = v
	}
	now[again] = vecs[len(vecs)-1] // a loner's, far from its old group
	for i := range vecs {
		p.Put(face(i+1), now[face(i+1)])
	}
	same(t, Restore(p, stored), now, Options{Cut: testCut})
}

func TestSameTellsAVectorReadAgain(t *testing.T) {
	vecs, _ := crowd(rand.New(rand.NewPCG(27, 28)), 2, 4, 0)
	s := built(t, vecs)
	if !s.Same(face(1), vecs[0]) || s.Same(face(1), vecs[7]) || s.Same(face(99), vecs[0]) {
		t.Error("the same vector, another's, and a face that is not there")
	}
}

func TestChangedAndGoneAreWhatIsWrittenBack(t *testing.T) {
	vecs, _ := crowd(rand.New(rand.NewPCG(25, 26)), 2, 6, 0)
	s := built(t, vecs)
	if len(s.Changed()) != len(vecs) {
		t.Fatalf("after a build %d lists are changed, want all %d", len(s.Changed()), len(vecs))
	}
	s.Saved()
	if len(s.Changed()) != 0 || len(s.Gone()) != 0 {
		t.Fatal("something is left after Saved")
	}
	s.Remove(face(1))
	changed := s.Changed()
	if len(changed) == 0 || len(changed) == len(vecs)-1 && K < len(vecs)-2 {
		t.Fatalf("%d lists changed by one face gone", len(changed))
	}
	for _, n := range changed {
		if n.Face == face(1) || slices.ContainsFunc(n.List, func(x c.FaceNeighbour) bool { return x.Face == face(1) }) {
			t.Fatalf("the face gone is in the changed list of %v", n.Face)
		}
	}
	if !slices.Equal(s.Gone(), []c.FaceRef{face(1)}) {
		t.Fatalf("gone %v", s.Gone())
	}
	s.Put(face(1), vecs[0])
	if len(s.Gone()) != 0 || !s.Has(face(1)) {
		t.Fatal("a face put again is still gone")
	}
	if s.Put(face(50), make([]float32, testDim)) || s.Has(face(50)) {
		t.Fatal("a vector without a length was taken")
	}
}
