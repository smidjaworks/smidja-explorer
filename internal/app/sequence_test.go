package app

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// heldCountLib answers its first CountJobs with a job still pending, and
// only once release is closed: a status read before the last job ended, and
// sent late. Every later call reads the store as it is.
type heldCountLib struct {
	*memlib.Library
	calls   atomic.Int32
	held    chan struct{} // closed once the first call is waiting
	release chan struct{}
}

func (l *heldCountLib) CountJobs(ctx context.Context, kind c.JobKind) (c.JobCounts, error) {
	if l.calls.Add(1) == 1 {
		close(l.held)
		<-l.release
		return c.JobCounts{Pending: 1}, nil
	}
	return l.Library.CountJobs(ctx, kind)
}

// The UI keeps the jobs.progress with the highest revision. A status read
// before the queue emptied must not be sent with a later revision than one
// read after: the pill would say a job is left when none is.
func TestAProgressReadEarlierNeverCarriesALaterRevision(t *testing.T) {
	lib := &heldCountLib{Library: memlib.New(), held: make(chan struct{}), release: make(chan struct{})}
	b := NewBacklog(lib, NewThumbs(thumbs.NewMemory(), &fakeMaker{}, lib, platformtest.NewFake()), func() bool { return true }, aRun())
	board := NewJobBoard(lib)
	b.Line = board.Line(api.JobThumbnail, "")
	b.Line.Fill(b.fillLine)
	ev := &events{}
	board.UseEmit(ev.add)

	var wg sync.WaitGroup
	wg.Go(board.send) // reads one job pending, and waits
	<-lib.held
	wg.Go(board.send)                 // reads the empty queue
	time.Sleep(50 * time.Millisecond) // let the second read go first, if it can
	close(lib.release)
	wg.Wait()

	var newest api.JobsProgress
	for _, e := range ev.got[api.EvJobsProgress] {
		if p, ok := e.(api.JobsProgress); ok && p.Rev.Rev > newest.Rev.Rev {
			newest = p
		}
	}
	if st, ok := lineIn(newest.Jobs, api.JobThumbnail); !ok || st.Pending != 0 {
		t.Errorf("the newest jobs.progress is %+v, want the empty queue", newest)
	}
}

// Events sent at once from many goroutines leave in the order of their
// revisions, with no revision skipped.
func TestASequenceSendsInTheOrderOfItsRevisions(t *testing.T) {
	var s sequence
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
