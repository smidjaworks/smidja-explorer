package api

// The export and the import (ADR 0046 §4, §5, board 43): one file per
// library, written where the owner picks, read back on another computer
// by size and MD5. Each runs as a job, one at a time, held by the pause
// and the governor; exchange.progress says how far it is.

// EvExchange says how the export or the import stands: Exchange.
const EvExchange = "exchange.progress"

// The kinds and states of an exchange.
const (
	ExchangeExport = "export"
	ExchangeImport = "import"

	ExchangeWriting  = "writing"  // the export writes its lines
	ExchangeReading  = "reading"  // the import waits for the MD5s of the folders' files
	ExchangeMatching = "matching" // the import matches the files of the export
	ExchangeSaving   = "saving"   // the import writes what it matched
	ExchangeDone     = "done"
	ExchangeStopped  = "stopped"
	ExchangeFailed   = "failed"
)

// Why a file of an export was not matched (UnmatchedFile.Reason).
const (
	UnmatchedNotFound = "not_found" // no file here has its size and MD5
	UnmatchedChanged  = "changed"   // a file at its path has other content
	UnmatchedSeveral  = "several"   // identical copies here, none at its path or with its name
)

// Reasons of the export and the import.
const (
	ReasonNotExport       = "not_export"        // values: path; its first line is not an export's header
	ReasonExportNewer     = "export_newer"      // values: path, version, supported
	ReasonExportInLibrary = "export_in_library" // values: path; the export is not written into a library folder
	ReasonExportUnread    = "export_unread"     // values: path, detail
	ReasonExportUnwritten = "export_unwritten"  // values: path, detail
	ReasonListUnwritten   = "list_unwritten"    // a list saved as text; values: path, detail
	ReasonExchangeBusy    = "exchange_busy"     // an export, an import or a writing of metadata files runs
	ReasonNoUnmatched     = "no_unmatched"      // no import left files not found
)

// ExportPlan is what an export would hold, for its dialog.
type ExportPlan struct {
	Files    int   `json:"files"`    // with something of the owner's
	AllFiles int   `json:"allFiles"` // in the library folders
	Bytes    int64 `json:"bytes"`    // about
	// Folder and Name are where it is written by default: the folder of
	// the last export, or Documents, and a name with today's date.
	Folder string `json:"folder"`
	Name   string `json:"name"`
	// Collection and Builtin name the collection exported alone; both
	// empty for the library.
	Collection string `json:"collection"`
	Builtin    string `json:"builtin"`
}

// LastExport is the owner's last export of the library; Path is empty when
// there is none.
type LastExport struct {
	Path string `json:"path"`
	AtMs int64  `json:"atMs"`
}

// ExportHeader is what an export says it holds, for the import's dialog.
type ExportHeader struct {
	Path        string       `json:"path"`
	Version     int          `json:"version"`
	App         string       `json:"app"`
	ExportedMs  int64        `json:"exportedMs"`
	Files       int          `json:"files"`
	Tags        int          `json:"tags"`
	Aliases     int          `json:"aliases"`
	Collections int          `json:"collections"`
	Views       int          `json:"views"`
	Collection  string       `json:"collection"` // the collection exported alone
	Roots       []ExportRoot `json:"roots"`
}

// ExportRoot is a folder of the export and the one it is here: the same
// path when that folder exists, otherwise empty, to be chosen.
type ExportRoot struct {
	ID      int    `json:"id"`
	Path    string `json:"path"`
	Library bool   `json:"library"` // a library folder there; otherwise a drive of files outside them
	Files   int    `json:"files"`
	Here    string `json:"here"`
}

// RootChoice is the folder a root of the export is here; an empty Path
// leaves it out.
type RootChoice struct {
	ID   int    `json:"id"`
	Path string `json:"path"`
}

// Exchange is the export or import that runs or ran last: the
// exchange.progress event and ExportAPI.Exchange.
type Exchange struct {
	Rev
	ID        int64  `json:"id"` // 0: none ran in this run of the app
	Kind      string `json:"kind"`
	State     string `json:"state"`
	Path      string `json:"path"` // the export file
	Done      int    `json:"done"`
	Total     int    `json:"total"`
	Hashed    int    `json:"hashed"` // reading: files whose MD5 is read, of ToHash
	ToHash    int    `json:"toHash"`
	Held      string `json:"held"` // why it waits: a BackgroundState reason; empty while it runs
	StartedMs int64  `json:"startedMs"`
	// The result, once done or stopped.
	Export   *ExportResult   `json:"export"`
	Import   *ImportResult   `json:"import"`
	Metadata *MetadataResult `json:"metadata"`
	// Failure is why it failed: an error the UI words as any other.
	Failure *APIError `json:"failure"`
}

