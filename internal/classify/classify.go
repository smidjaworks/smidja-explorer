// Package classify is the classifier of ADR 0044 and ADR 0047 §8: a small
// rule per tag, fitted in Go on the stored image vectors of the owner's
// examples, or made from the text vector of the tag's description, and
// every stored vector scored against it. It is pure: the caller reads the
// examples, the vectors and the rules from the stores and writes what comes
// out.
//
// A rule of any kind scores a vector the same way: the probability
// sigmoid(CalibA × (Weights·v + Bias) + CalibB). A phrase rule's weights
// are the phrase's vector and its calibration the embedding model's own
// logit scale and bias, several phrases their middle; a ready-made rule's
// are the words its model's catalogue entry gives, with the calibration
// measured for them; a centroid's are the positives' normalised mean,
// calibrated by Platt scaling; a linear rule's are a logistic regression's,
// calibrated the same way. A medium's example rule has its phrase folded
// in (rivalry): its weights are the examples' and the phrase's together.
// The media's trained rule (trained.go) is not linear: a function and a
// small network taught beforehand and blended, for the media as they came,
// with the examples folded in once there are enough.
// methods.go is the table of the kinds: a new way to score is a row there.
//
// Also: the media's softmax; a text model's scale fitted on the owner's
// answers (FitScale, board 134); a picture scored by its best face, with
// evidence that names the face's box (faces.go, ADR 0065 §7), against one
// centre or, for a person in several looks, the nearest of a few
// (centres.go, ADR 0074). A rule on faces is a centroid only, on the
// scale of the examples the recogniser's calibration was measured with,
// and a face the owner said is not the person is left out of the scan.
package classify

import (
	"strings"

	c "reflib/internal/contracts"
	"reflib/internal/merge"
)

// Version is the fitting code's version, stored with each rule. A rule of
// another version is fitted again: 2 learns the weight of a medium's own
// phrase next to its examples, 3 reads each line of a description as a
// phrase.
const Version = 3

// The starting values (ADR 0047 §8), chosen on generated data: see
// classtest.
const (
	// MinPositives is how many confirmed images a tag needs before an
	// example rule replaces its phrase rule.
	MinPositives = 5
	// MinNegatives is how many rejected images a tag needs, and at least a
	// NegativeShare-th as many as its positives, before the linear rule
	// replaces the centroid.
	MinNegatives  = 5
	NegativeShare = 5
	// CrossFrom is how many examples, confirmed and rejected, a linear rule
	// needs before it is calibrated by Folds-fold cross-validation; with
	// fewer it is calibrated on its own training margins.
	CrossFrom = 20
	Folds     = 5
	// BackgroundSize is how many library vectors not confirmed for a tag
	// serve as its weak negatives, each at BackgroundWeight.
	BackgroundSize   = 2000
	BackgroundWeight = 0.5
	// PhraseFloor and ExampleFloor are the least probability written as
	// evidence for a phrase rule and an example rule; a ready-made rule,
	// whose calibration was measured, has the example rule's.
	PhraseFloor  = 0.3
	ExampleFloor = 0.5
	// PhraseTrust and ExampleTrust are the merge's trust in the evidence
	// of a phrase rule and an example rule (centroid or linear).
	PhraseTrust  = 0.55
	ExampleTrust = 0.9
)

// Scale is an embedding model's own calibration of an image's cosine to a
// text: SigLIP's logit_scale and logit_bias, as its catalogue entry gives
// them (the scale already exponentiated).
type Scale struct {
	Logit float64
	Bias  float64
}

// Calibrated says the model gives its own calibration: a scale that is not
// zero.
func (s Scale) Calibrated() bool { return s.Logit != 0 }

// Estimate is how likely the model reckons it that a text describes an
// image at this cosine: sigmoid(Logit × cosine + Bias), its phrase rule's
// probability. A model without a calibration gives the cosine, from 0 to 1
// (ADR 0059 §3).
func (s Scale) Estimate(cosine float64) float64 {
	if !s.Calibrated() {
		return min(1, max(0, cosine))
	}
	return sigmoid(s.Logit*cosine + s.Bias)
}

// EvidenceModel is the Model of the classifier's evidence from a rule of
// the kind on an embedding model: "phrase:siglip2-so400m-16-384-v1".
func EvidenceModel(kind c.RuleKind, embedding string) string {
	return string(kind) + ":" + embedding
}

// ParseEvidenceModel splits an evidence's Model into the rule kind and the
// embedding model; ok is false for one that is not the classifier's.
func ParseEvidenceModel(model string) (c.RuleKind, string, bool) {
	kind, embedding, ok := strings.Cut(model, ":")
	for _, k := range Kinds {
		if ok && embedding != "" && string(k) == kind {
			return k, embedding, true
		}
	}
	return "", "", false
}

// Trusts are the classifier's counted models on an embedding model, for
// merge.Rules.Models: one per rule kind, each with its kind's trust.
func Trusts(embedding string) []merge.ModelTrust {
	out := make([]merge.ModelTrust, 0, len(Kinds))
	for _, k := range Kinds {
		out = append(out, merge.ModelTrust{Producer: c.ProducerClassifier, Model: EvidenceModel(k, embedding), Trust: Trust(k)})
	}
	return out
}
