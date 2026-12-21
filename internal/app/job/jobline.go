package job

import (
	"context"
	"errors"
	"time"

	"reflib/internal/api"
)

// JobLine is one line of the Queue as its job keeps it: a pass starts,
// counts what it did, says what it does now or what it waits for, and
// ends. Every method may be called on nil, which does nothing: a job
// built without a board reports to no one.
type JobLine struct {
	b *JobBoard
	// fill completes the line from the job's own state each time the
	// board reads it: the thumbnails' queue. nil fills nothing. Set it
	// with Fill before the job starts.
	fill func(ctx context.Context, st *api.JobStatus) error

	// Guarded by the board's lock.
	st   api.JobStatus
	pass *jobPass // the pass under way, or nil
	run  *jobRun  // the passes shown as one steady Working, or nil
}

// jobPass is what a pass under way counts besides the line's Done.
type jobPass struct {
	start               time.Time
	failed, later, made int
}

// Fill has fn complete the line each time the board reads it.
func (l *JobLine) Fill(fn func(ctx context.Context, st *api.JobStatus) error) {
	if l != nil {
		l.update(func() { l.fill = fn })
	}
}

// update changes the line under the board's lock and has the board send it.
func (l *JobLine) update(change func()) {
	if l == nil {
		return
	}
	l.b.mu.Lock()
	change()
	l.b.mu.Unlock()
	l.b.Changed()
}

// Start starts a pass, unless one is under way: the line works, from
// nothing done of total (0 when not known). Within a pass a total other
// than 0 replaces the one before.
func (l *JobLine) Start(total int) {
	l.update(func() {
		if l.pass == nil {
			l.startLocked()
		}
		if total > 0 {
			l.st.Total = total
		}
		l.st.State, l.st.Reason = api.JobWorking, ""
	})
}

// StartAlone starts a pass as Start, unless one is under way: then it
// changes nothing and is false. Two jobs that share a line start with it,
// so neither counts into the other's pass or ends it.
func (l *JobLine) StartAlone() bool {
	started := false
	l.update(func() {
		if l.pass == nil {
			l.startLocked()
			started = true
		}
	})
	return started
}

// startLocked begins a pass from nothing done. The caller holds the
// board's lock.
func (l *JobLine) startLocked() {
	l.runs(l.b.now())
	l.pass = &jobPass{start: time.Now()}
	l.st.Done, l.st.Total, l.st.Later, l.st.Pending = 0, 0, 0, 0
	l.st.State, l.st.Reason = api.JobWorking, ""
}

// Begin starts a pass of n things to do when there are any, as Start.
func (l *JobLine) Begin(n int) {
	if n > 0 {
		l.Start(n)
	}
}

// Add counts n more done.
func (l *JobLine) Add(n int) { l.update(func() { l.st.Done += n }) }

// Progress says done of total; total 0 when not known.
func (l *JobLine) Progress(done, total int) {
	l.update(func() { l.st.Done, l.st.Total = done, total })
}

// Remaining says n are still due: the line's Pending, and its total what
// is done with them.
func (l *JobLine) Remaining(n int) {
	l.update(func() { l.st.Pending, l.st.Total = n, l.st.Done+n })
}

// Doing says what the work does now; an empty code says nothing.
func (l *JobLine) Doing(code, path string, count int) {
	l.update(func() { l.st.Now = api.JobNow{Code: code, Path: path, Count: count} })
}

// Failed counts n files the pass failed for.
func (l *JobLine) Failed(n int) {
	l.update(func() {
		if l.pass != nil {
			l.pass.failed += n
		}
	})
}

// Made counts n things the pass made: groups, tags fitted, names that
// reached the gate. Outside a pass it counts nothing.
func (l *JobLine) Made(n int) {
	l.update(func() {
		if l.pass != nil {
			l.pass.made += n
		}
	})
}

// Later says n files are to be read again later (in use, away).
func (l *JobLine) Later(n int) {
	l.update(func() {
		l.st.Later = n
		if l.pass != nil {
			l.pass.later = n
		}
	})
}

