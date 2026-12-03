package contracts

import (
	"context"
	"errors"
)

// File identity (ADR 0043): a new file is a missing file that came back
// when both have the same size and the same MD5. The match runs once the
// new file's MD5 is known: after the worker's first probe of an image it
// draws, after Go hashed any other file (UnhashedTwins, Unhashed, SetMD5). A row the owner
// deleted in the app is never taken: the deletion counts (ADR 0024).

// HashCursor is where a sweep of Unhashed is: the size and the ID of the
// last file it listed.
type HashCursor struct {
	Size int64
	ID   FileID
}

// HashAfter is the cursor just past the file.
func (f File) HashAfter() HashCursor { return HashCursor{Size: f.Size, ID: f.ID} }

// ErrNotMissing says a row is not marked missing, so no file can take it.
var ErrNotMissing = errors.New("the file is not missing")

// IdentityChoice is a new file that could be any of several missing files,
// identical copies the tie rules could not tell apart. The owner chooses
// which row it takes, or none.
type IdentityChoice struct {
	File       FileID
	Candidates []FileID // still missing, by ID
}

// IdentityStore re-attaches a file moved or renamed outside the app to the
// row it had. A row UpsertScan makes for a file it did not know is new
// until ClaimNew takes the mark off; a file whose content changed at its
// path is not new.
type IdentityStore interface {
	// ClaimNew takes the new mark off a file whose MD5 is known and returns
	// the missing files with its size and MD5 that were not deleted in the
	// app, by ID: the rows it may be. A file that was not new has none; one
	// with no MD5 yet has none and stays new, for the claim once its MD5 is
	// read. An unknown file is ErrNoRow.
	ClaimNew(ctx context.Context, id FileID) ([]File, error)
	// AttachFile gives the row of a missing file to the file found: the row
	// takes the found file's folder, name, listing and probe, and its state
	// on disk. What was stored for the found file (tags, note, sources,
	// evidence, origin, batch, pins, review items, jobs) is folded into the
	// row, which keeps its own where both have one: the stronger state of a
	// tag, the two notes one after the other; the found file's jobs replace
	// the row's. The found file's duplicate answers go to the row, whose
	// own answer for a pair wins; an answer between the two goes. The
	// found file's row is then deleted, and the row leaves an unlabelled
	// batch of a folder other than its new one. ErrNoRow when either
	// is unknown or they are the same; ErrNotMissing when missing is not
	// marked missing, or was deleted in the app.
	AttachFile(ctx context.Context, found, missing FileID) error
	// AddIdentityChoice records that found could be any of the candidates,
	// replacing what was recorded for it. ErrNoRow when found or a
	// candidate is unknown.
	AddIdentityChoice(ctx context.Context, found FileID, candidates []FileID) error
	// IdentityChoices lists the choices left to the owner, by file, with the
	// candidates that are still missing and not deleted in the app; a
	// choice with none is left out.
	IdentityChoices(ctx context.Context) ([]IdentityChoice, error)
	// ResolveIdentityChoice ends a choice: with chosen, one of its
	// candidates, as AttachFile(found, chosen); with chosen 0, the file
	// keeps a row of its own. ErrNoRow when there is no such choice or
	// candidate; ErrNotMissing when the candidate came back meanwhile.
	ResolveIdentityChoice(ctx context.Context, found, chosen FileID) error
	// UnhashedTwins lists the new files with no MD5 that Go reads for one
	// first, wherever they are and whatever their size: on disk, not
	// deleted, with an extension (FileExt) not in skip, the ones the
	// worker's probe reads, and with the size of a missing file, not
	// deleted, that has an MD5; a move outside the app may have left them.
	// By size, smallest first, then by ID.
	UnhashedTwins(ctx context.Context, skip []string) ([]File, error)
	// Unhashed lists the library's files with no MD5 that Go reads for
	// one, so that identity and the exact duplicates cover every kind of
	// file: on disk, not deleted, with an extension not in skip, in a
	// library folder (as a recursive Query with InLibrary and ShowHidden),
	// and no larger than maxSize (0 leaves out none). They come by size,
	// smallest first, then by ID, from after the cursor: of a larger size,
	// or of its size with a larger ID; the zero HashCursor starts at the
	// first. At most limit of them (Library: -1 lists all).
	Unhashed(ctx context.Context, skip []string, maxSize int64, after HashCursor, limit int) ([]File, error)
	// CountUnhashed counts every file Unhashed lists from the first: what
	// the hasher's sweep has still to read.
	CountUnhashed(ctx context.Context, skip []string, maxSize int64) (int, error)
	// SetMD5 stores the MD5 Go read from a file, where the probe stores
	// its own; Probed stays as it is. It writes only while the row has no
	// MD5 and still has the size and modification time of f, the listing
	// the file was read under, and reports whether it wrote. An unknown
	// file is ErrNoRow.
	SetMD5(ctx context.Context, f File, md5 string) (bool, error)
}

// JoinNotes is the note of a row that takes another file's: both, the
// row's own first, or the one that is not empty.
func JoinNotes(own, other string) string {
	switch {
	case other == "" || other == own:
		return own
	case own == "":
		return other
	}
	return own + "\n\n" + other
}
