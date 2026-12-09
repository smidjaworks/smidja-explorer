// Package scans holds the walks and the watches of the library folders (ADR
// 0069 §3, depguard app-job).
//
// Scans (scans.go) queues the folders and walks them one at a time
// (library.scan), telling what a walk listed through OnFound. The watches of
// the library folders and what they report are watches.go (Changed:
// dirs.changed and files.changed); the open folder's watch outside the
// library is OpenWatch (openwatch.go); what they tell their line of the
// Queue is lines.go. internal/app names them through forwards.go.
package scans

import "reflib/internal/applog"

// logger is the log of the scans.
var logger = applog.For("scans")
