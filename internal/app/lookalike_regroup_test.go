package app

import (
	"math"
	"reflect"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/lookalike"

	c "reflib/internal/contracts"
)

// storedGroups are the groups in vectors.db, with their members, largest
// first, then by medoid.
func storedGroups(t *testing.T, k *Core) []c.LookalikeGroup {
	t.Helper()
	all, err := k.Vectors.Groups(tctx, "m", 0, math.MaxInt32)
	must(t, err)
	out := []c.LookalikeGroup{}
	for _, g := range all {
		full, ok, err := k.Vectors.GroupOf(tctx, "m", g.Medoid)
		must(t, err)
		if !ok {
			t.Fatalf("group %d has no members", g.Medoid)
		}
		out = append(out, full)
	}
	return out
}

// regroupedAnew are the groups made from nothing out of the stored lists,
// τ and the owner's answers, as every regroup was made before.
func regroupedAnew(t *testing.T, k *Core) []c.LookalikeGroup {
	t.Helper()
	l := k.Lookalikes
	model, p, ok, err := l.points(tctx)
	must(t, err)
	if !ok {
		t.Fatal("no points")
	}
	st, err := l.state(tctx, model, nil, p)
	must(t, err)
	tau, err := l.Tau(tctx)
	must(t, err)
	o, err := l.options(tctx, tau, p.Similarity)
	must(t, err)
	return lookalike.Groups(st.Lists(), o)
}

// sameGroups checks the stored groups against grouping anew: medoids,
// members and sizes; the means within a rounding of the store.
func sameGroups(t *testing.T, k *Core, after string) {
	t.Helper()
	got, want := storedGroups(t, k), regroupedAnew(t, k)
	if len(got) != len(want) {
		t.Fatalf("after %s: %d groups; grouping anew makes %d", after, len(got), len(want))
	}
	for i := range got {
		g, w := got[i], want[i]
		if g.Medoid != w.Medoid || g.Size != w.Size || !reflect.DeepEqual(g.Members, w.Members) || math.Abs(float64(g.Alike-w.Alike)) > 1e-6 {
			t.Errorf("after %s: group %+v; grouping anew makes %+v", after, g, w)
		}
	}
}

// check reports an error from a goroutine of the test's own.
func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Error(err)
	}
}

// within runs f and fails the test when it does not end in time.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("%s waited on the build", what)
	}
}

// Tighter, Looser, Not alike and its undo go on while a build holds its
// lock, and each leaves the groups that grouping anew would make.
func TestTheOwnerDoesNotWaitOnABuild(t *testing.T) {
	l := newLookalikeLib(t)
	k := l.core
	svc := NewLookalikeService(k.Lookalikes)
	must(t, k.Lookalikes.Refresh(tctx))
	k.Lookalikes.build.Lock() // a build of the lists is running
	defer k.Lookalikes.build.Unlock()
	within(t, "tighter", func() { _, err := svc.LookalikesTighter(); check(t, err) })
	sameGroups(t, k, "tighter")
	within(t, "looser", func() {
		for range 3 {
			_, err := svc.LookalikesLooser()
			check(t, err)
		}
	})
	sameGroups(t, k, "looser")
	first := groupsOf(t, svc).Groups[0]
	within(t, "not alike", func() { check(t, svc.NotAlike(first.ID)) })
	sameGroups(t, k, "not alike")
	within(t, "undo", func() {
		_, err := NewUndoService(k).Undo()
		check(t, err)
		k.Life.Wait()
	})
	sameGroups(t, k, "undo")
	if page := groupsOf(t, svc); page.Total == 0 {
		t.Error("no groups were left to compare")
	}
}

// While new groups are being made, the old ones are read as they were.
func TestTheOldGroupsStayReadableWhileNewOnesAreMade(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	must(t, l.core.Lookalikes.Refresh(tctx))
	before := groupsOf(t, svc)
	l.core.Lookalikes.mu.Lock() // a regroup is running
	defer l.core.Lookalikes.mu.Unlock()
	var during api.LookalikePage
	within(t, "reading the groups", func() {
		var err error
		during, err = svc.LookalikeGroups(tctx, api.LookalikesLargest, 0, 100)
		check(t, err)
	})
	if !reflect.DeepEqual(during, before) {
		t.Errorf("during a regroup: %+v; want the groups before, %+v", during, before)
	}
}

// A build, the owner's moves and readers all at once; run with -race.
func TestARegroupBesideABuildAndReaders(t *testing.T) {
	l := newLookalikeLib(t)
	k := l.core
	svc := NewLookalikeService(k.Lookalikes)
	must(t, k.Lookalikes.Refresh(tctx))
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 3 {
			check(t, k.Lookalikes.Refresh(tctx))
		}
	})
	wg.Go(func() {
		for range 3 {
			_, err := svc.LookalikesTighter()
			check(t, err)
			_, err = svc.LookalikesLooser()
			check(t, err)
		}
	})
	wg.Go(func() {
		for range 6 {
			page, err := svc.LookalikeGroups(tctx, api.LookalikesLargest, 0, 100)
			check(t, err)
			if len(page.Groups) > 0 {
				_, err = svc.LookalikeGroupFiles(page.Groups[0].ID)
				if err != nil && reason(err) != api.ReasonLookalikeGroup {
					t.Error(err)
				}
			}
		}
	})
	wg.Wait()
	sameGroups(t, k, "all at once")
}
