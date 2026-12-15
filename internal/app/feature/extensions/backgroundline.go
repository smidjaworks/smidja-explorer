package extensions

import (
	"context"
	"errors"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/job"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"

	c "reflib/internal/contracts"
)

// One extension's background line (background.go): a pass asks about the
// files due, those with no result of this extension and not held back by
// the never-send rules, newest first; one file a call, paced by perMinute,
// with the background retries. A file answered meanwhile is passed over
// before the pace's wait. A file answered is never asked again by the
// line, by whatever version of the extension (docs/design/extensions.md
// §11: a result of an older version still counts; only Ask again for all
// asks again), so a pass cut by the quit goes on at the next start. What
// a call gave goes into Sent, the answer is kept as Find source online
// keeps it (keepResult), and the sources are read again every few files.
// A tool not reachable is tried again a minute later, then every ten
// minutes; rate_limited and unavailable wait their retryAfter; any other
// failure passes the file over for this run, and counts towards the
// switch-off as every call's does.

// reasonBackground is source.find's reason for the background line.
const reasonBackground = "background"

// rereadEvery is how many files' answers are kept before their sources are
// read again; the rest at the pass's end.
const rereadEvery = 20

// findChunk is how many files' results are read at once.
const findChunk = 500

// findState is one line's run.
type findState struct {
	plan linePlan
	line *job.JobLine
	run  *commandRun // the calls as Find source online makes them
	skip map[c.FileID]bool
	// last is when the last call began; unreachable the tries in a row
	// that found the tool not reachable.
	last        time.Time
	unreachable int
}

// runFinder is the line of p until ctx ends; wake has it look for files
// at once.
func (x *Extensions) runFinder(ctx context.Context, p linePlan, wake <-chan struct{}) {
	s := &findState{plan: p, line: x.b.Jobs.Line(api.JobExtensionFind, p.e.ID), skip: map[c.FileID]bool{}}
	s.run = findRun(ctx, p.e, p.m, reasonBackground)
	defer s.line.End(context.Canceled)
	for job.Turn(ctx, x.find.isHeld) {
		todo, err := x.findTodo(ctx, s)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			logger.Error("list the files of a background line", "extension", p.e.ID, "err", err)
			s.line.End(err)
			job.Sleep(ctx, x.find.times.retry)
		case len(todo) == 0:
			s.line.End(nil)
			if x.find.idle != nil {
				x.find.idle()
			}
			idleFor(ctx, x.find.times.poll, wake)
		default:
			x.findPass(ctx, s, todo)
		}
	}
}

// idleFor waits for a wake, poll or ctx's end.
func idleFor(ctx context.Context, poll time.Duration, wake <-chan struct{}) {
	timer := time.NewTimer(poll)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-wake:
	case <-timer.C:
	}
}

// findTodo are the files due: those of the scope the assembly lists, less
// those passed over in this run and those the extension answered, by any
// version.
func (x *Extensions) findTodo(ctx context.Context, s *findState) ([]c.FileID, error) {
	if x.FindFiles == nil {
		return nil, nil
	}
	ids, err := x.FindFiles(ctx, s.run.scope)
	if err != nil {
		return nil, err
	}
	ids = slices.DeleteFunc(ids, func(id c.FileID) bool { return s.skip[id] })
	var due []c.FileID
	for chunk := range slices.Chunk(ids, findChunk) {
		results, err := x.store.ExtensionResultsFor(ctx, chunk)
		if err != nil {
			return nil, err
		}
		for _, id := range chunk {
			if _, ok := foundVersion(results[id], s.plan.e.ID); !ok {
				due = append(due, id)
			}
		}
	}
	return due, nil
}

// foundVersion is the version whose source.find answer of the extension id
// is among rs; false for none.
func foundVersion(rs []c.ExtensionResult, id string) (string, bool) {
	for _, r := range rs {
		if r.Extension == id && r.Hook == extensions.HookSourceFind {
			return r.Version, true
		}
	}
	return "", false
}

