package contracts

import (
	"context"
	"time"
)

// Undo and redo (ADR 0046 §3). One step is one action of the owner's,
// however many rows it touched. A store method that is a step takes its ID
// and writes, in the transaction of the change, every row of the tracked
// tables it changed, before and after. A file operation's step holds the
// paths it changed instead (PathChange); the app undoes those on disk.

// StepID names one step of undo; 0 is "not a step".
type StepID int64

// StepState is where a step stands.
type StepState string

const (
	StepDone    StepState = "done"    // in the line Undo walks back
	StepUndone  StepState = "undone"  // in the line Redo walks forward
	StepBlocked StepState = "blocked" // an undo found its rows changed since; passed over
)

// How far back undo goes: the last UndoKeep steps, none older than UndoAge,
// the time a deleted row is kept before the purge (ADR 0024).
const (
	UndoKeep = 50
	UndoAge  = 30 * 24 * time.Hour
)

// Why a step cannot be undone, or could not be: codes the UI words.
const (
	UndoChanged    = "changed"      // a row it wrote changed since, outside the log
	UndoReplaced   = "replaced"     // a copy or move replaced a file, which is in the bin
	UndoRemoved    = "removed"      // the rows went for good, by the owner's choice
	UndoDeleteOff  = "delete_off"   // undoing a copy needs deleting, which is switched off
	UndoNotInOrder = "not_in_order" // a newer step must be undone, or done again, first
)

// Why one file of a file step was left as it is.
const (
	UndoFileChanged  = "file_changed" // changed on disk, or moved again outside the app
	UndoFileTaken    = "name_taken"   // something else has the name it goes back to
	UndoFileNotInBin = "not_in_bin"   // the bin was emptied, or the file restored by hand
	UndoFileFailed   = "failed"       // the system refused
	UndoKeptChanged  = "kept_changed" // a duplicate whose kept copy is gone, changed or not known: it does not go again
)

// StepInfo is what a new step is: its action code (tags.add, review.confirm,
// tag.merge, file.move, ...), the names and counts its label needs, and how
// many files it touched. NotUndoable, a reason code, records an action that
// cannot be undone, so the history can list it.
type StepInfo struct {
	Action      string
	Args        map[string]string
	Files       int
	NotUndoable string
}

// Step is one step as the history lists it.
type Step struct {
	ID StepID
	StepInfo
	State StepState
	// Reason is why it cannot be undone (with NotUndoable), or why its last
	// undo was refused (blocked).
	Reason  string
	Created time.Time
	Undone  time.Time // zero unless undone
	// Paths says the step changed files on disk: the app undoes it.
	Paths bool
	// HasResult says an import's result is kept with the step
	// (PutImportResult).
	HasResult bool
}

// Undoable reports whether Undo may take the step.
func (s Step) Undoable() bool { return s.State == StepDone && s.NotUndoable == "" }

// PathKind is what a PathChange moved.
type PathKind string

const (
	PathFile PathKind = "file"
	PathDir  PathKind = "dir"
)

// PathChange is one file or folder a file operation changed on disk: where
// it was (Before, "" for a copy or a new folder) and where it is (After, ""
// for a move to the recycle bin), its row when it has one, the size and
// changed time the file has, so an undo can tell it is as the app left it,
// and when the change was made: a file is taken back out of the bin only if
// it went in after that. Kept is the copy a duplicate moved to the recycle
// bin was folded into, which is looked at before it goes again; 0 for any
// other change, and in the steps recorded before it was kept. There says a
// folder without a Before was there already when files went into it, so an
// undo never removes it; a step recorded before this was kept says it of none.
type PathChange struct {
	Kind     PathKind
	ID       int64 // the file's or folder's row; 0 when it has none
	Before   string
	After    string
	Size     int64
	Modified time.Time
	At       time.Time
	Kept     FileID
	There    bool
}

// UndoResult is what an undo or a redo of library rows did. With State
// blocked nothing changed and Reason says why. Files are the files whose
// rows it wrote, in order of ID; Gone counts the files purged or removed
// since, left out; Tables names the tables it wrote, so the app can say
// what changed.
type UndoResult struct {
	State  StepState
	Reason string
	Files  []FileID
	Gone   int
	Tables []string
}

// UndoStore keeps the steps of undo in library.db, so they survive a
// restart.
type UndoStore interface {
	// NewStep starts a step and returns its ID; the steps that could be done
	// again are dropped, a new action ends the redo line. A step with
	// NotUndoable is kept as done at once. Any other step is listed only once
	// a change was written with it; one left empty is dropped by the next.
	// The steps past UndoKeep go.
	NewStep(ctx context.Context, info StepInfo) (StepID, error)
	// AddPaths records what a file operation changed on disk, for the step.
	AddPaths(ctx context.Context, step StepID, changes []PathChange) error
	// StepPaths lists a file step's paths, in the order they were added.
	StepPaths(ctx context.Context, step StepID) ([]PathChange, error)
	// Steps lists the steps, newest first, at most limit.
	Steps(ctx context.Context, limit int) ([]Step, error)
	// UndoStep checks each row the step wrote is still as it left it, and
	// writes them back as they were, in one transaction; a row the merge
	// owns (a suggestion) does not count as changed. When a row changed, the
	// step is blocked and nothing changes. The rows of files purged or
	// removed since are left out and counted. A step not done is ErrNoRow.
	UndoStep(ctx context.Context, step StepID) (UndoResult, error)
	// RedoStep is UndoStep the other way, for an undone step.
	RedoStep(ctx context.Context, step StepID) (UndoResult, error)
	// CheckStep says, writing nothing, what UndoStep (back) or RedoStep
	// would find: its State is StepBlocked with the Reason UndoChanged
	// when a row changed, else the state the turn reaches. A step not in
	// the state the turn starts from is ErrNoRow. A file step with rows
	// asks it before its files turn, so that both turn or neither does.
	CheckStep(ctx context.Context, step StepID, back bool) (UndoResult, error)
	// SetStepState records a file step undone or done again by the app.
	SetStepState(ctx context.Context, step StepID, state StepState) error
	// DropSteps removes the steps made before the cutoff, and the oldest past
	// keep, and returns how many went.
	DropSteps(ctx context.Context, before time.Time, keep int) (int, error)
	// PutImportResult keeps what an import from a folder did, as JSON, with
	// the step of undo the import made, replacing what it kept before. It
	// goes when the step goes. A step not there is ErrNoRow (ADR 0052).
	PutImportResult(ctx context.Context, step StepID, result string) error
	// ImportResult reads what PutImportResult kept for the step; false
	// when there is nothing.
	ImportResult(ctx context.Context, step StepID) (string, bool, error)
	// PutImportTaggings keeps copies an import from a folder made, each with
	// the tags it gets, until DropImportTaggings: a stop of the app before
	// their folder was tagged leaves them to tag at the next start (ADR 0052
	// §3). A path kept already gets the tags given too.
	PutImportTaggings(ctx context.Context, copies []ImportTagging) error
	// ImportTaggings is every copy kept, by path, each with its tags in
	// ascending order.
	ImportTaggings(ctx context.Context) ([]ImportTagging, error)
	// DropImportTaggings forgets the copies at paths; a path not kept is
	// no error.
	DropImportTaggings(ctx context.Context, paths []string) error
}

// ImportTagging is a copy an import from a folder made that waits for its
// tags (PutImportTaggings).
type ImportTagging struct {
	Path string // where the copy landed
	Tags []TagID
}
