//go:build windows

package platform

import (
	"reflib/internal/platform/anyos"
	"reflib/internal/platform/windows"
)

// native is the Windows implementation.
func native() anyos.System { return windows.System() }
