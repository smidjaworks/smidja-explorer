// Package origins is where the files came from (ADR 0043, 0024): Origins
// over the base, handed the roles' claimSettled and the clean-up's
// dropStored by NewCore (origins.go); the reading of the sources in the
// background (sources.go); SourceService, the sites and batches
// (sourceapi.go, batchlist.go); the missing files (missing.go), those only away told apart
// (missingaway.go, board 170); and the
// match that gives a file moved outside the app its row (identity.go).
//
// Core.UseSources and LibraryService's calls of the missing files and the
// choices are internal/app/originsuse.go. The reading itself is
// internal/sources.
package origins

import "reflib/internal/applog"

var logger = applog.For("origins")
