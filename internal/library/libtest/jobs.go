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

// A job postponed waits for its time as one retried does, but however
// often, it never fails for it.
func testPostponeWaitsAndNeverGivesUp(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	a, _, _ := fill(t, l)
	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}}, false))
	id := jobFor(t, l, a).ID
	for range c.MaxJobAttempts + 2 {
		same(t, "taken once its time came", take(t, l, 1), []c.FileID{a})
		must(t, l.Postpone(ctx, id, now.Add(time.Minute), c.JobErrAway))
		same(t, "not before its time", take(t, l, 1), nil)
		now = now.Add(2 * time.Minute)
	}
	if j := jobFor(t, l, a); j.State != c.JobPending || j.Attempts != 0 || j.LastError != c.JobErrAway {
		t.Errorf("after %d postponements: %+v", c.MaxJobAttempts+2, j)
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

func testReleaseAndCount(t *testing.T, l Store) {
	a, b, f := fill(t, l)
	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}, {File: b, Kind: c.JobThumbnail}, {File: f, Kind: c.JobThumbnail}}, false))
	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobOrigin}}, false))
	got := take(t, l, 2)
	j := jobFor(t, l, got[0])
	must(t, l.Fail(ctx, j.ID, "decode_failed"))
	counts, err := l.CountJobs(ctx, c.JobThumbnail)
	must(t, err)
	if counts != (c.JobCounts{Pending: 1, Running: 1, Failed: 1}) {
		t.Errorf("counts: %+v", counts)
	}
	must(t, l.Release(ctx, []c.JobID{jobFor(t, l, got[1]).ID, j.ID}))
	if r := jobFor(t, l, got[1]); r.State != c.JobPending || r.Attempts != 0 {
		t.Errorf("released: %+v", r)
	}
	if r := jobFor(t, l, got[0]); r.State != c.JobFailed {
		t.Errorf("a failed job was released: %+v", r)
	}
	counts, err = l.CountJobs(ctx, c.JobThumbnail)
	must(t, err)
	if counts != (c.JobCounts{Pending: 2, Failed: 1}) {
		t.Errorf("counts after release: %+v", counts)
	}
}

// testEnsureManyAtOnce: a library folder brings a job for every file.
func testEnsureManyAtOnce(t *testing.T, l Store) {
	const n = 2000
	want := make([]c.Job, n)
	for i := range want {
		want[i] = c.Job{File: c.FileID(i + 1), Kind: c.JobThumbnail}
	}
	must(t, l.Ensure(ctx, want, false))
	must(t, l.Ensure(ctx, want, false)) // again: nothing doubles
	counts, err := l.CountJobs(ctx, c.JobThumbnail)
	must(t, err)
	if counts.Pending != n {
		t.Errorf("pending: %d, want %d", counts.Pending, n)
	}
}

func testFailedJobs(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	must(t, l.Ensure(ctx, []c.Job{
		{File: a, Kind: c.JobThumbnail},
		{File: b, Kind: c.JobThumbnail},
		{File: cc, Kind: c.JobThumbnail},
		{File: a, Kind: c.JobOrigin},
	}, false))
	for _, j := range jobs(t, l) {
		if j.File != cc {
			must(t, l.Fail(ctx, j.ID, c.ErrDecodeFailed))
		}
	}
	failed, err := l.FailedJobs(ctx, c.JobThumbnail, 10)
	must(t, err)
	if len(failed) != 2 || failed[0].ID < failed[1].ID || failed[0].LastError != c.ErrDecodeFailed {
		t.Fatalf("failed thumbnails: %+v, want a and b, the latest first, with their reason", failed)
	}
	if one, _ := l.FailedJobs(ctx, c.JobThumbnail, 1); len(one) != 1 || one[0].ID != failed[0].ID {
		t.Errorf("with a limit of 1: %+v", one)
	}
	of, err := l.FailedOf(ctx, c.JobThumbnail, []c.FileID{a, cc})
	must(t, err)
	if len(of) != 1 || of[a] != c.ErrDecodeFailed {
		t.Errorf("FailedOf a and c: %v, want a alone with its reason", of)
	}
	if none, err := l.FailedOf(ctx, c.JobThumbnail, nil); err != nil || len(none) != 0 {
		t.Errorf("FailedOf no files: %v, %v", none, err)
	}

	n, err := l.RetryFailed(ctx, c.JobThumbnail)
	must(t, err)
	if n != 2 {
		t.Errorf("RetryFailed put back %d, want 2", n)
	}
	for _, f := range []c.FileID{a, b} {
		if j := jobFor(t, l, f); j.State != c.JobPending || j.Attempts != 0 || j.LastError != "" {
			t.Errorf("file %d after RetryFailed: %+v", f, j)
		}
	}
	counts, err := l.CountJobs(ctx, c.JobOrigin)
	must(t, err)
	if counts.Failed != 1 {
		t.Errorf("RetryFailed of the thumbnails touched another kind: %+v", counts)
	}
}

