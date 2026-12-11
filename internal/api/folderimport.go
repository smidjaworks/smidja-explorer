package api

import "context"

// Import from a folder (board 54, ADR 0052): the files of a folder copied
// into a library folder, keeping its subfolders, with the tags the owner
// chose and those its subfolders' names give. The folder imported from
// never changes. One runs at a time: first the look (each file's size and
// MD5, the library folder's MD5s), then the preview, then the copy through
// the transfer engine as one step of undo.

// EvFolderImport says how the import from a folder stands: FolderImport.
const EvFolderImport = "folderimport.progress"

// EvFolderImportDropped says a folder from outside the library was dropped
// alone on a library folder (board 90, D2): the UI opens the import's
// dialog with From and Into filled. The window's drop, not a call.
// Payload: FolderImportDrop.
const EvFolderImportDropped = "folderimport.dropped"

// FolderImportDrop is a folder dropped from Explorer to import with tags.
type FolderImportDrop struct {
	From string `json:"from"` // the folder dropped
	Into string `json:"into"` // the library folder it was dropped on
}

// The phases of an import from a folder.
const (
	FolderImportLooking = "looking" // reading the files of From; Done of Total
	FolderImportWaiting = "waiting" // waiting for the library folder's MD5s; Hashed of ToHash
	FolderImportReady   = "ready"   // the plan is made: Plan
	FolderImportCopying = "copying" // the transfer Transfer copies
	FolderImportDone    = "done"    // Result
	FolderImportStopped = "stopped"
	FolderImportFailed  = "failed" // Failure
)

// What a subfolder's name becomes (FolderName.Becomes).
const (
	BecomesTag     = "tag"        // the tag of the level's kind with that name
	BecomesAlias   = "alias"      // the tag of the level's kind with that other name
	BecomesNew     = "new"        // a new tag of the level's kind
	BecomesOther   = "other_kind" // a tag of another kind has the name: waits for an answer
	BecomesNone    = "none"       // the level is Not a tag
	BecomesChosen  = "chosen"     // the owner's answer: Tag
	BecomesNotATag = "not_a_tag"  // the owner made it Not a tag
)

// The answers to a subfolder's name (FolderNameAnswer.Answer).
const (
	AnswerNew  = "new"  // make the tag of the level's kind with the name
	AnswerUse  = "use"  // the tag FolderNameAnswer.Tag
	AnswerText = "text" // the tag typed, as the tag field reads it
	AnswerNone = "none" // Not a tag
)

// Reasons of the import from a folder.
const (
	ReasonImportIntoOutside = "import_into_outside" // values: path; Into is not in a library folder
	ReasonImportFromInto    = "import_from_into"    // values: path; From is inside Into or holds it
	ReasonImportBusy        = "import_busy"         // an import from a folder runs
	ReasonImportUnanswered  = "import_unanswered"   // values: name; a name waits for an answer
)

// FolderImportOptions are the dialog's choices (board 54, panel 1).
type FolderImportOptions struct {
	From string `json:"from"`
	Into string `json:"into"`
	// AskSame asks once about the files the library folder has already
	// (Q4); otherwise they are skipped.
	AskSame bool `json:"askSame"`
	// Tags are typed as in the tag field: a kind before a colon sets it.
	Tags []string `json:"tags"`
	// ByNames tags each file with the names of its subfolders, by Kinds:
	// a kind per level, "" for Not a tag.
	ByNames bool     `json:"byNames"`
	Kinds   []string `json:"kinds"`
}

// FolderLevel is the names of the subfolders of From at one level.
type FolderLevel struct {
	Names []string `json:"names"`
	Kind  string   `json:"kind"` // the kind chosen last for this From; "" Not a tag
}

// FolderImportLevels is what the dialog shows before the look.
type FolderImportLevels struct {
	From   string        `json:"from"`
	Levels []FolderLevel `json:"levels"`
	// ByNames is whether the subfolder names were chosen last for this From.
	ByNames bool `json:"byNames"`
}

// SameFile is a file of From the library folder has already.
type SameFile struct {
	Path    string `json:"path"`    // from From
	There   string `json:"there"`   // from the library folder
	ThereID int64  `json:"thereId"` // its row
	Size    int64  `json:"size"`
	// Gets is how many of the import's tags the file there would get: those
	// it has confirmed already are not counted (board 219).
	Gets int `json:"gets"`
}

// PlannedTag is a tag typed for every file, as it was read.
type PlannedTag struct {
	Text string `json:"text"`
	Tag  int64  `json:"tag"` // 0: made new
	Name string `json:"name"`
	Kind string `json:"kind"`
	// SameGets is how many of the files already there would get it (board
	// 219).
	SameGets int `json:"sameGets"`
}

// FolderName is a subfolder's name at a level, and what it becomes.
type FolderName struct {
	Name    string `json:"name"`
	Level   int    `json:"level"` // 1 is the folders directly in From
	Kind    string `json:"kind"`  // the level's kind; "" Not a tag
	Files   int    `json:"files"` // the files it would tag
	Becomes string `json:"becomes"`
	// Tag, TagName and TagKind are the tag it becomes, or the tag of
	// another kind that has the name.
	Tag     int64  `json:"tag"`
	TagName string `json:"tagName"`
	TagKind string `json:"tagKind"`
	// ByAlias says the tag of another kind has it as an other name: a new
	// tag cannot have it (ADR 0049).
	ByAlias bool `json:"byAlias"`
	// SameGets is how many of the files already there below it would get
	// the tag it becomes; a name still to answer counts as a tag none has
	// (board 219).
	SameGets int `json:"sameGets"`
}

