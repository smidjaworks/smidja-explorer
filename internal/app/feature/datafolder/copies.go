package datafolder

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"

	c "reflib/internal/contracts"
)

// The scheduled copies of library.db (ADR 0058, board 122): while the app
// runs, a whole copy of the file is written beside it, or in a folder the
// owner chose (copiesfolder.go), every day until the owner changes it, and the last few are kept. The app looks a while after
// the first screen is ready and then every hour; a copy is due when the
// last one is older than the interval, so a machine that was off catches
// up at its next start. A copy is made only of a file that passes the
// quick check, so a damaged file never pushes a sound copy out. It waits
// while the owner pauses background work, not for the governor's holds.

// CopyIntervals are what the setting offers; the first is the default.
var CopyIntervals = []string{api.CleanupDay, api.CleanupWeek, api.CleanupMonth, api.CopiesOff}

// The keys of the settings, the last copy and the last failure.
const (
	keyCopyEvery  = "libraryCopy"
	keyCopyKeep   = "libraryCopyKeep"
	keyCopyLast   = "libraryCopyLast"
	keyCopyFailed = "libraryCopyFailed"
)

// copyFirstWait is how long after the first screen the app first looks;
// copyLookEvery is how often it looks again; copyPoll how often the bytes
// written are read while a copy is made.
const (
	copyFirstWait = 5 * time.Minute
	copyLookEvery = time.Hour
	copyPoll      = 500 * time.Millisecond
)

// CopyRun is the last scheduled copy, or the last that failed: when, its
// name, and why it failed.
type CopyRun struct {
	At      time.Time `json:"at"`
	Path    string    `json:"path,omitempty"`
	Failed  string    `json:"failed,omitempty"` // an api.CopyFailed constant
	Problem string    `json:"problem,omitempty"`
}

// copySettingsIn checks the settings the UI sends: an interval and a count
// the setting offers, or the whole call is refused.
func copySettingsIn(s api.CopySettings) (api.CopySettings, error) {
	if !slices.Contains(CopyIntervals, s.Every) || !keepOffered(s.Keep) {
		return s, errCopySetting(s)
	}
	return s, nil
}

// keepOffered says whether the setting offers keeping n copies.
func keepOffered(n int) bool { return slices.Contains(api.CopiesKeep, n) }

// storedCopySettings are the stored settings, the defaults for those never
// stored or no longer offered.
func storedCopySettings(ctx context.Context, store c.SettingsStore) (api.CopySettings, error) {
	offered := func(v string) bool { return slices.Contains(CopyIntervals, v) }
	every, err := setting.ReadOffered(ctx, store, keyCopyEvery, offered, CopyIntervals[0])
	if err != nil {
		return api.CopySettings{}, err
	}
	keep, err := setting.ReadOffered(ctx, store, keyCopyKeep, keepOffered, api.CopiesKeepDefault)
	return api.CopySettings{Every: every, Keep: keep}, err
}

// Copies makes the scheduled copies of library.db and the copies the owner
// asks for, and keeps the restore chosen for the next start. The zero
// value is not usable; call NewCopies.
type Copies struct {
	store    c.SettingsStore
	path     string // library.db
	makeCopy func(ctx context.Context, keep int) (string, error)
	check    func(ctx context.Context) error
	held     func() bool
	// Line is the copies' line of the Queue. nil reports to no one.
	Line *job.JobLine
	// Emit sends library.copies. nil sends nothing.
	Emit event.Emit
	// Free is the bytes free on the drive of a path; nil is not asked.
	Free func(path string) (int64, error)

	force atomic.Bool // the owner asked for a copy
	// periodic is the schedule: the job starts once the first screen is
	// ready, ends a copy under way, and a kick has it look now.
	job.Periodic

	revs            event.Sequence
	mu              sync.Mutex
	running, paused bool
	done, total     int64
}

// NewCopies copies library.db at path and keeps its settings and last copy
// in store. makeCopy writes a copy and keeps the last keep; check is the
// quick check of the file, which must pass before a copy is made. held
// says whether the owner paused background work; a copy waits while it
// is. nil holds never.
func NewCopies(store c.SettingsStore, path string, makeCopy func(ctx context.Context, keep int) (string, error),
	check func(ctx context.Context) error, held func() bool,
) *Copies {
	u := &Copies{store: store, path: path, makeCopy: makeCopy, check: check, held: held}
	u.Periodic = job.NewPeriodic(api.JobCopy, copyFirstWait, copyLookEvery, u.look)
	return u
}

