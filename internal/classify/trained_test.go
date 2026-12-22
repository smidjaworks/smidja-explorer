package classify

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"os"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
	"reflib/internal/vectors"
)

const siglip = "siglip2-so400m-16-384-v1"

func sharedRule(t *testing.T) *Trained {
	t.Helper()
	r := TrainedFor(siglip)
	if r == nil {
		t.Fatal("no trained rule")
	}
	return r
}

// answers are pictures' vectors, the probabilities the teaching script had
// for them, and the lesser of its two ways' (medium/train.py).
func answers(t *testing.T, r *Trained) (vecs, p, least [][]float32) {
	t.Helper()
	data, err := os.ReadFile("testdata/trained-answers.bin")
	testkit.Must(t, err)
	all := make([]float32, len(data)/4)
	for i := range all {
		all[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:]))
	}
	k, dim := r.head.classes, r.head.dim
	for ; len(all) > 0; all = all[dim+2*k:] {
		vecs, p, least = append(vecs, all[:dim]), append(p, all[dim:dim+k]), append(least, all[dim+k:dim+2*k])
	}
	return vecs, p, least
}

// mediaRules are the media's rules, the tag of a class one past it.
func mediaRules(t *testing.T, r *Trained, classes ...int) []c.ClassifierRule {
	t.Helper()
	var out []c.ClassifierRule
	for _, k := range classes {
		rule, ok, err := Fit(t.Context(), Fitting{Tag: c.TagID(k + 1), Model: siglip}, Examples{Trained: &TrainedClass{Rule: r, Class: k}})
		if err != nil || !ok || rule.Kind != c.RuleTrained {
			t.Fatalf("class %d: %v %v %v", k, rule.Kind, ok, err)
		}
		out = append(out, rule)
	}
	return out
}

func anyMedium(c.TagID) bool { return true }

func TestTrainedRuleScoresAsItWasTaught(t *testing.T) {
	r := sharedRule(t)
	vecs, want, wantLeast := answers(t, r)
	s := NewSet(mediaRules(t, r, 0, 1, 2, 3, 4, 5), anyMedium)
	p, least := make([]float64, 6), make([]float64, 6)
	for n, v := range vecs {
		s.score(v, p, least)
		for k := range p {
			if math.Abs(p[k]-float64(want[n][k])) > 1e-3 || math.Abs(least[k]-float64(wantLeast[n][k])) > 1e-3 {
				t.Errorf("picture %d, %s: %.4f and %.4f, taught %.4f and %.4f", n, r.Media[k].Name, p[k], least[k], want[n][k], wantLeast[n][k])
			}
		}
	}
	if len(vecs) != 6 {
		t.Errorf("%d pictures, want one a class", len(vecs))
	}
}

// A tag deleted leaves its class's share where it is: its pictures do not
// become the next medium's.
func TestTrainedRuleKeepsTheShareOfAMediumWithoutATag(t *testing.T) {
	r := sharedRule(t)
	vecs, want, _ := answers(t, r)
	p := make([]float64, 1)
	NewSet(mediaRules(t, r, 0), anyMedium).Probabilities(vecs[5], p)
	if math.Abs(p[0]-float64(want[5][0])) > 1e-3 {
		t.Errorf("photo alone gets %.4f of an AI picture, %.4f among all", p[0], want[5][0])
	}
	if alone := Score(mediaRules(t, r, 0)[0], vecs[5]); math.Abs(alone-p[0]) > 1e-3 {
		t.Errorf("scored alone %.4f, in the set %.4f", alone, p[0])
	}
}

// around is n unit vectors around v.
func around(v []float32, n int, seed uint64) [][]float32 {
	rng, out := rand.New(rand.NewPCG(seed, 1)), make([][]float32, n)
	for i := range out {
		sum := make([]float64, len(v))
		for j, x := range v {
			sum[j] = float64(x) + rng.NormFloat64()*0.4/math.Sqrt(float64(len(v)))
		}
		out[i], _ = vectors.Normalised(sum)
	}
	return out
}

// Examples correct the trained rule where it is wrong and leave it be
// elsewhere.
func TestExamplesCorrectTheTrainedRule(t *testing.T) {
	r := sharedRule(t)
	vecs, _, _ := answers(t, r)
	render, drawing := vecs[2], vecs[1] // renders the owner calls photos
	var background [][]float32
	for i, v := range vecs {
		background = append(background, around(v, 100, uint64(i)+10)...)
	}
	rule, ok, err := Fit(t.Context(), Fitting{Tag: 1, Model: siglip}, Examples{
		Positives: around(render, 30, 1), Background: background, Trained: &TrainedClass{Rule: r, Class: 0},
	})
	if err != nil || !ok || rule.Kind != c.RuleTaught {
		t.Fatalf("%v %v %v", rule.Kind, ok, err)
	}
	before, after := make([]float64, 6), make([]float64, 6)
	rules := mediaRules(t, r, 0, 1, 2, 3, 4, 5)
	for _, x := range []struct {
		name string
		v    []float32
		more bool
	}{{"a render", around(render, 1, 99)[0], true}, {"a drawing", drawing, false}} {
		NewSet(rules, anyMedium).Probabilities(x.v, before)
		NewSet(append([]c.ClassifierRule{rule}, rules[1:]...), anyMedium).Probabilities(x.v, after)
		if x.more && after[0] < before[0]+0.3 || !x.more && after[1] < 0.8 {
			t.Errorf("%s: photo %.3f, was %.3f; illustration %.3f", x.name, after[0], before[0], after[1])
		}
	}
}

func TestTrainedRuleIsReadWithCare(t *testing.T) {
	r := sharedRule(t)
	if TrainedFor("another-model") != nil {
		t.Error("a model without a trained rule has one")
	}
	if r.Class(6) != -1 || r.Class(-1) != -1 || r.Class(5) != 5 {
		t.Error("sketch has no class of its own, AI-generated has")
	}
	for _, w := range [][]float32{nil, {0}, r.pack[:100], append([]float32{0}, r.pack[:200]...)} {
		if _, ok := partOf(c.ClassifierRule{Kind: c.RuleTrained, Weights: w}); ok {
			t.Errorf("%d numbers read as a rule", len(w))
		}
		if _, ok := partOf(c.ClassifierRule{Kind: c.RuleTaught, Weights: w}); ok {
			t.Errorf("%d numbers read as a taught rule", len(w))
		}
	}
}

func BenchmarkTrainedRule(b *testing.B) {
	r := TrainedFor(siglip)
	v := r.head.phrases[0][0]
	for b.Loop() {
		r.head.score(v)
	}
}
