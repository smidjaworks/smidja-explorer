//go:build windows

package platform

import (
	"path/filepath"
	"strings"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

// Paths past the old limit of MAX_PATH (260 characters).
//
// The os package handles them itself. The calls of this package that go to
// Windows directly pass a path through winPath, which gives a long one the
// \\?\ prefix. The shell is the other way round: it reads a long path as it
// is and refuses the prefix, so a path for the shell goes through plainPath.

// longPath gives a path past the old limit of 260 characters the prefix
// that lifts it, as the os package does for its own calls.
func longPath(p string) string {
	if len(p) < 248 || strings.HasPrefix(p, `\\?\`) || !filepath.IsAbs(p) {
		return p
	}
	p = filepath.Clean(p)
	if strings.HasPrefix(p, `\\`) {
		return `\\?\UNC\` + p[2:]
	}
	return `\\?\` + p
}

// winPath is a path for a call of the Win32 API that takes one.
func winPath(p string) (*uint16, error) {
	return windows.UTF16PtrFromString(longPath(p))
}

// plainPath takes the \\?\ prefix off again: \\?\UNC\host\share is
// \\host\share, \\?\C:\ is C:\.
func plainPath(p string) string {
	if rest, ok := strings.CutPrefix(p, `\\?\UNC\`); ok {
		return `\\` + rest
	}
	if rest, ok := strings.CutPrefix(p, `\\?\`); ok {
		return rest
	}
	return p
}

// pastMaxPath reports whether a path is too long for the parts of Windows
// that still stop at MAX_PATH, counted as the system counts: in UTF-16 units,
// with room for the closing zero.
func pastMaxPath(p string) bool {
	return len(utf16.Encode([]rune(plainPath(p)))) >= windows.MAX_PATH
}
