package app

import (
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/mcp"
	"reflib/internal/metadata"
	"reflib/internal/shape"

	c "reflib/internal/contracts"
)

// File is one file with the parts asked for (get_file).
func (a *Assistant) File(ctx context.Context, args mcp.FileArgs) (mcp.FileAnswer, error) {
	parts, err := partsAsked(args.Parts)
	if err != nil {
		return mcp.FileAnswer{}, err
	}
	s, err := a.scope(ctx)
	if err != nil {
		return mcp.FileAnswer{}, err
	}
	ref, err := a.fileOf(ctx, s, args.File)
	if err != nil {
		return mcp.FileAnswer{}, err
	}
	out := mcp.FileAnswer{File: ref}
	for _, part := range parts {
		if err := a.fill(ctx, s, c.FileID(ref.Ref), part, &out); err != nil {
			return mcp.FileAnswer{}, err
		}
	}
	return out, nil
}

// fill puts one part of a file into its answer.
func (a *Assistant) fill(ctx context.Context, s *assistantScope, id c.FileID, part string, out *mcp.FileAnswer) error {
	var err error
	switch part {
	case mcp.PartTags, mcp.PartSuggestions:
		err = a.fillTags(ctx, s, id, part, out)
	case mcp.PartDescription:
		out.Description, err = a.descriptionOf(ctx, id)
	case mcp.PartPalette:
		out.Palette, err = a.paletteOf(id)
	case mcp.PartMetadata:
		out.Metadata, err = a.metadataOf(id, s.owner)
	case mcp.PartSources:
		out.Sources, err = a.sourcesOf(ctx, id)
	case mcp.PartSequence:
		out.Sequence, err = a.sequenceOf(ctx, id)
	case mcp.PartNote:
		var files []c.File
		if files, err = a.k.Lib.Files(ctx, []c.FileID{id}); err == nil && len(files) > 0 {
			out.Note = files[0].Note
		}
	}
	return err
}

// fillTags puts a file's confirmed tags, or its pending suggestions, into
// its answer; a never-send tag is never named.
func (a *Assistant) fillTags(ctx context.Context, s *assistantScope, id c.FileID, part string, out *mcp.FileAnswer) error {
	as, err := a.k.Lib.Assignments(ctx, id)
	if err != nil {
		return err
	}
	vocab, err := a.k.vocabulary(ctx)
	if err != nil {
		return err
	}
	for _, as := range as {
		t, ok := vocab[as.Tag]
		if !ok || !s.tagShown(as.Tag) {
			continue
		}
		switch {
		case part == mcp.PartTags && as.State == c.TagConfirmed:
			out.Tags = append(out.Tags, fileTag(vocab, t, as.Producers))
		case part == mcp.PartSuggestions && as.State == c.TagSuggested:
			out.Suggestions = append(out.Suggestions, mcp.Suggested{
				Name: t.Name, Kind: string(t.Type), Confidence: share(float64(as.Confidence)), Producers: as.Producers,
			})
		}
	}
	return nil
}

// byOf says whether a confirmed tag was put on by hand or accepted from a
// suggestion or a source.
func byOf(producers []string) string {
	if !slices.ContainsFunc(producers, func(p string) bool { return p != c.ProducerManual }) {
		return "hand"
	}
	return "accepted"
}

// descriptionOf is a file's description, nil when it has none.
func (a *Assistant) descriptionOf(ctx context.Context, id c.FileID) (*mcp.Description, error) {
	d, err := a.k.description(ctx, id)
	if err != nil || (d.Text == "" && len(d.Fields) == 0) {
		return nil, err
	}
	return &mcp.Description{Text: d.Text, Fields: shapeFields(d.Fields), Model: d.Model, State: d.State}, nil
}

// paletteOf is a file's palette, the largest share first.
func (a *Assistant) paletteOf(id c.FileID) ([]mcp.Swatch, error) {
	p, err := (&PaletteService{core: a.k}).Palette(int64(id))
	if err != nil {
		return nil, err
	}
	out := []mcp.Swatch{}
	for _, sw := range p.Swatches {
		out = append(out, mcp.Swatch{Hex: sw.Hex, Share: float64(sw.Share) / 1000})
	}
	return out, nil
}

// metadataOf is a file's embedded metadata in the viewer panel's parts.
// Where the picture was taken goes to the owner's own commands only, never
// to an assistant (ADR 0067).
func (a *Assistant) metadataOf(id c.FileID, owner bool) ([]shape.MetadataPart, error) {
	m, err := (&LibraryService{core: a.k}).FileMetadata(int64(id))
	if err != nil {
		return nil, err
	}
	parts := m.Parts
	if !owner {
		parts = withoutLocation(parts)
	}
	return shapeMetadata(parts), nil
}

// withoutLocation is the metadata's parts without a picture's position; a
// part left with nothing is left out.
func withoutLocation(parts []api.MetadataPart) []api.MetadataPart {
	out := make([]api.MetadataPart, 0, len(parts))
	for _, p := range parts {
		kept := slices.DeleteFunc(slices.Clone(p.Fields), func(f api.MetadataField) bool {
			return f.Code == metadata.Location
		})
		if len(kept) > 0 {
			out = append(out, api.MetadataPart{Code: p.Code, Fields: kept})
		}
	}
	return out
}

// sourcesOf is where a file came from: its recorded origin, the posts it
// is linked to, and its batch.
func (a *Assistant) sourcesOf(ctx context.Context, id c.FileID) (*mcp.Sources, error) {
	d, err := (&LibraryService{core: a.k}).Detail(int64(id))
	if err != nil {
		return nil, err
	}
	out := &mcp.Sources{Origin: d.OriginURL, Posts: shapePosts(d.Sources)}
	if d.Batch == 0 {
		return out, nil
	}
	batches, err := a.k.Lib.Batches(ctx)
	for _, b := range batches {
		if int64(b.ID) == d.Batch {
			out.Batch = strings.TrimSpace(b.Label)
		}
	}
	return out, err
}

// sequenceOf is the file's step of a sequence; nil for none, an offered
// step and a maybe, which only the window shows (ADR 0061).
func (a *Assistant) sequenceOf(ctx context.Context, id c.FileID) (*shape.FileSequence, error) {
	marks, err := a.k.Lib.SequenceMarks(ctx, []c.FileID{id})
	if err != nil {
		return nil, err
	}
	m, ok := marks[id]
	if !ok || m.Offered || m.Maybe {
		return nil, nil
	}
	return &shape.FileSequence{Name: m.Name, Step: m.Step, Steps: m.Steps, Role: string(m.Role), State: string(m.State)}, nil
}
