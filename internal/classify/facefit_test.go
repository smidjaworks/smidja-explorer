package classify

import (
	"context"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// faceScale is a recogniser's calibration for the tests: a half at a
// cosine of 0.5.
var faceScale = Scale{Logit: 8, Bias: -4}

// unitAt is a unit vector at the cosine to a unit centre.
func unitAt(rng *rand.Rand, centre []float32, cos float64) []float32 {
	u := randomUnit(rng, len(centre))
	d := dot(u, centre)
	out := make([]float64, len(centre))
	for i := range out {
		out[i] = float64(u[i]) - d*float64(centre[i])
	}
	side, _ := vectors.Normalised(out)
	for i := range out {
		out[i] = cos*float64(centre[i]) + math.Sqrt(1-cos*cos)*float64(side[i])
	}
	v, _ := vectors.Normalised(out)
	return v
}

// unitsAt are n unit vectors at the cosine to a centre.
func unitsAt(rng *rand.Rand, centre []float32, cos float64, n int) [][]float32 {
	out := make([][]float32, n)
	for i := range out {
		out[i] = unitAt(rng, centre, cos)
	}
	return out
}

func fitFace(t *testing.T, ex Examples) c.ClassifierRule {
	t.Helper()
	rule, ok, err := FitFace(context.Background(), Fitting{Tag: 7, Model: "sface", Scale: faceScale}, ex)
	if err != nil || !ok {
		t.Fatalf("no rule: %v, %v", ok, err)
	}
	return rule
}

// A rule of five faces is scored by the recogniser's own calibration of
// the cosine to their centre (ADR 0065 §7): the library's other faces,
// few or many, do not move it.
func TestAFacesScoreDoesNotMoveWithTheLibrarysOtherFaces(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 5))
	person := randomUnit(rng, 64)
	ex := Examples{Positives: unitsAt(rng, person, 0.8, 5)}
	alone := fitFace(t, ex)
	ex.Background = units(rng, 2000, 64)
	among := fitFace(t, ex)
	if alone.Kind != c.RuleCentroid || alone.Version != FaceVersion || alone.CalibA != faceScale.Logit || alone.CalibB != faceScale.Bias {
		t.Fatalf("the rule of five faces: kind %s, version %d, calibration %v, %v", alone.Kind, alone.Version, alone.CalibA, alone.CalibB)
	}
	own, stranger := unitAt(rng, person, 0.8), randomUnit(rng, 64)
	if a, b := Score(alone, own), Score(among, own); a != b || a < 0.7 {
		t.Errorf("her own face: %.3f alone, %.3f among 2,000 others", a, b)
	}
	if p := Score(among, stranger); p >= ExampleFloor {
		t.Errorf("a stranger's face: %.3f", p)
	}
	if p := Score(alone, unitAt(rng, alone.Weights, 0.5)); math.Abs(p-0.5) > 1e-3 {
		t.Errorf("a face at the calibration's half: %.4f", p)
	}
	if p := Score(alone, unitAt(rng, alone.Weights, 0.4)); p >= ExampleFloor {
		t.Errorf("a face under the half is written: %.3f", p)
	}
}

// With five rejections the rule is linear: the centroid, less what the
// rejected faces share with it. A look-alike the owner rejected scores at
// most RejectedCeiling, another face of the look-alike falls under the
// floor with it, and the person's own face stays. The library's other
// faces are not read.
func TestARejectedLookAlikeScoresLowerAfterTheRefit(t *testing.T) {
	rng := rand.New(rand.NewPCG(6, 6))
	person := randomUnit(rng, 64)
	twin := unitAt(rng, person, 0.75)
	ex := Examples{Positives: unitsAt(rng, person, 0.8, 5)}
	before := fitFace(t, ex)
	alike, own := unitAt(rng, twin, 0.9), unitAt(rng, person, 0.8)
	was := Score(before, alike)
	if was < ExampleFloor {
		t.Fatalf("the look-alike is no match for the centroid: %.3f", was)
	}
	ex.Negatives = unitsAt(rng, twin, 0.9, 5)
	rule := fitFace(t, ex)
	if rule.Kind != c.RuleLinear || rule.Negatives != 5 || rule.CalibA != faceScale.Logit || rule.Version != FaceVersion {
		t.Fatalf("the rule with five rejections: %s, %+v", rule.Kind, rule)
	}
	for _, n := range ex.Negatives {
		if p := Score(rule, n); p > RejectedCeiling+1e-3 {
			t.Errorf("a rejected face scores %.3f", p)
		}
	}
	if p := Score(rule, alike); p >= was || p >= ExampleFloor {
		t.Errorf("another face of the look-alike scores %.3f, %.3f before", p, was)
	}
	if p := Score(rule, own); p < ExampleFloor {
		t.Errorf("her own face scores %.3f, %.3f before", p, Score(before, own))
	}
	ex.Background = units(rng, 2000, 64)
	if among := fitFace(t, ex); !slices.Equal(among.Weights, rule.Weights) {
		t.Error("the library's other faces moved the rule")
	}
}

// Rejections that were no match change nothing: the rule's vector is the
// centroid's.
func TestRejectionsThatWereNoMatchLeaveTheCentroid(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 8))
	person := randomUnit(rng, 64)
	ex := Examples{Positives: unitsAt(rng, person, 0.8, 5)}
	centroid := fitFace(t, ex)
	ex.Negatives = units(rng, 5, 64)
	rule := fitFace(t, ex)
	if rule.Kind != c.RuleLinear || !slices.Equal(rule.Weights, centroid.Weights) {
		t.Errorf("strangers rejected moved the rule: %s", rule.Kind)
	}
}

func TestNoFaceRuleWithoutFiveFacesOrACalibration(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 7))
	person := randomUnit(rng, 64)
	f := Fitting{Tag: 7, Model: "sface", Scale: faceScale}
	if _, ok, err := FitFace(context.Background(), f, Examples{Positives: unitsAt(rng, person, 0.8, 4)}); ok || err != nil {
		t.Errorf("a rule from four faces: %v, %v", ok, err)
	}
	f.Scale = Scale{}
	if _, ok, err := FitFace(context.Background(), f, Examples{Positives: unitsAt(rng, person, 0.8, 5)}); ok || err != nil {
		t.Errorf("a rule for a recogniser without a calibration: %v, %v", ok, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := FitFace(ctx, f, Examples{}); err == nil {
		t.Error("a fit after its end gave no error")
	}
}
