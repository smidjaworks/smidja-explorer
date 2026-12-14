package browse

import (
	"context"
	"sync"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/library/memlib"
)

// revsOf are the revisions of the events of one name, in the order they
// were sent.
func revsOf(t *testing.T, ev *apptest.Events, name string) []int64 {
	t.Helper()
	all := ev.All(name)
	out := make([]int64, 0, len(all))
	for _, e := range all {
		switch e := e.(type) {
		case api.SearchIndex:
			out = append(out, e.Rev.Rev)
		case api.IDsChanged:
			out = append(out, e.Rev.Rev)
		case api.ScanStatus:
			out = append(out, e.Rev.Rev)
		default:
			t.Fatalf("%s: an event of type %T", name, e)
		}
	}
	return out
}

// inOrder fails unless the revisions are 1, 2, 3, ... (ADR 0019).
func inOrder(t *testing.T, name string, revs []int64) {
	t.Helper()
	for i, r := range revs {
		if r != int64(i+1) {
			t.Fatalf("%s left with revisions %v", name, revs)
		}
	}
}

// Reports sent at once from many goroutines leave in the order of their
// revisions, and Status says the revision of the last one.
func TestSearchIndexEventsLeaveInTheOrderOfTheirRevisions(t *testing.T) {
	t.Parallel()
	x := NewSearchIndexer(memlib.New())
	ev := &apptest.Events{}
	x.Emit = ev.Add
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { x.report(context.Background(), true) })
	}
	wg.Wait()
	revs := revsOf(t, ev, api.EvSearchIndex)
	if len(revs) != 20 {
		t.Fatalf("%d events, want 20", len(revs))
	}
	inOrder(t, api.EvSearchIndex, revs)
	st, err := x.Status(context.Background())
	if err != nil || st.Rev.Rev != 20 {
		t.Errorf("Status = %+v, %v; want revision 20", st, err)
	}
}
