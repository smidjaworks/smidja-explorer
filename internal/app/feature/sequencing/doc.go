// Package sequencing is the sequences of a folder's pictures (ADR 0061, 0069
// step 16): Sequencing over the base, which the core embeds (sequencing.go);
// the finding in the background (sequences.go); SequenceService
// (sequenceapi.go); the Sequences tab's list (sequencelist.go); the answers'
// labelled pairs (sequencelabels.go); the fitted table (sequencetable.go);
// the explanation and the look here (sequenceexplain.go). The finders are
// internal/sequences and are listed in internal/shell/shell.go.
package sequencing

import "reflib/internal/applog"

var logger = applog.For("sequencing")
