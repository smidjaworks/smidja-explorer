package origins

import (
	"context"

	"reflib/internal/app/base"

	c "reflib/internal/contracts"
)

// Origins is where the library's files came from (ADR 0043): the reading
// of their sources in the background (Sources), the sites and the batches
// (SourceService), and the files missing from their folders with the
// match that gives a file moved outside the app its row again (ADR 0024).
type Origins struct {
	*base.Base
	// Sources reads the sources in the background; nil until the assembly
	// sets it (UseSources).
	Sources *Sources
	// Claiming is called before a new file's claim settles, and the func it
	// returns once ClaimSettled was told: who waits for claims does not look
	// between the two. nil is nobody.
	Claiming func() (done func())
	// ClaimSettled has the describe jobs of a file whose new-file claim
	// settled given at once (the roles', ADR 0047 §17): found is the row the
	// file had until then, now the one it has, another when it took back
	// that of a missing file (found is then gone); nil gives none.
	ClaimSettled func(ctx context.Context, found, now c.FileID)
	// DropStored drops the thumbnails and vectors of the files removed
	// from the library (the clean-up's); nil drops nothing.
	DropStored func(ctx context.Context, ids []c.FileID)
	// Reclaimed is told the folder of a file that took back the row it had
	// before it was moved or renamed outside the app: what was found there
	// with the new row's ID is looked at again (the sequences'); nil tells
	// nothing.
	Reclaimed func(dir c.DirID)
}

// NewOrigins is the origins over the base; the assembly hands it the rest.
func NewOrigins(b *base.Base) *Origins { return &Origins{Base: b} }
