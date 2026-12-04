package classify

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

func TestEstimateIsTheModelsOwnSigmoidOfTheCosine(t *testing.T) {
	s := Scale{Logit: 109.855, Bias: -15.93}
	if got := s.Estimate(0.1); got > 0.01 {
		t.Errorf("a weak cosine gives %v", got)
	}
	if got := s.Estimate(0.2); got < 0.99 {
		t.Errorf("a strong cosine gives %v", got)
	}
	if got := s.Estimate(0.145); got < 0.4 || got > 0.6 {
		t.Errorf("the cosine at the bias's balance gives %v", got)
	}
	if got := (Scale{}).Estimate(0.3); got != 0.3 || (Scale{}).Estimate(-0.2) != 0 {
		t.Errorf("without a calibration, the cosine from 0 to 1: %v", got)
	}
}

func randomUnit(rng *rand.Rand, dim int) []float32 {
	v := make([]float64, dim)
	for i := range v {
		v[i] = rng.NormFloat64()
	}
	u, _ := vectors.Normalised(v)
	return u
}

func units(rng *rand.Rand, n, dim int) [][]float32 {
	out := make([][]float32, n)
	for i := range out {
		out[i] = randomUnit(rng, dim)
	}
	return out
}

// The rule's kind follows the counts of ADR 0044 and 0047 §8.
func TestTheRuleFollowsTheCounts(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	phrase := randomUnit(rng, 16)
	cases := []struct {
		pos, neg int
		phrase   bool
		want     c.RuleKind
	}{
		{0, 0, false, ""},
		{4, 9, false, ""},
		{4, 0, true, c.RulePhrase},
		{5, 0, true, c.RuleCentroid},
		{5, 4, false, c.RuleCentroid},
		{5, 5, false, c.RuleLinear},
		{30, 5, false, c.RuleCentroid}, // fewer than a fifth as many negatives
		{25, 5, false, c.RuleLinear},
	}
	for _, tc := range cases {
		ex := Examples{Positives: units(rng, tc.pos, 16), Negatives: units(rng, tc.neg, 16), Background: units(rng, 50, 16)}
		if tc.phrase {
			ex.Phrase = phrase
		}
		rule, ok := fit(Fitting{Tag: 3, Model: "m", Scale: Scale{Logit: 100, Bias: -10}}, ex)
		if ok != (tc.want != "") || rule.Kind != tc.want {
			t.Errorf("%d positives, %d negatives, phrase %v: %q %v, want %q", tc.pos, tc.neg, tc.phrase, rule.Kind, ok, tc.want)
		}
		if ok && (rule.Positives != tc.pos || rule.Negatives != tc.neg || rule.Version != Version || rule.Tag != 3) {
			t.Errorf("rule %+v", rule)
		}
	}
}

// A phrase rule is the model's own sigmoid of the cosine.
func TestAPhraseRuleIsTheModelsSigmoid(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	phrase := randomUnit(rng, 32)
	rule, _ := fit(Fitting{Tag: 1, Model: "m", Scale: Scale{Logit: 100, Bias: -10}}, Examples{Phrase: phrase})
	v := randomUnit(rng, 32)
	if got, want := Score(rule, v), sigmoid(100*dot(phrase, v)-10); got != want {
		t.Errorf("score %v, want %v", got, want)
	}
	if Score(rule, phrase) < 0.99 {
		t.Errorf("the phrase itself scores %v", Score(rule, phrase))
	}
}

// Platt scaling puts the positives above a half and the negatives below.
func TestPlattSeparates(t *testing.T) {
	var s []sample
	for i := range 10 {
		s = append(s, sample{score: 0.7 + float64(i)*0.01, pos: true, weight: 1})
	}
	for i := range 1000 {
		s = append(s, sample{score: 0.1 + float64(i%20)*0.01, weight: 0.5})
	}
	k := platt(s, false)
	a, b := k.a, k.b
	if p := sigmoid(a*0.7 + b); p < 0.5 {
		t.Errorf("a positive at %v", p)
	}
	if p := sigmoid(a*0.29 + b); p > 0.05 {
		t.Errorf("a negative at %v", p)
	}
}

