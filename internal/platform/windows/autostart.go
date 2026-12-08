package windows

import (
	"path/filepath"
	"strings"
)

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
