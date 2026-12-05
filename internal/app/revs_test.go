package app

import (
	"context"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/index"
	"reflib/internal/library/memlib"
)

// revsOf are the revisions of the events of one name, in the order they
// were sent.
func revsOf(t *testing.T, ev *events, name string) []int64 {
	t.Helper()
	ev.mu.Lock()
	defer ev.mu.Unlock()
	out := make([]int64, 0, len(ev.got[name]))
	for _, e := range ev.got[name] {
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
	x := NewSearchIndexer(memlib.New())
	ev := &events{}
	x.Emit = ev.add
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

// Flushes of a hub leave in the order of their revisions.
func TestHubEventsLeaveInTheOrderOfTheirRevisions(t *testing.T) {
	ev := &events{}
	h := NewIDHub(api.EvTagsChanged, ev.add)
	h.every = time.Millisecond
	for i := range 20 {
		h.Add(int64(i + 1))
		time.Sleep(3 * time.Millisecond)
	}
	h.Close()
	inOrder(t, api.EvTagsChanged, revsOf(t, ev, api.EvTagsChanged))
}

// What Queue says of the folders it queues takes the scans' sequence.
func TestQueuedFoldersTakeTheScansSequence(t *testing.T) {
	s := NewScans(nil, nil, aRun())
	ev := &events{}
	s.Emit = ev.add
	s.stopped = true // queue, walk nothing
	s.Queue(`C:\a`, `C:\b`, `C:\a`)
	s.progress(`C:\b`, api.ScanScanning, index.Progress{})
	inOrder(t, api.EvLibraryScan, revsOf(t, ev, api.EvLibraryScan))
	if n := ev.count(api.EvLibraryScan); n != 3 {
		t.Errorf("%d events, want 3: a folder already waiting is not queued twice", n)
	}
	if st := s.Status(`C:\b`); st.Rev.Rev != 3 || st.State != api.ScanScanning {
		t.Errorf("Status = %+v", st)
	}
}
