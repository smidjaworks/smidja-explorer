package app

import (
	"context"
	"path/filepath"

	"reflib/internal/facts"

	c "reflib/internal/contracts"
)

// A file's facts (ADR 0065), built once from the library and viewed by each
// format that carries them outside the app: the export's file line, the
// JSON and XMP sidecars, and the public shape of rl and MCP. What every
// view needs is read with the export's one read (Lib.ExportFiles); the
// other parts are read only when a view asks for them (factsWant).

// factsWant are the parts read beyond the export's.
type factsWant struct {
	names            bool // the tags' names, kinds, series and how each was put on
	description      bool // the owner's description
	modelDescription bool // the model's, where the owner wrote none
	sequence         bool // the place in a confirmed sequence
}

// baseFacts are what the export's read and a file's row give.
func baseFacts(e c.ExportFile, f c.File) facts.File {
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

// factsOf are the files' facts with the parts asked for, in the order the
// export reads them; a file the library no longer has is left out.
func (k *Core) factsOf(ctx context.Context, ids []c.FileID, want factsWant) ([]facts.File, error) {
	exported, err := k.Lib.ExportFiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	rows, err := k.Lib.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := keyed(rows, func(f c.File) c.FileID { return f.ID })
	out := make([]facts.File, 0, len(exported))
	for _, e := range exported {
		if f, ok := byID[e.ID]; ok {
			out = append(out, baseFacts(e, f))
		}
	}
	return out, k.addFacts(ctx, out, want, nil)
}

// addFacts reads the parts asked for into the facts. places are the
// sequences' places already read, by file; nil reads them.
func (k *Core) addFacts(ctx context.Context, fs []facts.File, want factsWant, places map[c.FileID]facts.Place) error {
	if want.names {
		if err := k.addNames(ctx, fs); err != nil {
			return err
		}
	}
	if want.description || want.modelDescription {
		if err := k.addDescriptions(ctx, fs, want); err != nil {
			return err
		}
	}
	if !want.sequence {
		return nil
	}
	if places == nil {
		var err error
		if places, err = k.placesOfFiles(ctx, factIDs(fs)); err != nil {
			return err
		}
	}
	for i := range fs {
		if p, ok := places[fs[i].ID]; ok {
			fs[i].Sequence = &p
		}
	}
	return nil
}

// factIDs are the files' IDs.
func factIDs(fs []facts.File) []c.FileID {
	out := make([]c.FileID, len(fs))
	for i, f := range fs {
		out[i] = f.ID
	}
	return out
}

// addNames names each tag with its kind and series, and says how each
// confirmed one was put on; a tag the vocabulary lacks is left out.
func (k *Core) addNames(ctx context.Context, fs []facts.File) error {
	vocab, err := k.vocabulary(ctx)
	if err != nil {
		return err
	}
	for i := range fs {
		as, err := k.Lib.Assignments(ctx, fs[i].ID)
		if err != nil {
			return err
		}
		producers := map[c.TagID][]string{}
		for _, a := range as {
			producers[a.Tag] = a.Producers
		}
		fs[i].Tags = namedTags(vocab, fs[i].Tags, producers)
	}
	return nil
}

// namedTags are the tags with their names, kinds and series.
func namedTags(vocab map[c.TagID]c.Tag, tags []facts.Tag, producers map[c.TagID][]string) []facts.Tag {
	out := make([]facts.Tag, 0, len(tags))
	for _, t := range tags {
		v, ok := vocab[t.ID]
		if !ok {
			continue
		}
		t.Name, t.Kind, t.Series = v.Name, string(v.Type), nil
		for _, id := range v.Series {
			if s, ok := vocab[id]; ok {
				t.Series = append(t.Series, s.Name)
			}
		}
		if t.State == c.TagConfirmed {
			t.By = facts.ByOf(producers[t.ID])
		}
		out = append(out, t)
	}
	return out
}

// addDescriptions reads the owner's descriptions, and the model's where
// asked for and the owner wrote none.
func (k *Core) addDescriptions(ctx context.Context, fs []facts.File, want factsWant) error {
	ids := factIDs(fs)
	own, err := k.Lib.EvidenceOf(ctx, c.ProducerManual, ids)
	if err != nil {
		return err
	}
	made, err := k.Lib.EvidenceOf(ctx, c.ProducerCaptioner, ids)
	if err != nil {
		return err
	}
	model := k.captionerID()
	for i := range fs {
		fs[i].Description = descriptionFact(own[fs[i].ID], made[fs[i].ID], want, model)
	}
	return nil
}

// descriptionFact is a picture's description: the owner's when asked and
// written, else the model in use's when asked; nil for none.
func descriptionFact(own, made []c.Evidence, want factsWant, model string) *facts.Description {
	if e, ok := ownCaptionOf(own); ok && want.description {
		if text := captionText(e); text != "" {
			return &facts.Description{Text: text, By: facts.ByOwner}
		}
	}
	if !want.modelDescription {
		return nil
	}
	if e, ok := currentCaption(made, model); ok {
		if text := captionText(e); text != "" {
			return &facts.Description{Text: text, By: facts.ByModel, Model: e.Model}
		}
	}
	return nil
}

// placesOfFiles are the places of the files in the confirmed sequences
// they are steps of.
func (k *Core) placesOfFiles(ctx context.Context, ids []c.FileID) (map[c.FileID]facts.Place, error) {
	seqs, err := k.metaSequences(ctx, ids)
	if err != nil {
		return nil, err
	}
	return k.placesOf(ctx, seqs)
}

// placesOf are each step's place in the sequences, by file.
func (k *Core) placesOf(ctx context.Context, seqs []c.Sequence) (map[c.FileID]facts.Place, error) {
	out := map[c.FileID]facts.Place{}
	for _, s := range seqs {
		names, files := make([]string, len(s.Steps)), make([]c.FileID, len(s.Steps))
		for i, st := range s.Steps {
			files[i] = st.File
			path, err := k.Lib.Path(ctx, st.File)
			if err != nil {
				return nil, err
			}
			names[i] = filepath.Base(path)
		}
		for i, st := range s.Steps {
			out[st.File] = facts.Place{
				UID: s.UID, Name: s.Name, State: string(s.State), Step: i + 1, Steps: len(s.Steps),
				Role: string(st.Role), Files: files, Names: names,
			}
		}
	}
	return out, nil
}
