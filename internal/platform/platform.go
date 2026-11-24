// Package platform holds the OS-specific operations behind
// contracts.Platform. The rest of the app sees only that interface:
//
//	windows.go   the Windows implementation; watch_windows.go and
//	             trash_windows.go hold its two larger parts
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

	"reflib/internal/contracts"
)

// ErrNotImplemented is returned by an operation this system's
// implementation does not have yet.
// appFolder is the name of the app's folder inside the system's data folder.
const appFolder = "reflib"

var ErrNotImplemented = errors.New("platform: not implemented on this system yet")

// New returns the platform for the running system.
func New() contracts.Platform { return newNative() }