// findPass asks about the files of todo in turn, until they are done, the
// line is held or ctx ends.
func (x *Extensions) findPass(ctx context.Context, s *findState, todo []c.FileID) {
	s.line.Start(len(todo))
	s.line.Progress(0, len(todo))
	defer x.readFound(s, 0)
	for i := 0; i < len(todo); {
		if !job.Turn(ctx, x.find.isHeld) {
			return
		}
		if x.answeredNow(ctx, s, todo[i]) {
			i++
			s.line.Progress(i, len(todo))
			continue
		}
		if !x.pace(ctx, s) {
			return
		}
		next, ok := x.askOne(ctx, s, todo[i])
		if !ok {
			return
		}
		if next {
			i++
			s.line.Progress(i, len(todo))
		}
	}
}

// pace waits until the next call is due by the manifest's perMinute;
// false once ctx ends.
func (x *Extensions) pace(ctx context.Context, s *findState) bool {
	every := x.find.times.pace
	if every == 0 {
		every = time.Minute / time.Duration(perMinuteOf(s.plan.m))
	}
	if wait := time.Until(s.last.Add(every)); wait > 0 && !job.Sleep(ctx, wait) {
		return false
	}
	s.last = time.Now()
	return true
}

// askOne asks about one file: next says the line goes on to the next file,
// ok false that ctx ended.
func (x *Extensions) askOne(ctx context.Context, s *findState, id c.FileID) (next, ok bool) {
	sentBefore := s.run.sent
	err := x.findOne(s.run, []c.FileID{id})
	x.readFound(s, rereadEvery)
	if ctx.Err() != nil {
		return false, false
	}
	if err == nil {
		s.unreachable = 0
		if s.run.sent == sentBefore { // held back by the never-send rules, or outside the scope now
			s.skip[id] = true
		}
		return true, true
	}
	wait, again := x.find.times.waitAfter(&s.unreachable, err)
	if !again {
		logger.Debug("a background source.find failed", "extension", s.plan.e.ID, "file", id, "err", err)
		s.skip[id] = true
		s.line.Failed(1)
		return true, wait == 0 || waitLine(ctx, s.line, wait)
	}
	return false, waitLine(ctx, s.line, wait)
}

// answeredNow says whether the file was answered meanwhile (Find source
// online asked about it).
func (x *Extensions) answeredNow(ctx context.Context, s *findState, id c.FileID) bool {
	results, err := x.store.ExtensionResultsFor(ctx, []c.FileID{id})
	if err != nil {
		return false
	}
	_, ok := foundVersion(results[id], s.plan.e.ID)
	return ok
}

// waitAfter is how long a line waits before it asks about the same file
// again after err, or, again false for a failure of the file, before it
// goes on to the next. unreachable counts the tries in a row that found
// the tool not reachable.
func (t findTimes) waitAfter(unreachable *int, err error) (wait time.Duration, again bool) {
	f := call.AsFailure(err)
	var own *fileError
	switch {
	case errors.As(err, &own): // the tool is not to blame: the file is passed over, and the app given time
		return t.retry, false
	case f != nil && f.Kind == call.KindError && f.Code == extensions.CodeRateLimited:
		return orWait(f.RetryAfter, t.unreachable), true
	case f != nil && f.Kind == call.KindError && f.Code == extensions.CodeUnavailable:
		return orWait(f.RetryAfter, t.unavailable), true
	case f == nil || f.Kind == call.KindRefused: // not reachable, or refused before the call (its tool not started)
		*unreachable++
		if *unreachable > unreachableTries {
			return t.unreachableLong, true
		}
		return t.unreachable, true
	}
	return 0, false
}

// orWait is d, or otherwise when d is none.
func orWait(d, otherwise time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return otherwise
}

// waitLine has line wait for d, its next try shown; false once ctx ends.
func waitLine(ctx context.Context, line *job.JobLine, d time.Duration) bool {
	line.Wait(api.JobWaitSchedule)
	job.NextIn(line, d)
	ok := job.Sleep(ctx, d)
	line.Set(func(st *api.JobStatus) { st.NextMs = 0 })
	line.Start(0)
	return ok
}

// readFound has the sources of the files answered read again once at
// least most wait (0: all).
func (x *Extensions) readFound(s *findState, most int) {
	if len(s.run.reread) == 0 || len(s.run.reread) < most {
		return
	}
	x.readAgain(s.run.ctx, s.run.replyWriter)
	s.run.reread = nil
}
