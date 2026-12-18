package platform

import (
	"testing"

	"reflib/internal/platform/rolestest"
)

// TestMain lets the test binary be the role suite's child (rolestest.Main).
func TestMain(m *testing.M) { rolestest.Main(m) }

// The running system's platform, every role, through the interface.
func TestThePlatformPassesTheRoleSuites(t *testing.T) {
	rolestest.RunAll(t, New())
}
