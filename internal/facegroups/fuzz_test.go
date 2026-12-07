package facegroups

import (
	"math/rand/v2"
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

// holds fails unless the groups keep what the package promises: MinSize
// or more faces each, the representative among them, no face twice,
// largest first, and no two faces the owner said are apart in one group.
func holds(t *testing.T, groups []c.FaceGroup, apart []c.FacePair) {
	t.Helper()
	in := map[c.FaceRef]int{}
	for i, g := range groups {
		if g.Size < MinSize || g.Size != len(g.Members) {
			t.Fatalf("group %d has %d faces, %d listed", i, g.Size, len(g.Members))
		}
		if i > 0 && groups[i-1].Size < g.Size {
			t.Fatalf("group %d is larger than the one before", i)
		}
		named := false
		for _, m := range g.Members {
			if _, twice := in[m]; twice {
				t.Fatalf("%v is in two groups", m)
			}
			in[m] = i
			named = named || m == g.Face
		}
		if !named {
			t.Fatalf("group %d is named by a face not in it", i)
		}
	}
	for _, p := range apart {
		a, okA := in[p.A]
		b, okB := in[p.B]
		if okA && okB && a == b && p.A != p.B {
			t.Fatalf("%v and %v, said apart, are in one group", p.A, p.B)
		}
	}
}

// FuzzGroups makes a crowd and the owner's answers from the seed, and
// holds the groups to their promises, the same in whatever order the
// faces arrived.
func FuzzGroups(f *testing.F) {
	f.Add(uint64(1), uint8(5), uint8(6), uint8(4), uint8(50))
	f.Add(uint64(2), uint8(1), uint8(40), uint8(30), uint8(30))
	f.Add(uint64(3), uint8(12), uint8(3), uint8(0), uint8(70))
	f.Add(uint64(4), uint8(0), uint8(0), uint8(9), uint8(0))
	f.Fuzz(func(t *testing.T, seed uint64, people, each, answers, cut uint8) {
		rng := rand.New(rand.NewPCG(seed, 7))
		vecs, _ := crowd(rng, int(people%16), int(each%48), int(seed%10))
		if len(vecs) == 0 {
			return
		}
		// People near one another, so that the answers part real groups.
		for i := range vecs {
			vecs[i] = near(rng, vecs[i], 0.05)
			for j := range vecs[i] {
				vecs[i][j] += 0.12 * vecs[0][j]
			}
		}
		o := Options{Cut: float32(cut%100) / 100}
		for range answers % 64 {
			o.Apart = append(o.Apart, c.FacePair{A: face(1 + rng.IntN(len(vecs)+2)), B: face(1 + rng.IntN(len(vecs)+2))})
		}
		groups := built(t, vecs).Groups(o)
		holds(t, groups, o.Apart)
		s := New()
		for _, i := range rng.Perm(len(vecs)) {
			s.Put(face(i+1), vecs[i])
		}
		if again := s.Groups(o); !reflect.DeepEqual(again, groups) {
			t.Fatalf("faces in another order give other groups: %d and %d", len(again), len(groups))
		}
	})
}

// Many crowds with answers taken from their own groups: the answers are
// heeded, and only by the groups that hold their faces.
func TestAnswersFromTheGroupsAreHeeded(t *testing.T) {
	for seed := range uint64(40) {
		rng := rand.New(rand.NewPCG(seed, 31))
		vecs, _ := crowd(rng, 6, 10, 10)
		s := built(t, vecs)
		groups := s.Groups(Options{Cut: testCut})
		var apart []c.FacePair
		for _, g := range groups[:len(groups)/2] {
			apart = append(apart, c.FacePair{A: g.Members[rng.IntN(g.Size)], B: g.Members[rng.IntN(g.Size)]})
		}
		after := s.Groups(Options{Cut: testCut, Apart: apart})
		holds(t, after, apart)
		for _, g := range groups[len(groups)/2:] {
			if got, _ := groupOf(after, g.Face); !reflect.DeepEqual(got, g) {
				t.Fatalf("seed %d: a group without an answer changed", seed)
			}
		}
	}
}
