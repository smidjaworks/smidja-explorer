package datafolder

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"reflib/internal/sqlitedb"
)

// NewLibrary makes a new, empty library at a path, up to date and marked as
// last opened by this version, and closes it. The shell gives it to the
// start-up window. The window makes the library itself, before the app
// starts again: a chosen data folder without a library is never opened
// (DataFolder.Check), so only a library that is there can be started on.
type NewLibrary func(ctx context.Context, path string) error

// startNewLibrary puts a new library in the place of the one at path, set
// aside when it is there. Its files get IDs past those the thumbnails and
// the vectors left in the folder are kept by. It returns the name of the
// file set aside, empty when there was none.
func startNewLibrary(path string, create NewLibrary) (string, error) {
	aside, err := sqlitedb.StartNew(path, time.Now(), func(at string) error {
		return create(context.Background(), at)
	})
	if err == nil {
		keepIDsAhead(filepath.Dir(path))
	}
	return aside, err
}

var errChoiceTaken = errors.New("another choice is being carried out")

// chooseOnce carries out a choice of the owner that changes which library
// the app starts with, then starts the app. One is taken at a time, and
// none after one went through: the window stays up until the app has
// started again, and a second choice would undo the first. The window does
// not close meanwhile.
func (s *StartupService) chooseOnce(do func() error) error {
	if !s.choosing.CompareAndSwap(false, true) {
		return notReplaced("A choice is taken already", errChoiceTaken)
	}
	if err := s.whileHeld(do); err != nil {
		s.choosing.Store(false)
		return err
	}
	s.folders.restart()
	return nil
}

// whileHeld runs do with the window kept from closing.
func (s *StartupService) whileHeld(do func() error) error {
	s.held.Store(true)
	defer s.held.Store(false)
	return do()
}

// KeepsWindow says whether the start-up window must stay for now: a
// database is updated, or a copy or a new library takes its place. Closing
// the window would end the process in the middle of it. It is a function
// and no method: the window's page can call every method.
func KeepsWindow(s *StartupService) bool { return s.held.Load() }
