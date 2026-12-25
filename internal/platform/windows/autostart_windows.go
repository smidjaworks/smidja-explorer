package windows

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

// runKey holds the current user's starts with the system: a value per
// program, its command line.
const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// MoveAutostart writes every value of the Run key that starts the program
// file from again under name, starting to with the same arguments.
func (native) MoveAutostart(from, to, name string) (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = key.Close() }()
	return moveStarts(key, from, to, name)
}