// UseCopies hands the core the copies and the emitter.
func (d *Data) UseCopies(u *Copies) {
	d.Copies = u
	u.Emit = d.Send
	u.Free = d.Plat.FreeSpace
	u.Line = d.Jobs.Line(api.JobCopy, "")
	d.Runner.Add(u)
}

// RunNow asks for a copy whatever the schedule says.
func (u *Copies) RunNow() {
	u.force.Store(true)
	u.Kick()
}

// look makes a copy when the owner asked for one or when one is due.
func (u *Copies) look(ctx context.Context) {
	defer u.copyNext(ctx)
	asked := u.force.Swap(false)
	if !asked {
		due, err := u.due(ctx, time.Now())
		if err != nil {
			logger.Error("library copy failed", "err", err)
		}
		if !due {
			return
		}
	}
	u.run(ctx, asked)
}

// due says whether the last copy is older than the interval; never when
// the setting is off.
func (u *Copies) due(ctx context.Context, now time.Time) (bool, error) {
	s, err := storedCopySettings(ctx, u.store)
	if err != nil {
		return false, err
	}
	every, on := job.Intervals[s.Every]
	if !on {
		return false, nil
	}
	last, err := setting.Read[CopyRun](ctx, u.store, keyCopyLast)
	if err != nil {
		return false, err
	}
	return job.Due(last.At, now, every), nil
}

// run makes one copy, once the owner's pause has ended and its folder can
// take it; asked says the owner asked for it.
func (u *Copies) run(ctx context.Context, asked bool) {
	if u.held != nil && u.held() {
		u.set(func() { u.paused = true })
		err := job.WaitWhile(ctx, u.held)
		u.set(func() { u.paused = false })
		if err != nil {
			return
		}
	}
	if err := u.ready(); err != nil {
		u.failed(ctx, err, asked)
		return
	}
	u.set(func() { u.running, u.done, u.total = true, 0, fileBytes(u.path) })
	defer u.set(func() { u.running, u.done, u.total = false, 0, 0 })
	u.Line.Start(0)
	stop := u.follow()
	err := u.copyOnce(ctx)
	stop()
	if err != nil && ctx.Err() == nil {
		u.failed(ctx, err, asked)
	}
	u.Line.End(err)
}

// follow reads the bytes of the copy written so far until the returned
// function is called.
func (u *Copies) follow() func() {
	return every(copyPoll, func() {
		n := sqlitedb.WrittenSoFar(u.path)
		u.set(func() { u.done = min(n, u.total) })
	})
}

// every calls f at each tick of d until the returned function is called;
// f is not called after it returns.
func every(d time.Duration, f func()) func() {
	done, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		tick := time.NewTicker(d)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				f()
			}
		}
	}()
	return func() {
		close(done)
		<-ended
	}
}

// copyOnce checks the file, copies it and records the copy or why none
// was made. A failed check copies nothing and keeps every older copy.
func (u *Copies) copyOnce(ctx context.Context) error {
	if err := u.check(ctx); err != nil {
		return &copyError{api.CopyFailedCheck, err}
	}
	s, err := storedCopySettings(ctx, u.store)
	if err != nil {
		return err
	}
	name, err := u.makeCopy(ctx, s.Keep)
	if err != nil {
		return err
	}
	logger.Info("library copy made", "file", name)
	u.Line.Add(1)
	return setting.Write(ctx, u.store, keyCopyLast, CopyRun{At: time.Now(), Path: name})
}

// newFailure is the record of a copy not made now.
func newFailure(err error) CopyRun {
	return CopyRun{At: time.Now(), Failed: copyFailure(err), Problem: sqlitedb.FirstProblem(err)}
}

// copyFailure is why a copy could not be made: what a copyError says, the
// drive is full, or another failure.
func copyFailure(err error) string {
	if known := (*copyError)(nil); errors.As(err, &known) {
		return known.why
	}
	text := strings.ToLower(err.Error())
	if strings.Contains(text, "disk is full") || strings.Contains(text, "not enough space") {
		return api.CopyFailedFull
	}
	return api.CopyFailedWrite
}

