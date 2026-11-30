package app

import (
	"context"
	"log"
	"path/filepath"
	"sync"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// StartupService is api.StartupAPI: what the start-up window calls when
// the app could not start with its data folder (design board "Start-up").
// The window is all the app shows then; once the owner has settled it, the
// app starts again with the data folder in place.
type StartupService struct {
	problem api.StartupProblem
	folders startupFolders

	mu       sync.Mutex
	progress api.MoveProgress // how far a move is
	moving   DataFolder       // the folder to move; Path is empty when there is none
	begun    sync.Once
	update   *updating // the databases to bring up to date; nil when there are none
	check    *checking // the check of library.db before it opens; nil when there is none
}

// startupFolders is what the start-up window works with.
type startupFolders struct {
	defaultDir  string                             // where the bootstrap file is
	libraryFile string                             // the file that makes a folder a library
	pick        func(title string) (string, error) // the folder dialog; empty is cancelled
	restart     func()                             // starts the app again and ends this copy
	quit        func()
}

var _ api.StartupAPI = (*StartupService)(nil)

// NewStartupService describes the problem with the data folder at path.
func NewStartupService(defaultDir, path, libraryFile string, pick func(string) (string, error), restart, quit func()) *StartupService {
	return &StartupService{
		problem: api.StartupProblem{Kind: api.StartupUnreachable, Path: path},
		folders: startupFolders{defaultDir: defaultDir, libraryFile: libraryFile, pick: pick, restart: restart, quit: quit},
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
	log.Printf("data folder: moving from %s to %s", from, to)
	next := DataFolder{Default: folder.Default, Path: to, KeptCopy: from, Moved: true}
	if err := CopyDataFolder(context.Background(), from, to, s.setProgress); err != nil {
		log.Printf("data folder: not moved: %v", err)
		next = DataFolder{Default: folder.Default, Path: from, KeptCopy: folder.KeptCopy, MoveFailed: MoveReason(err)}
	} else {
		log.Printf("data folder: moved to %s; the old one at %s is kept", to, from)
	}
	if err := next.save(); err != nil {
		// Starting again would try the same move once more.
		log.Printf("data folder: record the move: %v", err)
		s.folders.quit()
		return
	}
	s.folders.restart()
}

func (s *StartupService) setProgress(p api.MoveProgress) {
	s.mu.Lock()
	s.progress = p
	s.mu.Unlock()
}

// MoveProgress says how far moving the data folder is.
func (s *StartupService) MoveProgress() api.MoveProgress {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.progress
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
		return api.StartupChoice{}, errNotBuilt()
	}
	path, err := s.folders.pick(title)
	if err != nil || path == "" {
		if err != nil {
			log.Printf("start-up: folder dialog: %v", err)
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
// agreed to. A folder that holds a library is simply used.
func (s *StartupService) StartNew(path string) error {
	if !filepath.IsAbs(path) {
		return errPathNotFull()
	}
	return s.use(c.CleanDirPath(path))
}

// Quit ends the app without starting it.
func (s *StartupService) Quit() { s.folders.quit() }

// use records the data folder and starts the app with it. A window that
// does not know the default folder, where the record goes, records none.
func (s *StartupService) use(path string) error {
	if s.folders.defaultDir == "" {
		return errNotBuilt()
	}
	if err := SaveDataFolder(s.folders.defaultDir, path); err != nil {
		log.Printf("start-up: record the data folder: %v", err)
		return withDetail(api.APIFileSystem, api.ReasonDataFolderNotSaved, "Could not record the data folder", err)
	}
	log.Printf("start-up: data folder is now %s", path)
	s.folders.restart()
	return nil
}
