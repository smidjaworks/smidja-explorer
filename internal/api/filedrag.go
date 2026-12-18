package api

// Files dragged in from Explorer over the window. The window's web view is
// hosted by composition (ADR 0022) and takes no drop of its own, so the
// shell takes the drag and tells the page where it is: the page shows what
// a drop there would do, as it would for a drag it saw itself, and says
// whether the place under the pointer takes the files; on the drop the
// page names the place, and the drop goes on as one Wails reports (board
// 23, board 72).

// EvFileDrag is files from Explorer over the window. Payload: FileDrag.
const EvFileDrag = "window.filedrag"

// The steps of a drag (FileDrag.Phase).
const (
	DragEnter = "enter" // the files came over the window: Paths and Types are given
	DragOver  = "over"  // the pointer moved or the keys changed
	DragLeave = "leave" // they left the window, not dropped
	DragDrop  = "drop"  // they were let go: Paths are given
)

// FileDrag is one step of a drag of files from Explorer.
type FileDrag struct {
	Phase string `json:"phase"`
	// Paths are the files and folders dragged, on entering and on the drop.
	Paths []string `json:"paths"`
	// Types are their media types, as a browser gives them: image/png for an
	// image the app reads, empty for a folder or a type it does not know.
	Types []string `json:"types"`
	// Files are the library's files among Paths, by ID, on entering: a drop
	// on a tag tags only these (board 104). Empty on the other steps.
	Files []int64 `json:"files"`
	// Extension is the way Add takes what is dragged, on entering, when it
	// is one .smidja-extension or one extension's folder (ExtensionDrop's
	// Way): the window takes it to add it (board 189, 3). Empty otherwise.
	Extension string `json:"extension"`
	// Unsearched says, on entering, that an image dragged is outside the
	// library and of a format not searched with (base.Searched, ADR 0056):
	// the search field's hint refuses it before the drop (board 72).
	Unsearched bool `json:"unsearched"`
	// X and Y are where the pointer is in the window, in the window's pixels
	// (the page divides by its device pixel ratio).
	X     int  `json:"x"`
	Y     int  `json:"y"`
	Shift bool `json:"shift"`
	Ctrl  bool `json:"ctrl"`
	// Web says the drag is a picture from a web browser (board 136): it
	// has no path; Paths holds the one name it would be saved under ("" when
	// the browser gives none), and only a folder takes it, as a copy.
	Web bool `json:"web"`
}

// EvWebPicture says what became of a picture dragged from a web browser
// and dropped on a folder (board 136). Payload: WebPictureDrop.
const EvWebPicture = "window.webpicture"

// Why a picture from a browser was not saved (WebPictureDrop.Reason).
const (
	ReasonWebNoPicture   = "web_no_picture"   // what was dragged holds no picture the app reads
	ReasonWebFetchOff    = "web_fetch_off"    // only its address came, and fetching is off (Settings › Privacy)
	ReasonWebFetchFailed = "web_fetch_failed" // values: host; the address did not give a picture
	ReasonWebTooLarge    = "web_too_large"    // larger than the app takes
	ReasonWebNotSaved    = "web_not_saved"    // it could not be written for the copy
)

// WebPictureDrop is a picture from a browser not saved, and why; one that
// is saved goes on as a copy into the folder, with its transfer.
type WebPictureDrop struct {
	Reason string            `json:"reason"`
	Values map[string]string `json:"values"`
}

// FileDragAPI is the part of AppAPI a drag from Explorer adds.
type FileDragAPI interface {
	// FileDragTaken says whether the place under the pointer takes the
	// files dragged now; where it does not, Explorer shows "no drop".
	FileDragTaken(taken bool) error
}
