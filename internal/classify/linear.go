package classify

import (
	"math"
	"slices"
	"sync"
)

// The logistic regression's settings: the L2 penalty on the weights (not
// the bias), and the rounds of Nesterov's accelerated gradient descent, until the gradient is all but zero.
const (
	lambda       = 3e-3
	linearRounds = 300
)

// example is one training vector with its fold for cross-validation and
// its sample: its class, its weight and its rivals' offset (rivalry), the
// score left for its margin.
type example struct {
	v    []float32
	fold int
	sample
}

// trainingSet is the positives and rejections at full weight and the
// background as weak negatives (for a medium, of the medium by its
// phrase's share), each class dealt into the folds in turn.
func trainingSet(ex Examples, r rivalry) []example {
	out := make([]example, 0, len(ex.Positives)+len(ex.Negatives)+len(ex.Background))
	for i, v := range ex.Positives {
		out = append(out, example{v: v, fold: i % Folds, sample: r.sample(v, 0, true)})
	}
	for i, v := range ex.Negatives {
		out = append(out, example{v: v, fold: i % Folds, sample: r.sample(v, 0, false)})
	}
	for i, v := range ex.Background {
		out = append(out, example{v: v, fold: i % Folds, sample: r.backgroundSample(v, 0)})
	}
	return out
}

// fitLinear fits the logistic regression and calibrates its margin: by
// cross-validation from CrossFrom examples, else on its own margins; for a
// medium, in its rivals' softmax.
func fitLinear(ex Examples, r rivalry) (weights []float32, bias float64, k calibration) {
	set := trainingSet(ex, r)
	weights, bias = logistic(set, len(ex.Positives[0]))
	var samples []sample
	if len(ex.Positives)+len(ex.Negatives) >= CrossFrom {
		samples = crossMargins(set, len(ex.Positives[0]))
	} else {
		samples = margins(nil, set, weights, bias)
	}
	return weights, bias, platt(samples, r.learnsPhrase())
}

// crossMargins is each example's margin under the rule fitted on the other
// folds; the folds are fitted at once.
func crossMargins(set []example, dim int) []sample {
	parts := make([][]sample, Folds)
	var wg sync.WaitGroup
	for fold := range Folds {
		wg.Go(func() {
			var train, held []example
			for _, e := range set {
				if e.fold == fold {
					held = append(held, e)
				} else {
					train = append(train, e)
				}
			}
			w, bias := logistic(train, dim)
			parts[fold] = margins(nil, held, w, bias)
		})
	}
	wg.Wait()
	return slices.Concat(parts...)
}

// margins adds each example's margin under w and bias as a sample.
func margins(out []sample, set []example, w []float32, bias float64) []sample {
	for _, e := range set {
		m := e.sample
		m.score = dot(w, e.v) + bias
		out = append(out, m)
	}
	return out
}

// logistic fits an L2-regularised logistic regression by Nesterov's
// accelerated gradient descent, the classes weighted to the same total, so
// a handful of positives is not drowned by the background.
func logistic(set []example, dim int) ([]float32, float64) {
	fw := balanced(set)
	w, prev := make([]float32, dim), make([]float32, dim)
	look := make([]float32, dim)
	grad := make([]float64, dim)
	var bias, prevBias float64
	// Every vector is a unit one, so with the bias the gradient's Lipschitz
	// constant is at most a quarter of 2, plus the penalty.
	step := 1 / (0.5 + lambda)
	for round := range linearRounds {
		mom := float64(round) / float64(round+3)
		for i := range w {
			look[i] = w[i] + float32(mom)*(w[i]-prev[i])
		}
		lookBias := bias + mom*(bias-prevBias)
		gBias := gradient(grad, set, fw, look, lookBias)
		copy(prev, w)
		prevBias = bias
		norm := 0.0
		for i := range w {
			g := grad[i] + lambda*float64(look[i])
			w[i] = look[i] - float32(step*g)
			norm += g * g
		}
		bias = lookBias - step*gBias
		if math.Sqrt(norm+gBias*gBias) < 1e-4 {
			break
		}
	}
	return w, bias
}

// classWeights are an example's weights in the fit as a positive and as
// a negative.
type classWeights struct{ pos, neg float64 }

// balanced is each example's weights in the fit: its own, split by its
// share of the positive class (a medium's background by its phrase's), and
// scaled so each class weighs a half.
func balanced(set []example) []classWeights {
	var posW, negW float64
	for _, e := range set {
		y := e.share(1)
		posW += e.weight * y
		negW += e.weight * (1 - y)
	}
	out := make([]classWeights, len(set))
	for i, e := range set {
		y := e.share(1)
		out[i] = classWeights{pos: e.weight * y / (2 * posW), neg: e.weight * (1 - y) / (2 * negW)}
	}
	return out
}

// gradient writes the weighted log loss's gradient at w and bias into grad
// and returns the bias's.
func gradient(grad []float64, set []example, fw []classWeights, w []float32, bias float64) float64 {
	clear(grad)
	gBias := 0.0
	for i, e := range set {
		d := (fw[i].pos+fw[i].neg)*sigmoid(dot(w, e.v)+bias-e.offset) - fw[i].pos
		addScaled(grad, e.v, d)
		gBias += d
	}
	return gBias
}
