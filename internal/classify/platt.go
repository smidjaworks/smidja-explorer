package classify

import "math"

// sample is one score of a rule on an example, with its class and weight:
// what Platt scaling is fitted on. offset is taken from its logit: the
// rivals' log-sum-exp for a medium's rule (rivalry), 0 for another.
type sample struct {
	score  float64
	pos    bool
	weight float64
	offset float64
}

// plattRounds bounds Newton's method; it settles in a handful.
const plattRounds = 100

// platt fits A and B so that sigmoid(A×score + B − offset) is the
// probability of the positive class (Platt 1999, with the targets of Lin, Lin and Weng
// 2007): the classes' targets are pulled in from 1 and 0 by their weights,
// so separable examples give a finite slope.
func platt(samples []sample) (a, b float64) {
	var posW, negW float64
	for _, s := range samples {
		if s.pos {
			posW += s.weight
		} else {
			negW += s.weight
		}
	}
	hi, lo := (posW+1)/(posW+2), 1/(negW+2)
	target := func(s sample) float64 {
		if s.pos {
			return hi
		}
		return lo
	}
	a, b = 0, math.Log((posW+1)/(negW+1))+meanOffset(samples)
	loss := plattLoss(samples, target, a, b)
	for range plattRounds {
		da, db, ok := newtonStep(samples, target, a, b)
		if !ok {
			break
		}
		next, settled := lineSearch(samples, target, a, b, da, db, loss)
		a, b, loss = next[0], next[1], next[2]
		if settled {
			break
		}
	}
	return a, b
}

// meanOffset is the samples' weighted mean offset, where b starts from.
func meanOffset(samples []sample) float64 {
	sum, w := 0.0, 0.0
	for _, s := range samples {
		sum += s.weight * s.offset
		w += s.weight
	}
	if w == 0 {
		return 0
	}
	return sum / w
}

// plattLoss is the weighted cross-entropy of the fit at a, b.
func plattLoss(samples []sample, target func(sample) float64, a, b float64) float64 {
	loss := 0.0
	for _, s := range samples {
		z := a*s.score + b - s.offset
		// log(1+e^z) - t×z, written so neither end overflows.
		loss += s.weight * (softplus(z) - target(s)*z)
	}
	return loss
}

// softplus is log(1 + e^z).
func softplus(z float64) float64 {
	if z > 0 {
		return z + math.Log1p(math.Exp(-z))
	}
	return math.Log1p(math.Exp(z))
}

// newtonStep is Newton's direction for a and b, the Hessian held a little
// off singular; ok is false once the gradient is all but zero.
func newtonStep(samples []sample, target func(sample) float64, a, b float64) (da, db float64, ok bool) {
	const sigma = 1e-12
	h11, h22, h21, g1, g2 := sigma, sigma, 0.0, 0.0, 0.0
	for _, s := range samples {
		p := sigmoid(a*s.score + b - s.offset)
		d1 := s.weight * (p - target(s))
		d2 := s.weight * p * (1 - p)
		h11 += s.score * s.score * d2
		h22 += d2
		h21 += s.score * d2
		g1 += s.score * d1
		g2 += d1
	}
	if math.Abs(g1) < 1e-9 && math.Abs(g2) < 1e-9 {
		return 0, 0, false
	}
	det := h11*h22 - h21*h21
	if det == 0 {
		return 0, 0, false
	}
	return -(h22*g1 - h21*g2) / det, -(-h21*g1 + h11*g2) / det, true
}

// lineSearch halves the step until the loss falls; next is a, b and the
// loss, settled true when no step helps.
func lineSearch(samples []sample, target func(sample) float64, a, b, da, db, loss float64) (next [3]float64, settled bool) {
	for step := 1.0; step >= 1e-10; step /= 2 {
		na, nb := a+step*da, b+step*db
		if l := plattLoss(samples, target, na, nb); l < loss-1e-12 {
			return [3]float64{na, nb, l}, false
		}
	}
	return [3]float64{a, b, loss}, true
}
