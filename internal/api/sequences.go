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
	SureMaybe  = "maybe" // found only by a look the owner asked for, below sure (board 126)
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

	// LookHere looks at a folder of the library again at the lower
	// confidence of the table's Candidate ("Look for sequences here",
	// board 126): what it finds below sure is suggested as Maybe. Not a
	// step of undo; the answers are.
	LookHere(dir int64) (SequenceLook, error)
	// Explain says, for two or more files in their order, each clue the
	// rules read between each picture and the next, its weight and its part
	// of the sum ("Why isn't this a sequence?", board 127).
	Explain(files []int64) (SequenceExplain, error)
	// InFolder lists the sequences with a step in a file's folder, by name:
	// what "Add to a sequence…" offers (board 128).
	InFolder(file int64) ([]SequenceBrief, error)
	// Learning says how the rules learn from the answers (board 128).
	Learning() (SequenceLearning, error)
	// SetLearning uses the table fitted on the answers (true) or goes back
	// to the starting rules (false); every folder is looked at again.
	SetLearning(use bool) error
}

// SequenceLook is what a look at one folder found: how many sequences
// are suggested there now, and of them how many only as Maybe.
type SequenceLook struct {
	Suggested int `json:"suggested"`
	Maybe     int `json:"maybe"`
}

// The kinds of clue of a pair (sequences.FeatureNames), in their order:
// the UI names each.
const (
	CluePost       = "post"
	ClueStem       = "stem"
	ClueNumber     = "number"
	ClueRole       = "role"
	ClueNoName     = "noName"
	ClueSameSize   = "sameSize"
	ClueSameShape  = "sameShape"
	ClueOtherShape = "otherShape"
	ClueLikeness   = "likeness"
	ClueUnlike     = "unlike"
	ClueLayout     = "layout"
	CluePalette    = "palette"
	ClueBytes      = "bytes"
	ClueBatch      = "batch"
	ClueTime       = "time"
)

// SequenceClue is one clue of a pair: how much it was seen (0 to 1), its
// weight in the table, and its part of the sum (the two multiplied).
type SequenceClue struct {
	Code   string  `json:"code"`
	Value  float64 `json:"value"`
	Weight float64 `json:"weight"`
	Part   float64 `json:"part"`
}

// Why a pair is never one, whatever the clues.
const (
	NeverNone    = ""
	NeverCopy    = "copy"    // one picture saved twice
	NeverGeneric = "generic" // a name a program or a camera gives, and no post
	NeverFolders = "folders" // in two folders: the rules look inside one
)

// SequencePair is what the rules read between two pictures: each clue,
// the starting value (Bias), the sum, the confidence it gives, and
// whether that reaches Sure. Never says why a pair is never one; the raw
// values are those the clues were made from, -1 where not known.
type SequencePair struct {
	A          FileRow        `json:"a"`
	B          FileRow        `json:"b"`
	Clues      []SequenceClue `json:"clues"`
	Bias       float64        `json:"bias"`
	Total      float64        `json:"total"`
	Confidence float64        `json:"confidence"`
	Linked     bool           `json:"linked"`
	Never      string         `json:"never"`
	Cosine     float64        `json:"cosine"`
	Layout     int            `json:"layout"`
	Palette    int            `json:"palette"`
	Gap        int            `json:"gap"`
}

// SequenceExplain is Explain's answer: each picture with the next, the
// confidence a pair needs (Sure) and the lower one a look links at
// (Candidate), and whether the table is fitted on the owner's answers.
type SequenceExplain struct {
	Pairs     []SequencePair `json:"pairs"`
	Sure      float64        `json:"sure"`
	Candidate float64        `json:"candidate"`
	Fitted    bool           `json:"fitted"`
}

// SequenceBrief is a sequence by name, as a list to pick one shows it.
type SequenceBrief struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	State string `json:"state"`
	Steps int    `json:"steps"`
}

// How the rules are chosen (SequenceLearning.Using).
const (
	UsingStarting = "starting" // the table set by hand
	UsingAnswers  = "answers"  // the table fitted on the owner's answers
)

// The outcomes of the last fitting (sequences.FitOutcome); "" before any.
const (
	FitUsed      = "used"
	FitTooFew    = "too_few"
	FitNoSure    = "no_sure"
	FitNotBetter = "not_better"
)

// SequenceLearning is the Settings line of the rules (board 128): how many
// pairs the answers gave of each kind, how many of each a fitting needs,
// when the table was last fitted (Unix ms, 0 for never) and with what
// outcome, which table is used, and whether the owner lets the answers be
// used (Use: false after "Go back to the starting rules").
type SequenceLearning struct {
	Yes      int    `json:"yes"`
	No       int    `json:"no"`
	Needed   int    `json:"needed"`
	FittedAt int64  `json:"fittedAt"`
	FittedOn int    `json:"fittedOn"` // the answers the last fitting read
	Outcome  string `json:"outcome"`
	Using    string `json:"using"`
	Use      bool   `json:"use"`
}
