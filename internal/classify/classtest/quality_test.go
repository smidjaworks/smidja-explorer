package classtest

import (
	"context"
	"fmt"
	"testing"
	"time"

	"reflib/internal/classify"
	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// The precision and recall of each rule on generated data, at the floors
// it writes evidence from (ADR 0047 §8). A functional result, not a
// benchmark: the test reports the numbers and holds the ones the starting
// values were chosen by. -short uses 20,000 library images; the full run
// the 150,000 of the ADR.

const (
	wrongShare = 0.05 // the owner's wrong answers among the examples
	model      = "siglip-test"
	tagID      = c.TagID(1)
)

// world is a library with one tag's images in it, its look-alike twin's
// and a phrase for it.
type world struct {
	g       *Gen
	lib     *vectors.Loaded
	centre  []float32
	twin    []float32
	isTag   map[c.FileID]bool
	members int // the tag's images in the library: 300 in 150,000
}

// newWorld puts members of the tag (around centre at spread) and as many
// of its twin into a generated library.
func newWorld(t *testing.T, seed uint64, spread, twinCos float64) *world {
	t.Helper()
	n := 20000
	if !testing.Short() {
		n = 150000
	}
	g := New(seed, 400)
	w := &world{g: g, lib: g.Library(model, 1, n), isTag: map[c.FileID]bool{}, members: n / 500}
	w.centre = g.Centre()
	w.twin = g.Twin(w.centre, twinCos)
	next := c.FileID(n + 1)
	for _, v := range g.Members(w.centre, spread, w.members) {
		Append(w.lib, next, v)
		w.isTag[next] = true
		next++
	}
	for _, v := range g.Members(w.twin, spread, w.members) {
		Append(w.lib, next, v)
		next++
	}
	return w
}

// examples are fresh images of the tag and rejections from its twin, a
// share of each wrong, with the library's background.
func (w *world) examples(spread float64, pos, neg int) classify.Examples {
	ex := classify.Examples{
		Positives: w.g.Mislabel(w.g.Members(w.centre, spread, pos), wrongShare),
		Negatives: w.g.Members(w.twin, spread, neg),
	}
	for _, i := range classify.Background(w.lib.Len(), classify.BackgroundSize, nil, 7) {
		ex.Background = append(ex.Background, w.lib.Vector(i))
	}
	return ex
}

// quality is a rule's precision and recall on the library, at its floor.
type quality struct{ precision, recall float64 }

func (w *world) measure(rule c.ClassifierRule) quality {
	set := classify.NewSet([]c.ClassifierRule{rule}, func(c.TagID) bool { return false })
	res := scan(classify.Held(w.lib), set, nil)
	tp, fp := 0, 0
	for file := range res.Hits {
		if w.isTag[file] {
			tp++
		} else {
			fp++
		}
	}
	q := quality{recall: float64(tp) / float64(w.members)}
	if tp+fp > 0 {
		q.precision = float64(tp) / float64(tp+fp)
	}
	return q
}

func fit(t *testing.T, ex classify.Examples) c.ClassifierRule {
	t.Helper()
	rule, ok := fitRule(classify.Fitting{Tag: tagID, Model: model, Scale: classify.Scale(SigLIP), At: time.Now()}, ex)
	if !ok {
		t.Fatal("no rule")
	}
	return rule
}

// trial is one row of the report.
type trial struct {
	name     string
	pos, neg int
	phrase   bool
	kind     c.RuleKind
	// least is the precision the starting values promise for a tight tag.
	least float64
}

var trials = []trial{
	{name: "phrase", phrase: true, kind: c.RulePhrase},
	{name: "centroid 5", pos: 5, kind: c.RuleCentroid, least: 0.9},
	{name: "centroid 10", pos: 10, kind: c.RuleCentroid, least: 0.9},
	{name: "centroid 20", pos: 20, kind: c.RuleCentroid, least: 0.9},
	{name: "linear 10+5", pos: 10, neg: 5, kind: c.RuleLinear, least: 0.9},
	{name: "linear 20+10", pos: 20, neg: 10, kind: c.RuleLinear, least: 0.9},
	{name: "linear 50+20", pos: 50, neg: 20, kind: c.RuleLinear, least: 0.9},
}

// tags are the tags of the ADR: tight, middling and scattered, each with
// a related tag at cosine 0.7 whose images the owner rejects, and a tight
// one with a look-alike twin at cosine 0.9. The starting values promise
// precision for a tight tag; a look-alike is told apart only by
// rejections, so the centroid, which has none, cannot.
var tags = []struct {
	name    string
	spread  float64
	twinCos float64
	tight   bool
}{
	{"tight 0.8", 0.8, 0.7, true},
	{"middling 0.7", 0.7, 0.7, false},
	{"scattered 0.55", 0.55, 0.7, false},
	{"look-alike 0.8", 0.8, 0.9, false},
}

func TestPrecisionAndRecallOnGeneratedData(t *testing.T) {
	t.Parallel()
	for ti, tag := range tags {
		t.Run(tag.name, func(t *testing.T) {
			t.Parallel()
			if testing.Short() && !tag.tight {
				t.Skip("skipped with -short: its numbers are reported, not held to a value")
			}
			w := newWorld(t, uint64(100+ti), tag.spread, tag.twinCos)
			report := "\nrule           | precision | recall\n"
			for _, tr := range trials {
				q := w.try(t, tr, tag.spread)
				report += fmt.Sprintf("%-14s | %9.3f | %6.3f\n", tr.name, q.precision, q.recall)
				if tag.tight && q.precision < tr.least {
					t.Errorf("%s on a tight tag: precision %.3f, want %.2f or more", tr.name, q.precision, tr.least)
				}
			}
			t.Logf("a library of %d images, 1 in 500 of the tag and as many of its related tag:%s", w.members*500, report)
		})
	}
}

// try fits the trial's rule on examples of the world's tag and measures it.
func (w *world) try(t *testing.T, tr trial, spread float64) quality {
	t.Helper()
	ex := w.examples(spread, tr.pos, tr.neg)
	if tr.phrase {
		ex = classify.Examples{Phrases: [][]float32{w.g.Phrase(w.centre)}}
	}
	rule := fit(t, ex)
	if rule.Kind != tr.kind {
		t.Errorf("%s: a %s rule", tr.name, rule.Kind)
	}
	return w.measure(rule)
}

// fitRule is classify.Fit with a context that never ends.
func fitRule(f classify.Fitting, ex classify.Examples) (c.ClassifierRule, bool) {
	rule, ok, err := classify.Fit(context.Background(), f, ex)
	if err != nil {
		panic(err) // a context that never ends has no error
	}
	return rule, ok
}

// scan is classify.Scan with a context that never ends.
func scan(views classify.Views, s classify.Set, watch []c.TagID) classify.Result {
	res, err := classify.Scan(context.Background(), views, s, watch)
	if err != nil {
		panic(err) // a context that never ends has no error
	}
	return res
}
