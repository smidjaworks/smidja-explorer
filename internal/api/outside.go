package api

import "context"

// Search with an image from outside the library (ADR 0055 point 3, board
// 72): one dropped on the search field or its button, pasted with Ctrl+V,
// or chosen with the system's dialog. It is read by the worker and searched
// like a file of the library; nothing of it is stored. Go holds a small
// picture and its vector in memory until the UI forgets it with its tab.

// EvOutsideImage says files were dropped on the search field or its button
// (the window's drop, not a call). Payload: OutsideDrop.
const EvOutsideImage = "similar.outside"

// RouteOutside serves the small picture of an outside image held:
// /outside/<id>/<n>, n counting the images not in the library from 0.
const RouteOutside = "/outside/"

// The reasons of a search with an outside image.
const (
	ReasonNoPicture   = "no_picture"   // the clipboard holds no picture
	ReasonNotImage    = "not_image"    // only an image can be searched with
	ReasonNotSearched = "not_searched" // an image from outside the library of a format not approved (base.Searched, ADR 0056)
	ReasonTooMany     = "too_many"     // values: count, most; more images than are searched together
	ReasonCannotRead  = "cannot_read"  // the worker could not read the image; nothing was kept
	ReasonOutsideGone = "outside_gone" // the image is no longer held: its tab was closed
	ReasonReadNotNow  = "read_not_now" // the worker or the card failed, not the image; the log has the code
)

// How an outside image came (OutsideImage.Origin).
const (
	OutsidePasted  = "pasted"
	OutsideDropped = "dropped"
	OutsideChosen  = "chosen"
)

// OutsideMost is how many images are searched together at most.
const OutsideMost = 20

// OutsideImage is an image, or several, held to search with.
type OutsideImage struct {
	ID     int64  `json:"id"`
	Origin string `json:"origin"`
	// Name is the file's name when one file was dropped or chosen; empty
	// for a pasted image and for several.
	Name string `json:"name"`
	// From is the folder that file is in; empty otherwise.
	From string `json:"from"`
	// Count is how many images are searched with; Outside how many of them
	// are not in the library, the others being Files.
	Count   int     `json:"count"`
	Outside int     `json:"outside"`
	Files   []int64 `json:"files"`
	// Width and Height are the first outside image's, once read; 0 before.
	Width  int `json:"width"`
	Height int `json:"height"`
	// Pictures is how many small pictures RouteOutside serves, once read.
	Pictures int `json:"pictures"`
	// AtMs is when it was pasted, dropped or chosen.
	AtMs int64 `json:"atMs"`
	// Read says the worker has read it: the pictures and the vectors are
	// held.
	Read bool `json:"read"`
	// Savable says "Save it to a folder…" can keep it: one image, not in
	// the library.
	Savable bool `json:"savable"`
}

// OutsideDrop is a drop on the search field: the image held, or why
// nothing was (Reason, with Values for ReasonTooMany).
type OutsideDrop struct {
	Image  OutsideImage      `json:"image"`
	Reason string            `json:"reason"`
	Values map[string]string `json:"values"`
}

// OutsideQuery asks for the files most like an outside image held, as
// SimilarQuery does for files of the library.
type OutsideQuery struct {
	ID int64 `json:"id"`
	ScopeQuery
}

// OutsideSaved is where "Save it to a folder…" wrote the image: empty when
// the owner cancelled the dialog.
type OutsideSaved struct {
	Path   string `json:"path"`
	Name   string `json:"name"`
	Folder string `json:"folder"`
	// Dir is the folder's ID when the library knows it, 0 otherwise.
	Dir int64 `json:"dir"`
	// File is the saved file's ID once its folder is listed; 0 when it has
	// no row, and the tab keeps the image held as its header.
	File int64 `json:"file"`
}

// OutsideAPI is the search with an outside image.
type OutsideAPI interface {
	// OutsideReady is "" when an image can be searched with, else the
	// reason: ReasonNoEmbedder.
	OutsideReady() string
	// PasteImage holds the picture on the clipboard: ReasonNoPicture when
	// there is none, ReasonNoEmbedder without the model.
	PasteImage() (OutsideImage, error)
	// ChooseImage asks for an image with the system's dialog, title its
	// title and filter the name of its filter; ID 0 when cancelled.
	ChooseImage(title, filter string) (OutsideImage, error)
	// ReadOutside has the worker read the image held: its small pictures
	// and its vectors. ReasonCannotRead when it cannot; the pasted file
	// is removed either way.
	ReadOutside(id int64) (OutsideImage, error)
	// FindSimilarOutside is the files most like the image held, read
	// first when it is not yet.
	FindSimilarOutside(ctx context.Context, q OutsideQuery) (SimilarResult, error)
	// SaveOutside writes the one image held into a folder the owner picks
	// (the dialog titled title), as a new file through the file log: a
	// pasted one as name with ".png", a file under its own name.
	SaveOutside(id int64, title, name string) (OutsideSaved, error)
	// ForgetOutside lets the image go: its tab was closed.
	ForgetOutside(id int64)
}
