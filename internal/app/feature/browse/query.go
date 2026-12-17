package browse

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Listed is the files a query matches, with their dates when its first key is one.
func (k *Browser) Listed(ctx context.Context, q c.Query) (api.QueryResult, error) {
	if q.DateKey() == "" {
		found, err := k.Lib.QueryIDs(ctx, q)
		return api.QueryResult{IDs: conv.Plain(found)}, err
	}
	dated, err := k.Lib.QueryDated(ctx, q)
	ids, times := datedOut(dated)
	return api.QueryResult{IDs: ids, Times: times}, err
}

// datedOut is the files of a listing and their dates, apart, as the UI gets them.
func datedOut(dated []c.DatedFile) (ids, times []int64) {
	ids, times = make([]int64, len(dated)), make([]int64, len(dated))
	for i, d := range dated {
		ids[i], times[i] = int64(d.ID), base.Ms(d.At)
	}
	return ids, times
}

// toQuery is Filter with the core's types, showing hidden files, and
// those marked NSFW, when the settings say so. The expanded view is of a library folder, so it leaves
// out the excluded folders below it, as the library does.
func (k *Browser) toQuery(f api.Filter) c.Query {
	return c.Query{
		ShowHidden:    k.ShowsHidden(),
		Nsfw:          k.Nsfw(),
		AppFiles:      k.AppFiles.Load(),
		FoldSequences: k.FoldSeq.Load() && f.Collection == 0,
		FoldGroups:    k.FoldGroups.Load() && f.Collection == 0,
		Missing:       f.Missing,
		Text:          f.Text,
		Semantic:      f.Semantic,
		Dirs:          conv.Typed[c.DirID](f.Dirs),
		Recursive:     f.Recursive,
		InLibrary:     f.Recursive,
		AllTags:       conv.Typed[c.TagID](f.AllTags),
		AnyTags:       conv.Typed[c.TagID](f.AnyTags),
		NoTags:        conv.Typed[c.TagID](f.NoTags),
		TagStates:     names[c.TagState](f.TagStates),
		SuggestedTags: conv.Typed[c.TagID](f.SuggestedTags),
		NeedsReview:   f.NeedsReview,
		Kinds:         names[c.MediaKind](f.Kinds),
		Site:          f.Site,
		Batch:         c.BatchID(f.Batch),
		Collection:    c.CollectionID(f.Collection),
		SimilarTo:     c.FileID(f.SimilarTo),
		Order:         searchOrderIn(f.Order),
	}
}

// searchOrderIn is orderIn that keeps a leading "Best match" or "Your
// order", which only a query may have: a folder's order and the default
// never do.
func searchOrderIn(in []api.SortBy) []c.SortBy {
	if len(in) > 0 && (in[0].Key == api.SortMatch || in[0].Key == api.SortPosition) {
		return append([]c.SortBy{{Key: c.SortKey(in[0].Key), Ascending: in[0].Ascending}}, OrderIn(in[1:])...)
	}
	return OrderIn(in)
}
