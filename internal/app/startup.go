package app

import (
	"log"
	"path/filepath"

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

// use records the data folder and starts the app with it.
func (s *StartupService) use(path string) error {
	if err := SaveDataFolder(s.folders.defaultDir, path); err != nil {
		log.Printf("start-up: record the data folder: %v", err)
		return withDetail(api.APIFileSystem, api.ReasonDataFolderNotSaved, "Could not record the data folder", err)
	}
	log.Printf("start-up: data folder is now %s", path)
	s.folders.restart()
	return nil
}
