// Package undo is the undo and the file log (ADR 0046 §3, 0050, 0069 step
// 18): Undoing over the base, which the core embeds, with Turns, the one
// table of how the other features' steps are turned and what they are told
// after an undo, and the browse's rename handed (undoing.go); UndoService
// and the turn of a step of rows (undo.go); the turns of the steps of files
// (undofiles.go); the file log's level and FileLogService (filelog.go,
// filelogread.go); the names of what is hidden as NSFW left out of both
// (hidden.go). The assembly fills the table in internal/app/undouse.go.
package undo

import "reflib/internal/applog"

var logger = applog.For("undo")
