// Package platform holds the OS-specific operations behind
// contracts.Platform. The rest of the app sees only that interface:
//
//	windows.go   the Windows implementation
//	other.go     every other system, until one is written
//	fake.go      the stand-in for tests
//
// New returns the implementation for the system the program was built for.
// Two helpers that the scanner needs per file, where a call through the
// interface with a path would cost a system call each, are plain functions
// with the same split: Created and Hidden.
package platform

import (
	"errors"
	"os"
	"path/filepath"

	"reflib/internal/contracts"
)

// ErrNotImplemented is returned by an operation this system's
// implementation does not have yet.
var ErrNotImplemented = errors.New("platform: not implemented on this system yet")

// New returns the platform for the running system.
func New() contracts.Platform { return newNative() }

// knownDirs returns the standard folders under the home folder that exist.
// It is the fallback where the system has no better way to ask.
func knownDirs() []contracts.Place {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var out []contracts.Place
	for _, name := range []string{"Pictures", "Downloads", "Desktop", "Documents"} {
		p := filepath.Join(home, name)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			out = append(out, contracts.Place{Kind: "known", Name: name, Path: p})
		}
	}
	return out
}
