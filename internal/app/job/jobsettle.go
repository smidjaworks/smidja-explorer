package job

import (
	"time"

	"reflib/internal/api"
)

// A line settles before the board sends it (board 94, F2): a card says
// Working only for work that lasts, so the passes of a moment, such as the
// search index's while other work writes, never make it blink. A run is
// the passes of a line less than settleOut apart: it shows as Working once
// it has lasted settleIn, and idle again settleOut after its last pass
// ended; its count adds up its passes.

// SettleTimes are how long a run lasts before it shows, and how long a
// line stays Working after its last pass.
type SettleTimes struct {
	in, out time.Duration
}

// lineSettle is every new board's settling, unless Unsettled says none.
var lineSettle = SettleTimes{in: 2 * time.Second, out: 5 * time.Second}

// BoardOption changes a board NewJobBoard makes.
type BoardOption func(*JobBoard)

// Unsettled makes a board whose lines show at once, without settling: the
// tests that read a line's state as it changes.
func Unsettled() BoardOption { return func(b *JobBoard) { b.settle = SettleTimes{} } }

// jobRun is a line's passes shown as one steady Working.
type jobRun struct {
	from   time.Time     // when its first pass started
	ended  time.Time     // when its last pass ended; zero while one runs
	done   int           // what its passes that ended counted
	shown  bool          // it has been shown as Working
	now    api.JobNow    // what its last pass said it did
	before api.JobStatus // the line before the run, shown until it settles
}

// runs starts a run for a pass that starts, or carries on the one under
// way when its last pass ended less than settleOut ago. The caller holds
// the board's lock.
func (l *JobLine) runs(now time.Time) {
	set := l.b.settle
	if r := l.run; r != nil && (r.ended.IsZero() || now.Sub(r.ended) < set.out) {
		r.ended = time.Time{}
		return
	}
	l.run = &jobRun{from: now, before: l.st}
	l.b.later(set.in)
}

// passEnded counts the pass that ended into its run, which shows at once
// when it lasted settleIn. The caller holds the board's lock.
func (l *JobLine) passEnded(now time.Time) {
	r := l.run
	if r == nil {
		return
	}
	r.ended, r.done, r.now = now, r.done+l.st.Done, l.st.Now
	if now.Sub(r.from) >= l.b.settle.in {
		r.shown = true
	}
	l.b.later(l.b.settle.out)
}

// settled is the line as the board sends it: before its run while the run
// is too young to show, Working with the run's count while it lasts, and
// as the job keeps it otherwise. The caller holds the board's lock.
func (l *JobLine) settled(now time.Time) api.JobStatus {
	st, r := l.st, l.run
	if r == nil {
		return st
	}
	set := l.b.settle
	switch {
	case l.pass != nil && !r.shown && now.Sub(r.from) < set.in:
		return r.unsettled(st)
	case l.pass != nil:
		r.shown = true
		return r.counted(st)
	case r.shown && now.Sub(r.ended) < set.out && st.State == api.JobIdle:
		st.State, st.Now, st.Done, st.FromMs = api.JobWorking, r.now, r.done, r.from.UnixMilli()
		return st
	}
	if now.Sub(r.ended) >= set.out {
		l.run = nil
	}
	return st
}

// unsettled is the line while its run is too young to show: its state and
// counts from before the run.
func (r *jobRun) unsettled(st api.JobStatus) api.JobStatus {
	b := r.before
	if b.State == api.JobWorking {
		b.State = api.JobIdle
	}
	st.State, st.Reason, st.Now = b.State, b.Reason, b.Now
	st.Done, st.Total, st.Pending = b.Done, b.Total, b.Pending
	return st
}

// counted is the line of a pass under way with what the run's passes that
// ended counted, and since when the run works.
func (r *jobRun) counted(st api.JobStatus) api.JobStatus {
	if st.Total > 0 {
		st.Total += r.done
	}
	st.Done += r.done
	st.FromMs = r.from.UnixMilli()
	return st
}

// later has the board send its lines again a moment after d: a run that
// settles in or out changes what they say with no call of its job. The
// caller may hold the board's lock: Changed runs on the timer's goroutine.
func (b *JobBoard) later(d time.Duration) {
	if d > 0 {
		time.AfterFunc(d+10*time.Millisecond, b.Changed)
	}
}