// Wait says the line waits, for an api.JobWait code or JobWaitsFor and a
// kind; what it did now is no longer said.
func (l *JobLine) Wait(reason string) {
	l.update(func() {
		l.st.State, l.st.Reason, l.st.Now = api.JobWaiting, reason, api.JobNow{}
	})
}

// Set changes the line as change says: what only one job has, such as
// NextMs or Reason.
func (l *JobLine) Set(change func(st *api.JobStatus)) { l.update(func() { change(&l.st) }) }

// End ends the pass under way, if one is, and the line is idle: done for
// no error, stopped when the work was cancelled, failed otherwise.
func (l *JobLine) End(err error) {
	switch {
	case err == nil:
		l.end(api.ActivityDone, "")
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		l.end(api.ActivityStopped, "")
	default:
		l.end(api.ActivityFailed, "")
	}
}

// Stop ends the pass under way, if one is, as stopped for the reason: the
// pill's reason of a hold or a pause.
func (l *JobLine) Stop(reason string) { l.end(api.ActivityStopped, reason) }

// end makes the line idle, and hands the board the pass that ended.
func (l *JobLine) end(result, reason string) {
	if l == nil {
		return
	}
	l.b.mu.Lock()
	a, ok := l.passLocked(result, reason)
	if ok {
		l.passEnded(l.b.now())
	}
	same := !ok && l.st.State == api.JobIdle && l.st.Reason == "" && l.st.Now == (api.JobNow{}) && l.st.Pending == 0
	l.pass = nil
	l.st.State, l.st.Reason, l.st.Now, l.st.Pending = api.JobIdle, "", api.JobNow{}, 0
	l.b.mu.Unlock()
	switch {
	case ok:
		l.b.ended(a)
	case !same:
		l.b.Changed()
	}
}

// passLocked is the pass under way as Recent activity keeps it; false
// when none is. The caller holds the board's lock.
func (l *JobLine) passLocked(result, reason string) (api.Activity, bool) {
	p := l.pass
	if p == nil {
		return api.Activity{}, false
	}
	a := api.Activity{
		Kind: l.st.Kind, Model: l.st.Model, StartMs: p.start.UnixMilli(), EndMs: time.Now().UnixMilli(),
		Result: result, Reason: reason, Files: l.st.Done, Failed: p.failed, Later: p.later, Made: p.made,
	}
	if l.st.Kind == api.JobScan {
		a.Path = l.st.Now.Path
	}
	return a, true
}

// Changed has the board send the line again: what fill reads changed.
func (l *JobLine) Changed() {
	if l != nil {
		l.b.Changed()
	}
}

// Running says a pass is under way.
func (l *JobLine) Running() bool {
	if l == nil {
		return false
	}
	l.b.mu.Lock()
	defer l.b.mu.Unlock()
	return l.pass != nil
}

// Snapshot is the line as its job keeps it.
func (l *JobLine) Snapshot() api.JobStatus {
	if l == nil {
		return api.JobStatus{}
	}
	l.b.mu.Lock()
	defer l.b.mu.Unlock()
	return l.st
}

// read is the line as the board sends it: the job's state, completed by
// fill.
func (l *JobLine) read(ctx context.Context) (api.JobStatus, error) {
	l.b.mu.Lock()
	st, fill := l.settled(l.b.now()), l.fill
	l.b.mu.Unlock()
	if fill == nil {
		return st, nil
	}
	err := fill(ctx, &st)
	return st, err
}

// NextIn says the line's next pass is due in d.
func NextIn(l *JobLine, d time.Duration) {
	next := time.Now().Add(d).UnixMilli()
	l.Set(func(st *api.JobStatus) { st.NextMs = next })
}

// Checked says how a library check ended: passed, or failed.
func Checked(l *JobLine, err error) {
	l.End(err)
	if err == nil {
		l.Set(func(st *api.JobStatus) { st.Reason = api.JobCheckPassed })
	}
}
