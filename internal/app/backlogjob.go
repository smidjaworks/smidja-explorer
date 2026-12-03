package app

import (
	"context"
	"errors"
	"log"
	"time"

	"reflib/internal/api"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// one runs one thumbnail job and records how it ended. It returns
// errWorkerGone, leaving the job running, when the worker went away under
// it, and errStopped when a write failed and stopped the backlog.
func (b *Backlog) one(ctx context.Context, j c.Job) error {
	err := b.fill(ctx, j.File)
	b.gave(ctx, j.File, err)
	switch {
	case err == nil:
		err = b.lib.Complete(ctx, j.ID)
	case errors.Is(err, errAway):
		err = b.lib.Postpone(ctx, j.ID, time.Now().Add(backlogRetry), c.JobErrAway)
	case errors.Is(err, errNoThumb):
		b.problem(ctx, j.File, failReason(err))
		b.Line.Failed(1)
		err = b.lib.Fail(ctx, j.ID, failReason(err))
	case errors.Is(err, worker.ErrHung):
		b.hung(j)
		return errWorkerGone
	case errors.Is(err, worker.ErrStopped) || !b.ready():
		return errWorkerGone
	case ctx.Err() != nil:
		return b.lib.Release(context.Background(), []c.JobID{j.ID})
	case b.stop(err):
		return errStopped
	default:
		log.Printf("thumbnail of file %d: %v", j.File, err)
		b.problem(ctx, j.File, retryReason(err))
		err = b.lib.Retry(ctx, j.ID, time.Now().Add(backlogRetry), retryReason(err))
	}
	if b.stop(err) {
		return errStopped
	}
	if err != nil && ctx.Err() == nil {
		log.Printf("backlog: job %d: %v", j.ID, err)
	}
	b.count()
	return nil
}

// fill makes what the job asks for. A file that left, or that has no
// thumbnail to make, needs nothing: its job is done.
func (b *Backlog) fill(ctx context.Context, id c.FileID) error {
	files, err := b.lib.Files(ctx, []c.FileID{id})
	if err != nil || len(files) == 0 {
		return err
	}
	f := files[0]
	if f.Missing || !f.DeletedAt.IsZero() || b.thumbs.Version(f) == "" {
		return nil
	}
	path, err := b.lib.Path(ctx, id)
	if err != nil {
		return err
	}
	if awayIn(ctx, b.lib, b.thumbs.Files, path) != "" {
		return errAway
	}
	b.Work.Took(workTask{lane: api.LaneThumbnail, kind: string(c.JobThumbnail)}, []api.LaneFile{laneFile(f, path)})
	err = b.thumbs.Fill(ctx, f, path)
	if errors.Is(err, errNoThumb) && awayIn(ctx, b.lib, b.thumbs.Files, path) != "" {
		return errAway // its drive went while the worker read it
	}
	return err
}

// gave tells the work log what came of a thumbnail (board 95): done,
// failed with its code, lost with the worker, or back to the line when the
// drive went or the work stopped. A file never handed is not told.
func (b *Backlog) gave(ctx context.Context, file c.FileID, err error) {
	lane, files := api.LaneThumbnail, []c.FileID{file}
	switch {
	case err == nil:
		b.Work.Gave(lane, file, done(0, 0))
	case errors.Is(err, errAway) || ctx.Err() != nil:
		b.Work.Dropped(lane, files)
	case errors.Is(err, errNoThumb):
		b.Work.Gave(lane, file, failedFor(failReason(err)))
	default:
		if errors.Is(err, worker.ErrStopped) || errors.Is(err, worker.ErrHung) {
			b.Work.Lost(lane, files)
		}
		b.Work.Gave(lane, file, failedFor(retryReason(err)))
	}
}

// errAway is a job whose library folder cannot be reached: an unplugged
// drive. It waits for the drive instead of failing for good.
var errAway = errors.New("its library folder cannot be reached")

// problem records a thumbnail that failed, by the file's path, for the
// diagnostics page.
func (b *Backlog) problem(ctx context.Context, id c.FileID, code string) {
	if b.Problems == nil {
		return
	}
	path, err := b.lib.Path(ctx, id)
	if err != nil {
		path = ""
	}
	b.Problems.Add(api.ProblemThumbnail, code, path)
}

// failReason is the code a failed job keeps: the worker's, which the queue
// screen turns into words.
func failReason(err error) string {
	var w *c.WorkerError
	if errors.As(err, &w) {
		return w.Code
	}
	return c.ErrDecodeFailed
}

// retryReason is the code a job keeps for a failure that may pass; the log
// has the error itself. A model's file that stopped the worker, even when
// sent again alone (models.runBatch), keeps the crash or the deadline as
// its reason, as a thumbnail's does.
func retryReason(err error) string {
	var w *c.WorkerError
	switch {
	case errors.As(err, &w):
		return w.Code
	case errors.Is(err, worker.ErrHung):
		return c.JobErrTimeout
	case errors.Is(err, worker.ErrStopped):
		return c.JobErrCrashed
	}
	return c.JobErrOther
}

// hung counts an attempt on the job the worker was killed for, as taking
// too long. It is no longer running, so the crash that follows does not
// blame it again; the others in flight become suspects.
func (b *Backlog) hung(j c.Job) {
	log.Printf("thumbnail of file %d: the worker took too long and was stopped", j.File)
	b.problem(context.Background(), j.File, c.JobErrTimeout)
	if err := b.lib.Retry(context.Background(), j.ID, time.Now().Add(backlogRetry), c.JobErrTimeout); err != nil {
		log.Printf("backlog: job %d: %v", j.ID, err)
	}
}

// count records a job that ended and reports the progress.
func (b *Backlog) count() {
	b.mu.Lock()
	b.finished++
	b.mu.Unlock()
	b.Line.Add(1)
}

// Status is how far the backlog is. A refill ends here, when the queue is
// found empty.
func (b *Backlog) Status(ctx context.Context) (api.JobStatus, error) {
	counts, err := b.lib.CountJobs(ctx, c.JobThumbnail)
	if err != nil {
		return api.JobStatus{}, err
	}
	b.mu.Lock()
	empty := counts.Pending+counts.Running == 0
	refilled := empty && b.refill
	if empty {
		b.finished, b.refill = 0, false // the next backlog counts from nothing
	}
	st := api.JobStatus{
		Kind: string(c.JobThumbnail), Pending: counts.Pending, Running: counts.Running,
		Failed: counts.Failed, Done: b.finished, Paused: b.pausedLocked() || b.kinds[api.JobThumbnail],
		Refill: b.refill,
	}
	b.mu.Unlock()
	if refilled && b.RefillDone != nil {
		b.RefillDone()
	}
	return st, nil
}

// progress has the board send the thumbnails' line with the others; now
// is kept for the callers' sake, the board sends at most once a second.
func (b *Backlog) progress(bool) { b.Line.Changed() }

// fillLine completes the thumbnails' line from the queue: what is due,
// with the worker, failed and done since it was last empty; it works while
// anything is due.
func (b *Backlog) fillLine(ctx context.Context, st *api.JobStatus) error {
	own, err := b.Status(ctx)
	if err != nil {
		return err
	}
	st.Pending, st.Running, st.Failed, st.Done = own.Pending, own.Running, own.Failed, own.Done
	st.Paused, st.Refill = own.Paused, own.Refill
	if own.Pending+own.Running > 0 && st.State == api.JobIdle {
		st.State = api.JobWorking
	}
	return nil
}

// Background is whether background work runs, and why not.
func (b *Backlog) Background() api.BackgroundState { return b.background(b.stateRevs.last()) }

// background is the state with its revision, with the heavy work's hold
// and the owner's override when Heavy is set.
func (b *Backlog) background(rev api.Rev) api.BackgroundState {
	st := b.lightState(rev)
	if b.Heavy != nil {
		b.Heavy(&st)
	}
	return st
}

// Announce sends background.state again: the heavy work's hold or the
// owner's override changed.
func (b *Backlog) Announce() {
	b.sendBackground()
	b.progress(true)
}

// lightState is the backlog's own state.
func (b *Backlog) lightState(rev api.Rev) api.BackgroundState {
	b.mu.Lock()
	defer b.mu.Unlock()
	st := api.BackgroundState{Rev: rev, Light: api.BackgroundRun, Heavy: api.BackgroundRun, PausedKinds: b.pausedKindsLocked()}
	switch {
	case b.damaged: // nothing helps in this run
		st.Light, st.Heavy, st.Reason = api.BackgroundPaused, api.BackgroundPaused, api.ReasonLibraryDamaged
	case b.stopped != "": // nothing else helps until the write works
		st.Light, st.Heavy, st.Reason = api.BackgroundPaused, api.BackgroundPaused, b.stopped
	case b.paused: // the owner's pause is the one to undo first
		st.Light, st.Heavy, st.Reason = api.BackgroundPaused, api.BackgroundPaused, api.ReasonUserPause
	case b.held != "":
		st.Light, st.Heavy, st.Reason = api.BackgroundPaused, api.BackgroundPaused, b.held
	}
	return st
}

func (b *Backlog) sendBackground() {
	b.stateRevs.send(b.Emit, api.EvBackgroundState, func(rev api.Rev) (any, bool) { return b.background(rev), true })
}

// Queue gives the backlog the images of a library folder that the worker
// has not read: of the folder with everything below it when dirs is nil,
// otherwise of those folders alone, as files that just appeared.
func (b *Backlog) Queue(ctx context.Context, root string, dirs []c.DirID) error {
	q := c.Query{Kinds: []c.MediaKind{c.KindImage}, Unprobed: true, Dirs: dirs, ShowHidden: b.ShowHidden != nil && b.ShowHidden()}
	if dirs != nil {
		return b.queue(ctx, q, c.PriorityNew)
	}
	d, ok, err := b.libraryRoot(ctx, root)
	if err != nil || !ok {
		return err
	}
	q.Dirs, q.Recursive, q.InLibrary = []c.DirID{d.ID}, true, true
	return b.queue(ctx, q, c.PriorityBacklog)
}

// libraryRoot is the row of the library folder at root, read without
// changing it: a library folder on a drive that is away keeps its missing
// mark. ok is false when root is no longer a library folder.
func (b *Backlog) libraryRoot(ctx context.Context, root string) (c.Dir, bool, error) {
	marked, err := b.lib.LibraryDirs(ctx)
	if err != nil {
		return c.Dir{}, false, err
	}
	key := c.PathKey(root)
	for _, d := range marked {
		if c.PathKey(d.Path) == key {
			return d, true, nil
		}
	}
	return c.Dir{}, false, nil
}

// Refill gives the backlog every image of the library folders roots, read
// or not, at the lowest priority: their thumbnails are made again after the
// thumbnail settings changed (ADR 0026). A job makes the normal size, and
// the large size of a file that had one.
func (b *Backlog) Refill(ctx context.Context, roots []c.Dir) error {
	for _, d := range roots {
		q := c.Query{
			Kinds: []c.MediaKind{c.KindImage}, Dirs: []c.DirID{d.ID}, Recursive: true, InLibrary: true,
			ShowHidden: b.ShowHidden != nil && b.ShowHidden(),
		}
		if err := b.queue(ctx, q, c.PriorityRefill); err != nil {
			return err
		}
	}
	b.SetRefill(true) // after the jobs: an empty queue ends the refill
	b.progress(true)
	return nil
}

// SetRefill says that the queue holds a refill an earlier run started.
func (b *Backlog) SetRefill(on bool) {
	b.mu.Lock()
	b.refill = on
	b.mu.Unlock()
}

// queue makes a job of each file q finds, at priority.
func (b *Backlog) queue(ctx context.Context, q c.Query, priority c.Priority) error {
	ids, err := b.lib.QueryIDs(ctx, q)
	if err != nil || len(ids) == 0 {
		return err
	}
	jobs, err := b.jobsFor(ctx, ids, priority)
	if err != nil || len(jobs) == 0 {
		return err
	}
	if err := b.lib.Ensure(ctx, jobs, false); err != nil {
		return err
	}
	b.Kick()
	b.progress(true)
	return nil
}

// queueChunk is how many file rows Queue reads at once.
const queueChunk = 1000

// jobsFor makes a job of each file the worker can draw, but for an excluded name.
func (b *Backlog) jobsFor(ctx context.Context, ids []c.FileID, priority c.Priority) ([]c.Job, error) {
	jobs := make([]c.Job, 0, len(ids))
	for start := 0; start < len(ids); start += queueChunk {
		files, err := b.lib.Files(ctx, ids[start:min(start+queueChunk, len(ids))])
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			if b.thumbs.Version(f) != "" && (b.Skip == nil || !b.Skip(f.Name)) {
				jobs = append(jobs, c.Job{File: f.ID, Kind: c.JobThumbnail, Priority: priority})
			}
		}
	}
	return jobs, nil
}
