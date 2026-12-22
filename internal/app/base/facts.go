package base

import (
	"reflib/internal/exchange/facts"

	c "reflib/internal/contracts"
)

// FileFacts are what the export's read and a file's row give.
// Its description is left out: each view asks for the one it carries.
func FileFacts(e c.ExportFile, f c.File) facts.File {
	out := facts.File{
		ID: e.ID, Path: e.Path, Size: e.Size, MD5: e.MD5, Width: f.Width, Height: f.Height,
		Created: e.Created, Modified: e.Modified, Note: e.Note, Turn: e.Turn,
		Sources: e.Sources, Origin: e.Origin, Batch: e.Batch,
	}
	for _, t := range e.Tags {
		out.Tags = append(out.Tags, facts.Tag{ID: t.Tag, State: t.State})
	}
	return out
}
