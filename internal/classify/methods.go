package classify

import (
	"context"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// method is one way to score a tag: everything the classifier knows of a
// rule's kind. A new one, a small network say, is a kind of its own and a
// row in methods: its fit packs what it learns into the rule's weights and
// its logit reads them; the stores, the evidence, the merge's trust and the
// media's softmax follow the table.
type method struct {
	kind c.RuleKind
	// floor is the least probability written as evidence, trust the merge's
	// trust in that evidence.
	floor, trust float64
	// words says the rule is made of words, not of the owner's examples.
	words bool
	// takes says whether the examples are enough for the method; the last
	// row that takes them fits the rule.
	takes func(Examples) bool
	// fit fills in the rule's weights and calibration; nil weights are no
	// rule.
	fit func(ctx context.Context, f Fitting, ex Examples, rule *c.ClassifierRule) error
	// logit is the rule's log-odds for a unit vector of its model.
	logit func(r c.ClassifierRule, v []float32) float64
}

// methods are the ways to score, in the order they take over. Every one is
// linear in the vector but the trained rule (trained.go).
var methods = []method{
	{
		kind: c.RulePhrase, floor: PhraseFloor, trust: PhraseTrust, words: true, logit: linearLogit,
		takes: func(ex Examples) bool { return len(ex.Phrases) > 0 },
		fit:   fitPhrases,
	},
	{
		kind: c.RuleReady, floor: ExampleFloor, trust: ExampleTrust, words: true, logit: linearLogit,
		takes: func(ex Examples) bool { return ex.Ready != nil },
		fit:   fitReady,
	},
	{
		kind: c.RuleTrained, floor: ExampleFloor, trust: ExampleTrust, words: true, logit: trainedLogit,
		takes: func(ex Examples) bool { return ex.Trained != nil && ex.Trained.Class >= 0 },
		fit:   fitTrained,
	},
	{
		// What the two below become for a medium with a trained rule.
		kind: c.RuleTaught, floor: ExampleFloor, trust: ExampleTrust, logit: trainedLogit,
		takes: func(Examples) bool { return false },
	},
	{
		kind: c.RuleCentroid, floor: ExampleFloor, trust: ExampleTrust, logit: linearLogit,
		takes: func(ex Examples) bool { return len(ex.Positives) >= MinPositives },
		fit: func(_ context.Context, f Fitting, ex Examples, rule *c.ClassifierRule) error {
			r := newRivalry(f.Tag, ex)
			weights, k := fitCentroid(ex, r)
			learned(rule, weights, 0, k, r)
			return nil
		},
	},
	{
		kind: c.RuleLinear, floor: ExampleFloor, trust: ExampleTrust, logit: linearLogit,
		takes: func(ex Examples) bool {
			return len(ex.Positives) >= MinPositives && linearReady(len(ex.Positives), len(ex.Negatives))
		},
		fit: func(ctx context.Context, f Fitting, ex Examples, rule *c.ClassifierRule) error {
			r := newRivalry(f.Tag, ex)
			weights, bias, k, err := fitLinear(ctx, ex, r)
			if err == nil {
				learned(rule, weights, bias, k, r)
			}
			return err
		},
	},
}

// methodOf is the kind's row. A kind this version does not have, a rule of
// a newer one's, is scored as an example rule until it is fitted again.
func methodOf(kind c.RuleKind) method {
	for _, m := range methods {
		if m.kind == kind {
			return m
		}
	}
	return methods[len(methods)-1]
}

// kindsWhere are the kinds of the rows kept, in the order they take over.
func kindsWhere(keep func(method) bool) []c.RuleKind {
	var out []c.RuleKind
	for _, m := range methods {
		if keep(m) {
			out = append(out, m.kind)
		}
	}
	return out
}

// Kinds are the rule kinds, in the order they take over.
var Kinds = kindsWhere(func(method) bool { return true })

// WordKinds are the kinds made of words: a description's phrases, a model's
// ready-made rule. ExampleKinds are those learned from the owner's examples.
var (
	WordKinds    = kindsWhere(func(m method) bool { return m.words })
	ExampleKinds = kindsWhere(func(m method) bool { return !m.words })
)

// Floor is the least probability a rule of the kind writes as evidence.
func Floor(kind c.RuleKind) float64 { return methodOf(kind).floor }

// Trust is the merge's trust in the evidence of a rule of the kind.
func Trust(kind c.RuleKind) float64 { return methodOf(kind).trust }

// linearLogit is the log-odds of a rule linear in the vector.
func linearLogit(r c.ClassifierRule, v []float32) float64 {
	return r.CalibA*(dot(r.Weights, v)+r.Bias) + r.CalibB
}

// learned puts an example rule's weights and calibration into the rule, a
// medium's phrase folded in.
func learned(rule *c.ClassifierRule, weights []float32, bias float64, k calibration, r rivalry) {
	if weights == nil {
		return
	}
	rule.Weights, rule.Bias, rule.CalibA, rule.CalibB = weights, bias, k.a, k.b
	*rule = r.fold(*rule, k.w)
}

// fitPhrases is a description's rule: the middle of its phrases' vectors,
// at the model's own calibration.
func fitPhrases(_ context.Context, f Fitting, ex Examples, rule *c.ClassifierRule) error {
	rule.Weights = Middle(ex.Phrases)
	rule.CalibA, rule.CalibB = f.Scale.Logit, f.Scale.Bias
	return nil
}

// Ready is a ready-made rule's words as vectors, with its own calibration,
// measured with the model it comes with.
type Ready struct {
	Phrases [][]float32 // what a picture of the tag looks like
	Against [][]float32 // what it is told apart from; none for the phrases alone
	Scale   Scale
}

// fitReady is a ready-made rule: the middle of its phrases less the middle
// of those against it.
func fitReady(_ context.Context, _ Fitting, ex Examples, rule *c.ClassifierRule) error {
	rule.Weights = Middle(ex.Ready.Phrases)
	if against := Middle(ex.Ready.Against); rule.Weights != nil && against != nil {
		addScaled32(rule.Weights, against, -1)
	}
	rule.CalibA, rule.CalibB = ex.Ready.Scale.Logit, ex.Ready.Scale.Bias
	return nil
}

// Middle is the normalised mean of vectors, one phrase's its own vector;
// nil for none. Several phrases for one thing make a steadier rule than any
// one of them: on 2,142 pictures the middle of a few general phrases told
// photos from drawings 98 times in 100, one phrase each 85.
func Middle(vecs [][]float32) []float32 {
	if len(vecs) == 0 {
		return nil
	}
	middle, _ := vectors.Normalised(sumOf(vecs, len(vecs[0])))
	return middle
}
