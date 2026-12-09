package datafolder

import (
	"context"
	"path/filepath"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/sqlitedb"
)

// DatabaseUpdate is one database file to bring up to date before the app
// opens it: the file, and the call that opens and closes it, which runs its
// migrations.
type DatabaseUpdate struct {
	Path string
	Run  func(ctx context.Context) error
	// HasCopy is set for a file that is copied before its schema changes
	// (library.db): a failed update puts the copy back.
	HasCopy bool
	// Verify checks the file after the update (library.db: the links
	// between rows and the quick check, ADR 0046); a failure is a failed
	// update. nil checks nothing.
	Verify func(ctx context.Context) error
}

// updating is the update the start-up window runs, and how far it is.
type updating struct {
	files   []DatabaseUpdate
	logDir  string
	now     event.Guarded[api.UpdateProgress]
	started sync.Once
}

// newUpdating is the update of files in the data folder dir.
func newUpdating(files []DatabaseUpdate, dir string) *updating {
	u := &updating{files: files, logDir: LogDir(dir)}
	u.now.Set(api.UpdateProgress{Total: len(files)})
	return u
}

// NewNewerService says that the database at path was written by a newer
// version of the app. The app does not open it: the owner chooses another
// data folder, or quits.
func NewNewerService(folder DataFolder, path, libraryFile, version string, pick func(string) (string, error), restart, quit func()) *StartupService {
	return &StartupService{
		problem: api.StartupProblem{Kind: api.StartupNewer, Path: path, Version: version},
		folders: startupFolders{defaultDir: folder.Default, libraryFile: libraryFile, pick: pick, restart: restart, quit: quit},
	}
}

// NewUpdatingService brings the databases of the data folder dir up to
// date, with the window showing how far, and starts the app again when they
// are. The window starts it with BeginUpdate once it shows.
func NewUpdatingService(dir string, files []DatabaseUpdate, restart, quit func()) *StartupService {
	return &StartupService{
		problem: api.StartupProblem{Kind: api.StartupUpdating, Path: dir},
		folders: startupFolders{restart: restart, quit: quit},
		update:  newUpdating(files, dir),
	}
}

// BeginUpdate starts the update, once; it does nothing when there is none.
func (s *StartupService) BeginUpdate() {
	if s.update == nil {
		return
	}
	s.update.started.Do(func() { go s.runUpdate() })
}

// UpdateProgress says how far the update is, and why it failed.
func (s *StartupService) UpdateProgress() api.UpdateProgress {
	if s.update == nil {
		return api.UpdateProgress{}
	}
	return s.update.now.Get()
}

// runUpdate updates each file in turn and starts the app again. On a
// failure it stops there and the window says why; the app does not start.
func (s *StartupService) runUpdate() {
	if s.updateAll() {
		s.folders.restart()
	}
}

// updateAll updates each file in turn and reports whether all were. On a
// failure it stops there, and the progress says why.
func (s *StartupService) updateAll() bool {
	u := s.update
	for i, f := range u.files {
		u.now.Update(func(p *api.UpdateProgress) { p.File, p.Done = filepath.Base(f.Path), i })
		if reason, err := updateOne(f); err != nil {
			u.now.Update(func(p *api.UpdateProgress) {
				p.Failed, p.Reason, p.Detail, p.LogFolder = true, reason, err.Error(), u.logDir
			})
			return false
		}
	}
	u.now.Update(func(p *api.UpdateProgress) { p.Done = len(u.files) })
	logger.Info("database update done")
	return true
}

// runAndVerify runs the update of one file and its check after.
func runAndVerify(f DatabaseUpdate) error {
	if err := f.Run(context.Background()); err != nil {
		return err
	}
	if f.Verify == nil {
		return nil
	}
	return f.Verify(context.Background())
}

// updateOne runs the update of one file; when it fails and the file was
// copied first, the copy is put back. A failure comes with what became of
// the file, an api.Update constant.
func updateOne(f DatabaseUpdate) (string, error) {
	logger.Info("database update", "path", f.Path)
	err := runAndVerify(f)
	if err == nil {
		return "", nil
	}
	logger.Error("database update failed", "path", f.Path, "err", err)
	if !f.HasCopy {
		return api.UpdateNoCopy, err
	}
	aside, putErr := sqlitedb.PutCopyBack(f.Path)
	if putErr != nil {
		logger.Error("put the copy back after a failed database update", "path", f.Path, "err", putErr)
		return api.UpdateCopyNotBack, err
	}
	logger.Warn("copy made before the database update is back in place", "aside", aside)
	return api.UpdateCopyBack, err
}
