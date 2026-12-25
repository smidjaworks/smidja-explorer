package datafolder

import (
	"context"
	"path/filepath"
	"sync"
	"sync/atomic"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/event"

	c "reflib/internal/contracts"
)

// StartupService is api.StartupAPI: what the start-up window calls when
// the app could not start with its data folder (design board "Start-up").
// The window is all the app shows then; once the owner has settled it, the
// app starts again with the data folder in place.
type StartupService struct {
	problem api.StartupProblem
	folders startupFolders

	progress event.Guarded[api.MoveProgress] // how far a move is
	moving   DataFolder                      // the folder to move; Path is empty when there is none
	begun    sync.Once
	update   *updating   // the databases to bring up to date; nil when there are none
	check    *checking   // the check of library.db before it opens; nil when there is none
	choosing atomic.Bool // a choice of the library to start with is carried out, or went through (chooseOnce)
	held     atomic.Bool // the window stays open for now (KeepsWindow)
}

// startupFolders is what the start-up window works with.
type startupFolders struct {
	defaultDir  string                             // where the bootstrap file is
	libraryFile string                             // the file that makes a folder a library
	create      NewLibrary                         // makes the library of StartNew
	pick        func(title string) (string, error) // the folder dialog; empty is cancelled
	restart     func()                             // starts the app again and ends this copy
	quit        func()
}

var _ api.StartupAPI = (*StartupService)(nil)

// NewStartupService describes the problem with the data folder at path.
func NewStartupService(defaultDir, path, libraryFile string, create NewLibrary, pick func(string) (string, error), restart, quit func()) *StartupService {
	return &StartupService{
		problem: api.StartupProblem{Kind: api.StartupUnreachable, Path: path},
		folders: startupFolders{defaultDir: defaultDir, libraryFile: libraryFile, create: create, pick: pick, restart: restart, quit: quit},
	}
}

// NewMovingService moves the data folder to folder.MoveTo: it copies and
// checks the databases, records how it went and starts the app again. The
// window starts it with BeginMove once it shows.
func NewMovingService(folder DataFolder, libraryFile string, restart, quit func()) *StartupService {
	return &StartupService{
		problem: api.StartupProblem{Kind: api.StartupMoving, Path: folder.Path, To: folder.MoveTo},
		folders: startupFolders{defaultDir: folder.Default, libraryFile: libraryFile, restart: restart, quit: quit},
		moving:  folder,
	}
}

// BeginMove starts moving the data folder, once; later calls, and calls
// when nothing moves, do nothing.
func (s *StartupService) BeginMove() {
	if s.moving.MoveTo == "" {
		return
	}
	s.begun.Do(func() { go s.move(s.moving) })
}

// move copies the data folder and starts the app on the new one, or on the
// old one when the copy failed. The old folder is kept either way.
func (s *StartupService) move(folder DataFolder) {
	from, to := folder.Path, folder.MoveTo
	logger.Info("moving the data folder", "from", from, "to", to)
	next := DataFolder{Default: folder.Default, Path: to, KeptCopy: from, Moved: true}
	if err := CopyDataFolder(context.Background(), from, to, s.progress.Set); err != nil {
		logger.Error("data folder not moved", "err", err)
		next = DataFolder{Default: folder.Default, Path: from, KeptCopy: folder.KeptCopy, MoveFailed: MoveReason(err)}
	} else {
		logger.Info("data folder moved; the old one is kept", "from", from, "to", to)
	}
	if err := next.save(); err != nil {
		// Starting again would try the same move once more.
		logger.Error("record the data folder move", "err", err)
		s.folders.quit()
		return
	}
	s.folders.restart()
}

// MoveProgress says how far moving the data folder is.
func (s *StartupService) MoveProgress() api.MoveProgress {
	return s.progress.Get()
}

// Problem says what stopped the start.
func (s *StartupService) Problem() api.StartupProblem { return s.problem }

// TryAgain starts the app when the data folder is there now, and reports
// whether it is.
func (s *StartupService) TryAgain() bool {
	if !HasLibrary(s.problem.Path, s.folders.libraryFile) {
		return false
	}
	s.folders.restart()
	return true
}

// Choose asks for another data folder. One that holds a library is taken
// at once and the app starts with it; for one that does not, the answer
// says so and the window asks before StartNew makes a new library there.
func (s *StartupService) Choose(title string) (api.StartupChoice, error) {
	if s.folders.pick == nil { // a window that moves or updates the folder offers no choice
		return api.StartupChoice{}, apierr.NotBuilt()
	}
	path, err := s.folders.pick(title)
	if err != nil || path == "" {
		if err != nil {
			logger.Error("data folder dialog", "err", err)
		}
		return api.StartupChoice{}, nil
	}
	path = c.CleanDirPath(path)
	if !HasLibrary(path, s.folders.libraryFile) {
		return api.StartupChoice{Path: path}, nil
	}
	if err := s.use(path); err != nil {
		return api.StartupChoice{}, err
	}
	return api.StartupChoice{Path: path, HasLibrary: true}, nil
}

// StartNew starts a new, empty library in a folder the owner chose and
// agreed to: the library is made there, the folder recorded, and the app
// starts with it. A folder that holds a library is simply used.
func (s *StartupService) StartNew(path string) error {
	if !filepath.IsAbs(path) {
		return apierr.PathNotFull()
	}
	if s.folders.defaultDir == "" {
		return apierr.NotBuilt()
	}
	path = c.CleanDirPath(path)
	return s.chooseOnce(func() error {
		if err := s.makeLibrary(path); err != nil {
			logger.Error("make a new library", "folder", path, "err", err)
			return apierr.WithDetail(api.APIFileSystem, api.ReasonNewLibraryFailed, "Could not make a new library in the folder", err)
		}
		return s.record(path)
	})
}

// makeLibrary makes a new library in the folder, unless it holds one. The
// folder itself is never made: a drive that went away stays the problem.
func (s *StartupService) makeLibrary(folder string) error {
	if HasLibrary(folder, s.folders.libraryFile) {
		return nil
	}
	if err := folderThere(folder); err != nil {
		return err
	}
	_, err := startNewLibrary(filepath.Join(folder, s.folders.libraryFile), s.folders.create)
	return err
}

// Quit ends the app without starting it.
func (s *StartupService) Quit() { s.folders.quit() }

// use records the data folder and starts the app with it.
func (s *StartupService) use(path string) error {
	if err := s.record(path); err != nil {
		return err
	}
	s.folders.restart()
	return nil
}

// record writes the data folder in the bootstrap file. A window that does
// not know the default folder, where that file is, records none.
func (s *StartupService) record(path string) error {
	if s.folders.defaultDir == "" {
		return apierr.NotBuilt()
	}
	if err := SaveDataFolder(s.folders.defaultDir, path); err != nil {
		logger.Error("record the data folder", "err", err)
		return apierr.WithDetail(api.APIFileSystem, api.ReasonDataFolderNotSaved, "Could not record the data folder", err)
	}
	logger.Info("data folder changed", "path", path)
	return nil
}
