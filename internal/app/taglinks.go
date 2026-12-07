package app

import (
	"context"
	"strings"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/merge"
	"reflib/internal/tagtext"

	c "reflib/internal/contracts"
)

// A tag's context (board 111): the web pages the owner keeps about it, and
// how it is suggested from the pictures' descriptions.

// SetLinks replaces the tag's links as one step.
func (s *TagService) SetLinks(tag int64, links []api.TagLink) error {
	ctx := context.Background()
	given := conv.Map(links, func(l api.TagLink) c.TagLink { return c.TagLink{URL: l.URL, Title: l.Title} })
	if _, ok := c.CleanTagLinks(given); !ok {
		return errTagLinkRefused(firstRefused(given))
	}
	return s.core.InStep(ctx, s.core.tagStep(ctx, "tag.links", 0, tagArg{api.ValueTag, c.TagID(tag)}), func(step c.StepID) error {
		return tagError(s.core.Lib.SetTagLinks(ctx, step, c.TagID(tag), given))
	})
}

// firstRefused is the first address that is not a web address, "" when
// every one is (there are too many).
func firstRefused(links []c.TagLink) string {
	for _, l := range links {
		if !c.WebAddress(strings.TrimSpace(l.URL)) {
			return l.URL
		}
	}
	return ""
}

// HowSuggested says how the tag is suggested from the descriptions.
func (s *TagService) HowSuggested(tag int64) (api.TagSuggestedBy, error) {
	ctx := context.Background()
	vocab, err := s.core.Vocabulary(ctx)
	if err != nil {
		return api.TagSuggestedBy{}, tagError(err)
	}
	t, ok := vocab[c.TagID(tag)]
	if !ok {
		return api.TagSuggestedBy{}, errTagUnknown()
	}
	out := api.TagSuggestedBy{Describes: merge.Descriptive(t.Type), Phrases: []string{}}
	if !out.Describes {
		return out, nil
	}
	aliases, err := s.core.Lib.Aliases(ctx)
	if err != nil {
		return out, tagError(err)
	}
	names := conv.Map(aliasesByTag(aliases)[t.ID], func(a c.Alias) string { return a.Text })
	out.Phrases = tagtext.Phrases(t.Name, names, t.Description)
	out.Model, out.Read, err = s.core.tagRead(ctx, t.ID, tagtext.Passage(t.Name, names, t.Description))
	return out, tagError(err)
}

// tagRead is the text model in use, "" for none, and whether it has read
// the passage as it is now.
func (k *Core) tagRead(ctx context.Context, tag c.TagID, passage string) (string, bool, error) {
	if k.CaptionMatch == nil {
		return "", false, nil
	}
	m, ok := k.CaptionMatch.Model()
	if !ok {
		return "", false, nil
	}
	model := m.Embedder.Info().ID
	stored, err := k.Texts.TagVectors(ctx, model)
	if err != nil {
		return model, false, err
	}
	for _, v := range stored {
		if v.Tag == tag {
			return model, v.Hash == c.DescriptionHash(passage), nil
		}
	}
	return model, false, nil
}

func errTagLinkRefused(url string) error {
	return fail(api.APIInvalid, api.ReasonTagLinkRefused, "A tag's link is an http or https address, at most ten",
		map[string]string{"url": url})
}
