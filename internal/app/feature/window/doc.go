// Package window is Window, which the core embeds: what the tray icon shows
// (tray.go, ADR 0040), the closing and quitting and the requests to the UI
// (lifetime.go), starting with the system (autostart.go), and where the
// window was (windowplace.go). The shell's tray.go and window.go draw them.
package window

import "reflib/internal/applog"

var logger = applog.For("window")
