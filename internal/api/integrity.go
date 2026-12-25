package api

// The check of library.db (ADR 0046 §6, board 44).

// Why library.db is checked in the start-up window (LibraryCheck.Reason).
const (
	CheckUpdated = "updated" // the app is another version than the one that last opened the library
	CheckUnclean = "unclean" // the app did not end properly last time
	CheckDamaged = "damaged" // the last check found the file damaged
	CheckRestore = "restore" // the owner chose a copy to go back to (board 122)
)

// Where the check in the start-up window is (LibraryCheck.State).
const (
	CheckRunning  = "checking" // the quick check runs
	CheckUpdating = "updating" // it passed; the update runs, as UpdateProgress says
	CheckPassed   = "passed"   // it passed; the app starts again
	CheckFailed   = "damaged"  // the file is damaged: the owner chooses
	// CheckCopyFailed says the copy chosen for a restore failed its check:
	// the library was not changed, and the owner chooses (board 122).
	CheckCopyFailed = "copy_failed"
)

// Why the copy chosen for a restore was not used (LibraryCheck.ProblemCode).
const (
	RestoreCheckFailed = "check"      // it failed its check
	RestoreNotPlaced   = "not_placed" // it passed, and could not be put in the library's place
)

// LibraryCheck is the check of library.db in the start-up window (kind
// "checking"), and what the owner can do when it failed.
type LibraryCheck struct {
	Reason  string `json:"reason"`  // a Check constant
	Version string `json:"version"` // this app's version, for "updated"
	State   string `json:"state"`   // a Check state
	Path    string `json:"path"`    // library.db
	Done    int64  `json:"done"`    // bytes read so far; 0 when the system cannot say
	Total   int64  `json:"total"`   // the file's size with its journal
	// Problem is the first problem found, as SQLite says it; for state
	// CheckCopyFailed, ProblemCode says what it is (a Restore constant),
	// and Problem is then the system's words when the copy was not placed.
	Problem     string `json:"problem"`
	ProblemCode string `json:"problemCode"`
	// CopyPath and CopyMs are the newest copy, made before an update or on
	// the schedule, that passes the check; empty and 0 when there is none.
	// CopyKind says which: a Copy constant.
	CopyPath string `json:"copyPath"`
	CopyMs   int64  `json:"copyMs"`
	CopyKind string `json:"copyKind"`
	// RestorePath, RestoreMs and RestoreKind are the copy a restore puts in
	// the library's place, for reason CheckRestore; Done and Total are then
	// the copy's, being checked.
	RestorePath string `json:"restorePath"`
	RestoreMs   int64  `json:"restoreMs"`
	RestoreKind string `json:"restoreKind"`
	// ExportPath and ExportMs are the owner's last export, which can fill a
	// new library; empty and 0 when there is none.
	ExportPath string `json:"exportPath"`
	ExportMs   int64  `json:"exportMs"`
	// CanOpen says "Open it anyway" is offered: not when an update is due,
	// since a damaged file is never updated and this app cannot open it as
	// it is, nor when its schema cannot be read.
	CanOpen   bool   `json:"canOpen"`
	LogFolder string `json:"logFolder"`
}

// The kinds of a check of library.db (LibraryHealth.CheckKind).
const (
	CheckQuick = "quick" // SQLite's quick check, at start and in the background
	CheckFull  = "full"  // the full check, on request
)

// LibraryHealth is what the app knows of library.db while it runs: the
// last check, a full check running, and what the start did that the owner
// should hear of (board 44).
type LibraryHealth struct {
	Damaged bool   `json:"damaged"` // a check failed, or the owner opened it anyway; background work is paused
	Problem string `json:"problem"` // the first problem found, as SQLite says it
	// The last check that ended: when, of what kind, and whether it passed;
	// 0 when none has.
	CheckedMs int64  `json:"checkedMs"`
	CheckKind string `json:"checkKind"`
	CheckOK   bool   `json:"checkOk"`
	// Running is set while a full check runs, with how far it is.
	Running bool `json:"running"`
	Done    int  `json:"done"`
	Total   int  `json:"total"`
	// RestoredMs is when the copy that replaced a damaged file was made,
	// on the first start after; 0 otherwise.
	RestoredMs int64 `json:"restoredMs"`
	// RestoreDroppedMs is when the copy of a restore the owner chose was
	// made, on the first start after the restore was dropped because the
	// copy was gone (board 122); 0 otherwise.
	RestoreDroppedMs int64 `json:"restoreDroppedMs"`
	// ThumbsRemade is set on a start that set a damaged thumbs.db aside,
	// VectorsRemade on one that set a damaged vectors.db aside.
	ThumbsRemade  bool `json:"thumbsRemade"`
	VectorsRemade bool `json:"vectorsRemade"`
}

// ReasonLibraryDamaged pauses the background work while library.db is
// damaged (BackgroundState.Reason). Only a start with a whole file ends it.
const ReasonLibraryDamaged = "library_damaged"

// ProblemLibraryDamaged is the code of a Problem of kind ProblemLibrary.
const ProblemLibraryDamaged = "damaged"
