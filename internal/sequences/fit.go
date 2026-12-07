package sequences

import (
	"cmp"
	"math"
	"slices"
)

// Fitting the table on the owner's answers (ADR 0061 §2, §3, board 128):
// logistic regression over the labelled pairs' features, its weights held
// near the starting table by an L2 penalty, solved by Newton's method in a
// fixed order, so the same labels give the same table. A quarter of the
// pairs, chosen by their files, is held out: the threshold Sure is the
// lowest at which the held-out pairs it links are TargetPrecision right,
// and the fitted table is used only when it does no worse than the
// starting one on them.

// The rules of the fitting.
const (
	// MinLabels is how many pairs of each answer, steps of one and not,
	// the fitting needs.
	MinLabels = 30
	// RefitAfter is how many new labelled pairs have the table fitted
	// again.
	RefitAfter = 20
	// TargetPrecision is the share of the held-out pairs a fitted Sure
	// links that must be steps of one.
	TargetPrecision = 0.95
	// penalty is the L2 penalty's weight, towards the starting table;
	// biasPenalty the bias's, small.
	penalty     = 1.0
	biasPenalty = 0.01
	// heldEvery is one pair in heldEvery held out.
	heldEvery = 4
	// newtonSteps bounds the solving; it settles in under ten.
	newtonSteps = 50
	// sureFloor and sureCeiling bound a fitted Sure.
	sureFloor, sureCeiling = 0.5, 0.99
	// candidateBelow is how far below Sure a fitted Candidate is, as the
	// starting table's.
	candidateBelow = 0.25
)

// Label is one pair the owner answered about, as the fitting reads it:
// its features, whether the two are steps of one piece of work, and a key
// that says which pairs are held out (the two files' IDs).
type Label struct {
	Features Features
	Same     bool
	Key      [2]int64
}

// FitOutcome says why a fitting kept the starting table.
type FitOutcome string

const (
	FitUsed      FitOutcome = "used"       // the fitted table is used
	FitTooFew    FitOutcome = "too_few"    // fewer than MinLabels of an answer
	FitNoSure    FitOutcome = "no_sure"    // no threshold reaches TargetPrecision on the held-out pairs
	FitNotBetter FitOutcome = "not_better" // the starting table does better on the held-out pairs
)

// Scores are how a table does on pairs: the share of those it links that
// are steps of one, and the share of the steps of one it links.
type Scores struct {
	Precision float64 `json:"precision"`
	Recall    float64 `json:"recall"`
}

// f1 is the two scores in one.
func (s Scores) f1() float64 {
	if s.Precision+s.Recall == 0 {
		return 0
	}
	return 2 * s.Precision * s.Recall / (s.Precision + s.Recall)
}

// Fitted is a fitting's result: the table to use (the start when the
// fitting lost), why, the counts, and both tables' scores on the held-out
// pairs.
type Fitted struct {
	Table    Weights
	Outcome  FitOutcome
	Yes, No  int
	Fit      Scores // the fitted table's, at its Sure
	Starting Scores // the starting table's, at its Sure
}

// Fit fits the table on the labels, starting from start.
func Fit(labels []Label, start Weights) Fitted {
	out := Fitted{Table: start}
	for _, l := range labels {
		if l.Same {
			out.Yes++
		} else {
			out.No++
		}
	}
	if out.Yes < MinLabels || out.No < MinLabels {
		out.Outcome = FitTooFew
		return out
	}
	train, held := split(labels)
	w := solve(train, start)
	sure, ok := sureFor(held, w)
	if !ok {
		out.Outcome = FitNoSure
		return out
	}
	w.Sure, w.Candidate = sure, max(sureFloor-candidateBelow, sure-candidateBelow)
	w.CoverageFloor = start.CoverageFloor
	out.Fit, out.Starting = scoresOf(held, w), scoresOf(held, start)
	if !wins(out.Fit, out.Starting) {
		out.Outcome = FitNotBetter
		return out
	}
	out.Table, out.Outcome = w, FitUsed
	return out
}

// wins says whether the fitted scores are no worse than the starting
// ones: as precise as TargetPrecision or the start, and as good in both
// together.
func wins(fit, start Scores) bool {
	return fit.Precision >= min(TargetPrecision, start.Precision) && fit.f1() >= start.f1()
}

// split puts one pair in heldEvery aside, by the order of their files, so
// the split does not depend on the order the labels come in.
func split(labels []Label) (train, held []Label) {
	sorted := slices.SortedFunc(slices.Values(labels), func(a, b Label) int {
		return cmp.Or(cmp.Compare(a.Key[0], b.Key[0]), cmp.Compare(a.Key[1], b.Key[1]))
	})
	for i, l := range sorted {
		if i%heldEvery == heldEvery-1 {
			held = append(held, l)
		} else {
			train = append(train, l)
		}
	}
	return train, held
}

// dims is the bias and each feature's weight.
const dims = int(featureCount) + 1

// vec is a label's features with a leading 1 for the bias.
func vec(f Features) [dims]float64 {
	var x [dims]float64
	x[0] = 1
	copy(x[1:], f[:])
	return x
}

// solve is the weights that fit the labels best, each held near start's
// by the penalty (the bias a little), by Newton's method.
func solve(labels []Label, start Weights) Weights {
	var theta, prior [dims]float64
	theta[0], prior[0] = start.Bias, start.Bias
	copy(theta[1:], start.W[:])
	copy(prior[1:], start.W[:])
	for range newtonSteps {
		grad, hess := gradient(labels, theta, prior)
		d, ok := solveLinear(hess, grad)
		if !ok {
			break
		}
		next, moved := descend(labels, theta, prior, d)
		theta = next
		if moved < 1e-9 {
			break
		}
	}
	w := start
	w.Bias = theta[0]
	copy(w.W[:], theta[1:])
	return w
}

