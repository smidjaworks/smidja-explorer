package api

// The picture the owner gives a tag (ADR 0078, boards 230 and 231): a
// square cut from a file of the library or from a file on disk, of which
// the app keeps its own small copy.

const (
	// RouteTagPicture serves the copy of a tag's picture:
	// /tagpicture/<tag id>?v=<TagPicture.Version>.
	RouteTagPicture = "/tagpicture/"
	// RouteHeldPicture serves the file chosen on disk while its square is
	// placed, small: /heldpicture/<HeldPicture.ID>.
	RouteHeldPicture = "/heldpicture/"
)

// TagPicture is the owner's picture of a tag.
type TagPicture struct {
	// Version names the copy in its address: another picture has another.
	Version string `json:"version"`
	// File is the library's file it was cut from, 0 for a file on disk.
	File int64 `json:"file"`
	// Gone says that file is no longer there: the picture stands, its
	// square is not changed and the file is not opened. Always false for a
	// file on disk, which is looked for when the square is changed.
	Gone bool `json:"gone"`
	// Box is the part cut, as fractions of the picture after its
	// orientation tag and before the owner's turn, as a face's box is.
	Box FaceBox `json:"box"`
}

// HeldPicture is a file chosen for a tag's picture. The path stays in Go:
// the UI names the file by File, or by ID while it is held.
type HeldPicture struct {
	// ID names a file on disk held; 0 when the dialog was cancelled, and
	// for a file of the library.
	ID int64 `json:"id"`
	// File is the library's file, when the one chosen is one of it.
	File int64  `json:"file"`
	Name string `json:"name"`
	// Width and Height are the held file's, in pixels, as it is drawn.
	Width  int `json:"width"`
	Height int `json:"height"`
}

// TagPictureCut says what a tag's picture is cut from: a file of the
// library (File) or the file held (Held), one of the two, and the box.
type TagPictureCut struct {
	File int64   `json:"file"`
	Held int64   `json:"held"`
	Box  FaceBox `json:"box"`
}
