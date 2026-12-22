// Package metafiles writes the metadata files beside the pictures (ADR 0061
// §5, boards 118, 132, 133): Metafiles over the base, handed the exchanges'
// run slot and the facts' AddFacts and PlacesOf; MetadataService, the
// scope's targets and the plan (metafiles.go); what the files hold
// (metafilescontent.go); where each goes and what is there
// (metafilesplace.go); the writing (metafilesrun.go); the XMP sidecar
// (metafilesxmp.go); the undo and redo of a writing (metafilesundo.go, its
// turn in undo's table). The assembly's part is
// internal/app/metafilesuse.go; the formats are internal/exchange and
// internal/exchange/xmp.
package metafiles

import "reflib/internal/applog"

var logger = applog.For("metafiles")