// descend takes Newton's step d from theta, halved until the loss does not
// rise, and says how far it moved; far from the answer a whole step can
// overshoot.
func descend(labels []Label, theta, prior, d [dims]float64) ([dims]float64, float64) {
	before := loss(labels, theta, prior)
	for t := 1.0; t > 1e-6; t /= 2 {
		var next [dims]float64
		moved := 0.0
		for i := range theta {
			next[i] = theta[i] - t*d[i]
			moved = max(moved, math.Abs(t*d[i]))
		}
		if loss(labels, next, prior) <= before {
			return next, moved
		}
	}
	return theta, 0
}

// loss is the labels' log loss at theta with the penalty.
func loss(labels []Label, theta, prior [dims]float64) float64 {
	sum := 0.0
	for _, l := range labels {
		x := vec(l.Features)
		z := 0.0
		for i := range x {
			z += theta[i] * x[i]
		}
		if !l.Same {
			z = -z
		}
		sum += softplus(-z)
	}
	for i := range theta {
		sum += penaltyOf(i) / 2 * (theta[i] - prior[i]) * (theta[i] - prior[i])
	}
	return sum
}

// softplus is log(1 + e^x) without overflow.
func softplus(x float64) float64 {
	if x > 30 {
		return x
	}
	return math.Log1p(math.Exp(x))
}

// penaltyOf is the penalty on a weight: the bias is held only a little.
func penaltyOf(i int) float64 {
	if i == 0 {
		return biasPenalty
	}
	return penalty
}

// gradient is the penalised loss's gradient and Hessian at theta.
func gradient(labels []Label, theta, prior [dims]float64) ([dims]float64, [dims][dims]float64) {
	var g [dims]float64
	var h [dims][dims]float64
	for _, l := range labels {
		x := vec(l.Features)
		z := 0.0
		for i := range x {
			z += theta[i] * x[i]
		}
		p := 1 / (1 + math.Exp(-z))
		y := 0.0
		if l.Same {
			y = 1
		}
		for i := range x {
			g[i] += (p - y) * x[i]
			for j := range x {
				h[i][j] += p * (1 - p) * x[i] * x[j]
			}
		}
	}
	for i := range dims {
		g[i] += penaltyOf(i) * (theta[i] - prior[i])
		h[i][i] += penaltyOf(i)
	}
	return g, h
}

// solveLinear solves a·x = b by Gaussian elimination with partial
// pivoting; ok is false for a singular a.
func solveLinear(a [dims][dims]float64, b [dims]float64) (x [dims]float64, ok bool) {
	for col := range dims {
		pivot := col
		for r := col + 1; r < dims; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[pivot][col]) {
				pivot = r
			}
		}
		if math.Abs(a[pivot][col]) < 1e-12 {
			return x, false
		}
		a[col], a[pivot] = a[pivot], a[col]
		b[col], b[pivot] = b[pivot], b[col]
		for r := col + 1; r < dims; r++ {
			f := a[r][col] / a[col][col]
			for k := col; k < dims; k++ {
				a[r][k] -= f * a[col][k]
			}
			b[r] -= f * b[col]
		}
	}
	for r := dims - 1; r >= 0; r-- {
		s := b[r]
		for k := r + 1; k < dims; k++ {
			s -= a[r][k] * x[k]
		}
		x[r] = s / a[r][r]
	}
	return x, true
}

// sureFor is the lowest confidence, among the held-out pairs' own, at
// which those linked are TargetPrecision steps of one, within the bounds.
func sureFor(held []Label, w Weights) (float64, bool) {
	ps := make([]float64, len(held))
	for i, l := range held {
		ps[i] = w.Score(l.Features)
	}
	for _, t := range slices.Sorted(slices.Values(ps)) {
		t = min(sureCeiling, max(sureFloor, t))
		if s := scoreAt(held, w, t); s.Recall > 0 && s.Precision >= TargetPrecision {
			return t, true
		}
	}
	return 0, false
}

// scoresOf is how the table does on the pairs at its Sure.
func scoresOf(labels []Label, w Weights) Scores { return scoreAt(labels, w, w.Sure) }

// scoreAt is how the table does on the pairs at a threshold.
func scoreAt(labels []Label, w Weights, sure float64) Scores {
	var linked, right, same int
	for _, l := range labels {
		on := w.Score(l.Features) >= sure
		if on {
			linked++
		}
		if l.Same {
			same++
			if on {
				right++
			}
		}
	}
	var s Scores
	if linked > 0 {
		s.Precision = float64(right) / float64(linked)
	}
	if same > 0 {
		s.Recall = float64(right) / float64(same)
	}
	return s
}

// LabelOf is a recorded pair as the fitting reads it; ok is false for one
// recorded by other rules (another RulesVersion) or one the hard rules
// decide whatever the weights: a copy, or a generic stem with no post.
func LabelOf(r PairRecord, same bool, a, b int64) (Label, bool) {
	if r.Version != RulesVersion || len(r.Features) != int(featureCount) {
		return Label{}, false
	}
	var f Features
	copy(f[:], r.Features)
	if r.Copy || (r.Generic && f[FeaturePost] == 0) {
		return Label{}, false
	}
	return Label{Features: f, Same: same, Key: [2]int64{min(a, b), max(a, b)}}, true
}
