// Package platform is the one door to the operating system: the machine
// behind contracts.Platform, the owner's files behind contracts.Files and
// the desktop behind contracts.Desktop. The rest of the app sees only those
// interfaces, and nothing outside this folder asks which system it runs on.
//
//	platform             New, NewFiles, NewDesktop: the only place that
//	                     picks an implementation, by build tag
//	                     (native_windows.go; other.go, the fallback for
//	                     every system without one of its own); the places
//	                     of REFLIB_PLACES (internal/shell/places.go)
//	platform/windows     the Windows implementation, all of it; only this
//	                     package imports it (depguard)
//	platform/anyos       what every implementation shares
//	platform/program     a program's file name on this system
//	platform/filestest   the tests every Files runs
//	platform/platformtest the stand-ins for tests
//
// Another system is one new package beside windows that returns an
// anyos.System, and one file here of one line that picks it
// (native_<system>.go, as native_windows.go); other.go's build tag then
// leaves that system out. The conformance it must pass is filestest, run
// here over NewFiles (files_test.go), and native_test.go.
package platform

import (
	"io/fs"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/platform/anyos"
)

// ErrNotImplemented is returned by an operation this system's
// implementation does not have yet.
var ErrNotImplemented = anyos.ErrNotImplemented

// New returns the platform for the running system.
func New() contracts.Platform { return native().Platform }

// NewFiles returns the owner's files on the running system. The shell wraps
// it in the audit once (internal/audit) and hands only the wrapped one on.
func NewFiles() contracts.Files { return native().Files }

// NewDesktop returns the desktop of the running system, for the shell's
// window.
func NewDesktop() contracts.Desktop { return native().Desktop }

// Created returns when a file landed on this disk, from what a directory
// listing already holds.
func Created(info fs.FileInfo) time.Time { return native().Marks.Created(info) }

// Hidden reports whether a listing entry is hidden.
func Hidden(info fs.FileInfo) bool { return native().Marks.Hidden(info) }

// MarkHidden hides a file or folder, where the system can without renaming
// it. The tests use it to make what the scans must leave out.
func MarkHidden(path string) error { return native().Marks.MarkHidden(path) }
