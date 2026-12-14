package job

import (
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/testkit"
)

// settledBoard is a board that settles its lines as the app's do, on a
// clock the test moves.
func settledBoard() (*JobBoard, *time.Time) {
	b := NewJobBoard(memlib.New())
	b.settle = SettleTimes{in: 2 * time.Second, out: 5 * time.Second}
	clock := time.Unix(1_800_000_000, 0)
	b.now = func() time.Time { return clock }
	return b, &clock
}

// searchLine is the search index's line as the board sends it.
func searchLine(t *testing.T, b *JobBoard) api.JobStatus {
	t.Helper()
	st, _ := lineIn(boardStatus(t, b), api.JobSearch)
	return st
}

// A pass of a moment never shows as Working (board 94, rule 5).
func TestAShortPassNeverShowsAsWorking(t *testing.T) {
	t.Parallel()
	b, clock := settledBoard()
	l := b.Line(api.JobSearch, "")
	l.Start(0)
	l.Add(4)
	if st := searchLine(t, b); st.State != api.JobIdle {
		t.Errorf("a pass just started: %s, want idle", st.State)
	}
	*clock = clock.Add(time.Second)
	l.End(nil)
	*clock = clock.Add(6 * time.Second)
	if st := searchLine(t, b); st.State != api.JobIdle {
		t.Errorf("after a short pass: %s, want idle", st.State)
	}
}

// Short passes 3 seconds apart are one steady Working that counts them
// all, idle 5 seconds after the last.
func TestPassesAMomentApartAreOneSteadyWorking(t *testing.T) {
	t.Parallel()
	b, clock := settledBoard()
	l := b.Line(api.JobSearch, "")
	from := clock.UnixMilli()
	for range 3 {
		l.Start(0)
		l.Add(4)
		*clock = clock.Add(500 * time.Millisecond)
		l.End(nil)
		*clock = clock.Add(2500 * time.Millisecond)
	}
	l.Start(0)
	l.Add(4)
	st := searchLine(t, b)
	if st.State != api.JobWorking || st.Done != 16 || st.FromMs != from {
		t.Fatalf("the fourth pass: %+v, want working, 16 done since the first", st)
	}
	l.End(nil)
	*clock = clock.Add(4 * time.Second)
	if st := searchLine(t, b); st.State != api.JobWorking || st.Done != 16 {
		t.Errorf("between passes: %+v, want still working", st)
	}
	*clock = clock.Add(2 * time.Second)
	if st := searchLine(t, b); st.State != api.JobIdle {
		t.Errorf("5 seconds after the last pass: %s, want idle", st.State)
	}
}

// A line waiting before a pass keeps saying so until the pass lasts.
func TestALineKeepsItsStateUntilAPassLasts(t *testing.T) {
	t.Parallel()
	b, clock := settledBoard()
	l := b.Line(api.JobCensus, "")
	l.Wait(api.JobWaitMoreTags)
	l.Start(10)
	st, _ := lineIn(boardStatus(t, b), api.JobCensus)
	if st.State != api.JobWaiting || st.Reason != api.JobWaitMoreTags {
		t.Errorf("a pass just started: %+v, want waiting as before", st)
	}
	*clock = clock.Add(3 * time.Second)
	if st, _ := lineIn(boardStatus(t, b), api.JobCensus); st.State != api.JobWorking || st.Total != 10 {
		t.Errorf("a pass that lasts: %+v, want working of 10", st)
	}
}

// Recent activity joins the passes of a line that end less than a minute
// apart into one row; another line's pass, a stop, keep rows of their own.
func TestRecentActivityJoinsPassesOfOneLine(t *testing.T) {
	t.Parallel()
	b := NewJobBoard(memlib.New())
	ev := &testkit.Events{}
	b.UseEmit(ev.Add)
	search := b.Line(api.JobSearch, "")
	for range 3 {
		search.Start(0)
		search.Add(4)
		search.End(nil)
	}
	got := b.Activity(0)
	if len(got) != 1 || got[0].Files != 12 || got[0].Passes != 3 {
		t.Fatalf("three passes: %+v, want one row of 12 files in 3 passes", got)
	}
	start := got[0].StartMs
	merge := b.Line(api.JobMerge, "")
	merge.Start(0)
	merge.End(nil)
	search.Start(0)
	search.Add(1)
	search.End(nil)
	got = b.Activity(0)
	if len(got) != 2 || got[0].Kind != api.JobSearch || got[0].Passes != 4 || got[0].StartMs != start {
		t.Errorf("a pass after another line's: %+v, want the search row first with 4 passes", got)
	}
	search.Start(0)
	search.Stop(api.ReasonGame)
	if got = b.Activity(0); len(got) != 3 || got[0].Result != api.ActivityStopped {
		t.Errorf("a stopped pass: %+v, want a row of its own", got)
	}
}
