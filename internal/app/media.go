package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// The medium filter (board 58): medium:<group> or medium:<tag> in the
// search, and the counts of the sidebar's Medium section.

// withoutTagFilters is a query without its filters of tags and media, nor
// its order: what "Tags in this view" and the Medium section count.
func withoutTagFilters(q c.Query) c.Query {
	q.AllTags, q.AnyTags, q.NoTags, q.TagSets, q.SuggestedTags = nil, nil, nil, nil, nil
	q.Media, q.NoMedia, q.MediaKinds, q.NoMediaKinds, q.Order = nil, nil, nil, nil, nil
	return q
}

// MediaInView counts the files a filter matches in each group of the medium
// filter and each of its tags, the filter's tags and media left out.
func (s *TagService) MediaInView(f api.Filter) ([]api.MediumInView, error) {
	ctx := context.Background()
	named, err := s.core.TagsByKey(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	out, sets := mediumGroups(named)
	q, _, found, err := s.core.FilterQuery(ctx, f)
	if err != nil || !found {
		return out, storeError(err, errFolderUnknown())
	}
	q, none, err := s.core.Sentences.ShownOnly(ctx, f, q)
	if err != nil || none {
		return out, storeError(err, errFolderUnknown())
	}
	q = withoutTagFilters(q)
	counts, err := s.core.Lib.CountMediaIn(ctx, q, sets)
	if err != nil {
		return nil, storeError(err, errFolderUnknown())
	}
	q.MediaKinds = []c.MediaKind{c.KindVideo}
	videos, err := s.core.Lib.CountQuery(ctx, q)
	if err != nil {
		return nil, storeError(err, errFolderUnknown())
	}
	out[len(out)-1].Count = videos
	next := 0
	for i := range out[:len(out)-1] {
		out[i].Count, next = counts[next], next+1
		for j := range out[i].Tags {
			out[i].Tags[j].Count, next = counts[next], next+1
		}
	}
	return out, nil
}

// mediumGroups is each group with its tags at 0, Video last with none, and
// the sets to count in the same order: a group, then each of its tags.
func mediumGroups(named browse.TagKeys) ([]api.MediumInView, [][]c.TagID) {
	out := make([]api.MediumInView, 0, len(search.MediumGroups)+1)
	var sets [][]c.TagID
	for _, g := range search.MediumGroups {
		ids := named.Group(g)
		group := api.MediumInView{Key: g.Key, Tags: make([]api.MediumTagInView, 0, len(ids))}
		sets = append(sets, ids)
		for _, id := range ids {
			group.Tags = append(group.Tags, api.MediumTagInView{Tag: int64(id)})
			sets = append(sets, []c.TagID{id})
		}
		out = append(out, group)
	}
	return append(out, api.MediumInView{Key: search.MediumVideo, Tags: []api.MediumTagInView{}}), sets
}
