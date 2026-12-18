//go:build windows

package platform

import (
	"reflib/internal/platform/anyos"
	"reflib/internal/platform/windows"
)

// System is the code of the system the build is for: "windows". The UI
// chooses the texts that name the system's things by it (api.BootInfo).
func System() string { return "windows" }

// native is the Windows implementation.
func native() anyos.System { return windows.System() }
