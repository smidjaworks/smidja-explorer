package exchange

import (
	"path/filepath"
	"time"

	"reflib/internal/exchange/facts"

	c "reflib/internal/contracts"
)

// The export's file line and the JSON sidecar as views of a file's facts
// (ADR 0066): the one model, internal/exchange/facts, built once by the app; what
// each format carries of it is chosen here, so the two cannot drift apart.

// FileLineOf is a file's line in the export, without where it is (its
// root and path) and the parts the export reads with the vocabulary (its
// collections, answers and look-alike groups): its tags by their IDs with
// the owner's answer, its note, the owner's own description (a model's is
// made again and stays out), turn, batch, sources and origin.
func FileLineOf(f facts.File) File {
	line := File{
		Type: TypeFile, Size: f.Size, MD5: f.MD5, Created: ms(f.Created), Modified: ms(f.Modified),
		Note: f.Note, Turn: f.Turn, Batch: int(f.Batch), Origin: OriginOf(f.Origin),
	}
	for _, t := range f.Tags {
		line.Tags = append(line.Tags, TagMark{Tag: int(t.ID), State: string(t.State)})
	}
	if d := f.Description; d != nil && d.By == facts.ByOwner {
		line.Description = &Description{Text: d.Text, By: d.By, At: ms(d.At)}
	}
	for _, s := range f.Sources {
		line.Sources = append(line.Sources, SourceOf(s))
	}
	return line
}

// SidecarOf is a picture's JSON sidecar: what of its facts were built,
// confirmed tags only.
func SidecarOf(head Head, f facts.File) Sidecar {
	out := Sidecar{Head: head, File: FileRefOf(f), Tags: facts.ShapeTags(f, nil), Note: f.Note, Origin: OriginOf(f.Origin)}
	if d := f.Description; d != nil {
		out.Description = &Description{Text: d.Text, By: d.By, Model: d.Model}
	}
	for _, s := range f.Sources {
		out.Sources = append(out.Sources, SourceOf(s))
	}
	if p := f.Sequence; p != nil {
		out.Sequence = &SequencePlace{
			UID: p.UID, Name: p.Name, State: p.State, Step: p.Step, Steps: p.Steps, Role: p.Role,
			Previous: p.Previous(), Next: p.Next(),
		}
	}
	return out
}

// FileRefOf is a picture as the metadata files name it: by its name, beside
// it, with what tells it is the same picture.
func FileRefOf(f facts.File) FileRef {
	return FileRef{
		Name: filepath.Base(f.Path), Size: f.Size, MD5: f.MD5, Width: f.Width, Height: f.Height,
		Created: ms(f.Created), Modified: ms(f.Modified),
	}
}

// SourceOf is a post as the app's files write it.
func SourceOf(s c.Source) Source {
	return Source{
		Site: s.Site, PostURL: s.PostURL, MediaURL: s.MediaURL, Author: s.Author, AuthorHandle: s.AuthorHandle,
		Caption: s.Caption, Hashtags: s.Hashtags, PostedAt: ms(s.PostedAt),
	}
}

// OriginOf is a recorded origin as the app's files write it; nil for none.
func OriginOf(o *c.Origin) *Origin {
	if o == nil {
		return nil
	}
	return &Origin{Zone: o.Zone, HostURL: o.HostURL, ReferrerURL: o.ReferrerURL}
}

// ms is a time in Unix milliseconds; 0 for none.
func ms(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}
