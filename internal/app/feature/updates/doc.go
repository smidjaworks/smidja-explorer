// Package updates is the app's own updates (ADR 0058, board 120): the look
// for a newer release (updates.go), the download and its check
// (updatesdownload.go), the settings and the daily look (updatesettings.go),
// the install and UpdatesService (updatesinstall.go), and the files in the
// data folder (updatefile.go). Core.UseUpdates (internal/app/updatesuse.go)
// wires it; the shell's updates.go starts the installer at the end.
package updates

import "reflib/internal/applog"

var logger = applog.For("updates")
