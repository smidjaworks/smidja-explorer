package datafolder

import (
	"context"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/vectors/sqlitevec"
)

// The restore chosen in Settings or with smidja restore (board 122), done by
// the start-up window before library.db is opened: the copy is checked;
// when it passes it takes the library's place, the library as it was kept
// beside it, and the app starts again; when it fails nothing is changed and
// the owner chooses another copy, the library as it was, or quitting.

// PendingRestore is the restore waiting in the data folder dir for this
// start: the copy, or "" when none waits. A restore of a copy no longer
// there, or in a folder that cannot be reached now, is dropped, and the record says so, for the start to
// tell the owner (board 122); one cut short is finished first. sessions
// may be nil.
func PendingRestore(dir, lib string, sessions *Sessions) string {
	if done, err := sqlitedb.FinishRestore(lib); err != nil {
		logger.Error("finish the restore cut short", "err", err)
	} else if done {
		logger.Info("restore cut short finished")
	}
	p, err := dbcopy.ReadPending(dir)
	if err != nil {
		logger.Error("read the pending restore", "file", dbcopy.PendingFile, "err", err)
		return ""
	}
	if !p.Waiting() {
		return ""
	}
	if _, ok := dbcopy.Of(lib, p.Path, dbcopy.Kinds...); !ok {
		logger.Warn("copy to restore is gone; the library opens as it is", "path", p.Path)
		clearPending(dir)
		tellDropped(sessions, lib, p)
		return ""
	}
	return p.Path
}

// tellDropped records a restore dropped because its copy is gone, with
// when the copy was made (when it was chosen, for a name that does not
// say), for the start to tell the owner.
func tellDropped(sessions *Sessions, lib string, p dbcopy.Pending) {
	if sessions == nil {
		return
	}
	at := max(p.AskedMs, 1)
	if _, made, ok := dbcopy.Parse(lib, p.Path); ok {
		at = made.UnixMilli()
	}
	if err := sessions.Change(func(s *Session) { s.RestoreDroppedMs = at }); err != nil {
		logger.Error("record the restore dropped", "err", err)
	}
}

// keepIDsAhead raises the next file ID library.db in the data folder dir
// hands out past every file ID thumbs.db, vectors.db and textvectors.db
// still key rows by, after an older copy took the library's place: a file
// added later never reads another picture's thumbnail, vector or
// look-alike group (review 2026-12-04, A5). The rows of files the library
// does not have go at the clean-up the start runs. A failure is logged.
func keepIDsAhead(dir string) {
	ctx := context.Background()
	var floor int64
	for _, name := range []string{thumbsFile, vectorsFile, sqlitevec.TextFileName} {
		n, err := sqlitedb.HighestIn(ctx, filepath.Join(dir, name), "file_id")
		if err != nil {
			logger.Warn("read the file IDs", "file", name, "err", err)
			continue
		}
		floor = max(floor, n)
	}
	raised, err := sqlitedb.RaiseSequence(ctx, filepath.Join(dir, libraryFile), "files", floor)
	switch {
	case err != nil:
		logger.Error("raise the library's file IDs", "floor", floor, "err", err)
	case raised:
		logger.Info("library's next file ID raised past the files beside it", "floor", floor)
	}
}

// clearPending clears the restore that waited; a failure is logged.
func clearPending(dir string) {
	if err := dbcopy.WritePending(dir, dbcopy.Pending{}); err != nil {
		logger.Error("clear the pending restore", "file", dbcopy.PendingFile, "err", err)
	}
}

// restoring sets the check's progress for the restore of copyPath.
func restoring(p *api.LibraryCheck, lib, copyPath string) {
	k, _ := dbcopy.Of(lib, copyPath, dbcopy.Kinds...)
	p.State, p.Problem, p.ProblemCode, p.Done = api.CheckRunning, "", "", 0
	p.RestorePath, p.RestoreMs, p.RestoreKind, p.Total = k.Path, base.Ms(k.Made), k.Kind, k.Bytes
}

