package api

// Files and folders marked NSFW (ADR 0079). A file is NSFW when the owner
// marked it, or when it lies in a folder marked NSFW. While the settings do
// not show them, no call for the window lists, counts or names one.

// Why a file is NSFW (FileRow.Nsfw); empty for one that is not.
const (
	NsfwOwn      = "own"    // the tag NSFW is on it; it may lie in a marked folder too
	NsfwByFolder = "folder" // only the folder it lies in is marked
)

// ReasonNsfwHidden refuses a folder or a file that is hidden: it is marked
// NSFW and the settings do not show such files. Values: path, the marked
// folder's, or the file's when the mark is its own.
const ReasonNsfwHidden = "nsfw_hidden"

// ReasonNsfwDrive refuses the mark on a drive: only a folder takes one.
const ReasonNsfwDrive = "nsfw_drive"

// ReasonTagBuiltin refuses a rename, another kind, a merge into another tag
// or a delete of a tag that comes with the app. Values: name.
const ReasonTagBuiltin = "tag_builtin"

// ReasonNameHidden refuses a name something hidden has already (marked
// NSFW), which is not named. Values: none.
const ReasonNameHidden = "name_hidden"

// EvNsfwChanged says the marks or the switch changed, so what the window
// lists did: Rev.
const EvNsfwChanged = "nsfw.changed"

// NsfwFolder is a marked folder, the one a file or a folder in it is NSFW by.
type NsfwFolder struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// NsfwMarked is what a change of the marks did.
type NsfwMarked struct {
	On bool `json:"on"` // the mark was put on; false when it was taken off
	// Files is how many files got the mark or lost it; for a folder, how
	// many files are in it and below it.
	Files int `json:"files"`
	// Stay is how many of the files given stay NSFW because of the folder
	// they lie in, and Folder one such folder; only with On false.
	Stay   int         `json:"stay"`
	Folder *NsfwFolder `json:"folder"`
}

// NsfwPlace is how files moved or copied began or ceased to count as NSFW
// by where they went.
type NsfwPlace struct {
	Began  int `json:"began"`  // they count as NSFW where they are now
	Ceased int `json:"ceased"` // they counted by the folder they left, and no longer do
	Stay   int `json:"stay"`   // they left a marked folder and stay NSFW by their own mark
}

// NsfwAPI marks files and folders. Each change is one step of undo.
type NsfwAPI interface {
	// ToggleFiles marks every file given, or takes the marks off when every
	// one is NSFW already. A file NSFW by its folder keeps that: with none
	// marked of its own, nothing changes and Stay counts them.
	ToggleFiles(ids []int64) (NsfwMarked, error)
	// SetDirs marks the folders with everything in them, or takes their own
	// marks off. A drive is refused (ReasonNsfwDrive).
	SetDirs(ids []int64, on bool) (NsfwMarked, error)
	// ShownAbove is, for each folder's path, the nearest folder at or above
	// it that is not hidden now: where the window's tabs go.
	ShownAbove(paths []string) ([]string, error)
}
