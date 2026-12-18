// Package platform is the one door to the operating system: the machine
// behind contracts.Platform, the owner's files behind contracts.Files and
// the desktop behind contracts.Desktop. The rest of the app sees only those
// interfaces, and nothing outside this folder asks which system it runs on.
//
//	platform             New, NewFiles, NewDesktop: the only place that
//	                     picks an implementation, by build tag
//	                     (native_windows.go, native_linux.go; other.go for
//	                     every system without one of its own); fallback.go,
//	                     the answers of a system without its own, which
//	                     other.go hands over whole and Linux's package
//	                     builds on; System, the system's code the UI picks
//	                     its texts by; the places of REFLIB_PLACES
//	                     (internal/shell/places.go)
//	platform/windows     the Windows implementation, all of it; only this
//	                     package imports it (depguard)
//	platform/linux       the Linux implementation, role by role over the
//	                     fallback's answers: so far the trash by the
//	                     freedesktop.org specification; only this package
//	                     imports it (depguard)
//	platform/anyos       what every implementation shares
//	platform/program     a program's file name on this system
//	platform/filestest   the tests every Files runs
//	platform/rolestest   the tests every role of the Platform passes
//	platform/platformtest the stand-ins for tests
//
// Another system is one new package beside windows that returns an
// anyos.System, and one file here of one line that picks it
// (native_<system>.go, as native_windows.go); other.go's build tag then
// leaves that system out. Such a package may start from the fallback's
// answers and put its own parts over them, as linux does
// (linux.System(fallback())), so it is written one part at a time. contracts.Platform is the sum of small roles
// (Machine, Processes, Programs, Storage, LocalChannel, Clipboard,
// SystemInfo, SystemUI, Install), so the package can be written and
// checked role by role; each role's doc says what a system without it
// answers. Its Programs (finding a program, its short run) can be
// anyos's; its StartInJob needs the system's own way to cap and end a
// group of processes (a cgroup on Linux). The conformance it must pass is
// filestest, run here over NewFiles (files_test.go), rolestest's suites,
// run here over New (roles_test.go, whose TestMain lets the test binary be
// the suites' child process), and native_test.go.
//
// An operation a system's implementation does not have answers
// ErrNotImplemented, which is contracts.ErrNotOnThisSystem to errors.Is:
// a gap to fill. contracts.ErrNotOnThisSystem itself is for what the
// system will not have (the installer's PATH off Windows). A method with
// no error says on it what it answers instead (fallback.go's ProcessRunning
// false, DriveKind "fixed").
//
// The system's name rule, whether two file names that differ only in case
// are one (anyos.System.NamesFoldCase: Windows folds, Linux keeps case), is
// set in contracts once, from this package's init, before main runs
// (contracts.SetNamesFoldCase, ADR 0011).
//
// Desktop is the window's side: the owner of the system's questions and the
// files dragged in from the file manager. The depguard rules: one-door (only
// this package imports windows) and system (only windows imports
// golang.org/x/sys/windows and go-ole; system-linux: only linux imports
// golang.org/x/sys/unix). anyos has Disk, the reads of Files,
// and System; program also has the installer's ending and how running
// programs' names are compared, one table by system; platformtest's Fake is
// both on the real disk, FakeFiles is in memory with every call recorded
// with its actor, and depguard keeps them out of the app.
package platform

import (
	"io/fs"

	"reflib/internal/contracts"
	"reflib/internal/platform/anyos"
)

// ErrNotImplemented is returned by an operation this system's
// implementation does not have yet; it is contracts.ErrNotOnThisSystem to
// errors.Is, which a caller checks.
var ErrNotImplemented = anyos.ErrNotImplemented

// init sets the system's name rule in contracts, once, before main runs and
// so before anything keys a name: every program that imports this package
// (the app, smidja, the tools that open the library) compares names as the
// system does.
func init() { contracts.SetNamesFoldCase(native().NamesFoldCase) }

// New returns the platform for the running system.
func New() contracts.Platform { return native().Platform }

// NewFiles returns the owner's files on the running system. The shell wraps
// it in the audit once (internal/audit) and hands only the wrapped one on.
func NewFiles() contracts.Files { return native().Files }

// NewDesktop returns the desktop of the running system, for the shell's
// window.
func NewDesktop() contracts.Desktop { return native().Desktop }

// Hidden reports whether a listing entry is hidden.
func Hidden(info fs.FileInfo) bool { return native().Marks.Hidden(info) }

// MarkHidden hides a file or folder, where the system can without renaming
// it. The tests use it to make what the scans must leave out.
func MarkHidden(path string) error { return native().Marks.MarkHidden(path) }
