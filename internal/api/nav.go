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
	ModifiedMs  int64  `json:"modifiedMs"`
}

// Location is what the UI needs after opening a folder.
type Location struct {
	Dir    DirNode   `json:"dir"`
	Crumbs []DirNode `json:"crumbs"` // from the drive root down to Dir
	Dirs   []DirNode `json:"dirs"`   // subfolders, for the tiles in folder view
	// Order is the folder's own order; empty when it follows the default (ADR 0035).
	Order []SortBy `json:"order"`
}

// Roots are the top of the tree.
type Roots struct {
	Library []DirNode `json:"library"` // pinned at the top
	Known   []DirNode `json:"known"`   // pictures, downloads, desktop, documents
	Drives  []DirNode `json:"drives"`
}

// WalkStatus is the payload of walk.progress: an expanded view of a folder
// that was not stored yet is being walked.
type WalkStatus struct {
	Rev
	Dir     int64 `json:"dir"`
	Folders int   `json:"folders"`
	Files   int   `json:"files"`
	Done    bool  `json:"done"`
}

const (
	EvDirsChanged  = "dirs.changed"  // IDsChanged: folders whose children changed
	EvWalkProgress = "walk.progress" // WalkStatus
)

// RouteIcon serves the system icon for a file type: /icon/<extension>?size=<px>
const RouteIcon = "/icon/"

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
	// SetLibrary turns the background pipeline on or off for a folder and
	// everything below it.
	// SetLibrary refuses a folder that is not on a fixed local drive.
	SetLibrary(dir int64, on bool) error
	// SetOrder stores the order picked while the folder is open; an empty one
	// gives it back to the default order (ADR 0035).
	SetOrder(dir int64, order []SortBy) error
	// Reveal shows a folder in the file manager.
	Reveal(dir int64) error
	// StopWalk ends the walk behind an expanded view.
	StopWalk(dir int64) error
}

// NameCheck is what is wrong with a name (board 15). Problem is a reason
// code: ReasonNameEmpty, ReasonNameChars, ReasonNameEnd, ReasonNameReserved,
// ReasonNameLong or ReasonNameTaken; empty when the name may be used.
type NameCheck struct {
	Problem string `json:"problem"`
	Chars   string `json:"chars"` // for ReasonNameChars: the characters not allowed, as typed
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
	// They return the row as it now is.
	Rename(file int64, name string) (FileRow, error)
	RenameDir(dir int64, name string) (DirNode, error)
	// Move and Copy take files and folders. Progress for a long operation
	// arrives as jobs.progress.
	Move(files, dirs []int64, dest int64) error
	Copy(files, dirs []int64, dest int64) error
	// Import copies files and folders dropped from the file manager into a
	// folder. These are the only paths besides NavAPI.Open that the UI passes
	// in. Phase 1b (ADR 0025).
	Import(paths []string, dest int64) error
}
