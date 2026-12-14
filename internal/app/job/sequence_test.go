package job

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/testkit"
)

// heldFill fills a line with one job still pending on its first call, and
// only once release is closed: a status read before the last job ended,
// and sent late. Every later call reads the empty queue.
type heldFill struct {
	calls   atomic.Int32
	held    chan struct{} // closed once the first call is waiting
	release chan struct{}
}

func (f *heldFill) fill(_ context.Context, st *api.JobStatus) error {
	if f.calls.Add(1) == 1 {
		close(f.held)
		<-f.release
		st.Pending = 1
		return nil
	}
	st.Pending = 0
	return nil
}

// The UI keeps the jobs.progress with the highest revision. A status read
// before the queue emptied must not be sent with a later revision than one
// read after: the pill would say a job is left when none is.
func TestAProgressReadEarlierNeverCarriesALaterRevision(t *testing.T) {
	t.Parallel()
	f := &heldFill{held: make(chan struct{}), release: make(chan struct{})}
	board := NewJobBoard(memlib.New(), Unsettled())
	board.Line(api.JobThumbnail, "").Fill(f.fill)
	ev := &testkit.Events{}
	board.UseEmit(ev.Add)

	var wg sync.WaitGroup
	wg.Go(board.send) // reads one job pending, and waits
	<-f.held
	wg.Go(board.send)                 // reads the empty queue
	time.Sleep(50 * time.Millisecond) // let the second read go first, if it can
	close(f.release)
	wg.Wait()

	var newest api.JobsProgress
	for _, e := range ev.All(api.EvJobsProgress) {
		if p, ok := e.(api.JobsProgress); ok && p.Rev.Rev > newest.Rev.Rev {
			newest = p
		}
	}
	if st, ok := lineIn(newest.Jobs, api.JobThumbnail); !ok || st.Pending != 0 {
		t.Errorf("the newest jobs.progress is %+v, want the empty queue", newest)
	}
}
