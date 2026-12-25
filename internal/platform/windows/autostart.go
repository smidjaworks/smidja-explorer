package windows

import (
	"path/filepath"
	"strings"
)

// runValues are the values of the Run key: registry.Key, or a test's.
type runValues interface {
	ReadValueNames(n int) ([]string, error)
	GetStringValue(name string) (value string, kind uint32, err error)
	SetStringValue(name, value string) error
	DeleteValue(name string) error
}

// moveStarts is MoveAutostart over the values of the key. The new value is
// written before the old one goes, so a failure between the two leaves the
// app starting. Two names that differ in case alone are one value.
func moveStarts(key runValues, from, to, name string) (moved bool, err error) {
	names, err := key.ReadValueNames(-1)
	if err != nil {
		return false, err
	}
	for _, n := range names {
		command, _, err := key.GetStringValue(n)
		if err != nil {
			continue
		}
		next, ok := movedCommand(command, from, to)
		if !ok {
			continue
		}
		if err := key.SetStringValue(name, next); err != nil {
			return moved, err
		}
		moved = true
		if strings.EqualFold(n, name) {
			continue
		}
		if err := key.DeleteValue(n); err != nil {
			return moved, err
		}
	}
	return moved, nil
}

// movedCommand is a start with the system's command line run again with
// the program file to in place of from, the arguments kept; not ok when
// the command does not start the program file from. The program file is
// the first word, in double quotes when it holds a space, as Windows and
// Wails write it; case is not compared.
func movedCommand(command, from, to string) (string, bool) {
	file, args := splitCommand(strings.TrimSpace(command))
	if file == "" || !strings.EqualFold(filepath.Clean(file), filepath.Clean(from)) {
		return "", false
	}
	return `"` + to + `"` + args, true
}

// splitCommand is a command line's program file and the rest after it,
// the space before the arguments kept.
func splitCommand(command string) (file, args string) {
	if strings.HasPrefix(command, `"`) {
		end := strings.IndexByte(command[1:], '"')
		if end < 0 {
			return command[1:], ""
		}
		return command[1 : 1+end], command[2+end:]
	}
	if i := strings.IndexAny(command, " \t"); i >= 0 {
		return command[:i], command[i:]
	}
	return command, ""
}
