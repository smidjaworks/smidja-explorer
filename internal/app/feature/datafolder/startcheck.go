package datafolder

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"
)

// LibraryCheckPlan is what the start-up window checks and what it may do
// after (ADR 0046 §6, board 44).
type LibraryCheckPlan struct {
	Path   string // library.db
	Reason string // an api.Check reason
	// Restore is the copy to put in the library's place, for reason
	// api.CheckRestore (board 122); "" otherwise.
	Restore string
	Version string // this app's version
	// Settle runs once the file passed, and was updated if due: it records
	// this version in the library (app.lastVersion). nil records nothing.
	Settle func(ctx context.Context) error
	// ReadBytes is how many bytes this process has read, for how far the
	// check is; nil when the system cannot say.
	ReadBytes func() (int64, error)
	// LastExport is the owner's last export, which can fill a new library:
	// its path and when it was made, or "" when there is none. nil is none.
	LastExport func() (path string, at time.Time)
	// ShowLog opens the folder of the log.
	ShowLog func() error
}

// checking is the check the start-up window runs, and how far it is.
type checking struct {
	plan     LibraryCheckPlan
	sessions *Sessions
	now      event.Guarded[api.LibraryCheck]
	started  sync.Once
}

// checkPoll is how often the bytes read are asked while the check runs.
const checkPoll = 200 * time.Millisecond

// NewCheckingService checks library.db before the app opens it, after an
// update of the app or an unclean end, then runs the updates when they are
// due and starts the app again. When the file is damaged it is not updated:
// the window offers the copy from before the last update, a new library,
// opening it anyway, or quitting. The window starts it with BeginCheck.
func NewCheckingService(dir string, plan LibraryCheckPlan, updates []DatabaseUpdate, sessions *Sessions, restart, quit func()) *StartupService {
	s := &StartupService{
		problem: api.StartupProblem{Kind: api.StartupChecking, Path: dir, Version: plan.Version},
		folders: startupFolders{restart: restart, quit: quit},
		check:   &checking{plan: plan, sessions: sessions},
	}
	s.check.now.Set(api.LibraryCheck{
		Reason: plan.Reason, Version: plan.Version, State: api.CheckRunning, Path: plan.Path,
		Total: fileBytes(plan.Path), CanOpen: len(updates) == 0, LogFolder: LogDir(dir),
	})
	if plan.Reason == api.CheckRestore {
		s.check.now.Update(func(p *api.LibraryCheck) { restoring(p, plan.Path, plan.Restore) })
		return s // the restore starts the app again; the update comes after
	}
	if len(updates) > 0 {
		s.update = newUpdating(updates, dir)
	}
	return s
}

// fileBytes is the size of a database file with its write-ahead log.
func fileBytes(path string) int64 {
	var n int64
	for _, side := range []string{"", "-wal"} {
		if info, err := os.Stat(path + side); err == nil {
			n += info.Size()
		}
	}
	return n
}

// BeginCheck starts the check, once; it does nothing when there is none.
func (s *StartupService) BeginCheck() {
	if s.check == nil {
		return
	}
	s.check.started.Do(func() { go s.runCheck() })
}

// CheckProgress says how far the check is, and what can be done when it failed.
func (s *StartupService) CheckProgress() api.LibraryCheck {
	if s.check == nil {
		return api.LibraryCheck{}
	}
	return s.check.now.Get()
}

// runCheck checks the file; when it passes, runs the updates that are due,
// records the version and starts the app again.
func (s *StartupService) runCheck() {
	c := s.check
	if c.plan.Reason == api.CheckRestore {
		s.runRestore()
		return
	}
	log.Printf("library check (%s): %s", c.plan.Reason, c.plan.Path)
	if err := c.quickCheck(); err != nil {
		log.Printf("library check: %s failed: %v", c.plan.Path, err)
		c.failed(err)
		return
	}
	log.Printf("library check: passed")
	if s.update != nil {
		s.update.started.Do(func() {}) // runs here: the window's BeginUpdate then does nothing
		c.now.Update(func(p *api.LibraryCheck) { p.State = api.CheckUpdating })
		if !s.updateAll() {
			return // the window says why
		}
	}
	c.now.Update(func(p *api.LibraryCheck) { p.State = api.CheckPassed })
	c.settle()
	s.folders.restart()
}

// quickCheck runs the quick check, telling how far it is from the bytes
// this process reads meanwhile.
func (c *checking) quickCheck() error {
	stop := c.follow()
	defer stop()
	return sqlitedb.QuickCheckReadOnly(context.Background(), c.plan.Path)
}

// follow sets Done from the bytes read until the returned function is
// called. It stays under Total: the check reads about the whole file once.
func (c *checking) follow() func() {
	read := c.plan.ReadBytes
	if read == nil {
		return func() {}
	}
	start, err := read()
	if err != nil {
		return func() {}
	}
	done := make(chan struct{})
	go func() {
		tick := time.NewTicker(checkPoll)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				if now, err := read(); err == nil {
					c.now.Update(func(p *api.LibraryCheck) { p.Done = min(max(0, now-start), p.Total) })
				}
			}
		}
	}()
	return func() { close(done) }
}

