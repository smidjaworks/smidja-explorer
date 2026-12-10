package api

import "context"

// The Found by chip of the viewer's Source part (board 196; docs/design/
// extensions.md §11): a source an extension found (FileSource.FoundBy),
// asked again or forgotten for one file.

// ReasonExtensionNoFind: the extension no longer finds sources (its
// manifest serves no source.find); values: id.
const ReasonExtensionNoFind = "extension_no_find"

// ExtensionFoundAPI is Ask again and Forget what was found: part of
// ExtensionService.
type ExtensionFoundAPI interface {
	// AskAgain asks the extension id where the file came from again, as
	// Find source online does: sources.claim granted, the never-send rules
	// and its folders applied, what it was given recorded in Sent; its
	// answer replaces the one kept and the file's sources are read again.
	// It gives how many claims were kept. A file held back or outside its
	// folders is refused (ReasonExtensionNoFiles), a call that failed with
	// ReasonExtensionUnreachable.
	AskAgain(ctx context.Context, id string, file int64) (int, error)
	// ForgetFound drops what the extension id found for the file, and its
	// evidence; the file's sources are read again. As Remove what it
	// found, there is no undo: Ask again finds it again.
	ForgetFound(ctx context.Context, id string, file int64) error
}
