package api

import "context"

// Navigation and file operations (ADR 0020)

// DirNode is one folder, in the tree or as a tile in the grid.
type DirNode struct {
	// CanBeLibrary is false on network and removable drives (ADR 0025).
	CanBeLibrary bool `json:"canBeLibrary"`
	// Excluded is true when a setting, a pattern or a .ignore file excludes it.
	Excluded    bool   `json:"excluded"`
	ID          int64  `json:"id"`
	Parent      int64  `json:"parent"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	HasChildren bool   `json:"hasChildren"` // show an expander; may be a guess until listed
	Library     bool   `json:"library"`
	Denied      bool   `json:"denied"`
	// ModifiedMs is when the folder changed on disk, as last listed; 0 until
	// a listing saw it.
	ModifiedMs int64 `json:"modifiedMs"`
	// Unreachable is set on a library folder, and on a folder in one, that
	// cannot be reached: an Unreachable constant, empty when it can. Its
	// rows are kept and no walk runs; the tree and the grid show what is
	// stored, greyed out.
	Unreachable string `json:"unreachable"`
	// Files is how many files are directly in the folder, for its tile;
	// it is known only when Counted. Only Location.Dirs are counted, and a
	// folder that was never listed is not.
	Files   int  `json:"files"`
	Counted bool `json:"counted"`
	// Nsfw says the folder is marked NSFW itself, and NsfwBy is the nearest
	// marked folder at or above it, itself when Nsfw; nil for none (ADR 0079).
	Nsfw   bool        `json:"nsfw"`
	NsfwBy *NsfwFolder `json:"nsfwBy"`
}

// Why a library folder cannot be reached (DirNode.Unreachable).
const (
	UnreachableDrive  = "drive"  // its drive is not connected
	UnreachableFolder = "folder" // its drive is there, the folder is not
)

// Location is what the UI needs after opening a folder.
type Location struct {
	Dir    DirNode   `json:"dir"`
	Crumbs []DirNode `json:"crumbs"` // from the drive root down to Dir
	Dirs   []DirNode `json:"dirs"`   // subfolders, for the tiles in folder view
	// Order is the folder's own order; empty when it follows the default (ADR 0035).
	Order []SortBy `json:"order"`
	// Shows is the kind filter picked in the folder: "media", "image",
	// "video" or "other"; empty for every kind (ADR 0020).
	Shows string `json:"shows"`
	// MayAdd says the folder is outside every library folder and may become
	// one: the grid offers to add it (board 2).
	MayAdd bool `json:"mayAdd"`
}

// Roots are the top of the tree.
type Roots struct {
	Library []DirNode `json:"library"` // pinned at the top
	Known   []DirNode `json:"known"`   // pictures, downloads, desktop, documents
	Drives  []DirNode `json:"drives"`
}

// WalkStatus is the payload of walk.progress: the expanded view of a folder
// outside the library is being walked. Done comes once, when the walk ended,
// was stopped or failed; what it found is then stored.
type WalkStatus struct {
	Rev
	Dir     int64 `json:"dir"`
	Folders int   `json:"folders"`
	Files   int   `json:"files"`
	Done    bool  `json:"done"`
}

// ListingStatus is the payload of listing.progress: a long listing of one
// folder, opened or expanded, has written this many of its files so far.
// The UI reads them with NavAPI.Stored and Query while the listing goes on.
type ListingStatus struct {
	Rev
	Path  string `json:"path"`
	Dir   int64  `json:"dir"` // the folder's ID; 0 when it has no row yet
	Files int    `json:"files"`
}

const (
	EvDirsChanged     = "dirs.changed"     // IDsChanged: folders whose children changed
	EvWalkProgress    = "walk.progress"    // WalkStatus
	EvListingProgress = "listing.progress" // ListingStatus
)

// NavAPI is the folder tree and the address bar. Open is the one call in the
// whole surface that accepts a path typed by the user.
type NavAPI interface {
	Roots() (Roots, error)
	// Children lists a folder's subfolders, reading the disk if needed.
	Children(ctx context.Context, dir int64) ([]DirNode, error)
	// Open resolves a path, lists the folder and returns it. The files come
	// from LibraryAPI.Query with Filter.Dirs set to the returned folder.
	Open(ctx context.Context, path string) (Location, error)
	OpenDir(ctx context.Context, dir int64) (Location, error)
	// Stored returns a folder as the library holds it, without reading the
	// disk: during a long first listing, what is written so far.
	Stored(ctx context.Context, dir int64) (Location, error)
	// SetOrder stores the order picked while the folder is open; an empty one
	// gives it back to the default order (ADR 0035).
	SetOrder(dir int64, order []SortBy) error
	// SetShows stores the kind filter picked in a folder, which it shows
	// again when it is opened again; empty is every kind.
	SetShows(dir int64, shows string) error
	// Reveal shows a folder in the file manager.
	Reveal(dir int64) error
	// Walk lists everything below a folder outside the library, in the
	// background, for its expanded view: walk.progress says how far it is
	// and when it is done. A folder already being walked, and a library
	// folder, which its own walk keeps stored, are left alone.
	Walk(dir int64) error
	// StopWalk ends the walk behind an expanded view; what it found stays.
	StopWalk(dir int64) error
}

// NameCheck is what is wrong with a name (board 15). Problem is a reason
// code: ReasonNameEmpty, ReasonNameChars, ReasonNameEnd, ReasonNameReserved,
// ReasonNameLong or ReasonNameTaken; empty when the name may be used.
type NameCheck struct {
	Problem string `json:"problem"`
	Chars   string `json:"chars"` // for ReasonNameChars: the characters not allowed, as typed
}

// ClipboardFiles is what files the system's clipboard holds: how many,
// whether they were cut, and whether the app put them there last.
type ClipboardFiles struct {
	Files int  `json:"files"`
	Cut   bool `json:"cut"`
	Own   bool `json:"own"`
}

// FileOpsAPI changes the disk and the database together, so a file moved or
// renamed here keeps its tags and its source.
type FileOpsAPI interface {
	// CheckName says what is wrong with a name for a file or folder in dir,
	// while the owner types it: no Problem when it may be used. current is
	// the name being changed, so a change of case alone is not "taken".
	CheckName(dir int64, name, current string) (NameCheck, error)
	// NewFolder makes a folder in parent. When the name is taken it takes
	// the first free "name (2)", "name (3)"; the owner names it next.
	NewFolder(parent int64, name string) (DirNode, error)
	// Rename and RenameDir never replace: a taken name is ReasonNameTaken.
	// They return the row as it now is, and Rename which files grouped with
	// it kept their names.
	Rename(file int64, name string) (RenamedFile, error)
	RenameDir(dir int64, name string) (DirNode, error)
	// Copy and Move take files and folders into a folder and return the
	// transfer's ID. They run one after another; each change arrives as
	// transfer.progress (board 23).
	Copy(files, dirs []int64, dest int64) (int64, error)
	Move(files, dirs []int64, dest int64) (int64, error)
	// ClipFiles puts files and folders on the system's clipboard, as the
	// file manager copies them, or cuts them to be moved (board 23);
	// ReasonCopyFailed when the clipboard did not take them.
	ClipFiles(files, dirs []int64, cut bool) error
	// Clipboard says what files the system's clipboard holds.
	Clipboard() (ClipboardFiles, error)
	// PasteFiles copies the files on the system's clipboard into a folder,
	// or moves them when they were cut, and returns the transfer's ID;
	// ReasonNoClipFiles when it holds none.
	PasteFiles(dest int64) (int64, error)
	// Transfers are the ones waiting, running and lately ended.
	Transfers() ([]Transfer, error)
	// AnswerClash goes on after a taken name: "skip", "keep_both" or
	// "replace". clash is the TransferClash.Seq answered: an answer to a
	// clash already answered, or to another than the one asked, is
	// ReasonNotAsking and reaches no clash. all answers every clash after
	// it the same. Replace sends the file there to the recycle bin and needs
	// deleting switched on (ReasonDeleteOff).
	AnswerClash(transfer int64, clash int, choice string, all bool) error
	// CancelTransfer stops a transfer; what it finished stays.
	CancelTransfer(transfer int64) error
	// RetryTransfer starts a new transfer of what failed in one.
	RetryTransfer(transfer int64) (int64, error)
	// CopyUpPlan looks through a folder's subfolders, at every level, for
	// "Copy files from subfolders here" (board 55): the files, the same
	// files as one in the folder or as one earlier in the pass (by size and
	// MD5), and the names taken. Nothing is written. copyup.progress says
	// how far the reading is; StopCopyUpPlan ends it (ReasonLookStopped).
	CopyUpPlan(ctx context.Context, folder int64) (CopyUpPlan, error)
	// StopCopyUpPlan stops the look that runs, if one does.
	StopCopyUpPlan() error
	// CopyUp copies the files of a plan into its folder through the
	// transfer engine, as one copy: taken is "ask", "keep_both" or "skip",
	// the answer for every taken name given ahead (Q14). It returns the
	// transfer's ID; ReasonPlanGone when the plan is not the last one made.
	CopyUp(plan int64, taken string) (int64, error)
}

// EvCopyUp says how far a look through subfolders is: LookProgress.
const EvCopyUp = "copyup.progress"

// LookProgress is how many of the files a look reads it has read.
type LookProgress struct {
	Rev
	Done  int `json:"done"`
	Total int `json:"total"`
}

// CopyUpPlan is what copying the files from a folder's subfolders would do
// (board 55, panel 3).
type CopyUpPlan struct {
	ID         int64  `json:"id"`
	Folder     int64  `json:"folder"`
	Name       string `json:"name"`
	Found      int    `json:"found"`      // files in the subfolders, at every level
	Subfolders int    `json:"subfolders"` // walked
	Copy       int    `json:"copy"`       // to be copied
	Bytes      int64  `json:"bytes"`      // of those
	Same       int    `json:"same"`       // skipped: the same as a file in the folder or earlier in the pass
	Taken      int    `json:"taken"`      // to be copied under a name taken in the folder
	LeftOut    int    `json:"leftOut"`    // excluded subfolders
}

// Transfer is a copy or a move as the UI shows it: the transfer.progress
// event and FileOpsAPI.Transfers.
type Transfer struct {
	Rev
	ID          int64             `json:"id"`
	Op          string            `json:"op"`   // "copy" or "move"
	Dest        int64             `json:"dest"` // the folder
	DestName    string            `json:"destName"`
	Phase       string            `json:"phase"` // "waiting", "running", "asking", "done", "cancelled"
	Files       int               `json:"files"` // every file it takes, once counted
	FilesDone   int               `json:"filesDone"`
	Bytes       int64             `json:"bytes"`
	BytesDone   int64             `json:"bytesDone"`
	Done        int               `json:"done"` // copied or moved
	Skipped     int               `json:"skipped"`
	Clash       *TransferClash    `json:"clash"` // while asking
	ClashesLeft int               `json:"clashesLeft"`
	MayReplace  bool              `json:"mayReplace"` // deleting is on, so Replace may be offered
	Failed      []TransferFailure `json:"failed"`
	StartedMs   int64             `json:"startedMs"`
	Undoing     bool              `json:"undoing"` // it undoes or redoes a step; the undo toast speaks for it
	// Kind is "" for a copy or a move, "copyup" for the files copied from
	// subfolders (board 55), "import" for an import from a folder (board
	// 54).
	Kind string `json:"kind"`
	// Renamed counts the files that arrived under a new name.
	Renamed int `json:"renamed"`
	// Held is why it waits: a BackgroundState reason; empty while it runs.
	Held string `json:"held"`
	// Nsfw is how many of its files began or ceased to count as NSFW where
	// they are now (ADR 0079), once it ended. A folder hidden now has Dest 0
	// and no DestName.
	Nsfw NsfwPlace `json:"nsfw"`
}

// TransferClash is a file arriving where one of the same name is.
type TransferClash struct {
	Seq          int    `json:"seq"` // which clash of the transfer; AnswerClash names it
	Name         string `json:"name"`
	DirName      string `json:"dirName"` // the folder it lands in, which for an import or a copy up is not always Dest
	HereSize     int64  `json:"hereSize"`
	HereMs       int64  `json:"hereMs"`
	ArrivingSize int64  `json:"arrivingSize"`
	ArrivingMs   int64  `json:"arrivingMs"`
	KeepName     string `json:"keepName"` // what Keep both names the arriving file
	// Hidden says the file that is there is hidden now: its size and time
	// are left out.
	Hidden bool `json:"hidden"`
}

// TransferFailure is a file that was not copied or moved, and why: one of
// the Transfer codes.
type TransferFailure struct {
	Name    string `json:"name"`
	DirPath string `json:"dirPath"`
	Code    string `json:"code"`
}

// Why a file was not copied or moved (TransferFailure.Code).
const (
	TransferInUse       = "in_use"
	TransferDenied      = "denied"
	TransferDiskFull    = "disk_full"
	TransferTooLong     = "too_long"
	TransferTaken       = "name_taken"
	TransferIntoItself  = "into_itself"
	TransferGone        = "not_found"
	TransferNotRecycled = "not_recycled"
	TransferFailed      = "failed"
)
