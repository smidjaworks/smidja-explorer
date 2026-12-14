package event

import (
	"sync"
	"testing"

	"reflib/internal/api"
)

// Events sent at once from many goroutines leave in the order of their
// revisions, with no revision skipped.
func TestASequenceSendsInTheOrderOfItsRevisions(t *testing.T) {
	t.Parallel()
	var s Sequence
	var mu sync.Mutex
	var got []int64
	emit := func(_ string, data any) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, data.(api.Rev).Rev)
	}
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			s.Send(emit, "x", func(rev api.Rev) (any, bool) { return rev, true })
		})
	}
	wg.Wait()
	s.Send(emit, "x", func(api.Rev) (any, bool) { return nil, false }) // sends nothing, uses no revision
	for i, rev := range got {
		if rev != int64(i+1) {
			t.Fatalf("event %d has revision %d: %v", i, rev, got)
		}
	}
	if len(got) != 50 || s.Last().Rev != 50 {
		t.Errorf("%d events, last revision %d; want 50 and 50", len(got), s.Last().Rev)
	}
}
