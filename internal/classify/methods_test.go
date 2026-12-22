package classify

import (
	"math"
	"math/rand/v2"
	"testing"

	c "reflib/internal/contracts"
)

// Several phrases are the middle of their vectors, and a phrase written
// twice counts twice; one phrase is its own vector, as before.
func TestSeveralPhrasesAreTheirMiddle(t *testing.T) {
	t.Parallel()
	f := Fitting{Tag: 3, Model: "m", Scale: Scale{Logit: 100, Bias: -10}}
	one, _ := fit(f, Examples{Phrases: [][]float32{{1, 0}}})
	two, _ := fit(f, Examples{Phrases: [][]float32{{1, 0}, {0, 1}}})
	if one.Weights[0] != 1 || one.Weights[1] != 0 {
		t.Errorf("one phrase: %v", one.Weights)
	}
	half := math.Sqrt(0.5)
	if math.Abs(float64(two.Weights[0])-half) > 1e-6 || two.Weights[0] != two.Weights[1] || two.Kind != c.RulePhrase {
		t.Errorf("two phrases: %+v", two)
	}
}

// A ready-made rule scores by its own calibration, its phrases less those
// against it; it goes before the description and gives way to examples.
func TestAReadyRuleScoresUntilThereAreExamples(t *testing.T) {
	t.Parallel()
	f := Fitting{Tag: 3, Model: "m", Scale: Scale{Logit: 100, Bias: -10}}
	ready := &Ready{Phrases: [][]float32{{1, 0}}, Against: [][]float32{{0, 1}}, Scale: Scale{Logit: 4, Bias: 1}}
	rule, ok := fit(f, Examples{Phrases: [][]float32{{0, 1}}, Ready: ready})
	if !ok || rule.Kind != c.RuleReady {
		t.Fatalf("the rule %+v", rule)
	}
	if yes, no := Logit(rule, []float32{1, 0}), Logit(rule, []float32{0, 1}); yes != 5 || no != -3 {
		t.Errorf("log-odds %v for the phrase, %v for the one against it; want 5 and -3", yes, no)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	taught, _ := fit(f, Examples{Ready: ready, Positives: units(rng, MinPositives, 2), Background: units(rng, 20, 2)})
	if taught.Kind != c.RuleCentroid {
		t.Errorf("with examples enough: %q", taught.Kind)
	}
}

// Every kind has its row, and the merge a trust for each.
func TestEveryKindIsAMethod(t *testing.T) {
	t.Parallel()
	if len(WordKinds)+len(ExampleKinds) != len(Kinds) || len(Trusts("m")) != len(Kinds) {
		t.Errorf("kinds %v, of words %v, of examples %v", Kinds, WordKinds, ExampleKinds)
	}
	for _, k := range Kinds {
		if got, _, ok := ParseEvidenceModel(EvidenceModel(k, "m")); !ok || got != k {
			t.Errorf("%s is read back as %q", k, got)
		}
	}
}