func TestEvidenceModels(t *testing.T) {
	if got := EvidenceModel(c.RulePhrase, "siglip2-so400m-16-384-v1"); got != "phrase:siglip2-so400m-16-384-v1" {
		t.Errorf("model %q", got)
	}
	kind, emb, ok := ParseEvidenceModel("linear:siglip:v1")
	if !ok || kind != c.RuleLinear || emb != "siglip:v1" {
		t.Errorf("parsed %q %q %v", kind, emb, ok)
	}
	for _, bad := range []string{"", "phrase", "phrase:", "pixai:x"} {
		if _, _, ok := ParseEvidenceModel(bad); ok {
			t.Errorf("%q parsed", bad)
		}
	}
	trusts := Trusts("e")
	if len(trusts) != 3 || trusts[0].Trust != PhraseTrust || trusts[1].Trust != ExampleTrust || trusts[2].Model != "linear:e" {
		t.Errorf("trusts %+v", trusts)
	}
}

func scoresOf(t *testing.T, e c.Evidence) c.TagScores {
	t.Helper()
	var ts c.TagScores
	if err := json.Unmarshal(e.Payload, &ts); err != nil {
		t.Fatal(err)
	}
	return ts
}

// Update takes the scored tags out of the stored rows and puts the hits
// in, a row per kind; a row left empty goes, an unchanged one stays.
func TestUpdateRewritesOnlyTheScoredTags(t *testing.T) {
	have := []c.Evidence{
		row(5, "phrase:e", map[c.TagID]uint16{1: 400, 2: 350}),
		row(5, "centroid:e", map[c.TagID]uint16{3: 700}),
		{File: 5, Producer: c.ProducerTagger, Model: "pixai"},
	}
	hits := []Hit{{Tag: 2, Kind: c.RuleLinear, P: 0.8123}}
	rw := Update(have, 5, "e", hits, func(tag c.TagID) bool { return tag == 2 || tag == 3 })
	if !reflect.DeepEqual(rw.Drop, []string{"centroid:e"}) || len(rw.Put) != 2 {
		t.Fatalf("rewrite %+v", rw)
	}
	if ts := scoresOf(t, rw.Put[0]); rw.Put[0].Model != "phrase:e" || !reflect.DeepEqual(ts, c.TagScores{Tags: []c.TagID{1}, Scores: []uint16{400}}) {
		t.Errorf("phrase row %s %+v", rw.Put[0].Model, ts)
	}
	if ts := scoresOf(t, rw.Put[1]); rw.Put[1].Model != "linear:e" || !reflect.DeepEqual(ts, c.TagScores{Tags: []c.TagID{2}, Scores: []uint16{812}}) {
		t.Errorf("linear row %s %+v", rw.Put[1].Model, ts)
	}
	if rw.Put[1].Producer != c.ProducerClassifier || rw.Put[1].Kind != c.EvidenceTagScores {
		t.Errorf("row %+v", rw.Put[1])
	}
	same := Update(have, 5, "e", []Hit{{Tag: 3, Kind: c.RuleCentroid, P: 0.7}}, func(tag c.TagID) bool { return tag == 3 })
	if !same.Empty() {
		t.Errorf("an unchanged score rewrote %+v", same)
	}
	all := Update(have, 5, "e", nil, nil)
	if len(all.Put) != 0 || len(all.Drop) != 2 {
		t.Errorf("every tag scored again with no hits: %+v", all)
	}
}

func TestChangedFiles(t *testing.T) {
	before := map[c.FileID][]Hit{1: {{Tag: 1, P: 0.6}}, 2: {{Tag: 1, P: 0.6}}, 3: {{Tag: 1, P: 0.6}}}
	after := map[c.FileID][]Hit{1: {{Tag: 1, P: 0.61}}, 2: {{Tag: 1, P: 0.7}}, 4: {{Tag: 1, P: 0.6}}}
	if got := Changed(before, after); !slices.Equal(got, []c.FileID{2, 3, 4}) {
		t.Errorf("changed %v", got)
	}
}

