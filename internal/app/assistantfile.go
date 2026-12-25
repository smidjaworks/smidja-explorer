package app

import (
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/feature/palettes"
	"reflib/internal/conv"
	"reflib/internal/exchange/facts"
	"reflib/internal/mcp"
	"reflib/internal/metadata"
	"reflib/internal/palette"
	"reflib/internal/shape"

	c "reflib/internal/contracts"
)

// File is one file with the parts asked for (get_file). Its tags, note,
// sources and sequence are a view of its facts (ADR 0066), built once.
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
	f, err := a.factsFor(ctx, c.FileID(ref.Ref), parts)
	if err != nil {
		return mcp.FileAnswer{}, err
	}
	out := mcp.FileAnswer{File: ref}
	for _, part := range parts {
		if err := a.fill(ctx, s, f, part, &out); err != nil {
			return mcp.FileAnswer{}, err
		}
	}
	return out, nil
}

// factsFor are a file's facts with the parts asked for.
func (a *Assistant) factsFor(ctx context.Context, id c.FileID, parts []string) (facts.File, error) {
	want := factsWant{names: slices.Contains(parts, mcp.PartTags), sequence: slices.Contains(parts, mcp.PartSequence)}
	fs, err := a.k.factsOf(ctx, []c.FileID{id}, want)
	if err != nil || len(fs) == 0 {
		return facts.File{ID: id}, err
	}
	return fs[0], nil
}

// fill puts one part of a file into its answer.
func (a *Assistant) fill(ctx context.Context, s *assistantScope, f facts.File, part string, out *mcp.FileAnswer) error {
	var err error
	var others []c.FileID
	switch part {
	case mcp.PartTags:
		out.Tags = facts.ShapeTags(f, s.tagShown)
	case mcp.PartSuggestions:
		out.Suggestions, err = a.pendingOf(ctx, s, f.ID)
	case mcp.PartDescription:
		out.Description, err = a.descriptionOf(ctx, f.ID)
	case mcp.PartPalette:
		out.Palette, err = a.paletteOf(ctx, f.ID)
	case mcp.PartMetadata:
		out.Metadata, err = a.metadataOf(ctx, f.ID, s.owner)
	case mcp.PartSources:
		out.Sources, err = a.sourcesOf(ctx, f)
	case mcp.PartNote:
		out.Note = f.Note
	case mcp.PartSequence:
		out.Sequence, others, err = a.sequenceOf(ctx, s, f)
	case mcp.PartGroup:
		out.Group, others, err = a.groupOf(ctx, s, f.ID)
	}
	for _, id := range others {
		if id != f.ID && !slices.Contains(out.Named, int64(id)) {
			out.Named = append(out.Named, int64(id))
		}
	}
	return err
}

// pendingOf are a file's pending suggestions; a never-send tag is
// never named.
func (a *Assistant) pendingOf(ctx context.Context, s *assistantScope, id c.FileID) ([]mcp.Suggested, error) {
	as, err := a.k.Lib.Assignments(ctx, id)
	if err != nil {
		return nil, err
	}
	vocab, err := a.k.Vocabulary(ctx)
	if err != nil {
		return nil, err
	}
	var out []mcp.Suggested
	for _, as := range as {
		t, ok := vocab[as.Tag]
		if ok && s.tagShown(as.Tag) && as.State == c.TagSuggested {
			out = append(out, mcp.Suggested{
				Name: t.Name, Kind: string(t.Type), Confidence: share(float64(as.Confidence)), Producers: as.Producers,
			})
		}
	}
	return out, nil
}

// sequenceOf is a picture's place in its sequence, naming only the steps
// the assistant may see, and the files of those steps.
func (a *Assistant) sequenceOf(ctx context.Context, s *assistantScope, f facts.File) (*mcp.Sequence, []c.FileID, error) {
	if f.Sequence == nil {
		return nil, nil, nil
	}
	seen, err := s.visible(ctx, f.Sequence.Files)
	if err != nil {
		return nil, nil, err
	}
	shown := conv.Set(seen)
	return facts.ShapeSequence(f, func(id c.FileID) bool { return shown[id] }), seen, nil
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
func (a *Assistant) paletteOf(ctx context.Context, id c.FileID) ([]mcp.Swatch, error) {
	p, _, err := palettes.PaletteOf(ctx, a.k.Base, id)
	if err != nil {
		return nil, err
	}
	out := []mcp.Swatch{}
	for _, sw := range p.Swatches {
		out = append(out, mcp.Swatch{Hex: palette.Hex(sw.Lab), Share: float64(sw.Share) / 1000})
	}
	return out, nil
}

// metadataOf is a file's embedded metadata in the viewer panel's parts.
// Where the picture was taken goes to the owner's own commands only, never
// to an assistant (ADR 0067).
func (a *Assistant) metadataOf(ctx context.Context, id c.FileID, owner bool) ([]shape.MetadataPart, error) {
	m, err := a.k.fileMetadata(ctx, id)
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
func (a *Assistant) sourcesOf(ctx context.Context, f facts.File) (*mcp.Sources, error) {
	label := ""
	if f.Batch != 0 {
		batches, err := a.k.Lib.Batches(ctx)
		if err != nil {
			return nil, err
		}
		for _, b := range batches {
			if b.ID == f.Batch {
				label = strings.TrimSpace(b.Label)
			}
		}
	}
	return facts.ShapeSources(f, label), nil
}
