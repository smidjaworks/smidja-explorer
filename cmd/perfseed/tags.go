package main

import (
	"context"
	"fmt"

	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// tagSpec is a tag made.
type tagSpec struct {
	id   c.TagID
	kind c.TagType
}

// tagKinds are how many tags of each kind are made: 3,000 in all.
var tagKinds = []struct {
	kind c.TagType
	n    int
}{
	{c.TagGeneral, 1800},
	{c.TagCharacter, 500},
	{c.TagArtist, 400},
	{c.TagSeries, 150},
	{c.TagSubject, 100},
	{c.TagMeta, 42},
	{c.TagMedium, 8},
}

// setChunk is how many files one SetState call takes.
const setChunk = 2000

// makeTags makes the tags and confirms 0 to 6 of them on each file, the
// first tags of a kind far more often than the last.
func (s *seeder) makeTags(ctx context.Context) error {
	for _, k := range tagKinds {
		for i := range k.n {
			id, err := s.lib.PutTag(ctx, 0, c.Tag{Type: k.kind, Name: fmt.Sprintf("%s %04d", k.kind, i)})
			if err != nil {
				return err
			}
			s.tags = append(s.tags, tagSpec{id: id, kind: k.kind})
		}
	}
	z := newZipf(len(s.tags), 0.9)
	on := map[c.TagID][]c.FileID{}
	for _, f := range s.files {
		seen := map[c.TagID]bool{}
		for range s.rng.IntN(7) {
			t := s.tags[z.pick(s.rng)].id
			if !seen[t] {
				seen[t] = true
				on[t] = append(on[t], f.id)
			}
		}
	}
	return s.confirm(ctx, on)
}

// confirm stores the confirmed tags, a tag's files in parts.
func (s *seeder) confirm(ctx context.Context, on map[c.TagID][]c.FileID) error {
	for _, t := range s.tags {
		files := on[t.id]
		for start := 0; start < len(files); start += setChunk {
			part := files[start:min(start+setChunk, len(files))]
			if err := s.lib.SetState(ctx, 0, part, t.id, c.TagConfirmed); err != nil {
				return err
			}
		}
	}
	return nil
}

// index writes the full-text index of every file.
func (s *seeder) index(ctx context.Context) error {
	for {
		n, err := search.IndexChunk(ctx, s.lib, 500)
		if err != nil || n == 0 {
			return err
		}
	}
}