func TestBackgroundIsSeededAndSkips(t *testing.T) {
	skip := func(i int) bool { return i%2 == 0 }
	a, b := Background(1000, 50, skip, 9), Background(1000, 50, skip, 9)
	if !slices.Equal(a, b) || len(a) != 50 {
		t.Fatalf("%v and %v", a, b)
	}
	for _, i := range a {
		if skip(i) {
			t.Errorf("%d picked", i)
		}
	}
	if got := Background(10, 50, nil, 1); len(got) != 10 {
		t.Errorf("%d of 10", len(got))
	}
}

func TestRankIsNearestFirst(t *testing.T) {
	q := []float32{1, 0}
	views := Given(map[c.FileID][]c.ViewVector{
		1: {{Vec: []float32{0, 1}}},
		2: {{Vec: []float32{0.6, 0.8}}, {Vec: []float32{1, 0}}}, // its best view counts
		3: {{Vec: []float32{0.8, 0.6}}},
	})
	got := rank(views, q, 2)
	if len(got) != 2 || got[0].File != 2 || got[1].File != 3 {
		t.Errorf("ranked %+v", got)
	}
}

func TestRankRuleIsMostProbableFirst(t *testing.T) {
	r := c.ClassifierRule{Kind: c.RuleCentroid, Weights: []float32{1, 0}, CalibA: 10, CalibB: -5}
	views := Given(map[c.FileID][]c.ViewVector{
		1: {{Vec: []float32{0, 1}}},
		2: {{Vec: []float32{0.6, 0.8}}, {Vec: []float32{1, 0}}},
		3: {{Vec: []float32{0.8, 0.6}}},
	})
	got := rankRule(views, r, 2)
	if len(got) != 2 || got[0].File != 2 || got[1].File != 3 {
		t.Fatalf("ranked %+v", got)
	}
	if got[0].Cosine <= got[1].Cosine || got[0].Cosine > 1 || got[1].Cosine < 0 {
		t.Errorf("the scores are not probabilities, best first: %+v", got)
	}
	if rankRule(views, r, 0) != nil {
		t.Error("none asked for")
	}
}

// "Find images for this tag" for a medium ranks by its share of the
// media's softmax. Two close media's phrase rules each give the other's
// images nearly 1 alone; by share each medium's own images come first, at
// the probability its evidence is written at.
func TestRankShareRanksAMediumByItsShare(t *testing.T) {
	a := c.ClassifierRule{Tag: 1, Kind: c.RulePhrase, Weights: []float32{1, 0}, CalibA: 100, CalibB: -10}
	b := c.ClassifierRule{Tag: 2, Kind: c.RulePhrase, Weights: []float32{0.98, 0.199}, CalibA: 100, CalibB: -10}
	views := Given(map[c.FileID][]c.ViewVector{
		1: {{Vec: []float32{0.92, 0.39}}},  // b's: nearer b, still near a
		2: {{Vec: []float32{0.995, -0.1}}}, // a's
		3: {{Vec: []float32{0.97, 0.24}}},  // b's
	})
	if alone := rankRule(views, a, 3); alone[0].File == 2 || alone[2].Cosine < 0.99 {
		t.Fatalf("a's rule alone should give every image nearly 1 and not put its own first: %+v", alone)
	}
	set := NewSet([]c.ClassifierRule{a, b}, func(c.TagID) bool { return true })
	got := rankShare(views, set, 1, 3)
	if len(got) != 3 || got[0].File != 2 {
		t.Fatalf("a ranked by its share %+v", got)
	}
	p := make([]float64, 2)
	set.Probabilities([]float32{0.995, -0.1}, p)
	if math.Abs(got[0].Cosine-p[0]) > 1e-12 || got[2].Cosine > 0.5 {
		t.Errorf("shares %+v, a's share on its image %v", got, p[0])
	}
	if mine := rankShare(views, set, 2, 3); mine[0].File == 2 || mine[2].File != 2 {
		t.Errorf("b ranked by its share %+v", mine)
	}
	if rankShare(views, set, 9, 3) != nil {
		t.Error("a tag not in the set was ranked")
	}
}

