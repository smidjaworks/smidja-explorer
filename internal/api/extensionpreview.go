package api

import "context"

// The files an extension draws (file.preview, ADR 0056, 0072; board 249):
// the formats it makes the pictures of, how far it is with each, and why
// one was not given to it.

// Why a file has no picture from the extension that draws its format, or a
// video no frame (FileRow.Undrawn).
const (
	UndrawnWaiting    = "waiting"    // not asked about as the file is now
	UndrawnNone       = "none"       // asked: the file holds no picture
	UndrawnUnreadable = "unreadable" // asked: the extension cannot read it
	UndrawnNoTool     = "no_tool"    // a video, and no ffmpeg is there (ADR 0082)
)

// ExtensionFormat is one format an extension's manifest says it draws.
type ExtensionFormat struct {
	// Format is as the manifest names it: ".vox".
	Format string `json:"format"`
	// Refused is why it is not given (internal/formats' Reason: built-in,
	// other-kind, taken, invalid), "" for one given; TakenBy is the ID of
	// the extension that has it, for taken.
	Refused string `json:"refused"`
	TakenBy string `json:"takenBy"`
	// Files are the library's files of the format that it may be given;
	// Made those it made a picture of as they are now, None those it
	// answered it has none of. 0 for a format refused.
	Files int `json:"files"`
	Made  int `json:"made"`
	None  int `json:"none"`
}

// ExtensionPreviewAPI is what an extension draws: part of ExtensionService.
type ExtensionPreviewAPI interface {
	// Formats is how the extension id stands with formats, its manifest's
	// (Extension.Formats), in their order; also before it is agreed to.
	Formats(ctx context.Context, id string, formats []string) ([]ExtensionFormat, error)
}
