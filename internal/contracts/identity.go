package contracts

import (
	"context"
	"errors"
)

// File identity (ADR 0043): a new file is a missing file that came back
// when both have the same size and the same MD5. The MD5 is known only once
// the worker has read the file, so the match runs after its first probe.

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
	// ClaimNew takes the new mark off a file and returns the missing files
	// with its size and MD5, by ID: the rows it may be. A file that was not
	// new, or has no MD5, has none. An unknown file is ErrNoRow.
	ClaimNew(ctx context.Context, id FileID) ([]File, error)
	// AttachFile gives the row of a missing file to the file found: the row
	// takes the found file's folder, name, listing and probe, and its state
	// on disk. What was stored for the found file (tags, note, sources,
	// evidence, origin, batch, pins, review items, jobs) is folded into the
	// row, which keeps its own where both have one: the stronger state of a
	// tag, the two notes one after the other; the found file's jobs replace
	// the row's. The found file's row is then deleted. ErrNoRow when either
	// is unknown or they are the same; ErrNotMissing when missing is not
	// marked missing.
	AttachFile(ctx context.Context, found, missing FileID) error
	// AddIdentityChoice records that found could be any of the candidates,
	// replacing what was recorded for it. ErrNoRow when found is unknown.
	AddIdentityChoice(ctx context.Context, found FileID, candidates []FileID) error
	// IdentityChoices lists the choices left to the owner, by file, with the
	// candidates that are still missing; a choice with none is left out.
	IdentityChoices(ctx context.Context) ([]IdentityChoice, error)
	// ResolveIdentityChoice ends a choice: with chosen, one of its
	// candidates, as AttachFile(found, chosen); with chosen 0, the file
	// keeps a row of its own. ErrNoRow when there is no such choice or
	// candidate; ErrNotMissing when the candidate came back meanwhile.
	ResolveIdentityChoice(ctx context.Context, found, chosen FileID) error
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
