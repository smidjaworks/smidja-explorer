package classify

import (
	"math"
	"math/rand/v2"
	"testing"
)

// answersOf draws n answers at cosines spread over [0.1, 0.6], each yes
// with the probability the scale gives it.
func answersOf(n int, truth Scale, seed uint64) []Answer {
	r := rand.New(rand.NewPCG(seed, 1))
	out := make([]Answer, n)
	for i := range out {
		cos := 0.1 + 0.5*r.Float64()
		out[i] = Answer{Cosine: cos, Yes: r.Float64() < truth.Estimate(cos)}
	}
	return out
}

func TestFitScaleFindsTheScaleTheAnswersCameFrom(t *testing.T) {
	truth := Scale{Logit: 20, Bias: -7}
	got, ok := FitScale(answersOf(4000, truth, 7))
	if !ok {
		t.Fatal("no fit on 4000 answers")
	}
	for _, cos := range []float64{0.2, 0.35, 0.5} {
		if d := math.Abs(got.Estimate(cos) - truth.Estimate(cos)); d > 0.05 {
			t.Errorf("at %.2f the fit says %.3f, the truth %.3f", cos, got.Estimate(cos), truth.Estimate(cos))
		}
	}
}

func TestFitScaleWantsEnoughAnswersOfEachKind(t *testing.T) {
	if _, ok := FitScale(answersOf(MinScaleAnswers-1, Scale{Logit: 20, Bias: -7}, 3)); ok {
		t.Error("fitted on fewer than the least")
	}
	all := make([]Answer, 80)
	for i := range all {
		all[i] = Answer{Cosine: float64(i) / 100, Yes: i >= 78}
	}
	if _, ok := FitScale(all); ok {
		t.Error("fitted with 2 confirmed")
	}
}

func TestFitScaleRefusesAScaleFallingWithTheCosine(t *testing.T) {
	answers := make([]Answer, 100)
	for i := range answers {
		answers[i] = Answer{Cosine: float64(i) / 200, Yes: i < 50}
	}
	if s, ok := FitScale(answers); ok {
		t.Errorf("fitted %+v, falling with the cosine", s)
	}
}
