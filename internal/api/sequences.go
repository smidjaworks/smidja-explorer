package api

import "context"

// Sequences (ADR 0061, board 117): pictures that are the steps of one
// piece of work. Every change by the owner is one step of undo; every
// change, the finding's too, sends sequences.changed with the files whose
// step changed, or a reset.

// EvSequencesChanged names the files whose sequence changed; a reset when
// the finding or an undo changed many.
const EvSequencesChanged = "sequences.changed" // IDsChanged

// The roles of a step, as codes the UI names (contracts.StepRoles).
const (
	RoleNone    = ""
	RoleSketch  = "sketch"
	RoleLines   = "lines"
	RoleFlats   = "flats"
	RoleShading = "shading"
	RoleFinal   = "final"
)

// The states of a sequence.
const (
	SequenceSuggested = "suggested"
	SequenceConfirmed = "confirmed"
)

// SequenceMark is a file's step, on its row: the tile's badge "2 / 5" and
// the viewer's strip need no other call.
type SequenceMark struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Step  int    `json:"step"` // 1-based
	Steps int    `json:"steps"`
	Role  string `json:"role"`
	State string `json:"state"`
	// Offered is a step found to fit a confirmed sequence, not yet
	// confirmed: dashed in the strip.
	Offered bool `json:"offered"`
}

// SequenceStep is one step of a sequence: the file's row, its role, and
// whether it is only offered.
type SequenceStep struct {
	Row     FileRow `json:"row"`
	Role    string  `json:"role"`
	Offered bool    `json:"offered"`
}

// Sequence is a sequence as the viewer's part and strip draw it. FoundBy
// are the signals that found it as codes ("post", "name", "time",
// "likeness"), or "owner" for one made by hand.
type Sequence struct {
	ID      int64          `json:"id"`
	UID     string         `json:"uid"`
	Name    string         `json:"name"`
	State   string         `json:"state"`
	FoundBy []string       `json:"foundBy"`
	Steps   []SequenceStep `json:"steps"`
}

// SequenceMade says what Make made: the sequence, its name, and how many
// of the pictures were taken out of another sequence.
type SequenceMade struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Steps int    `json:"steps"`
	Moved int    `json:"moved"`
}

// SequenceQuery is what the Sequences tab lists (board 125): the find
// text, matched against the name and the folder's path as search folds
// them; a folder, by its path, that the first step is in; and the sort.
type SequenceQuery struct {
	Find   string `json:"find"`
	Folder string `json:"folder"`
	// Sort is SequenceSortName, SequenceSortFolder, SequenceSortSteps,
	// SequenceSortSure, or "" for the surest first, then by ID.
	Sort string `json:"sort"`
	Desc bool   `json:"desc"`
}

// The sort keys of a SequenceQuery.
const (
	SequenceSortName   = "name"
	SequenceSortFolder = "folder"
	SequenceSortSteps  = "steps"
	SequenceSortSure   = "sure"
)

// How sure a suggestion is, in a word the UI names (board 125): almost sure
// from contracts.SequenceAlmostSureAt, likely below it.
const (
	SureAlmost = "almost"
	SureLikely = "likely"
)

// SuggestedSequence is one row of the Sequences tab: the sequence with its
// steps' rows, the folder of its first step, and how sure, a Sure constant.
type SuggestedSequence struct {
	Sequence Sequence `json:"sequence"`
	Folder   string   `json:"folder"`
	Sure     string   `json:"sure"`
}

// SequenceFolder is a folder with suggestions, by path, and how many: a
// choice of the tab's Folder picker.
type SequenceFolder struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

// SuggestedPage is a page of the Sequences tab: the suggestions, how many
// the query keeps (Total), how many there are in all (All), and every
// folder with one, by path.
type SuggestedPage struct {
	Groups  []SuggestedSequence `json:"groups"`
	Total   int                 `json:"total"`
	All     int                 `json:"all"`
	Folders []SequenceFolder    `json:"folders"`
}

// SequenceAPI is the sequences as the UI calls them.
type SequenceAPI interface {
	// Of is the sequence a file is a step of; nil for none.
	Of(file int64) (*Sequence, error)
	// Get is a sequence by its ID, with its steps' rows; nil when it went.
	Get(id int64) (*Sequence, error)
	// Suggested lists a page of the suggested sequences the query keeps, in
	// its order (board 125).
	Suggested(ctx context.Context, q SequenceQuery, offset, limit int) (SuggestedPage, error)
	// SuggestedCount is how many suggested sequences there are: the
	// sidebar's count.
	SuggestedCount() (int, error)
	// Pickable lists the pictures of the folder of a sequence's first step
	// that are not steps of it, by name: what "Add a picture" offers.
	Pickable(id int64) ([]FileRow, error)
	// Make makes a sequence of two or more files, in the order given, named
	// by the part of the names they share; a file in another sequence
	// leaves it. Fewer than two, or more than 50, is ReasonSequenceBad.
	Make(files []int64) (SequenceMade, error)
	// Add puts the files at the end of a sequence.
	Add(id int64, files []int64) error
	// Move puts a step at another position, 0 first.
	Move(id, file int64, to int) error
	// SetRole gives a step a role, a Role constant.
	SetRole(id, file int64, role string) error
	// Rename names a sequence.
	Rename(id int64, name string) error
	// Confirm confirms a suggested sequence, or the steps offered to one.
	Confirm(id int64) error
	// NotSequence answers "Not a sequence": it goes and its pictures are
	// never suggested together again.
	NotSequence(id int64) error
	// NotStep answers "Not a step of this" for one step.
	NotStep(id, file int64) error
}
