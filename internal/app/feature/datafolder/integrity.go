package datafolder

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/job"
	"reflib/internal/sqlitedb"
)

// BackgroundCheckAfter is how long after start the quick check of
// library.db runs, when the start-up window did not run it (ADR 0046 §6).
const BackgroundCheckAfter = time.Minute

// checkedLately is how recent a check of the start-up window must be for
// the background check to be left out.
const checkedLately = 10 * time.Minute

// Integrity is the health of library.db while the app runs (board 44): the
// quick check in the background a minute after start, the full check on
// request, and a damaged file, which pauses the background work for the
// rest of the run. Make it with NewIntegrity.
type Integrity struct {
	path     string
	sessions *Sessions
	// Damaged is told when the file is found damaged: the backlog stops.
	// nil tells no one. Set it before Start.
	Damaged func()
	// Problems is told of a failed check. nil tells no one.
	Problems *job.Problems
	// Line is the library check's line of the Queue. nil reports to no one.
	Line *job.JobLine
	// After is how long after Start the background check runs.
	After time.Duration
	// quick and full are the checks; the tests replace them.
	quick func(ctx context.Context, path string) error
	full  func(ctx context.Context, path string, progress func(done, total int)) error

	life    job.Group
	started atomic.Bool // Start ran: a second one does nothing
	mu      sync.Mutex
	now     api.LibraryHealth
}

// NewIntegrity follows library.db at path, with the session record of its
// data folder.
func NewIntegrity(path string, sessions *Sessions) *Integrity {
	s := sessions.Now()
	return &Integrity{
		path: path, sessions: sessions, After: BackgroundCheckAfter,
		quick: sqlitedb.QuickCheckReadOnly, full: sqlitedb.IntegrityCheck,
		now: api.LibraryHealth{
			CheckedMs: s.CheckedMs, CheckKind: s.CheckKind, CheckOK: s.CheckOK, RestoredMs: s.RestoredMs,
			RestoreDroppedMs: s.RestoreDroppedMs,
		},
	}
}

// Start takes what the start-up window left in the record: a file opened
// anyway is damaged now, and a copy put in place is said once. It then
// runs the background check, unless the window checked the file lately.
// Only the first Start does anything.
func (g *Integrity) Start() {
	if g.started.Swap(true) {
		return
	}
	s := g.sessions.Now()
	if s.OpenAnyway || s.Damaged {
		g.markDamaged(s.Problem)
	}
	g.record(func(r *Session) { r.OpenAnyway, r.RestoredMs, r.RestoreDroppedMs = false, 0, 0 })
	if s.Damaged || time.Since(time.UnixMilli(s.CheckedMs)) < checkedLately {
		return
	}
	g.life.Go(func(ctx context.Context) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(g.After):
		}
		g.run(ctx, api.CheckQuick, func(ctx context.Context) error { return g.quick(ctx, g.path) })
	})
}

// Kind names the job (Job): the library check's line of the Queue.
func (*Integrity) Kind() string { return api.JobCheck }

// Kick does nothing: the background check runs once, a while after the
// start, and the owner starts any other.
func (*Integrity) Kick() {}

// Stop ends a check that runs and waits for it.
func (g *Integrity) Stop() { g.life.Stop() }

// Halt ends a check that runs without waiting for it; Stop waits.
func (g *Integrity) Halt() { g.life.Halt() }

// ThumbsRemade says the start set a damaged thumbs.db aside, for the toast.
func (g *Integrity) ThumbsRemade() {
	g.set(func(h *api.LibraryHealth) { h.ThumbsRemade = true })
}

// VectorsRemade says the start set a damaged vectors.db aside, for the
// toast: image search is made again from the pictures (board 44).
func (g *Integrity) VectorsRemade() {
	g.set(func(h *api.LibraryHealth) { h.VectorsRemade = true })
}

// Health is the state of the file.
func (g *Integrity) Health() api.LibraryHealth {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.now
}

// CheckNow starts the full check, unless one runs; Health follows it.
func (g *Integrity) CheckNow() {
	g.mu.Lock()
	running := g.now.Running
	g.now.Running, g.now.Done, g.now.Total = true, 0, 0
	g.mu.Unlock()
	if running {
		return
	}
	progress := func(done, total int) { g.set(func(h *api.LibraryHealth) { h.Done, h.Total = done, total }) }
	ok := g.life.Go(func(ctx context.Context) {
		defer g.set(func(h *api.LibraryHealth) { h.Running = false })
		g.run(ctx, api.CheckFull, func(ctx context.Context) error { return g.full(ctx, g.path, progress) })
	})
	if !ok {
		g.set(func(h *api.LibraryHealth) { h.Running = false })
	}
}

// run runs a check and records how it ended. A check stopped by the end
// of the app records nothing.
func (g *Integrity) run(ctx context.Context, kind string, check func(context.Context) error) {
	logger.Info("library check", "kind", kind, "path", g.path)
	g.Line.Start(0)
	err := check(ctx)
	if ctx.Err() != nil {
		g.Line.End(ctx.Err())
		return
	}
	job.Checked(g.Line, err)
	at := time.Now().UnixMilli()
	g.set(func(h *api.LibraryHealth) { h.CheckedMs, h.CheckKind, h.CheckOK = at, kind, err == nil })
	g.record(func(r *Session) { r.CheckedMs, r.CheckKind, r.CheckOK = at, kind, err == nil })
	if err == nil {
		logger.Info("library check passed", "kind", kind)
		return
	}
	logger.Error("library check failed", "kind", kind, "err", err)
	problem := sqlitedb.FirstProblem(err)
	g.record(func(r *Session) { r.Damaged, r.Problem = true, problem })
	g.Problems.Add(api.ProblemLibrary, api.ProblemLibraryDamaged, g.path)
	g.markDamaged(problem)
}

// markDamaged pauses the background work and keeps the banner up.
func (g *Integrity) markDamaged(problem string) {
	g.set(func(h *api.LibraryHealth) { h.Damaged, h.Problem = true, problem })
	if g.Damaged != nil {
		g.Damaged()
	}
}

func (g *Integrity) set(change func(*api.LibraryHealth)) {
	g.mu.Lock()
	change(&g.now)
	g.mu.Unlock()
}

// record changes the session record; a failure is logged.
func (g *Integrity) record(change func(*Session)) { recordCheck(g.sessions, change) }

// recordCheck changes the session record for a check of library.db; a
// failure is logged.
func recordCheck(sessions *Sessions, change func(*Session)) {
	if err := sessions.Change(change); err != nil {
		logger.Error("write the session record", "file", SessionFile, "err", err)
	}
}

// LibraryHealth is the last check of library.db, a full check running, and
// what the start did to a damaged file.
func (d *Data) LibraryHealth() (api.LibraryHealth, error) {
	if d.Integrity == nil {
		return api.LibraryHealth{}, apierr.NotBuilt()
	}
	return d.Integrity.Health(), nil
}

// CheckLibrary starts the full check of library.db.
func (d *Data) CheckLibrary() error {
	if d.Integrity == nil {
		return apierr.NotBuilt()
	}
	d.Integrity.CheckNow()
	return nil
}

// TakeImport is the export the start-up window chose to fill the new
// library from, once: the record forgets it.
func (g *Integrity) TakeImport() string {
	path := g.sessions.Now().ImportPath
	if path != "" {
		g.record(func(r *Session) { r.ImportPath = "" })
	}
	return path
}
