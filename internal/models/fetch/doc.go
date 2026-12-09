// Package fetch is the models' downloader (ADR 0071): the models folder's
// own part files (part.go: downloads, the pack, the write probe), which are
// outside the file log's gateway (ADR 0050 §6); the fetcher that resumes a
// part and checks it by size and SHA-256; FetchFile, lent to the app's own
// update; HashFile and HashReader, the one SHA-256 of a file the model
// manager, the downloader and the update check with; and the client of the
// internet.
//
// It imports nothing of internal/models, and nothing under internal/models
// imports internal/api or internal/app (depguard models-below, models-root).
package fetch

import "reflib/internal/applog"

// logger is the log of this package (ADR 0075).
var logger = applog.For("models")