// copyNext says when the next copy is due, or that copies are off: the
// line's NextMs, 0 when none was made or the setting is off.
func (u *Copies) copyNext(ctx context.Context) {
	s, err := storedCopySettings(ctx, u.store)
	if err != nil {
		return
	}
	last, err := setting.Read[CopyRun](ctx, u.store, keyCopyLast)
	if err != nil {
		return
	}
	next, reason := int64(0), ""
	if every, on := job.Intervals[s.Every]; !on {
		reason = api.JobOff
	} else if !last.At.IsZero() {
		next = last.At.Add(every).UnixMilli()
	}
	u.Line.Set(func(st *api.JobStatus) {
		st.NextMs = next
		if st.State == api.JobIdle {
			st.Reason = reason
		}
	})
	u.changed()
}

// set changes the state under the lock and sends it.
func (u *Copies) set(change func()) {
	u.mu.Lock()
	change()
	u.mu.Unlock()
	u.changed()
}

// changed sends library.copies.
func (u *Copies) changed() {
	u.revs.Send(u.Emit, api.EvLibraryCopies, func(rev api.Rev) (any, bool) {
		st, err := u.status(context.Background(), rev)
		if err != nil {
			logger.Error("read the library copies", "err", err)
		}
		return st, err == nil
	})
}

// Status is the copies as the settings show them.
func (u *Copies) Status(ctx context.Context) (api.LibraryCopies, error) {
	return u.status(ctx, u.revs.Last())
}

// status is Status with its revision.
func (u *Copies) status(ctx context.Context, rev api.Rev) (api.LibraryCopies, error) {
	s, err := storedCopySettings(ctx, u.store)
	if err != nil {
		return api.LibraryCopies{}, err
	}
	st := api.LibraryCopies{Rev: rev, Every: s.Every, Keep: s.Keep}
	if err := u.fillKept(&st); err != nil {
		return st, err
	}
	if err := u.fillFailed(ctx, &st); err != nil {
		return st, err
	}
	u.mu.Lock()
	st.Running, st.Paused, st.Done, st.Total = u.running, u.paused, u.done, u.total
	u.mu.Unlock()
	return st, nil
}

// fillKept fills in the folder of the copies, the scheduled copies kept
// there and elsewhere, the newest, and the restore that waits.
func (u *Copies) fillKept(st *api.LibraryCopies) error {
	beside := filepath.Dir(u.path)
	places, err := dbcopy.ReadPlaces(beside)
	if err != nil {
		logger.Warn("read the folder of the copies", "err", err)
	}
	st.Beside, st.Folder = beside, places.Folder
	st.Away = st.Folder != "" && dbcopy.Reachable(st.Folder) != nil
	kept, err := dbcopy.List(u.path, dbcopy.Scheduled)
	if err != nil {
		return err
	}
	for _, k := range kept {
		if c.PathKey(filepath.Dir(k.Path)) != c.PathKey(cmp.Or(st.Folder, beside)) {
			st.Elsewhere++
			continue
		}
		st.Count++
		st.Bytes += k.Bytes
	}
	if len(kept) > 0 {
		st.Last = copyOut(dbcopy.Newest(kept))
	}
	st.Pending, err = u.pending()
	return err
}

// fillFailed fills in why the last copy was not made, when it failed
// after the last one that was.
func (u *Copies) fillFailed(ctx context.Context, st *api.LibraryCopies) error {
	failed, err := setting.Read[CopyRun](ctx, u.store, keyCopyFailed)
	if err != nil {
		return err
	}
	last, err := setting.Read[CopyRun](ctx, u.store, keyCopyLast)
	if err != nil {
		return err
	}
	if failed.Failed != "" && failed.At.After(last.At) {
		st.Failed, st.FailedMs, st.Problem = failed.Failed, base.Ms(failed.At), failed.Problem
	}
	return nil
}

// copyOut is a copy as the UI gets it.
func copyOut(k dbcopy.Copy) api.LibraryCopy {
	return api.LibraryCopy{Path: k.Path, Kind: k.Kind, MadeMs: base.Ms(k.Made), Bytes: k.Bytes}
}

func errCopySetting(s api.CopySettings) error {
	return apierr.New(api.APIInvalid, api.ReasonCopySetting, "The settings do not offer this interval or count of library copies",
		map[string]string{"every": s.Every, "keep": strconv.Itoa(s.Keep)})
}
