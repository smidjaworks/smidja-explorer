package api

// Undo and redo (ADR 0046 §3, board 42). One step is one action of the
// owner's, however many files it touched; the steps are kept in library.db
// for 50 steps or 30 days and survive a restart. Go sends codes and
// counts; the UI writes the labels from Action and Args.

// EvUndoChanged says the steps changed: one was made, undone or done again.
// The menus and the history read UndoAPI.History again.
const EvUndoChanged = "undo.changed" // Rev

// The states of a step (Step.State).
const (
	StepDone    = "done"
	StepUndone  = "undone"
	StepBlocked = "blocked" // an undo found the rows changed since
)

// Why a step cannot be undone or was not (Step.Reason, UndoResult.Reason).
const (
	UndoChanged    = "changed"      // a row it wrote changed since, outside the log
	UndoReplaced   = "replaced"     // a copy or move replaced a file, which is in the bin
	UndoRemoved    = "removed"      // the rows went for good, by the owner's choice
	UndoDeleteOff  = "delete_off"   // undoing a copy needs deleting, which is switched off
	UndoNothing    = "nothing"      // no step to undo or to do again
	UndoFilesLeft  = "files_left"   // a file step changed none of its files: every one was left
	UndoNotInOrder = "not_in_order" // UndoTo was given a step that is not done
)

// Why one file of a file step was left (UndoLeft.Reason).
const (
	UndoFileChanged  = "file_changed" // changed on disk, or moved again outside the app
	UndoFileTaken    = "name_taken"   // something else has the name it goes back to
	UndoFileNotInBin = "not_in_bin"   // the bin was emptied, or the file restored by hand
	UndoFileFailed   = "failed"       // the system refused
	UndoKeptChanged  = "kept_changed" // a duplicate whose kept copy is gone, changed or not known: it does not go again
)

// Step is one step as the history lists it. Action is a code
// (tags.add, review.confirm, tag.merge, file.move, ...) and Args the names
// and counts its label needs; Files how many files it touched.
type Step struct {
	ID        int64             `json:"id"`
	Action    string            `json:"action"`
	Args      map[string]string `json:"args"`
	Files     int               `json:"files"`
	State     string            `json:"state"`
	Undoable  bool              `json:"undoable"`
	Reason    string            `json:"reason"`
	CreatedMs int64             `json:"createdMs"`
	UndoneMs  int64             `json:"undoneMs"`
	// HasResult says an import's result is kept with the step:
	// FolderImportAPI.Result reads it.
	HasResult bool `json:"hasResult"`
}

// UndoHistory is the steps, newest first, with the one Ctrl+Z undoes and
// the one Ctrl+Y does again (ID 0: "Nothing to undo", "Nothing to redo").
type UndoHistory struct {
	Rev
	Steps []Step `json:"steps"`
	Undo  Step   `json:"undo"`
	Redo  Step   `json:"redo"`
}

// UndoLeft is a file a file step left as it was, and why ("Show them").
type UndoLeft struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// UndoResult is what an undo or a redo did. State is the step's state
// after; with Reason set nothing changed (blocked, or refused). Done counts
// the files undone or done again, Gone the files purged or removed since,
// left out; Left the files of a file step left as they were. Transfer is
// the copy or move that takes files back, when one does: its progress comes
// as transfer.progress.
type UndoResult struct {
	Step     Step       `json:"step"`
	State    string     `json:"state"`
	Reason   string     `json:"reason"`
	Done     int        `json:"done"`
	Gone     int        `json:"gone"`
	Left     []UndoLeft `json:"left"`
	Transfer int64      `json:"transfer"`
}

// UndoAPI walks the one line of steps. Nothing is undone out of order.
type UndoAPI interface {
	// Undo undoes the newest done step, passing over those that cannot be
	// undone; with none, State is empty and Reason UndoNothing.
	Undo() (UndoResult, error)
	// Redo does the oldest undone step again.
	Redo() (UndoResult, error)
	// History lists the steps, newest first, at most limit.
	History(limit int) (UndoHistory, error)
	// UndoTo undoes that step and every done step after it, newest first
	// ("Undo to here"); it stops at the first that is not undone.
	UndoTo(step int64) ([]UndoResult, error)
}
