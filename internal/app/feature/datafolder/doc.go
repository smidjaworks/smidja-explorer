// Package datafolder is the data folder (ADR 0017, 0069 step 17): Data over
// the base, which the core embeds, handed what Settings › Storage reads of
// the thumbnails, the vectors and the duplicates by NewCore (data.go).
//
// How the folder is found and moved (datafolder.go, movedata.go); the
// start-up window and StartupService (startup.go, startcheck.go,
// startrestore.go, startchoice.go, dbupdate.go, webview.go); the session record (session.go,
// lastversion.go); the copies of library.db and their restore (copies.go,
// copiesapi.go, copiesfolder.go, board 122); the health of library.db (integrity.go, board
// 44); the logs, among them the rotated call logs, CallLog, the MCP's and
// the extensions', and ToolLog, a tool's own output capped (logfile.go); LanguageService (language.go); and
// StorageService, Settings › Storage (storage*.go, board 70). The App and Settings services' calls of it are
// internal/app/datafolderuse.go.
package datafolder

import "reflib/internal/applog"

var logger = applog.For("datafolder")
