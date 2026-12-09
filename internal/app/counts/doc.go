// Package counts holds the counts the UI shows, kept in memory and recounted
// when a write marks them (ADR 0051, ADR 0069 §3, depguard app-job).
//
// Counts (counts.go) takes the marks of each write, gathers them in bursts,
// runs one recount at a time and sends counts.changed. Each count held is
// countheld.go, the tags in a view countsview.go, the review's counts
// countsreview.go, and what they read that others write or keep waiting.go
// (the names waiting for the census, SiteCounts). internal/app names them
// through forwards.go.
package counts

import "reflib/internal/applog"

// logger is the log of the counts.
var logger = applog.For("counts")
