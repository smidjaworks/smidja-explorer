package classify

import "math"

// sample is one score of a rule on an example, with its class and weight:
// what Platt scaling is fitted on. offset is taken from its logit: the
// rivals' log-sum-exp less the medium's own phrase logit for a medium's
// rule (rivalry), 0 for another. phrase is that own phrase logit, 0 when
// there is none: the part of the offset whose weight is learned. A soft
// sample is a medium's background vector, of the medium by the phrases'
// share on it (share).
type sample struct {
	score  float64
	pos    bool
	soft   bool
	weight float64
	offset float64
	phrase float64
}

// share is the sample's chance of being of the positive class with the
// medium's own phrase at weight w: the phrases' share of the medium for a
// soft sample, 1 or 0 for another.
func (s sample) share(w float64) float64 {
	switch {
	case s.soft:
		return sigmoid((w-1)*s.phrase - s.offset)
	case s.pos:
		return 1
	}
	return 0
}

// calibration is what Platt scaling fits: the logit A×score + B − offset,
// with the medium's own phrase in it at weight W (ADR 0044, 0047 §8): 1
// keeps the phrase as the model gives it, less lets the examples count for
// more.
type calibration struct {
	a, b, w float64
}

// logit is a sample's logit under the calibration.
func (k calibration) logit(s sample) float64 {
	return k.a*s.score + k.b + (k.w-1)*s.phrase - s.offset
}

// phraseWeights are the weights a medium's own phrase may get next to its
// examples, 1 among them. Below a quarter the phrase no longer splits the
// background, and the rule loses what the library's share of the medium
// tells it (classtest).
var phraseWeights = []float64{0.25, 0.5, 0.75, 1, 1.25, 1.5, 2}

// platt fits the calibration (Platt 1999, with the targets of Lin, Lin and
// Weng 2007): A and B so that the sigmoid of its logit is the probability
// of the positive class, the classes' targets pulled in from 1 and 0 by
// their weights, so separable examples give a finite slope.
//
// With learnPhrase, the weight of the medium's own phrase is learned too:
// A and B are fitted at each of phraseWeights, the background's shares
// taken at it, and the weight kept is the one whose fit best predicts the
// owner's examples with the background as weak negatives (examplesLoss);
// 1 unless another is better. The background's shares come from the phrase,
// so they agree with it at any weight; only the examples can tell what the
// phrase is worth. A noisy description then holds back less of what the
// examples teach.
func platt(samples []sample, learnPhrase bool) calibration {
	k := plattAt(samples, 1)
	if !learnPhrase {
		return k
	}
	best := examplesLoss(samples, k)
	for _, w := range phraseWeights {
		if w == 1 {
			continue
		}
		next := plattAt(samples, w)
		if loss := examplesLoss(samples, next); loss < best {
			k, best = next, loss
		}
	}
	return k
}

// examplesLoss is the log loss of the calibration on the owner's examples
// against the background as weak negatives, each side weighing a half.
func examplesLoss(samples []sample, k calibration) float64 {
	var pos, neg, posW, negW float64
	for _, s := range samples {
		z := k.logit(s)
		if s.pos && !s.soft {
			pos += s.weight * (softplus(z) - z)
			posW += s.weight
		} else {
			neg += s.weight * softplus(z)
			negW += s.weight
		}
	}
	return pos/max(posW, 1) + neg/max(negW, 1)
}

// plattRounds bounds Newton's method; it settles in a handful.
const plattRounds = 100

// plattProblem is one Platt fit: the samples with their targets.
type plattProblem struct {
	samples []sample
	targets []float64
}

// plattAt fits A and B with the phrase at weight w, the background's
// shares taken at it.
func plattAt(samples []sample, w float64) calibration {
	p, prior := newPlattProblem(samples, w)
	k := calibration{b: prior, w: w}
	loss := p.loss(k)
	for range plattRounds {
		da, db, ok := p.newtonStep(k)
		if !ok {
			break
		}
		var settled bool
		k, loss, settled = p.lineSearch(k, da, db, loss)
		if settled {
			break
		}
	}
	return k
}

// newPlattProblem is the samples with their targets, each class's pulled
// in by its weight and a soft sample's the mix of the two by its share,
// and where B starts: the classes' log odds plus the samples' weighted
// mean offset, less the phrase's part at w.
func newPlattProblem(samples []sample, w float64) (plattProblem, float64) {
	var posW, negW, offsets float64
	shares := make([]float64, len(samples))
	for i, s := range samples {
		shares[i] = s.share(w)
		posW += s.weight * shares[i]
		negW += s.weight * (1 - shares[i])
		offsets += s.weight * (s.offset - (w-1)*s.phrase)
	}
	hi, lo := (posW+1)/(posW+2), 1/(negW+2)
	targets := make([]float64, len(samples))
	for i, q := range shares {
		targets[i] = q*hi + (1-q)*lo
	}
	prior := math.Log((posW + 1) / (negW + 1))
	if posW+negW > 0 {
		prior += offsets / (posW + negW)
	}
	return plattProblem{samples: samples, targets: targets}, prior
}

// loss is the weighted cross-entropy of the fit.
func (p plattProblem) loss(k calibration) float64 {
	loss := 0.0
	for i, s := range p.samples {
		z := k.logit(s)
		// log(1+e^z) - t×z, written so neither end overflows.
		loss += s.weight * (softplus(z) - p.targets[i]*z)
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

// newtonStep is Newton's direction for A and B, the Hessian held a little
// off singular; ok is false once the gradient is all but zero.
func (p plattProblem) newtonStep(k calibration) (da, db float64, ok bool) {
	const sigma = 1e-12
	h11, h22, h21, g1, g2 := sigma, sigma, 0.0, 0.0, 0.0
	for i, s := range p.samples {
		q := sigmoid(k.logit(s))
		d1 := s.weight * (q - p.targets[i])
		d2 := s.weight * q * (1 - q)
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

// lineSearch halves the step until the loss falls; it returns the fit and
// its loss after, settled true when no step helps.
func (p plattProblem) lineSearch(k calibration, da, db, loss float64) (calibration, float64, bool) {
	for step := 1.0; step >= 1e-10; step /= 2 {
		next := k
		next.a, next.b = k.a+step*da, k.b+step*db
		if l := p.loss(next); l < loss-1e-12 {
			return next, l, false
		}
	}
	return k, loss, true
}
