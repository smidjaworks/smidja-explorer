package api

// The copies of library.db and the restore of one (ADR 0058, board 122).
// Go sends kinds, times and bytes; the UI writes every word.

// EvLibraryCopies is sent when a scheduled copy starts and ends, when the
// settings change, and when a restore is chosen or cancelled, from the
// window or from smidja. LibraryCopies.
const EvLibraryCopies = "library.copies"

// The kinds of copy of library.db; "" when there is none.
const (
	CopyBeforeUpdate  = "update"         // made before a change of the schema; the last 3 kept
	CopyScheduled     = "scheduled"      // made on the schedule while the app ran
	CopyBeforeRestore = "before_restore" // the library as it was before a restore; the newest only
)

// How often library.db is copied: a Cleanup constant or CopiesOff, every
// day until the owner changes it; and how many scheduled copies are kept,
// one of CopiesKeep, CopiesKeepDefault until changed.
const (
	CopiesOff         = "off"
	CopiesKeepDefault = 7
)

// CopiesKeep are the counts the setting offers (D3 of board 122).
var CopiesKeep = []int{1, 3, 7, 14, 30}

// Why the last scheduled copy was not made (LibraryCopies.Failed).
const (
	CopyFailedCheck = "check_failed" // library.db failed its quick check: nothing was copied
	CopyFailedFull  = "disk_full"    // the drive of the data folder is full
	CopyFailedWrite = "write_failed" // the copy could not be written
)

// CopySettings are the settings of the scheduled copies of library.db.
type CopySettings struct {
	Every string `json:"every"`
	Keep  int    `json:"keep"`
}

// LibraryCopy is one copy of library.db beside it.
type LibraryCopy struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`   // a Copy constant
	MadeMs int64  `json:"madeMs"` // when it was made
	Bytes  int64  `json:"bytes"`
}

// LibraryCopies is the copies of library.db as Settings › Data and
// thumbnails shows them, and the payload of library.copies.
type LibraryCopies struct {
	Rev
	Every   string `json:"every"`
	Keep    int    `json:"keep"`
	Running bool   `json:"running"`
	// Done and Total are the bytes written of a copy under way, as far as
	// they are known; 0 otherwise.
	Done  int64 `json:"done"`
	Total int64 `json:"total"`
	// Paused says a copy is due and waits while background work is paused.
	Paused bool `json:"paused"`
	// Last is the newest scheduled copy; Path "" when there is none.
	Last LibraryCopy `json:"last"`
	// Count and Bytes are the scheduled copies kept and what they take.
	Count int   `json:"count"`
	Bytes int64 `json:"bytes"`
	// Failed says why the last scheduled copy was not made, a CopyFailed
	// constant, at FailedMs, with Problem as SQLite or the system says it;
	// "" when the last one was made.
	Failed   string `json:"failed"`
	FailedMs int64  `json:"failedMs"`
	Problem  string `json:"problem"`
	// Pending is the restore waiting for the next start; Path "" when none
	// waits.
	Pending LibraryCopy `json:"pending"`
}

// CopiesAPI is the copies' calls on the Settings service.
type CopiesAPI interface {
	// LibraryCopies is the copies as the settings show them.
	LibraryCopies() (LibraryCopies, error)
	// SetLibraryCopies stores how often library.db is copied and how many
	// copies are kept, refusing an interval or a count the setting does not
	// offer (ReasonCopySetting).
	SetLibraryCopies(s CopySettings) error
	// CopyLibraryNow makes a copy now, in the background, once the file
	// passes its quick check.
	CopyLibraryNow() error
	// CopyList is every copy of library.db, of every kind, newest first:
	// the copies a restore can go back to.
	CopyList() ([]LibraryCopy, error)
	// RestoreAtNextStart writes the restore of the copy at path for the
	// next start, refusing a path that is no copy (ReasonNoSuchCopy); with
	// restart the app quits and starts again at once.
	RestoreAtNextStart(path string, restart bool) error
	// CancelRestore clears a restore that waits; nothing was changed yet.
	CancelRestore() error
}
