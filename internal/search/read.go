package search

import (
	"context"

	c "reflib/internal/contracts"
)

// Store is what the documents of files are read from: the library.
type Store interface {
	Files(ctx context.Context, ids []c.FileID) ([]c.File, error)
	TagsOf(ctx context.Context, files []c.FileID) (map[c.FileID][]c.TagID, error)
	Tags(ctx context.Context, t c.TagType) ([]c.Tag, error)
	Aliases(ctx context.Context) ([]c.Alias, error)
	SourcesOf(ctx context.Context, file c.FileID) ([]c.Source, error)
	EvidenceFor(ctx context.Context, file c.FileID) ([]c.Evidence, error)
}

// Documents reads the documents of files, by ID. An unknown file is left
// out.
func Documents(ctx context.Context, s Store, ids []c.FileID) (map[c.FileID]Document, error) {
	out := map[c.FileID]Document{}
	if len(ids) == 0 {
		return out, nil
	}
	files, err := s.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	v, err := readVocabulary(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		in, err := readInput(ctx, s, f, v)
		if err != nil {
			return nil, err
		}
		out[f.ID] = Build(in)
	}
	return out, nil
}

// vocabulary is the tags of the files being read, with their aliases.
type vocabulary struct {
	on      map[c.FileID][]c.TagID
	tags    map[c.TagID]c.Tag
	aliases map[c.TagID][]string
}

func readVocabulary(ctx context.Context, s Store, ids []c.FileID) (vocabulary, error) {
	v := vocabulary{tags: map[c.TagID]c.Tag{}, aliases: map[c.TagID][]string{}}
	var err error
	if v.on, err = s.TagsOf(ctx, ids); err != nil || len(v.on) == 0 {
		return v, err
	}
	tags, err := s.Tags(ctx, "")
	if err != nil {
		return v, err
	}
	for _, t := range tags {
		v.tags[t.ID] = t
	}
	aliases, err := s.Aliases(ctx)
	for _, a := range aliases {
		v.aliases[a.Tag] = append(v.aliases[a.Tag], a.Text)
	}
	return v, err
}

// readInput reads what one file's document is made from.
func readInput(ctx context.Context, s Store, f c.File, v vocabulary) (Input, error) {
	in := Input{File: f, Aliases: v.aliases}
	for _, id := range v.on[f.ID] {
		if t, ok := v.tags[id]; ok {
			in.Tags = append(in.Tags, t)
		}
	}
	var err error
	if in.Sources, err = s.SourcesOf(ctx, f.ID); err != nil {
		return in, err
	}
	in.Evidence, err = s.EvidenceFor(ctx, f.ID)
	return in, err
}

// Index is a store the index can be written to.
type Index interface {
	Store
	SearchDue(ctx context.Context, limit int) ([]c.DueFile, error)
	SaveSearch(ctx context.Context, done []c.DueFile, docs []c.SearchDoc) error
}

// IndexChunk writes the rows of up to limit due files, the library's, and
// drops the others'. It returns how many it settled; 0 when none is due.
func IndexChunk(ctx context.Context, x Index, limit int) (int, error) {
	due, err := x.SearchDue(ctx, limit)
	if err != nil || len(due) == 0 {
		return 0, err
	}
	var ids []c.FileID
	for _, d := range due {
		if d.InLibrary {
			ids = append(ids, d.File)
		}
	}
	documents, err := Documents(ctx, x, ids)
	if err != nil {
		return 0, err
	}
	docs := make([]c.SearchDoc, 0, len(documents))
	for _, id := range ids {
		if d, ok := documents[id]; ok {
			docs = append(docs, d.Doc(id))
		}
	}
	return len(due), x.SaveSearch(ctx, due, docs)
}