// Platt scaling fits around each sample's offset: offsetting every sample
// alike moves B by as much and leaves A.
func TestPlattFitsAroundTheOffset(t *testing.T) {
	var plain, offset []sample
	for i := range 40 {
		s := sample{score: float64(i%20) * 0.05, pos: i%20 > 12, weight: 1}
		plain = append(plain, s)
		s.offset = 3
		offset = append(offset, s)
	}
	k, ko := platt(plain, false), platt(offset, false)
	a, b, oa, ob := k.a, k.b, ko.a, ko.b
	if math.Abs(oa-a) > 1e-6 || math.Abs(ob-b-3) > 1e-6 {
		t.Errorf("offset by 3: A %v B %v, plain A %v B %v", oa, ob, a, b)
	}
}

// A medium's example rule keeps its phrase: its logit is the phrase's, at
// the weight Platt scaling learned, plus the examples', one linear
// function of the vector.
func TestAMediumsRuleFoldsInItsPhrase(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	scale := Fitting{Model: "m", Scale: Scale{Logit: 100, Bias: -10}}
	var phrases []c.ClassifierRule
	for tag := range c.TagID(3) {
		scale.Tag = tag + 1
		rule, _ := fit(scale, Examples{Phrase: randomUnit(rng, 16)})
		phrases = append(phrases, rule)
	}
	r := newRivalry(1, phrases)
	ex := Examples{Positives: units(rng, 6, 16), Background: units(rng, 50, 16)}
	weights, k := fitCentroid(ex, r)
	alone := c.ClassifierRule{Weights: weights, CalibA: k.a, CalibB: k.b}
	folded := r.fold(alone, k.w)
	for _, v := range units(rng, 5, 16) {
		if got, want := Logit(folded, v), Logit(alone, v)+k.w*Logit(phrases[0], v); math.Abs(got-want) > 1e-4 {
			t.Errorf("folded logit %v, want %v", got, want)
		}
	}
	scale.Tag = 1
	rule, _ := fit(scale, Examples{Positives: ex.Positives, Background: ex.Background, Rivals: phrases})
	if rule.Kind != c.RuleCentroid || rule.CalibA != 1 || rule.Bias != 0 {
		t.Errorf("the medium's rule %+v", rule)
	}
}

// The media share one softmax, whatever their rules' kinds; a medium alone
// has its own sigmoid, and a tag that is not a medium scores alone.
func TestTheMediaShareOneSoftmax(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	rules := []c.ClassifierRule{
		{Tag: 1, Kind: c.RulePhrase, Weights: randomUnit(rng, 8), CalibA: 50, CalibB: -5},
		{Tag: 2, Kind: c.RuleCentroid, Weights: randomUnit(rng, 8), CalibA: 7, CalibB: 1},
		{Tag: 3, Kind: c.RuleLinear, Weights: randomUnit(rng, 8), CalibA: 2},
	}
	media := func(tag c.TagID) bool { return tag < 3 }
	v := randomUnit(rng, 8)
	p := make([]float64, 3)
	NewSet(rules, media).Probabilities(v, p)
	e1, e2 := math.Exp(Logit(rules[0], v)), math.Exp(Logit(rules[1], v))
	if math.Abs(p[0]-e1/(e1+e2)) > 1e-12 || math.Abs(p[0]+p[1]-1) > 1e-12 || p[2] != Score(rules[2], v) {
		t.Errorf("probabilities %v", p)
	}
	NewSet(rules[1:], media).Probabilities(v, p[:2])
	if p[0] != Score(rules[1], v) {
		t.Errorf("a medium alone at %v, its sigmoid %v", p[0], Score(rules[1], v))
	}
}
