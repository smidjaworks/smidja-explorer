package app

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// The medium filter (board 58): medium:<group> or medium:<tag> in the
// search, and the counts of the sidebar's Medium section.

// withoutTagFilters is a query without its filters of tags and media, nor
// its order: what "Tags in this view" and the Medium section count.
func withoutTagFilters(q c.Query) c.Query {
	q.AllTags, q.AnyTags, q.NoTags, q.TagSets, q.SuggestedTags = nil, nil, nil, nil, nil
	q.Media, q.NoMedia, q.Order = nil, nil, nil
	return q
}

// mediumTerm is the medium tags a medium: term names: a group's, or one
// tag's by name or alias.
func (t tagKeys) mediumTerm(value string) []c.TagID {
	g, ok := search.MediumGroupOf(value)
	if !ok {
		return t.find(search.TagTerm{Name: value, Type: c.TagMedium})
	}
	return t.group(g)
}

// group is the medium tags of a group the library has, in the group's order.
func (t tagKeys) group(g search.MediumGroup) []c.TagID {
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
func (k *Core) applyMedia(ctx context.Context, q *c.Query, terms []search.MediumTerm, state *api.SearchState) error {
	if len(terms) == 0 {
		return nil
	}
	named, err := k.tagsByKey(ctx)
	if err != nil {
		return err
	}
	for _, term := range terms {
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

// MediaInView counts the files a filter matches in each group of the medium
// filter and each of its tags, the filter's tags and media left out.
func (s *TagService) MediaInView(f api.Filter) ([]api.MediumInView, error) {
	ctx := context.Background()
	named, err := s.core.tagsByKey(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	out, sets := mediumGroups(named)
	q, _, found, err := s.core.filterQuery(ctx, f)
	if err != nil || !found {
		return out, storeError(err, errFolderUnknown())
	}
	q, none, err := s.core.Sentences.ShownOnly(ctx, f, q)
	if err != nil || none {
		return out, storeError(err, errFolderUnknown())
	}
	counts, err := s.core.Lib.CountMediaIn(ctx, withoutTagFilters(q), sets)
	if err != nil {
		return nil, storeError(err, errFolderUnknown())
	}
	next := 0
	for i := range out {
		out[i].Count, next = counts[next], next+1
		for j := range out[i].Tags {
			out[i].Tags[j].Count, next = counts[next], next+1
		}
	}
	return out, nil
}

// mediumGroups is each group with its tags at 0, and the sets to count in
// the same order: a group, then each of its tags.
func mediumGroups(named tagKeys) ([]api.MediumInView, [][]c.TagID) {
	out := make([]api.MediumInView, 0, len(search.MediumGroups))
	var sets [][]c.TagID
	for _, g := range search.MediumGroups {
		ids := named.group(g)
		group := api.MediumInView{Key: g.Key, Tags: make([]api.MediumTagInView, 0, len(ids))}
		sets = append(sets, ids)
		for _, id := range ids {
			group.Tags = append(group.Tags, api.MediumTagInView{Tag: int64(id)})
			sets = append(sets, []c.TagID{id})
		}
		out = append(out, group)
	}
	return out, sets
}
