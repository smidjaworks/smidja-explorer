package window

import (
	"reflib/internal/app/base"
)

// Window is the window's and the tray's part of the app (ADR 0040): what
// the tray icon shows, the closing and quitting, starting with the system.
type Window struct {
	*base.Base
	// Tray keeps what the tray icon shows (ADR 0040). nil means there is
	// no tray.
	Tray *Tray
	// Lifetime hides, shows and ends the app for the decisions of closing
	// and quitting. The shell sets its functions.
	Lifetime Lifetime
	// Autostart starts the app with Windows, in the tray. The shell sets it.
	Autostart Autostart
	// Exchanging says whether an export, an addition from one or a writing
	// of metadata files runs: Quit asks first then, as for a copy. The
	// assembly hands it; nil is none.
	Exchanging func() bool
}
