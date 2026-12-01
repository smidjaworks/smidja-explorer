package lookalike_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/lookalike"
	"reflib/internal/vectors"
)

// spread is generated vectors whose clusters are tight to loose, some of
// them in pairs of near clusters, so τ moving a step joins or parts some.
func spread(t *testing.T, seed uint64) *lookalike.Points {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, 7))
	loaded := &vectors.Loaded{Model: "m"}
	next := c.FileID(1)
	put := func(vec []float32) {
		if err := loaded.Add(next, c.ViewRef{Kind: c.ViewImage}, vec); err != nil {
			t.Fatal(err)
		}
		next++
	}
	zero := make([]float32, dim)
	for i := range 16 {
		centre := noisy(r, zero, 1)
		sigma := 0.2 + 0.05*float64(i%9)
		for range 4 + r.IntN(8) {
			put(noisy(r, centre, sigma))
		}
		if i%3 == 0 {
			twin := noisy(r, centre, 0.45)
			for range 3 + r.IntN(5) {
				put(noisy(r, twin, sigma))
			}
		}
	}
	for range 150 {
		put(noisy(r, zero, 1))
	}
	return lookalike.PointsOf(loaded, nil)
}

// answers are the owner's answers as the app keeps them: each step takes
// one file out, dismisses a group as a whole, or undoes an earlier step.
type answers struct {
	steps [][]c.LookalikePair
}

func (a *answers) all() []c.LookalikePair {
	out := []c.LookalikePair{}
	for _, s := range a.steps {
		out = append(out, s...)
	}
	return out
}

// answer takes a step on one of the groups, or undoes one.
func (a *answers) answer(r *rand.Rand, groups []c.LookalikeGroup) {
	if len(a.steps) > 0 && (len(groups) == 0 || r.IntN(4) == 0) {
		i := r.IntN(len(a.steps))
		a.steps = slices.Delete(a.steps, i, i+1)
		return
	}
	if len(groups) == 0 {
		return
	}
	g := groups[r.IntN(len(groups))]
	var step []c.LookalikePair
	for _, f := range g.Members {
		if f != g.Medoid {
			step = append(step, c.LookalikePair{File: f, Anchor: g.Medoid})
		}
	}
	if r.IntN(2) == 0 {
		step = step[r.IntN(len(step)):][:1]
	}
	a.steps = append(a.steps, step)
}

// Tighter, Looser and the owner's answers, one after the other in any
// order, give from the grouping before them what grouping the lists anew
// gives: the same groups, the same medoids, the same means.
func TestWithIsTheSameAsGroupingAnew(t *testing.T) {
	for seed := range uint64(6) {
		p := spread(t, seed)
		lists := build(t, p, seed).Lists
		r := rand.New(rand.NewPCG(seed, 11))
		var a answers
		o := lookalike.Options{Tau: 0.82, Similarity: p.Similarity}
		gr := lookalike.NewGrouping(lists, o)
		seen := 0
		for step := range 40 {
			switch r.IntN(3) {
			case 0:
				o.Tau = lookalike.Tighter(o.Tau)
			case 1:
				o.Tau = lookalike.Looser(o.Tau)
			default:
				a.answer(r, gr.Groups())
				o.Dismissed = a.all()
			}
			gr = gr.With(o)
			want := lookalike.Groups(lists, o)
			if got := gr.Groups(); !reflect.DeepEqual(got, want) {
				t.Fatalf("seed %d, step %d at τ %v: %v; grouped anew %v", seed, step, o.Tau, got, want)
			}
			if gr.Tau() != o.Tau {
				t.Fatalf("τ %v; want %v", gr.Tau(), o.Tau)
			}
			seen += len(want)
		}
		if seen == 0 {
			t.Fatalf("seed %d: no groups at any step, nothing was compared", seed)
		}
	}
}

// asked records the files Similarity is asked about: the files of the
// sets settled again.
type asked map[c.FileID]bool

func (a asked) of(sim func(x, y c.FileID) (float32, bool)) func(x, y c.FileID) (float32, bool) {
	return func(x, y c.FileID) (float32, bool) {
		a[x], a[y] = true, true
		return sim(x, y)
	}
}

func membersOf(groups []c.LookalikeGroup) map[c.FileID]bool {
	out := map[c.FileID]bool{}
	for _, g := range groups {
		for _, f := range g.Members {
			out[f] = true
		}
	}
	return out
}

// Not alike settles again only the set of the group it was said of: every
// other group stays as it was, and no other file is looked at.
func TestAnAnswerRedoesOnlyItsOwnGroup(t *testing.T) {
	p := spread(t, 3)
	lists := build(t, p, 3).Lists
	o := lookalike.Options{Tau: 0.82, Similarity: p.Similarity}
	gr := lookalike.NewGrouping(lists, o)
	before := gr.Groups()
	if len(before) < 3 {
		t.Fatalf("%d groups; the test wants three or more", len(before))
	}
	g := before[1]
	for _, f := range g.Members {
		if f != g.Medoid {
			o.Dismissed = append(o.Dismissed, c.LookalikePair{File: f, Anchor: g.Medoid})
		}
	}
	seen := asked{}
	o.Similarity = seen.of(p.Similarity)
	after := gr.With(o).Groups()
	want := slices.Delete(slices.Clone(before), 1, 2)
	if !reflect.DeepEqual(after, want) {
		t.Errorf("after not alike on %d: %v; want the others as they were, %v", g.Medoid, after, want)
	}
	for f := range seen {
		if !slices.Contains(g.Members, f) {
			t.Errorf("file %d of another group was looked at", f)
		}
	}
}

// Tighter only parts the sets it had: no file outside them is looked at,
// only those grouping at the old τ looked at.
func TestTighterLooksOnlyAtTheFilesGrouped(t *testing.T) {
	p := spread(t, 4)
	lists := build(t, p, 4).Lists
	grouped := asked{}
	o := lookalike.Options{Tau: 0.80, Similarity: grouped.of(p.Similarity)}
	gr := lookalike.NewGrouping(lists, o)
	if len(membersOf(gr.Groups())) == 0 {
		t.Fatal("no groups at the old τ")
	}
	seen := asked{}
	o.Tau, o.Similarity = lookalike.Tighter(o.Tau), seen.of(p.Similarity)
	tighter := gr.With(o)
	if len(seen) == 0 {
		t.Fatal("nothing was looked at")
	}
	for f := range seen {
		if !grouped[f] {
			t.Errorf("file %d, in no set of the old τ, was looked at", f)
		}
	}
	o.Similarity = p.Similarity
	if !reflect.DeepEqual(tighter.Groups(), lookalike.Groups(lists, o)) {
		t.Error("tighter differs from grouping anew")
	}
}