// failed records a failed check: the first problem, the copy and the export
// that can take the file's place. The file is marked damaged, so every start
// checks it until it is dealt with.
func (c *checking) failed(err error) {
	copyPath, copyAt, cerr := sqlitedb.SoundBackup(context.Background(), c.plan.Path)
	if cerr != nil {
		log.Printf("library check: the copies before an update: %v", cerr)
	}
	exportPath, exportAt := "", time.Time{}
	if c.plan.LastExport != nil {
		exportPath, exportAt = c.plan.LastExport()
	}
	problem := sqlitedb.FirstProblem(err)
	// The record is written before the state says failed: a choice is taken
	// only once the state says so, and the record must not overwrite it.
	c.record(func(s *Session) {
		s.Damaged, s.Problem, s.OpenAnyway = true, problem, false
		s.CheckedMs, s.CheckKind, s.CheckOK = time.Now().UnixMilli(), api.CheckQuick, false
	})
	c.now.Update(func(p *api.LibraryCheck) {
		p.State, p.Problem = api.CheckFailed, problem
		p.CopyPath, p.CopyMs, p.CopyKind = copyPath, base.Ms(copyAt), copyKind(c.plan.Path, copyPath)
		p.ExportPath, p.ExportMs = exportPath, base.Ms(exportAt)
	})
}

// settle records the version in the library and a passed check, with no
// running marker: the next start needs no check.
func (c *checking) settle() {
	if c.plan.Settle != nil {
		if err := c.plan.Settle(context.Background()); err != nil {
			log.Printf("library check: record the version: %v", err)
		}
	}
	c.record(func(s *Session) {
		*s = Session{CheckedMs: time.Now().UnixMilli(), CheckKind: api.CheckQuick, CheckOK: true, RestoredMs: s.RestoredMs}
	})
}

// record changes the session record; a failure is logged.
func (c *checking) record(change func(*Session)) {
	if err := c.sessions.Change(change); err != nil {
		log.Printf("library check: write %s: %v", SessionFile, err)
	}
}

// damagedNow is the failed check, or an error when the file is not known
// to be damaged: the choices are for a damaged file only.
func (s *StartupService) damagedNow() (api.LibraryCheck, error) {
	now := s.CheckProgress()
	if now.State != api.CheckFailed {
		return now, errNotDamaged
	}
	return now, nil
}

var errNotDamaged = errors.New("library.db is not known to be damaged")

// notReplaced is a choice for the damaged file that could not be done.
func notReplaced(message string, err error) error {
	if err == nil {
		return apierr.New(api.APIInternal, api.ReasonLibraryNotReplaced, message, nil)
	}
	return apierr.WithDetail(api.APIFileSystem, api.ReasonLibraryNotReplaced, message, err)
}

// UseCopy sets the damaged file aside, with its journal, puts the copy from
// before the last update in its place and starts the app. The copy and every
// other copy stay. The next start checks and updates the copy as any other.
func (s *StartupService) UseCopy() error {
	now, err := s.damagedNow()
	if err != nil || now.CopyPath == "" {
		return notReplaced("There is no copy to use", err)
	}
	aside, err := sqlitedb.UseCopy(now.Path, now.CopyPath, time.Now())
	if err != nil {
		log.Printf("library check: use the copy %s: %v", now.CopyPath, err)
		return notReplaced("Could not use the copy", err)
	}
	log.Printf("library check: the copy %s is in use; the damaged file is %s", filepath.Base(now.CopyPath), aside)
	keepIDsAhead(filepath.Dir(now.Path))
	s.check.record(func(r *Session) { *r = Session{RestoredMs: now.CopyMs} })
	s.folders.restart()
	return nil
}

// StartFresh sets the damaged file aside, with its journal, and starts the
// app, which makes a new library. With an export, the app then offers to
// fill it from that export (ADR 0046 §5, §6).
func (s *StartupService) StartFresh() error {
	now, err := s.damagedNow()
	if err != nil {
		return notReplaced("The library is not damaged", err)
	}
	aside, err := sqlitedb.SetAside(now.Path, time.Now())
	if err != nil {
		log.Printf("library check: set %s aside: %v", now.Path, err)
		return notReplaced("Could not set the damaged file aside", err)
	}
	log.Printf("library check: a new library starts; the damaged file is %s", aside)
	s.check.record(func(r *Session) { *r = Session{ImportPath: now.ExportPath} })
	s.folders.restart()
	return nil
}

// OpenAnyway starts the app with the damaged file as it is. The file is
// not changed here; the app runs with its background work paused and a
// banner, and the start after next shows this window again.
func (s *StartupService) OpenAnyway() error {
	now, err := s.damagedNow()
	if err != nil || !now.CanOpen {
		return notReplaced("The library cannot be opened as it is", err)
	}
	log.Printf("library check: opened anyway, damaged")
	s.check.record(func(r *Session) { r.OpenAnyway, r.Damaged, r.PID = true, true, 0 })
	s.folders.restart()
	return nil
}

// ShowLog opens the folder of the log.
func (s *StartupService) ShowLog() error {
	if s.check == nil || s.check.plan.ShowLog == nil {
		return apierr.NotBuilt()
	}
	if err := s.check.plan.ShowLog(); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the log", err)
	}
	return nil
}

// copyKind is the kind of a copy of the file at path: an api.Copy
// constant, "" for none. The copy older builds made is one before an
// update.
func copyKind(path, copyPath string) string {
	if copyPath == "" {
		return ""
	}
	if kind, _, ok := dbcopy.Parse(path, copyPath); ok {
		return kind
	}
	return api.CopyBeforeUpdate
}
