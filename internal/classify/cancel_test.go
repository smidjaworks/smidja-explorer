package classify

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync/atomic"
	"testing"

	c "reflib/internal/contracts"
)

// quitAfter is a context that ends after its first n looks at Err, from
// any goroutine.
type quitAfter struct {
	context.Context
	n atomic.Int64
}

func newQuitAfter(n int64) *quitAfter {
	q := &quitAfter{Context: context.Background()}
	q.n.Store(n)
	return q
}

func (q *quitAfter) Err() error {
	if q.n.Add(-1) < 0 {
		return context.Canceled
	}
	return nil
}

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// A fit stops at a quit, before it starts or while the logistic
// regression runs, with or without the cross-validation's folds.
func TestFitStopsWhenCancelled(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	f := Fitting{Tag: 1, Model: "m", Scale: Scale{Logit: 100, Bias: -10}}
	small := Examples{Positives: units(rng, 5, 16), Negatives: units(rng, 5, 16), Background: units(rng, 50, 16)}
	crossed := Examples{Positives: units(rng, 15, 16), Negatives: units(rng, 15, 16), Background: units(rng, 50, 16)}
	cases := []struct {
		name string
		ctx  context.Context
		ex   Examples
	}{
		{"before a phrase rule", cancelled(), Examples{Phrase: randomUnit(rng, 16)}},
		{"before a centroid", cancelled(), Examples{Positives: units(rng, 6, 16)}},
		{"in the regression", newQuitAfter(3), small},
		{"with the folds", newQuitAfter(40), crossed},
	}
	for _, tc := range cases {
		rule, ok, err := Fit(tc.ctx, f, tc.ex)
		if !errors.Is(err, context.Canceled) || ok || rule.Weights != nil {
			t.Errorf("%s: %v %v %v, want context.Canceled and no rule", tc.name, rule.Kind, ok, err)
		}
	}
	if _, ok, err := Fit(context.Background(), f, crossed); !ok || err != nil {
		t.Errorf("not cancelled: %v %v", ok, err)
	}
}

// A scan and the rankings stop at a quit, at the start or between two
// lots of files.
func TestScanAndRankStopWhenCancelled(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 10))
	m := map[c.FileID][]c.ViewVector{}
	for i := range 3 * checkEvery {
		m[c.FileID(i+1)] = []c.ViewVector{{Vec: randomUnit(rng, 8)}}
	}
	r := c.ClassifierRule{Tag: 1, Kind: c.RuleCentroid, Weights: randomUnit(rng, 8), CalibA: 10, CalibB: -5}
	set := NewSet([]c.ClassifierRule{r}, func(c.TagID) bool { return false })
	for _, ctx := range []context.Context{cancelled(), newQuitAfter(1)} {
		if _, err := Scan(ctx, Given(m), set, []c.TagID{1}); !errors.Is(err, context.Canceled) {
			t.Errorf("scan: %v, want context.Canceled", err)
		}
	}
	if _, err := Rank(cancelled(), Given(m), r.Weights, 5); !errors.Is(err, context.Canceled) {
		t.Errorf("rank: %v", err)
	}
	if _, err := RankRule(newQuitAfter(1), Given(m), r, 5); !errors.Is(err, context.Canceled) {
		t.Errorf("rank by rule: %v", err)
	}
	if _, err := RankShare(cancelled(), Given(m), set, 1, 5); !errors.Is(err, context.Canceled) {
		t.Errorf("rank by share: %v", err)
	}
	if res, err := Scan(context.Background(), Given(m), set, []c.TagID{1}); err != nil || len(res.Watched[1]) != len(m) {
		t.Errorf("not cancelled: %d watched, %v", len(res.Watched[1]), err)
	}
}

// fit and the rankings are the package's own with a context that
// never ends, for the tests of what they find.
func fit(f Fitting, ex Examples) (c.ClassifierRule, bool) {
	return must2(Fit(context.Background(), f, ex))
}

func rank(views Views, query []float32, n int) []Match {
	return must(Rank(context.Background(), views, query, n))
}

func rankRule(views Views, r c.ClassifierRule, n int) []Match {
	return must(RankRule(context.Background(), views, r, n))
}

func rankShare(views Views, s Set, tag c.TagID, n int) []Match {
	return must(RankShare(context.Background(), views, s, tag, n))
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err) // a context that never ends has no error
	}
	return v
}

func must2[T, U any](v T, u U, err error) (T, U) {
	if err != nil {
		panic(err) // a context that never ends has no error
	}
	return v, u
}
