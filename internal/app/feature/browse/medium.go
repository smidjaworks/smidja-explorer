package browse

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// mediumTerm is the medium tags a medium: term names: a group's, or one
// tag's by name or alias.
func (t TagKeys) mediumTerm(value string) []c.TagID {
	g, ok := search.MediumGroupOf(value)
	if !ok {
		return t.find(search.TagTerm{Name: value, Type: c.TagMedium})
	}
	return t.Group(g)
}

// Group is the medium tags of a Group the library has, in the Group's order.
func (t TagKeys) Group(g search.MediumGroup) []c.TagID {
	var out []c.TagID
	for _, name := range g.Names {
		for _, id := range t.find(search.TagTerm{Name: name, Type: c.TagMedium}) {
			if !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	return out
}

// applyMedia looks up the media the text names: those to have are one set,
// any of them; those not to have, all of them. A term that names no medium
// tag is unknown, as a tag is.
func (k *Browser) applyMedia(ctx context.Context, q *c.Query, terms []search.MediumTerm, state *api.SearchState) error {
	if len(terms) == 0 {
		return nil
	}
	named, err := k.TagsByKey(ctx)
	if err != nil {
		return err
	}
	for _, term := range terms {
		if kind, ok := search.MediumKindOf(term.Value); ok {
			applyMediumKind(q, kind, term.Negated)
			continue
		}
		ids := named.mediumTerm(term.Value)
		switch {
		case len(ids) == 0:
			state.UnknownTags = append(state.UnknownTags, term.Value)
		case term.Negated:
			q.NoMedia = append(q.NoMedia, ids...)
		default:
			q.Media = append(q.Media, ids...)
		}
	}
	return nil
}

// applyMediumKind takes the files of a kind that is a medium of its own, or
// leaves them out.
func applyMediumKind(q *c.Query, kind c.MediaKind, negated bool) {
	if negated {
		q.NoMediaKinds = append(q.NoMediaKinds, kind)
		return
	}
	q.MediaKinds = append(q.MediaKinds, kind)
}