// FolderTreeRow is a folder the import copies into, for the preview.
type FolderTreeRow struct {
	Label string `json:"label"`
	Level int    `json:"level"`
	Files int    `json:"files"` // copied into it, at every level below
	New   bool   `json:"new"`
}

// FolderImportPlan is what an import would do (board 54, panel 4).
type FolderImportPlan struct {
	ID       int64  `json:"id"`
	From     string `json:"from"`
	Into     string `json:"into"`
	Dest     string `json:"dest"`    // Into with From's name
	Library  string `json:"library"` // the library folder Into is in
	FromName string `json:"fromName"`
	IntoName string `json:"intoName"`
	Files    int    `json:"files"` // found in From
	Folders  int    `json:"folders"`
	Bytes    int64  `json:"bytes"`
	// Same are the files the library folder has already; SameBytes theirs.
	Same      []SameFile `json:"same"`
	SameBytes int64      `json:"sameBytes"`
	// SameTagged is how many of Same have every tag the import gives
	// already, confirmed: they are not tagged again (board 219, rule 4).
	SameTagged int `json:"sameTagged"`
	// Twins are files identical to one before them in From: skipped.
	Twins      int   `json:"twins"`
	TwinsBytes int64 `json:"twinsBytes"`
	Free       int64 `json:"free"` // on Into's drive; -1 unknown
	// NewFolders counts the folders made when Same is skipped, and
	// NewFoldersAll when it is copied too.
	NewFolders    int             `json:"newFolders"`
	NewFoldersAll int             `json:"newFoldersAll"`
	AskSame       bool            `json:"askSame"`
	Tags          []PlannedTag    `json:"tags"`
	Names         []FolderName    `json:"names"`
	Tree          []FolderTreeRow `json:"tree"`
}

// FolderNameAnswer is the owner's answer to one subfolder name.
type FolderNameAnswer struct {
	Level  int    `json:"level"`
	Name   string `json:"name"`
	Answer string `json:"answer"`
	Tag    int64  `json:"tag"`  // AnswerUse
	Text   string `json:"text"` // AnswerText
}

// FolderImportResult is what an import did.
type FolderImportResult struct {
	Copied    int      `json:"copied"`
	Skipped   int      `json:"skipped"` // already in the library folder, and twins
	Tags      int      `json:"tags"`    // distinct tags put on the copies
	ForAll    int      `json:"forAll"`  // of them, the tags for every file
	FromNames int      `json:"fromNames"`
	NewTags   []string `json:"newTags"`
	Dest      int64    `json:"dest"` // the folder made in Into, by ID; 0 unknown
	DestPath  string   `json:"destPath"`
	// From and Library are where the files came from and the library
	// folder imported into, so the result reads the same when it is
	// shown again from the history (board 63).
	From    string `json:"from"`
	Library string `json:"library"`
	// TaggedSkipped says the files skipped as already there were given the
	// import's tags: by "Add the tags to these too", or in the import's own
	// step when Start was asked to (board 219).
	TaggedSkipped bool `json:"taggedSkipped"`
}

// FolderImport is the import from a folder that runs or ran last.
type FolderImport struct {
	Rev
	ID       int64               `json:"id"` // 0: none in this run of the app
	Phase    string              `json:"phase"`
	From     string              `json:"from"`
	FromName string              `json:"fromName"`
	IntoName string              `json:"intoName"`
	Library  string              `json:"library"`
	Done     int                 `json:"done"`
	Total    int                 `json:"total"`
	Hashed   int                 `json:"hashed"`
	ToHash   int                 `json:"toHash"`
	Plan     *FolderImportPlan   `json:"plan"`
	Transfer int64               `json:"transfer"` // while copying and after
	Result   *FolderImportResult `json:"result"`
	Failure  *APIError           `json:"failure"`
}

// FolderImportAPI is import from a folder (board 54).
type FolderImportAPI interface {
	// Levels reads the names of From's subfolders by level, with the kinds
	// chosen last for it (Q6).
	Levels(ctx context.Context, from string) (FolderImportLevels, error)
	// Plan checks the options and starts the look; folderimport.progress
	// says how far it is, and the plan once it is made.
	Plan(opts FolderImportOptions) error
	// State is the import that runs or ran last.
	State() (FolderImport, error)
	// Stop ends the look, leaving nothing, or the copy, keeping what was
	// copied as one step of undo.
	Stop() error
	// Start copies a plan: importSame copies the files the library folder
	// has too (Ask me, Q4); tagSame puts the import's tags on the files it
	// skips as already there, in the same step of undo as the copy, or in
	// a step of its own when nothing is copied (board 219); answers settle
	// the subfolder names; batchLabel is the label, in the owner's
	// language, of the batches the copies make (Q9). It returns the
	// transfer's ID, 0 when nothing is copied.
	Start(plan int64, importSame, tagSame bool, answers []FolderNameAnswer, batchLabel string) (int64, error)
	// TagSkipped puts the import's tags on the files it skipped as already
	// there, as one step of undo (Q5).
	TagSkipped() error
	// SaveSkipped writes the skipped files' list where the owner picks, as
	// text; empty when cancelled.
	SaveSkipped(title, name string) (string, error)
	// Result reads what an import did, kept with the step of undo it made
	// for as long as the step is in the history (Step.HasResult).
	Result(step int64) (FolderImportResult, error)
}