// testSetAsideFailed: the failed jobs of a reason set aside are not counted
// as failed nor listed, RetryFailed leaves them, RetrySetAside puts them
// back in the queue, and Ensure with retryFailed clears the mark.
func testSetAsideFailed(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	must(t, l.Ensure(ctx, []c.Job{
		{File: a, Kind: c.JobThumbnail}, {File: b, Kind: c.JobThumbnail}, {File: cc, Kind: c.JobThumbnail},
	}, false))
	reasons := map[c.FileID]string{a: c.ErrUnsupported, b: c.ErrDecodeFailed, cc: c.JobErrTimeout}
	for _, j := range jobs(t, l) {
		must(t, l.Fail(ctx, j.ID, reasons[j.File]))
	}
	n, err := l.SetAsideFailed(ctx, c.JobThumbnail, "", []string{c.ErrUnsupported, c.ErrDecodeFailed})
	must(t, err)
	counts, _ := l.CountJobs(ctx, c.JobThumbnail)
	if n != 2 || counts.Failed != 1 || counts.Aside != 2 {
		t.Fatalf("set aside %d, counts %+v; want 2 aside, 1 failed", n, counts)
	}
	if listed, _ := l.FailedJobs(ctx, c.JobThumbnail, -1); len(listed) != 1 || listed[0].File != cc {
		t.Errorf("listed after the set aside: %+v, want the timeout alone", listed)
	}
	if j := jobFor(t, l, a); j.State != c.JobFailed || !j.Aside {
		t.Errorf("a set aside: %+v, want failed and aside", j)
	}
	if n, _ := l.RetryFailed(ctx, c.JobThumbnail); n != 1 || jobFor(t, l, a).State != c.JobFailed {
		t.Errorf("RetryFailed put back %d and a is %+v; want the timeout alone", n, jobFor(t, l, a))
	}
	if n, _ := l.RetrySetAside(ctx, c.JobThumbnail); n != 2 {
		t.Errorf("put back %d set aside, want 2", n)
	}
	if counts, _ := l.CountJobs(ctx, c.JobThumbnail); counts.Pending != 3 || counts.Failed != 0 || counts.Aside != 0 {
		t.Errorf("counts after putting back: %+v", counts)
	}
	for _, j := range jobs(t, l) {
		must(t, l.Fail(ctx, j.ID, c.ErrUnsupported))
	}
	must(t, firstErr(l.SetAsideFailed(ctx, c.JobThumbnail, "", []string{c.ErrUnsupported})))
	must(t, l.Ensure(ctx, []c.Job{{File: a, Kind: c.JobThumbnail}}, true))
	if j := jobFor(t, l, a); j.State != c.JobPending || j.Aside {
		t.Errorf("a after Ensure with retryFailed: %+v", j)
	}
}

// firstErr is the error of a call that also returns a count.
func firstErr(_ int, err error) error { return err }
