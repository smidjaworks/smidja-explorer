//go:build !windows && !linux

package platform

import "reflib/internal/platform/anyos"

// System is the code of the system the build is for: "other", every system
// without texts of its own. The UI chooses the texts that name the system's
// things by it (api.BootInfo).
func System() string { return "other" }

// native is the fallback whole: every system without a package of its own.
func native() anyos.System { return fallback() }