// ExportResult is what an export wrote.
type ExportResult struct {
	Path        string `json:"path"`
	Bytes       int64  `json:"bytes"`
	Files       int    `json:"files"`
	Tags        int    `json:"tags"`
	Aliases     int    `json:"aliases"`
	Collections int    `json:"collections"`
	Views       int    `json:"views"`
}

// ImportResult is what an import did.
type ImportResult struct {
	Matched   int `json:"matched"`
	NotFound  int `json:"notFound"`
	Changed   int `json:"changed"`
	Several   int `json:"several"`
	LeftOut   int `json:"leftOut"`   // files of roots left out
	NotesKept int `json:"notesKept"` // files whose note here differed from the export's
	// DescriptionsKept are the files whose own description here differed
	// from the export's, and stayed.
	DescriptionsKept int `json:"descriptionsKept"`
	// CollectionsLeft are the export's collections not added: their name,
	// and the one with "(imported)", are taken here by other files.
	CollectionsLeft int `json:"collectionsLeft"`
	// SequencesLeft are the export's sequences the library could not make,
	// though their files are here; the log says why.
	SequencesLeft int `json:"sequencesLeft"`
	// PinsAdded are the pins added to the sidebar, PinsAway those of them
	// whose folder or file cannot be reached here now, and PinsLeftOut the
	// export's pins below a folder left out of the import.
	PinsAdded   int   `json:"pinsAdded"`
	PinsAway    int   `json:"pinsAway"`
	PinsLeftOut int   `json:"pinsLeftOut"`
	Step        int64 `json:"step"` // the step of undo; 0 when nothing was written
	// AliasesSkipped are the export's other names not added here, listed
	// in SkippedAliases (ADR 0049 §3).
	AliasesSkipped int            `json:"aliasesSkipped"`
	SkippedAliases []SkippedAlias `json:"skippedAliases"`
}

// SkippedAlias is an other name of an export not added here: its text,
// the tag it was for here, that tag's kind, and why: "alias_is_tag" (the
// text is the name of a tag of another kind here) or "alias_taken"
// (another tag here has it).
type SkippedAlias struct {
	Text   string `json:"text"`
	Tag    int64  `json:"tag"`
	Kind   string `json:"kind"`
	Reason string `json:"reason"`
}

// UnmatchedFile is a file of the last import that was not matched.
type UnmatchedFile struct {
	Path        string   `json:"path"` // below its root, as the export has it
	Size        int64    `json:"size"`
	Reason      string   `json:"reason"`
	Tags        int      `json:"tags"`
	Note        bool     `json:"note"`
	Description bool     `json:"description"` // the owner's own
	Collections []string `json:"collections"` // their names; Favourites by its code
}

type ExportAPI interface {
	// ExportPlan says what an export of the library, or of one collection
	// (not 0), would hold.
	ExportPlan(collection int64) (ExportPlan, error)
	// Export starts the export into the folder under the name: never a
	// library folder, or one inside one.
	Export(collection int64, folder, name string) error
	// LastExport is the last export of the library.
	LastExport() (LastExport, error)
	// PickExport opens the system's dialog for an export to import, with
	// the title and the name of its filter; empty means cancelled.
	PickExport(title, filter string) (string, error)
	// PendingImport is the export the start-up window chose to fill this new
	// library from, once; empty when there is none.
	PendingImport() (string, error)
	// ReadHeader reads what an export holds and where its folders are here.
	ReadHeader(path string) (ExportHeader, error)
	// Import starts the import of an export, each root in the folder chosen.
	Import(path string, roots []RootChoice) error
	// Exchange is the export or import that runs or ran last.
	Exchange() (Exchange, error)
	// StopExchange stops it: a stopped export leaves no file; a stopped
	// import keeps what it wrote, as one step of undo.
	StopExchange() error
	// Unmatched lists up to limit files the last import did not match.
	Unmatched(limit int) ([]UnmatchedFile, error)
	// LookAgain imports the files the last import did not match.
	LookAgain() error
	// SaveUnmatched writes the list of them as a text file where the owner
	// picks in the system's dialog, with the title and the name offered,
	// and returns its path; empty means cancelled.
	SaveUnmatched(title, name string) (string, error)
	// RevealExport shows the last export in the file manager.
	RevealExport() error
}
