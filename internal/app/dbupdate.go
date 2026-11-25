package app

import (
	"context"
	"log"
	"path/filepath"
	"sync"

	"reflib/internal/api"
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
}

// updating is the update the start-up window runs, and how far it is.
type updating struct {
	files   []DatabaseUpdate
	logDir  string
	mu      sync.Mutex
	now     api.UpdateProgress
	started sync.Once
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
		update:  &updating{files: files, logDir: LogDir(dir), now: api.UpdateProgress{Total: len(files)}},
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
	s.update.mu.Lock()
	defer s.update.mu.Unlock()
	return s.update.now
}

// runUpdate updates each file in turn and starts the app again. On a
// failure it stops there and the window says why; the app does not start.
func (s *StartupService) runUpdate() {
	u := s.update
	for i, f := range u.files {
		u.set(func(p *api.UpdateProgress) { p.File, p.Done = filepath.Base(f.Path), i })
		if err := updateOne(f); err != nil {
			u.set(func(p *api.UpdateProgress) { p.Failed, p.Detail, p.LogFolder = true, err.Error(), u.logDir })
			return
		}
	}
	u.set(func(p *api.UpdateProgress) { p.Done = len(u.files) })
	log.Printf("database update: done")
	s.folders.restart()
}

// updateOne runs the update of one file; when it fails and the file was
// copied first, the copy is put back.
func updateOne(f DatabaseUpdate) error {
	log.Printf("database update: %s", f.Path)
	err := f.Run(context.Background())
	if err == nil {
		return nil
	}
	log.Printf("database update: %s failed: %v", f.Path, err)
	if !f.HasCopy {
		return err
	}
	if putErr := sqlitedb.PutCopyBack(f.Path); putErr != nil {
		log.Printf("database update: put the copy of %s back: %v", f.Path, putErr)
		return err
	}
	log.Printf("database update: the copy made before it is back in place; the failed file is %s",
		f.Path+sqlitedb.FailedSuffix)
	return err
}

func (u *updating) set(change func(*api.UpdateProgress)) {
	u.mu.Lock()
	change(&u.now)
	u.mu.Unlock()
}
