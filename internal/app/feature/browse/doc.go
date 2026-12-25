// Package browse is the browse of the library (ADR 0069 step 25): Browser
// over the base, with the open folder's watch, the walks, the search indexer
// and the pins' event, handed the thumbnails' drop of what is stored for a
// file, the exchanges' hold, the import from a folder's drop, arrival, end,
// result and copy from subfolders, and the search by a sentence
// (browser.go).
//
// The folder tree and the address bar, NavService (nav.go); the folders as
// the UI gets them (folders.go); the library folders that cannot be reached
// and the listing's progress (away.go); the expanded view's walks
// (walks.go). A filter as a query (query.go, convert.go); the search's text,
// tags, batches, kinds and scope (search.go), its media (medium.go), the people it finds by face
// (people.go) and the sites and sequences it names that no file has
// (searchsources.go); the
// search index kept in step (searchindex.go). The library folders and what
// may be one (libdirs.go), one taken out as a step of undo (libleave.go); the exclusions as stored and handed to the
// scanner (exclusions.go). The pins (pins.go), the saved views (views.go),
// the collections (collections.go). Renames and new folders, FileOpsService
// (fileops.go); the files on the clipboard (clipboard.go); the copies and moves, the library following them and the
// drop from Explorer (transfers.go); what follows a file or a folder renamed or moved (follow.go). The clearing out of folders long not
// opened (prune.go) and of files deleted a month ago (purge.go).
//
// LibraryService stays in internal/app for good (ADR 0069 §2); its calls of
// the search, the five SettingsService calls of the exclusions, the rescan
// with the settings it reads and the wiring are internal/app/browseuse.go.
package browse

import "reflib/internal/applog"

var logger = applog.For("browse")
