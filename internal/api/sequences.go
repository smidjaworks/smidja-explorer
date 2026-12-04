package api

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

// SequenceBrief is a sequence of the open folder as the sidebar lists it
// (board 124): its name, state, how many steps, and the file of its first
// step.
type SequenceBrief struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	State string `json:"state"`
	Steps int    `json:"steps"`
	First int64  `json:"first"`
}

// SequenceMade says what Make made: the sequence, its name, and how many
// of the pictures were taken out of another sequence.
type SequenceMade struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Steps int    `json:"steps"`
	Moved int    `json:"moved"`
}

// SequenceAPI is the sequences as the UI calls them.
type SequenceAPI interface {
	// Of is the sequence a file is a step of; nil for none.
	Of(file int64) (*Sequence, error)
	// Get is a sequence by its ID, with its steps' rows; nil when it went.
	Get(id int64) (*Sequence, error)
	// In lists the sequences with a step in the folder at dir, suggested
	// and confirmed, by ID; none for a folder not in the library.
	In(dir string) ([]SequenceBrief, error)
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
