package app

import (
	"context"
	"errors"

	"reflib/internal/api"
	"reflib/internal/transfer"
)

// What the jobs tell their lines of the Queue (board 6), kept here so each
// job's own code changes by a call or two.

// errExchangeFailed ends a line as failed; the export's and the import's
// own screens say why.
var errExchangeFailed = errors.New("the export or import failed")

// UseLines reads when each line of the Queue last finished, and has the
// library check's line say a check passed that the start-up window made.
// Call it before the jobs start. (Each job has its line from the setter
// that registers it.)
func (k *Core) UseLines(ctx context.Context) error {
	if k.Integrity != nil {
		if h := k.Integrity.Health(); h.CheckOK && h.CheckedMs > 0 {
			k.Integrity.Line.Set(func(st *api.JobStatus) { st.Reason = api.JobCheckPassed })
		}
	}
	return k.Jobs.Load(ctx)
}

// lineStarts starts the merge's line when files are due, and returns how
// many are; a count that cannot be read starts nothing.
func (m *Merge) lineStarts(ctx context.Context) int {
	due, err := m.lib.CountMergeDue(ctx)
	if err != nil {
		return 0
	}
	m.Line.Begin(due)
	m.Line.Remaining(due)
	return due
}

// merged counts n files merged of due, and returns how many are left.
func (m *Merge) merged(n, due int) int {
	if !m.Line.Running() {
		m.Line.Start(0) // files marked since the pass began
	}
	m.Line.Add(n)
	due = max(due-n, 0)
	m.Line.Remaining(due)
	return due
}

// tagged says how many files were tagged since the last census, of the
// censusEvery it waits for; none leaves the line as it is.
func (s *Census) tagged(since int) {
	if since == 0 || s.Line.Running() {
		return
	}
	s.Line.Wait(api.JobWaitMoreTags)
	s.Line.Progress(since, censusEvery)
}

// classifyCountMax is the most tags due the classifier's line counts.
const classifyCountMax = 100_000

// fitting starts the classifier's pass on a batch of n tags due, and says
// how many are due in all: n, or a count when the batch was full.
func (k *Classifier) fitting(ctx context.Context, n int) {
	due := n
	if n == classifyFitBatch {
		if all, err := k.lib.ClassifierDue(ctx, classifyCountMax); err == nil {
			due = len(all)
		}
	}
	k.Line.Start(0)
	k.Line.Set(func(st *api.JobStatus) { st.Pending = due })
	k.Line.Doing(api.NowFitting, "", n)
}

// cleanupNext says when the clean-up is next due, from its interval and
// its last run.
func (u *Cleanup) cleanupNext(ctx context.Context) {
	every, err := storedCleanupEvery(ctx, u.lib)
	if err != nil {
		return
	}
	last, err := readSetting[CleanupRun](ctx, u.lib, keyCleanupLast)
	if err != nil {
		return
	}
	next := int64(0)
	if !last.At.IsZero() {
		next = last.At.Add(cleanupEvery[every]).UnixMilli()
	}
	u.Line.Set(func(st *api.JobStatus) { st.NextMs = next })
}

// exchangeLine follows an export or an import: it works while it runs,
// with what it has done of what it has to do.
func (k *Core) exchangeLine(x api.Exchange, running bool) {
	l := k.Jobs.Line(x.Kind, "")
	if !running {
		return
	}
	l.Start(0)
	l.Progress(x.Done, x.Total)
	l.Doing(api.NowFile, x.Path, 0)
}

// exchangeEnded ends the line of an export or an import as it ended.
func (k *Core) exchangeEnded(x api.Exchange) {
	l := k.Jobs.Line(x.Kind, "")
	switch x.State {
	case api.ExchangeStopped:
		l.End(context.Canceled)
	case api.ExchangeFailed:
		l.End(errExchangeFailed)
	default:
		l.End(nil)
	}
}

// transferLine follows a copy or a move: it works while it runs or asks,
// and ends when it is done or cancelled.
func (k *Core) transferLine(s transfer.State) {
	l := k.Jobs.Line(api.JobTransfer, "")
	switch s.Phase {
	case transfer.Running, transfer.Asking:
		l.Start(s.Files)
		l.Progress(s.FilesDone, s.Files)
		code := api.NowCopying
		if s.Op == transfer.Move {
			code = api.NowMoving
		}
		l.Doing(code, s.Dest, s.Files)
		if s.Phase == transfer.Asking {
			l.Set(func(st *api.JobStatus) { st.Reason = api.JobAsking }) // it waits on the owner (board 137)
		}
	case transfer.Finished:
		l.Failed(len(s.Failed))
		l.Progress(s.Done, s.Files)
		l.End(nil)
	case transfer.Cancelled:
		l.End(context.Canceled)
	}
}

// follow tells the comparison's line how far it is while it runs: both
// taggers read the sample, so its files twice, the candidate's name with it.
func (k *Comparison) follow(st api.ComparisonProgress) {
	if st.State != api.ComparisonRunning && st.State != api.ComparisonHeld {
		return
	}
	k.Line.Progress(st.ActiveRead+st.CandidateRead, 2*st.Files)
	k.Line.Doing(api.NowCompare, st.Candidate, st.Reading)
}
