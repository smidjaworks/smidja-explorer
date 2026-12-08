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
	names, err := key.ReadValueNames(-1)
	if err != nil {
		return false, err
	}
	moved := false
	for _, n := range names {
		command, _, err := key.GetStringValue(n)
		if err != nil {
			continue
		}
		next, ok := movedCommand(command, from, to)
		if !ok {
			continue
		}
		if err := key.DeleteValue(n); err != nil {
			return moved, err
		}
		if err := key.SetStringValue(name, next); err != nil {
			return moved, err
		}
		moved = true
	}
	return moved, nil
}
