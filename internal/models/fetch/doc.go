// Package fetch is the models' downloader (ADR 0071): the models folder's
// own part files (part.go: downloads, the pack, the write probe), which are
// outside the file log's gateway (ADR 0050 §6); the fetcher that resumes a
// part and checks it by size and SHA-256, and says how it ended (Ended); the
// room a download needs (Room); FetchFile, lent to the app's own update;
// ReadSmall, a small file read whole within a time limit (small.go);
// HashFile and HashReader, the one SHA-256 of a file the model manager, the
// downloader and the update check with; the client of the internet, whose
// redirects never leave https (httpclient.go), the one of a server on the
// internet that names further addresses, which reaches no local one
// (public.go), and the watch of a body that stalls, all three also the
// extension market's (internal/extensions/market/reach).
//
// It imports nothing of internal/models, and nothing under internal/models
// imports internal/api or internal/app (depguard models-below, models-root).
package fetch

import "reflib/internal/applog"

var logger = applog.For("models")
