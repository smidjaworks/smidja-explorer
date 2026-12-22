package main

import (
	"context"
	"fmt"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// newNames is how many new names the review items are spread over.
const newNames = 5000

// mergeChunk is how many files one SaveMerges call takes.
const mergeChunk = 1000

// makeReview writes what the merge would leave for the review screen: on
// about two files in five, one to three suggestions; on some, an unsure
// item, a conflict between two characters, or a new name.
func (s *seeder) makeReview(ctx context.Context) error {
	tags := newZipf(len(s.tags), 0.9)
	names := newZipf(newNames, 1.0)
	chars := s.ofKind(c.TagCharacter)
	var out []c.MergeOutput
	for _, f := range s.files {
		r := s.mergeOf(tags, names, chars)
		if len(r.Assignments) > 0 || len(r.Review) > 0 {
			out = append(out, c.MergeOutput{File: f.id, Result: r})
		}
	}
	for start := 0; start < len(out); start += mergeChunk {
		if _, err := s.lib.SaveMerges(ctx, out[start:min(start+mergeChunk, len(out))]); err != nil {
			return err
		}
	}
	return nil
}

// ofKind are the tags of one kind, in the order made.
func (s *seeder) ofKind(kind c.TagType) []tagSpec {
	var out []tagSpec
	for _, t := range s.tags {
		if t.kind == kind {
			out = append(out, t)
		}
	}
	return out
}

// mergeOf is one file's merge, drawn at random.
func (s *seeder) mergeOf(tags, names zipf, chars []tagSpec) c.MergeResult {
	var r c.MergeResult
	seen := map[c.TagID]bool{}
	if s.rng.IntN(5) < 2 {
		for range 1 + s.rng.IntN(3) {
			t := s.tags[tags.pick(s.rng)]
			if !seen[t.id] {
				seen[t.id] = true
				r.Assignments = append(r.Assignments, c.TagAssignment{Tag: t.id, State: c.TagSuggested, Confidence: 0.7, Producers: []string{c.ProducerTagger}})
			}
		}
	}
	if s.rng.IntN(100) < 7 {
		t := s.tags[tags.pick(s.rng)]
		r.Review = append(r.Review, item(c.ReviewUnsure, t.kind, 0.4, t))
	}
	if s.rng.IntN(100) < 2 {
		a, b := chars[s.rng.IntN(len(chars))], chars[s.rng.IntN(len(chars))]
		if a.id != b.id {
			r.Review = append(r.Review, item(c.ReviewConflict, c.TagCharacter, 0.6, a, b))
		}
	}
	if s.rng.IntN(100) < 15 {
		r.Review = append(r.Review, newName(names.pick(s.rng)))
	}
	return r
}

// item is an unsure item or a conflict over the tags.
func item(kind c.ReviewKind, t c.TagType, score float32, tags ...tagSpec) c.ReviewItem {
	out := c.ReviewItem{Kind: kind, Type: t, Score: score}
	var ids []c.TagID
	for _, tag := range tags {
		ids = append(ids, tag.id)
		out.Candidates = append(out.Candidates, c.TagAssignment{Tag: tag.id, Confidence: score, Producers: []string{c.ProducerTagger}})
	}
	out.Key = c.ReviewKey(ids)
	return out
}

// newName is the review item of the new name numbered n.
func newName(n int) c.ReviewItem {
	kinds := []c.TagType{c.TagGeneral, c.TagCharacter, c.TagArtist}
	t := kinds[n%len(kinds)]
	name := fmt.Sprintf("new name %04d", n)
	return c.ReviewItem{
		Kind: c.ReviewUnresolved, Type: t, Score: 0.8, Key: tagkey.Alias(name),
		Candidates: []c.TagAssignment{{Confidence: 0.8, Producers: []string{c.ProducerSidecar}}},
		Raw:        []c.RawTag{{Text: name, Score: 1}},
		Proposed:   &c.Tag{Type: t, Name: name},
		KindSource: c.KindGuessed,
	}
}
