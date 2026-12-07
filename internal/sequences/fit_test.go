package sequences

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

// synthetic are labelled pairs drawn from a table: each pair's features
// at random, the answer whether the table links it, a share of the
// answers turned the other way.
func synthetic(n int, truth Weights, noise float64, seed uint64) []Label {
	r := rand.New(rand.NewPCG(seed, 1))
	out := make([]Label, 0, n)
	for i := range n {
		var f Features
		for k := range f {
			if r.Float64() < 0.4 {
				f[k] = r.Float64()
			}
		}
		same := truth.Score(f) >= 0.5
		if r.Float64() < noise {
			same = !same
		}
		out = append(out, Label{Features: f, Same: same, Key: [2]int64{int64(i), int64(i + n)}})
	}
	return out
}

// balanced keeps n of each answer.
func balanced(labels []Label, n int) []Label {
	var yes, no []Label
	for _, l := range labels {
		if l.Same && len(yes) < n {
			yes = append(yes, l)
		}
		if !l.Same && len(no) < n {
			no = append(no, l)
		}
	}
	return append(yes, no...)
}

// truthTable is the owner's labels' own table: the palette and the layout
// count far more than the starting table says, the names less.
var truthTable = func() Weights {
	w := Default
	w.W = Features{}
	w.W[FeaturePalette], w.W[FeatureLayout], w.W[FeatureStem] = 8, 6, 1
	w.Bias = -3
	return w
}()

func TestTooFewLabelsKeepTheStartingTable(t *testing.T) {
	labels := balanced(synthetic(400, truthTable, 0, 1), MinLabels-1)
	got := Fit(labels, Default)
	if got.Outcome != FitTooFew || got.Table != Default {
		t.Fatalf("with %d yes and %d no: %s; want the starting table", got.Yes, got.No, got.Outcome)
	}
}

func TestFittingLearnsTheLabelsTable(t *testing.T) {
	labels := balanced(synthetic(2000, truthTable, 0, 2), 200)
	got := Fit(labels, Default)
	if got.Outcome != FitUsed {
		t.Fatalf("outcome %s, fit %+v, start %+v; want the fitted table used", got.Outcome, got.Fit, got.Starting)
	}
	if got.Fit.Precision < TargetPrecision {
		t.Errorf("held-out precision %.2f; want at least %.2f", got.Fit.Precision, TargetPrecision)
	}
	if got.Table.W[FeaturePalette] <= Default.W[FeaturePalette] || got.Table.W[FeatureLayout] <= Default.W[FeatureLayout] {
		t.Errorf("palette %.2f, layout %.2f; want both above the starting table's", got.Table.W[FeaturePalette], got.Table.W[FeatureLayout])
	}
	if got.Table.Sure < sureFloor || got.Table.Sure > sureCeiling || got.Table.Candidate >= got.Table.Sure {
		t.Errorf("sure %.2f, candidate %.2f; want the sure in bounds and the candidate below it", got.Table.Sure, got.Table.Candidate)
	}
	if got.Table.Hash() == Default.Hash() {
		t.Error("the fitted table hashes as the starting one; the folders would not be looked at again")
	}
}

func TestFittingIsDeterministic(t *testing.T) {
	labels := balanced(synthetic(2000, truthTable, 0.02, 3), 120)
	first := Fit(labels, Default)
	reversed := make([]Label, len(labels))
	for i, l := range labels {
		reversed[len(labels)-1-i] = l
	}
	if again := Fit(reversed, Default); !reflect.DeepEqual(first, again) {
		t.Errorf("fitted twice, in another order: %+v and %+v", first.Table, again.Table)
	}
}

func TestNoiseKeepsTheStartingTable(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 1))
	labels := synthetic(200, truthTable, 0, 4)
	for i := range labels {
		labels[i].Same = r.IntN(2) == 0 // answers that say nothing of the features
	}
	got := Fit(labels, Default)
	if got.Outcome == FitUsed || got.Table != Default {
		t.Errorf("answers at random: %s; want the starting table kept", got.Outcome)
	}
}

func TestAFitNeverWorseThanTheStart(t *testing.T) {
	cases := []struct {
		fit, start Scores
		want       bool
	}{
		{Scores{0.96, 0.8}, Scores{1, 0.5}, true},
		{Scores{0.96, 0.4}, Scores{1, 0.5}, false},   // less found, less precise
		{Scores{0.9, 0.9}, Scores{0.97, 0.5}, false}, // below the target and the start
		{Scores{0.9, 0.9}, Scores{0.8, 0.5}, true},   // below the target, as precise as the start
	}
	for _, tc := range cases {
		if got := wins(tc.fit, tc.start); got != tc.want {
			t.Errorf("fit %+v against %+v: %v; want %v", tc.fit, tc.start, got, tc.want)
		}
	}
}

func TestLabelsOfOtherRulesOrHardRulesAreLeftOut(t *testing.T) {
	ok := PairRecord{Version: RulesVersion, Features: make([]float64, featureCount)}
	if _, used := LabelOf(ok, true, 2, 1); !used {
		t.Error("a pair of these rules left out")
	}
	old := ok
	old.Version = RulesVersion - 1
	copied := ok
	copied.Copy = true
	generic := ok
	generic.Generic = true
	for name, r := range map[string]PairRecord{"older rules": old, "a copy": copied, "a generic stem": generic} {
		if _, used := LabelOf(r, true, 1, 2); used {
			t.Errorf("%s used", name)
		}
	}
	if l, _ := LabelOf(ok, false, 9, 3); l.Key != [2]int64{3, 9} {
		t.Errorf("key %v; want the files in order", l.Key)
	}
}
