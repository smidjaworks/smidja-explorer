package libtest

import (
	"testing"
	"time"

	c "reflib/internal/contracts"
)

var thumb = []c.JobKind{c.JobThumbnail}

func take(t *testing.T, l Store, n int) []c.FileID {
	t.Helper()
	jobs, err := l.Take(ctx, thumb, n)
	must(t, err)
	out := make([]c.FileID, len(jobs))
	for i, j := range jobs {
		out[i] = j.File
	}
	return out
}

func jobFor(t *testing.T, l Store, f c.FileID) c.Job {
	t.Helper()
	for _, j := range jobs(t, l) {
		if j.File == f {
			return j
		}
	}
	t.Fatalf("no job for file %d", f)
	return c.Job{}
}

func testTakeOrder(t *testing.T, l Store) {
	a, b, cc := fill(t, l) // created in the order a, b, c
	must(t, l.Ensure(ctx, []c.Job{
		{File: a, Kind: c.JobThumbnail},
		{File: b, Kind: c.JobThumbnail},
		{File: cc, Kind: c.JobThumbnail},
		{File: a, Kind: c.JobOrigin}, // another kind: never taken here
	}, false))
	// The same identity again only raises the priority.
	must(t, l.Ensure(ctx, []c.Job{{File: b, Kind: c.JobThumbnail, Priority: c.PrioritySelection}}, false))
	if n := len(jobs(t, l)); n != 4 {
		t.Fatalf("want 4 jobs, got %d", n)
	}

	l.SetVisible([]c.FileID{a})
	same(t, "visible, then priority, then newest", take(t, l, 10), []c.FileID{a, b, cc})
	same(t, "nothing left", take(t, l, 10), nil)
}

func testRetryWaitsAndGivesUp(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	a, _, _ := fill(t, l)
	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}}, false))
	id := jobFor(t, l, a).ID

	take(t, l, 1)
	must(t, l.Retry(ctx, id, now.Add(time.Minute), "out of memory"))
	same(t, "not before its time", take(t, l, 1), nil)
	now = now.Add(2 * time.Minute)
	same(t, "after the wait", take(t, l, 1), []c.FileID{a})

	must(t, l.Retry(ctx, id, now, "again"))
	take(t, l, 1)
	must(t, l.Retry(ctx, id, now, "and again"))
	if j := jobFor(t, l, a); j.State != c.JobFailed || j.Attempts != c.MaxJobAttempts {
		t.Errorf("after %d retries: %+v", c.MaxJobAttempts, j)
	}

	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}}, false))
	same(t, "a failed job is left alone", take(t, l, 1), nil)
	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}}, true))
	same(t, "unless asked to retry", take(t, l, 1), []c.FileID{a})
	must(t, l.Complete(ctx, id))
	if n := len(jobs(t, l)); n != 0 {
		t.Errorf("a completed job is still stored")
	}
}

func testCrashWithSeveralInFlight(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	must(t, l.Ensure(ctx, []c.Job{
		{File: a, Kind: c.JobThumbnail}, {File: b, Kind: c.JobThumbnail}, {File: cc, Kind: c.JobThumbnail},
	}, false))
	same(t, "two in flight", take(t, l, 2), []c.FileID{cc, b})
	must(t, l.RequeueAfterCrash(ctx, thumb))

	for _, f := range []c.FileID{b, cc} {
		if j := jobFor(t, l, f); !j.Suspect || j.Attempts != 0 || j.State != c.JobPending {
			t.Errorf("file %d after a shared crash: %+v", f, j)
		}
	}
	// Suspects run one at a time, and nothing else runs beside one.
	same(t, "first suspect alone", take(t, l, 10), []c.FileID{cc})
	same(t, "nothing beside a suspect", take(t, l, 10), nil)
	must(t, l.Complete(ctx, jobFor(t, l, cc).ID))
	same(t, "second suspect alone", take(t, l, 10), []c.FileID{b})
	must(t, l.Complete(ctx, jobFor(t, l, b).ID))
	same(t, "then the rest", take(t, l, 10), []c.FileID{a})
}

func testCrashAloneCountsAndFails(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}}, false))
	for i := 1; i <= c.MaxJobAttempts; i++ {
		same(t, "taken alone", take(t, l, 10), []c.FileID{a})
		must(t, l.RequeueAfterCrash(ctx, thumb))
		if j := jobFor(t, l, a); j.Attempts != i {
			t.Errorf("crash %d: attempts = %d", i, j.Attempts)
		}
	}
	if j := jobFor(t, l, a); j.State != c.JobFailed {
		t.Errorf("after %d crashes: %+v", c.MaxJobAttempts, j)
	}
}

func testResetRunning(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}}, false))
	take(t, l, 1)
	must(t, l.ResetRunning(ctx))
	if j := jobFor(t, l, a); j.State != c.JobPending || j.Attempts != 0 {
		t.Errorf("after reset: %+v", j)
	}
}

func jobs(t *testing.T, l Store) []c.Job {
	t.Helper()
	out, err := l.Jobs(ctx)
	must(t, err)
	return out
}
