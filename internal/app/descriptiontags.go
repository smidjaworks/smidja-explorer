package app

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/search"
	"reflib/internal/tags/tagtext"

	c "reflib/internal/contracts"
)

// The tags and the descriptions side by side (board 111): the tags a
// description suggests, and the tags like a sentence.

// likeTagsTop is how many tags "Tags like this sentence" shows.
const likeTagsTop = 5

// LikeTags are the tags nearest the sentence by the text model.
func (s *DescriptionsService) LikeTags(sentence string) ([]api.TagLike, error) {
	ctx := context.Background()
	if s.core.CaptionMatch == nil {
		return []api.TagLike{}, nil
	}
	if _, ok := s.core.CaptionMatch.Model(); !ok {
		return []api.TagLike{}, nil
	}
	scored, err := s.core.CaptionMatch.LikeTags(ctx, sentence, likeTagsTop)
	if err != nil {
		return nil, tagMatchError(err, 0)
	}
	vocab, err := s.core.Vocabulary(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	out := []api.TagLike{}
	for _, sc := range scored {
		if t, ok := vocab[sc.Tag]; ok {
			out = append(out, api.TagLike{Tag: int64(t.ID), Name: t.Name, Type: string(t.Type), Score: sc.Estimate})
		}
	}
	return out, nil
}

// SuggestedTags are the tags the file's description suggests: those whose
// words its text has, found now, and those it read like when the text
// model last matched it, the best c.CaptionMatchTop whose description is
// the same; a tag the file has confirmed is left out.
func (s *DescriptionsService) SuggestedTags(file int64) (api.DescriptionTags, error) {
	ctx := context.Background()
	out := api.DescriptionTags{Tags: []api.TagLike{}, Marks: []api.TextSpan{}}
	d, err := s.core.description(ctx, c.FileID(file))
	if err != nil {
		return out, storeError(err, errFileUnknown())
	}
	tags, err := describingTags(ctx, s.core.Lib)
	if err != nil {
		return out, tagError(err)
	}
	byID := make(map[c.TagID]c.Tag, len(tags))
	phrases := make(map[c.TagID][]string, len(tags))
	for _, t := range tags {
		byID[t.tag.ID], phrases[t.tag.ID] = t.tag, t.phrases
	}
	found := map[c.TagID]*api.TagLike{}
	out.Marks = wordsFound(d.Text, tagtext.NewWords(phrases), byID, found)
	if err := s.core.readLike(ctx, c.FileID(file), byID, found); err != nil {
		return out, err
	}
	have, err := s.core.Lib.TagsOf(ctx, []c.FileID{c.FileID(file)})
	if err != nil {
		return out, storeError(err, errFileUnknown())
	}
	for _, l := range found {
		if !slices.Contains(have[c.FileID(file)], c.TagID(l.Tag)) {
			out.Tags = append(out.Tags, *l)
		}
	}
	slices.SortFunc(out.Tags, func(a, b api.TagLike) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Name, b.Name))
	})
	return out, nil
}

// wordsFound notes in found the tags whose words the text has, and gives
// where, by UTF-16 offsets.
func wordsFound(text string, words *tagtext.Words, byID map[c.TagID]c.Tag, found map[c.TagID]*api.TagLike) []api.TextSpan {
	var spans []search.Span
	for _, h := range words.Find(text) {
		t := byID[h.Tag]
		found[h.Tag] = &api.TagLike{Tag: int64(t.ID), Name: t.Name, Type: string(t.Type), Score: 1, By: api.TagByWords}
		spans = append(spans, search.Span{Start: h.Span.Start, End: h.Span.End})
	}
	return conv.Map(search.UTF16(text, spans), func(s search.Span) api.TextSpan {
		return api.TextSpan{Start: s.Start, End: s.End}
	})
}

// readLike notes in found the tags the file's description read like, as
// its evidence keeps them.
func (k *Core) readLike(ctx context.Context, file c.FileID, byID map[c.TagID]c.Tag, found map[c.TagID]*api.TagLike) error {
	if k.CaptionMatch == nil {
		return nil
	}
	m, ok := k.CaptionMatch.Model()
	if !ok {
		return nil
	}
	have, err := k.Lib.EvidenceOf(ctx, c.ProducerCaptionMatch, []c.FileID{file})
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	entries, _ := storedEntries(have[file], c.CaptionMatchVectors+m.Embedder.Info().ID)
	for tag, e := range best(entries, c.CaptionMatchTop) {
		t, ok := byID[tag]
		if !ok || e.desc != c.DescriptionHash(t.Description) {
			continue
		}
		score := float64(e.score) / 1000
		if l, ok := found[tag]; ok {
			l.By, l.Score = api.TagByBoth, score // the words' score is 1: the vectors' says more
			continue
		}
		found[tag] = &api.TagLike{Tag: int64(t.ID), Name: t.Name, Type: string(t.Type), Score: score, By: api.TagByReading}
	}
	return nil
}
