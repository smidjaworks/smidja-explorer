package sequencing

import (
	"reflib/internal/app/base"
)

// Sequencing is the sequences of a folder's pictures (ADR 0061, ADR 0069
// step 16): the finding in the background (Sequences), the owner's
// answers and the labelled pairs they leave, the table fitted on them,
// the Sequences tab's list and SequenceService.
type Sequencing struct {
	*base.Base
	// Sequences finds the sequences of each folder (ADR 0061). nil means
	// none are found: set it with UseSequences.
	Sequences *Sequences
}

// NewSequencing is the sequencing over the base.
func NewSequencing(b *base.Base) *Sequencing { return &Sequencing{Base: b} }