// runRestore checks the copy; when it passes, puts it in the library's
// place and starts the app again.
func (s *StartupService) runRestore() {
	c := s.check
	now := c.now.Get()
	logger.Info("checking the copy to restore", "path", now.RestorePath)
	stop := c.follow()
	err := sqlitedb.CheckCopy(context.Background(), now.RestorePath)
	stop()
	if err != nil {
		logger.Error("copy to restore failed its check", "path", now.RestorePath, "err", err)
		c.now.Update(func(p *api.LibraryCheck) {
			p.State, p.ProblemCode, p.Problem = api.CheckCopyFailed, api.RestoreCheckFailed, sqlitedb.FirstProblem(err)
		})
		return
	}
	if err := s.whileHeld(func() error { return c.putRestored(now) }); err != nil {
		logger.Error("put the restored copy in place", "path", now.RestorePath, "err", err)
		c.now.Update(func(p *api.LibraryCheck) {
			p.State, p.ProblemCode, p.Problem = api.CheckCopyFailed, api.RestoreNotPlaced, err.Error()
		})
		return
	}
	c.now.Update(func(p *api.LibraryCheck) { p.State = api.CheckPassed })
	s.folders.restart()
}

// putRestored puts the copy that passed its check in the library's place,
// and records that it did.
func (c *checking) putRestored(now api.LibraryCheck) error {
	kept, err := sqlitedb.Restore(now.Path, now.RestorePath, time.Now())
	if err != nil {
		return err
	}
	logger.Info("library restored; the library as it was is kept", "file", filepath.Base(now.RestorePath), "kept", kept)
	keepIDsAhead(filepath.Dir(now.Path))
	clearPending(filepath.Dir(now.Path))
	c.record(func(r *Session) { *r = Session{RestoredMs: now.RestoreMs} })
	return nil
}

// copyFailedNow is the restore whose copy failed, or an error when there is
// none: the choices are for that case only.
func (s *StartupService) copyFailedNow() (api.LibraryCheck, error) {
	now := s.CheckProgress()
	if now.State != api.CheckCopyFailed {
		return now, errNotCopyFailed
	}
	return now, nil
}

var errNotCopyFailed = notReplaced("No copy failed its check", nil)

// RestoreCopies is every copy of library.db a restore can go back to,
// newest first.
func (s *StartupService) RestoreCopies() ([]api.LibraryCopy, error) {
	if s.check == nil {
		return nil, apierr.NotBuilt()
	}
	all, err := dbcopy.List(s.check.plan.Path, dbcopy.Kinds...)
	if err != nil {
		return nil, apierr.WithDetail(api.APIFileSystem, api.ReasonCopiesUnread, "Could not list the copies", err)
	}
	out := make([]api.LibraryCopy, 0, len(all))
	for _, k := range slices.Backward(all) {
		out = append(out, copyOut(k))
	}
	return out, nil
}

// RestoreFrom checks the copy at path and puts it in the library's place,
// after the copy chosen first failed its check.
func (s *StartupService) RestoreFrom(path string) error {
	now, err := s.copyFailedNow()
	if err != nil {
		return err
	}
	if _, ok := dbcopy.Of(now.Path, path, dbcopy.Kinds...); !ok {
		return errNoSuchCopy(path)
	}
	dir := filepath.Dir(now.Path)
	if err := dbcopy.WritePending(dir, dbcopy.Pending{Path: path, AskedMs: time.Now().UnixMilli()}); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonRestoreNotWritten, "Could not write the restore", err)
	}
	s.check.now.Update(func(p *api.LibraryCheck) { restoring(p, now.Path, path) })
	go s.runRestore()
	return nil
}

// KeepLibrary drops the restore and starts the app with the library as it
// was.
func (s *StartupService) KeepLibrary() error {
	now, err := s.copyFailedNow()
	if err != nil {
		return err
	}
	if err := sqlitedb.CancelRestore(now.Path); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonRestoreNotWritten, "Could not put the library back as it was", err)
	}
	if err := dbcopy.WritePending(filepath.Dir(now.Path), dbcopy.Pending{}); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonRestoreNotWritten, "Could not cancel the restore", err)
	}
	logger.Info("restore dropped; the library opens as it was")
	s.folders.restart()
	return nil
}
