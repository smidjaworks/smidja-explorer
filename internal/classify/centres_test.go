package classify

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// near are n unit vectors close to the axis at, with a little noise.
func near(r *rand.Rand, at, n, dim int) [][]float32 {
	out := make([][]float32, n)
	for i := range out {
		v := make([]float32, dim)
		v[at] = 1
		for j := range v {
			v[j] += float32(r.NormFloat64() * 0.15)
		}
		out[i], _ = vectors.Normalised(v)
	}
	return out
}

var someCentres = Centres{From: 8, Most: 3, Least: 3, Apart: 0.4}

func TestCentresSplitTwoLooksAndKeepOneLook(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	two := append(near(r, 0, 6, 32), near(r, 1, 5, 32)...)
	got, ok := centresOf(two, someCentres, 0)
	if !ok || len(got) != 2 || dot(got[0], unit(32, 0)) < 0.9 || dot(got[1], unit(32, 1)) < 0.9 {
		t.Fatalf("two looks gave %d centres", len(got))
	}
	one, ok := centresOf(near(r, 0, 12, 32), someCentres, 0)
	if !ok || len(one) != 1 {
		t.Fatalf("one look gave %d centres", len(one))
	}
	few, _ := centresOf(two[:7], someCentres, 0)
	if len(few) != 1 {
		t.Fatalf("fewer than From gave %d centres", len(few))
	}
	off, _ := centresOf(two, Centres{}, 0)
	if len(off) != 1 {
		t.Fatalf("no centres asked gave %d", len(off))
	}
}

func TestAClumpOfTooFewFacesGivesNoCentre(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	odd := append(near(r, 0, 9, 32), near(r, 5, 2, 32)...) // two faces of another look
	got, _ := centresOf(odd, someCentres, 0)
	if len(got) != 1 {
		t.Fatalf("%d centres", len(got))
	}
}

func TestCentresNeverMoreThanMost(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	var many [][]float32
	for at := range 5 {
		many = append(many, near(r, at, 4, 32)...)
	}
	got, _ := centresOf(many, someCentres, 0)
	if len(got) < 2 || len(got) > someCentres.Most {
		t.Fatalf("%d centres", len(got))
	}
}

func TestAFaceScoresByItsNearestCentre(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	two := append(near(r, 0, 6, 32), near(r, 1, 5, 32)...)
	f := Fitting{Tag: 1, Model: "m", Scale: Scale{Logit: 8, Bias: -4}, Centres: someCentres}
	rule, ok, err := FitFace(context.Background(), f, Examples{Positives: two})
	if err != nil || !ok || len(rule.Weights) != 64 {
		t.Fatalf("rule of %d weights, %v, %v", len(rule.Weights), ok, err)
	}
	for _, at := range []int{0, 1} {
		if p := FaceScore(rule, unit(32, at)); p < 0.9 {
			t.Errorf("a face of look %d scores %.2f", at, p)
		}
	}
	if p := FaceScore(rule, unit(32, 7)); p > 0.1 {
		t.Errorf("another face scores %.2f", p)
	}
	one, _, _ := FitFace(context.Background(), Fitting{Tag: 1, Model: "m", Scale: f.Scale}, Examples{Positives: two})
	if FaceScore(one, unit(32, 0)) >= FaceScore(rule, unit(32, 0)) {
		t.Error("one centre scored a look as high as its own centre")
	}
	if FaceScore(rule, make([]float32, 5)) != 0 {
		t.Error("a vector of another length scored")
	}
}

// Rejected faces move no centre, and each centre is on the scale of the
// examples the calibration was measured with (centreOf).
func TestRejectedFacesMoveNoCentre(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 10))
	two := append(near(r, 0, 9, 32), near(r, 1, 8, 32)...)
	neg := near(r, 1, 6, 32) // rejected faces much like the second look
	f := Fitting{Tag: 1, Model: "m", Scale: Scale{Logit: 8, Bias: -4}, Centres: someCentres, MeasuredWith: 5}
	plain, _, _ := FitFace(context.Background(), f, Examples{Positives: two})
	rule, ok, err := FitFace(context.Background(), f, Examples{Positives: two, Negatives: neg})
	if err != nil || !ok || rule.Kind != c.RuleCentroid || rule.Negatives != 6 || len(rule.Weights) != 64 {
		t.Fatalf("rule %v of %d weights, %v, %v", rule.Kind, len(rule.Weights), ok, err)
	}
	if !slices.Equal(rule.Weights, plain.Weights) {
		t.Error("the rejected faces moved a centre")
	}
	for at := 0; at < 64; at += 32 {
		if l := dot(rule.Weights[at:at+32], rule.Weights[at:at+32]); l >= 1 || l < 0.8 {
			t.Errorf("a centre of more examples than five has the squared length %.3f", l)
		}
	}
}

func unit(dim, at int) []float32 {
	v := make([]float32, dim)
	v[at] = 1
	return v
}
