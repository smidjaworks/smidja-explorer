package app

import (
	"context"
	"errors"
	"time"

	"reflib/internal/api"
	"reflib/internal/index"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// What the jobs tell their lines of the Queue (board 6), kept here so each
// job's own code changes by a call or two.

// errExchangeFailed and errDownloadFailed end a line as failed; the
// export's and the model's own screens say why.
var (
	errExchangeFailed = errors.New("the export or import failed")
	errDownloadFailed = errors.New("the download failed")
)

// sourcesLine is the line of the reading of sources.
func (k *Core) sourcesLine() *JobLine { return k.Jobs.Line(api.JobSources, "") }

// UseLines gives the lines of the Queue to the parts built beside the
// core (the clean-up, the library check) and reads when each line last
// finished. Call it once they are set, before the jobs start.
func (k *Core) UseLines(ctx context.Context) error {
	if k.Cleanup != nil {
		k.Cleanup.Line = k.Jobs.Line(api.JobCleanup, "")
	}
	if k.Integrity != nil {
		k.Integrity.Line = k.Jobs.Line(api.JobCheck, "")
		if h := k.Integrity.Health(); h.CheckOK && h.CheckedMs > 0 {
			k.Integrity.Line.Set(func(st *api.JobStatus) { st.Reason = api.JobCheckPassed })
		}
	}
	return k.Jobs.Load(ctx)
}

// modelLines gives the models' work its lines: one per model in a role,
// and the census'.
func (k *Core) modelLines(d *Describe, census *Census) {
	if d != nil {
		d.Jobs = k.Jobs
		k.Jobs.Models = d.Lines
	}
	if census != nil {
		census.Line = k.Jobs.Line(api.JobCensus, "")
	}
}

// lineStarts starts the scans' line on a walk of path, one of the library
// folders known in this run.
func (s *Scans) lineStarts(path string) {
	s.mu.Lock()
	folders := len(s.status)
	s.added = 0
	s.mu.Unlock()
	s.Line.Start(0)
	s.Line.Doing(api.NowListing, path, folders)
}

// lineFound says the files a walk found so far, with those the watches
// added since it began.
func (s *Scans) lineFound(p index.Progress) {
	s.mu.Lock()
	added := s.added
	s.mu.Unlock()
	s.Line.Progress(p.Files+added, 0)
}

// watchAdded counts on the scans' line the files a watch added: its
// "files found" goes on after the walk.
func (s *Scans) watchAdded(n int) {
	if n <= 0 {
		return
	}
	s.mu.Lock()
	s.added += n
	s.mu.Unlock()
	s.Line.Add(n)
}

// watchingLocked says the scans watch the library folders once no walk is
// left. The caller holds s.mu.
func (s *Scans) watchingLocked() {
	if len(s.watches) == 0 {
		return
	}
	s.Line.Wait(api.JobWaitWatching)
	s.Line.Doing("", "", len(s.watches))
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

// nextIn says the line's next pass is due in d.
func nextIn(l *JobLine, d time.Duration) {
	next := time.Now().Add(d).UnixMilli()
	l.Set(func(st *api.JobStatus) { st.NextMs = next })
}

// checked says how a library check ended: passed, or failed.
func checked(l *JobLine, err error) {
	l.End(err)
	if err == nil {
		l.Set(func(st *api.JobStatus) { st.Reason = api.JobCheckPassed })
	}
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
	case transfer.Finished:
		l.Failed(len(s.Failed))
		l.Progress(s.Done, s.Files)
		l.End(nil)
	case transfer.Cancelled:
		l.End(context.Canceled)
	}
}

// Note follows the events the board has no job for: a model's download,
// from models.changed. It hands every event on to emit.
func (b *JobBoard) Note(emit Emit) Emit {
	return func(name string, data any) {
		if ev, ok := data.(api.ModelsChanged); ok && name == api.EvModelsChanged && ev.ID != "" {
			b.download(ev)
		}
		emit(name, data)
	}
}

// download follows one model's download: it works while the model
// downloads, with bytes done of its size, and ends when it stops.
func (b *JobBoard) download(ev api.ModelsChanged) {
	l := b.Line(api.JobDownload, ev.ID)
	switch {
	case ev.State == string(c.ModelDownloading):
		l.Start(0)
		l.Progress(int(ev.Done), int(ev.Total))
	case !l.Running():
	case ev.State == string(c.ModelFailed):
		l.End(errDownloadFailed)
	case ev.State == string(c.ModelPaused):
		l.Stop("")
	default:
		l.End(nil)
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
