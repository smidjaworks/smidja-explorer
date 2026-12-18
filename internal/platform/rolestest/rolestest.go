// Package rolestest is the set of tests every implementation of
// contracts.Platform's roles must pass: one Run per role (Machine,
// Processes, Programs, Storage, LocalChannel, Clipboard, SystemInfo,
// SystemUI, Install) and RunAll for a whole Platform. internal/platform
// runs it over the running system's (roles_test.go); a new system's
// package passes it the same way.
//
// It is safe on the owner's machine: it only reads what the system says,
// works in t.TempDir() and on processes it starts itself (the test binary
// again, by Main), and never writes the clipboard, opens a page or a
// message box, changes PATH or the starts with the system, or touches
// another program. An answer of contracts.ErrNotOnThisSystem is logged and
// that test skipped: it is what a system without the operation says.
package rolestest

import (
	"errors"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
)

// RunAll runs every role's tests over p.
func RunAll(t *testing.T, p c.Platform) {
	t.Run("Machine", func(t *testing.T) { RunMachine(t, p) })
	t.Run("Processes", func(t *testing.T) { RunProcesses(t, p) })
	t.Run("Programs", func(t *testing.T) { RunPrograms(t, p) })
	t.Run("Storage", func(t *testing.T) { RunStorage(t, p) })
	t.Run("LocalChannel", func(t *testing.T) { RunLocalChannel(t, p) })
	t.Run("Clipboard", func(t *testing.T) { RunClipboard(t, p) })
	t.Run("SystemInfo", func(t *testing.T) { RunSystemInfo(t, p) })
	t.Run("SystemUI", func(t *testing.T) { RunSystemUI(t, p) })
	t.Run("Install", func(t *testing.T) { RunInstall(t, p) })
}

// run runs a role's tests, each on the same subject: the roles hold no
// state a test could leave behind.
func run[S any](t *testing.T, s S, tests suite.Tests[S]) {
	t.Helper()
	suite.Run(t, func(*testing.T) S { return s }, tests)
}

// supported says whether err is anything but the system's "not here": a
// test of an operation the system does not have is skipped.
func supported(t *testing.T, err error) bool {
	t.Helper()
	if errors.Is(err, c.ErrNotOnThisSystem) {
		t.Skipf("not on this system: %v", err)
		return false
	}
	return true
}
