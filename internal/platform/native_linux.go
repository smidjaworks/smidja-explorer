package platform

import (
	"reflib/internal/platform/anyos"
	"reflib/internal/platform/linux"
)

// System is the code of the system the build is for: "linux". The UI
// chooses the texts that name the system's things by it (api.BootInfo).
func System() string { return "linux" }

// native is Linux: the fallback's answers with Linux's own parts over them.
func native() anyos.System { return linux.System(fallback()) }
