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

// faceMeasuredWith is how many examples the tests' calibration counts as
// measured with.
const faceMeasuredWith = 5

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
	return fitFaceAt(t, ex, faceMeasuredWith)
}

func fitFaceAt(t *testing.T, ex Examples, measuredWith int) c.ClassifierRule {
	t.Helper()
	rule, ok, err := FitFace(context.Background(), Fitting{Tag: 7, Model: "sface", Scale: faceScale, MeasuredWith: measuredWith}, ex)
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

// The owner's failure of 2026-12-13, kept as a test: a person with 15 or
// 40 example faces and 5 or 10 rejected faces of a look-alike, each of
// which scored as a match. The rule stays the centroid, the very one
// fitted without the rejections, so the person's own unseen faces score
// as high as before: a rule pushed away from the rejected faces lost
// them (their median fell from 0.81 to 0.46).
func TestAPersonWithManyRejectedLookAlikesKeepsTheirOwnFaces(t *testing.T) {
	for _, n := range []int{15, 40} {
		for _, rejected := range []int{5, 10} {
			rng := rand.New(rand.NewPCG(uint64(n), uint64(rejected)))
			person := randomUnit(rng, 128)
			twin := unitAt(rng, person, 0.75)
			ex := Examples{Positives: unitsAt(rng, person, 0.8, n)}
			before := fitFace(t, ex)
			ex.Negatives = unitsAt(rng, twin, 0.9, rejected)
			for _, v := range ex.Negatives {
				if p := FaceScore(before, v); p < ExampleFloor {
					t.Fatalf("%d examples: a rejected face was no match, %.3f", n, p)
				}
			}
			rule := fitFace(t, ex)
			if rule.Kind != c.RuleCentroid || rule.Positives != n || rule.Negatives != rejected || !slices.Equal(rule.Weights, before.Weights) {
				t.Fatalf("%d examples, %d rejected: the rule is %s of %d and %d, or the rejections moved it", n, rejected, rule.Kind, rule.Positives, rule.Negatives)
			}
			var own []float64
			for _, v := range unitsAt(rng, person, 0.8, 200) {
				own = append(own, FaceScore(rule, v))
			}
			slices.Sort(own)
			if own[0] < ExampleFloor || own[len(own)/2] < 0.75 {
				t.Errorf("%d examples, %d rejected: her own unseen faces score %.3f at the least, %.3f at the median", n, rejected, own[0], own[len(own)/2])
			}
		}
	}
}

// facesNear are n faces whose cosines to a person lie evenly from one
// cosine to another: other people, some of them look-alikes.
func facesNear(rng *rand.Rand, person []float32, from, to float64, n int) [][]float32 {
	out := make([][]float32, n)
	for i := range out {
		out[i] = unitAt(rng, person, from+(to-from)*float64(i)/float64(n-1))
	}
	return out
}

// faceScoresOf are the faces' scores under a rule, sorted, and how many are
// at the evidence's floor or more.
func faceScoresOf(rule c.ClassifierRule, faces [][]float32) (sorted []float64, atFloor int) {
	for _, v := range faces {
		p := FaceScore(rule, v)
		sorted = append(sorted, p)
		if p >= ExampleFloor {
			atFloor++
		}
	}
	slices.Sort(sorted)
	return sorted, atFloor
}

// The scale accounts for the number of examples (ADR 0065 §7): every
// face's cosine to the mean of many examples is higher than to the mean
// of few, a stranger's as the person's own. On the scale of the five
// examples the calibration was measured with, the strangers at the floor
// or more stay about as many with 15, 30 and 50 examples as with 5, and
// the person's own faces score as they did; on the plain mean the
// strangers grow.
func TestTheScoreDoesNotRiseWithTheNumberOfExamples(t *testing.T) {
	rng := rand.New(rand.NewPCG(13, 12))
	person := randomUnit(rng, 128)
	examples := unitsAt(rng, person, 0.8, 50)
	own := unitsAt(rng, person, 0.8, 300)
	strangers := facesNear(rng, person, 0.2, 0.7, 4000)
	var firstOwn float64
	var first, plainFirst int
	for _, n := range []int{5, 15, 30, 50} {
		ex := Examples{Positives: examples[:n]}
		ownScores, _ := faceScoresOf(fitFace(t, ex), own)
		_, wrong := faceScoresOf(fitFace(t, ex), strangers)
		_, plain := faceScoresOf(fitFaceAt(t, ex, 0), strangers)
		median := ownScores[len(ownScores)/2]
		if n == faceMeasuredWith {
			firstOwn, first, plainFirst = median, wrong, plain
			if wrong != plain {
				t.Fatalf("with the examples it was measured with the scale changed: %d strangers, %d on the plain mean", wrong, plain)
			}
			continue
		}
		if lo, hi := float64(first)*0.93, float64(first)*1.07; float64(wrong) < lo || float64(wrong) > hi {
			t.Errorf("%d examples: %d strangers at the floor or more, %d with five", n, wrong, first)
		}
		if n == 50 && float64(plain) < float64(plainFirst)*1.1 {
			t.Errorf("the plain mean of 50 examples names %d strangers, %d with five: the test shows nothing", plain, plainFirst)
		}
		if ownScores[len(ownScores)/100] < ExampleFloor || math.Abs(median-firstOwn) > 0.02 {
			t.Errorf("%d examples: her own faces score %.3f at the first hundredth and %.3f at the median, %.3f with five", n, ownScores[len(ownScores)/100], median, firstOwn)
		}
	}
}

// A centre is the examples' mean: of unit length with the examples the
// calibration was measured with or fewer, and shorter with more, by the
// length the mean of that many would have.
func TestACentreIsOnTheScaleOfTheExamplesMeasuredWith(t *testing.T) {
	rng := rand.New(rand.NewPCG(14, 15))
	person := randomUnit(rng, 128)
	examples := unitsAt(rng, person, 0.8, 40)
	for _, n := range []int{5, 40} {
		plain, _ := centreOf(examples[:n], 0)
		got, ok := centreOf(examples[:n], 5)
		if !ok {
			t.Fatal("no centre")
		}
		length := math.Sqrt(dot(got, got))
		if n == 5 && (math.Abs(length-1) > 1e-6 || !slices.Equal(got, plain)) {
			t.Errorf("five examples: a centre of length %.4f", length)
		}
		// Faces at a cosine of 0.8 to the person are 0.64 alike: the mean
		// of 40 is sqrt(0.64+0.36/40) long, that of 5 sqrt(0.64+0.36/5).
		if want := math.Sqrt((0.64 + 0.36/40) / (0.64 + 0.36/5)); n == 40 && (math.Abs(length-want) > 0.01 || dot(got, plain) < 0.999*length) {
			t.Errorf("forty examples: a centre of length %.4f, want %.4f, along the mean", length, want)
		}
	}
	if same, _ := centreOf(units(rng, 1, 16), 5); math.Abs(dot(same, same)-1) > 1e-6 {
		t.Error("one example's centre is not of unit length")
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
