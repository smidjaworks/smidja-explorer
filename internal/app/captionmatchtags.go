package app

import (
	"context"
	"maps"
	"slices"

	"reflib/internal/merge"
	"reflib/internal/tags/tagtext"

	c "reflib/internal/contracts"
)

// The tags the descriptions are matched against (board 111): each tag of
// a describing kind, its passage's hash, its description's (the evidence
// carries it, so a match counts only while the description is the same),
// its vector by the text model and its phrases.

// matchTags are the tags as one pass matches them.
type matchTags struct {
	hashes map[c.TagID]uint32 // the passage's hash, by tag
	descs  map[c.TagID]uint32 // c.DescriptionHash of the description, by tag
	vecs   []c.TagVector      // by tag ID
	words  *tagtext.Words
}

// pool is the tags' vectors a step ranks: the tags redone, every one for nil.
func (t *matchTags) pool(redone func(c.TagID) bool) []c.TagVector {
	if redone == nil {
		return t.vecs
	}
	return slices.DeleteFunc(slices.Clone(t.vecs), func(v c.TagVector) bool { return !redone(v.Tag) })
}

// tagSource is a tag of a describing kind with its passage and phrases.
type tagSource struct {
	tag     c.Tag
	passage string
	phrases []string
}

// describingTags are the library's tags of a describing kind, by ID, each
// with its passage and phrases: a character, series, artist or person is
// never matched against a description (ADR 0036, D6).
func describingTags(ctx context.Context, lib c.TagNames) ([]tagSource, error) {
	tags, err := lib.Tags(ctx, "")
	if err != nil {
		return nil, err
	}
	aliases, err := lib.Aliases(ctx)
	if err != nil {
		return nil, err
	}
	names := map[c.TagID][]string{}
	for _, a := range aliases {
		names[a.Tag] = append(names[a.Tag], a.Text)
	}
	var out []tagSource
	for _, t := range tags {
		if !merge.Descriptive(t.Type) {
			continue
		}
		out = append(out, tagSource{
			tag:     t,
			passage: tagtext.Passage(t.Name, names[t.ID], t.Description),
			phrases: tagtext.Phrases(t.Name, names[t.ID], t.Description),
		})
	}
	slices.SortFunc(out, func(a, b tagSource) int { return int(a.tag.ID - b.tag.ID) })
	return out, nil
}

// readTags has the text model read the tags whose passage changed, a few
// at a time while the work may run, drops the vectors of tags gone, and
// gives the tags as matched.
func (k *CaptionMatch) readTags(ctx context.Context, m CaptionModel) (*matchTags, error) {
	model := m.Embedder.Info().ID
	tags, err := describingTags(ctx, k.lib)
	if err != nil {
		return nil, err
	}
	stored, err := k.texts.TagVectors(ctx, model)
	if err != nil {
		return nil, err
	}
	byTag := make(map[c.TagID]c.TagVector, len(stored))
	for _, v := range stored {
		byTag[v.Tag] = v
	}
	if err := k.readChanged(ctx, m, tags, byTag); err != nil {
		return nil, err
	}
	return k.tagsAsMatched(ctx, model, tags, byTag)
}

// readChanged embeds the passages not stored as they are now, and keeps
// what it read in byTag.
func (k *CaptionMatch) readChanged(ctx context.Context, m CaptionModel, tags []tagSource, byTag map[c.TagID]c.TagVector) error {
	var due []tagSource
	for _, t := range tags {
		if v, ok := byTag[t.tag.ID]; !ok || v.Hash != c.DescriptionHash(t.passage) {
			due = append(due, t)
		}
	}
	model := m.Embedder.Info().ID
	for part := range slices.Chunk(due, tagReadBatch) {
		if !turn(ctx, k.Held) {
			return ctx.Err()
		}
		texts := make([]string, len(part))
		for i, t := range part {
			texts[i] = m.Prefix + t.passage
		}
		vecs, err := embedTexts(ctx, m.Embedder, texts)
		if err != nil {
			return err
		}
		read := make([]c.TagVector, len(part))
		for i, t := range part {
			read[i] = c.TagVector{Tag: t.tag.ID, Hash: c.DescriptionHash(t.passage), Vec: vecs[i]}
			byTag[t.tag.ID] = read[i]
		}
		if err := k.texts.PutTagVectors(ctx, model, read); err != nil {
			return err
		}
	}
	return nil
}

// tagsAsMatched drops the stored vectors of tags no longer matched and
// gives the tags with their vectors, hashes and phrases.
func (k *CaptionMatch) tagsAsMatched(ctx context.Context, model string, tags []tagSource, byTag map[c.TagID]c.TagVector) (*matchTags, error) {
	out := &matchTags{hashes: map[c.TagID]uint32{}, descs: map[c.TagID]uint32{}}
	phrases := map[c.TagID][]string{}
	for _, t := range tags {
		out.hashes[t.tag.ID] = c.DescriptionHash(t.passage)
		out.descs[t.tag.ID] = c.DescriptionHash(t.tag.Description)
		phrases[t.tag.ID] = t.phrases
		out.vecs = append(out.vecs, byTag[t.tag.ID])
	}
	var gone []c.TagID
	for _, id := range slices.Sorted(maps.Keys(byTag)) {
		if _, ok := out.hashes[id]; !ok {
			gone = append(gone, id)
		}
	}
	out.words = tagtext.NewWords(phrases)
	return out, k.texts.DeleteTagVectors(ctx, model, gone)
}
