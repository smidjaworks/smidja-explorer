package testkit

import (
	"testing"

	"reflib/internal/platform/program"
)

// Windows marks a test that holds only on Windows: it reads a C:\ path, needs
// names that do not differ by case, a program's .exe, a file's zone stream.
// Elsewhere the test is skipped. The tests run in Linux, and those marked run
// on this computer beside them (ADR 0086): cmd/dockertest finds them by this
// call, so it stands in the test itself, not in a helper.
func Windows(t testing.TB) {
	t.Helper()
	if program.System() != "windows" {
		t.Skip("holds only on Windows")
	}
}
