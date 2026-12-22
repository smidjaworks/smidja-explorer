package origins

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/sites"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The Batches tab (design board 52): the batches of the library folders
// found, filtered and sorted in Go, counted once per query and read in
// pages, so 6,000 or 60,000 batches cost the same to show.

// batchOrders are the sorts of the tab; any other is by date.
var batchOrders = map[string]c.BatchOrder{
	api.BatchSortDate:  c.BatchByDate,
	api.BatchSortSite:  c.BatchBySite,
	api.BatchSortFiles: c.BatchByFiles,
	api.BatchSortName:  c.BatchByName,
}

func (s *SourceService) BatchSummary(q api.BatchListQuery) (api.BatchSummary, error) {
	ctx := context.Background()
	bq := s.o.batchQuery(q, time.Now())
	picked, err := s.o.Lib.BatchBriefs(ctx, bq)
	if err != nil {
		return api.BatchSummary{}, apierr.Store(err, apierr.NotBuilt())
	}
	every := picked
	if bq.Find != "" || bq.Site != "" || !bq.From.IsZero() {
		if every, err = s.o.Lib.BatchBriefs(ctx, c.BatchQuery{Nsfw: bq.Nsfw}); err != nil {
			return api.BatchSummary{}, apierr.Store(err, apierr.NotBuilt())
		}
	}
	out := api.BatchSummary{Total: len(picked), All: len(every), Sites: batchSites(every), Months: []api.BatchMonth{}}
	if bq.Order == c.BatchByDate {
		out.Months = batchMonths(picked, q.Ascending, time.Local)
	}
	return out, nil
}

func (s *SourceService) BatchList(q api.BatchListQuery, offset, limit int) ([]api.Batch, error) {
	ctx := context.Background()
	bq := s.o.batchQuery(q, time.Now())
	bq.Offset, bq.Limit = offset, conv.Limit(limit, maxBatchPage, maxBatchPage)
	page, err := s.o.Lib.BatchList(ctx, bq)
	if err != nil {
		return nil, apierr.Store(err, apierr.NotBuilt())
	}
	pictures, err := s.o.Lib.BatchPictures(ctx, conv.Map(page, func(b c.Batch) c.BatchID { return b.ID }), api.BatchPictures, bq.Nsfw)
	if err != nil {
		return nil, apierr.Store(err, apierr.NotBuilt())
	}
	places := s.o.NewPlaces(ctx)
	return conv.Map(page, func(b c.Batch) api.Batch {
			dto := s.o.batchDTO(ctx, b, places)
			dto.Pictures = conv.Plain(pictures[b.ID])
			return dto
		}),

		nil
}

// batchQuery is the tab's query over the files shown (ADR 0079).
func (k *Origins) batchQuery(q api.BatchListQuery, now time.Time) c.BatchQuery {
	bq := batchQuery(q, now)
	bq.Nsfw = k.Nsfw()
	return bq
}

// batchQuery is the store's query for the tab's: the find folded and the
// sites it names, When as the start it is from.
func batchQuery(q api.BatchListQuery, now time.Time) c.BatchQuery {
	find := tagkey.Fold(strings.TrimSpace(q.Find))
	order, ok := batchOrders[q.Sort]
	if !ok {
		order = c.BatchByDate
	}
	return c.BatchQuery{
		Find: find, FindSites: sitesNamed(find), Site: q.Site, From: whenFrom(q.When, now),
		Order: order, Ascending: q.Ascending,
	}
}

// sitesNamed are the sites of the list whose names hold the find, folded.
func sitesNamed(find string) []string {
	if find == "" {
		return nil
	}
	out := []string{}
	for _, site := range sites.All() {
		if strings.Contains(tagkey.Fold(site.Name), find) {
			out = append(out, site.ID)
		}
	}
	return out
}

// whenFrom is the first moment of a When, in now's time zone: the start
// of today, of the week from Monday, of the month, of the year; zero for
// WhenAll and anything else.
func whenFrom(when string, now time.Time) time.Time {
	y, m, d := now.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	switch when {
	case api.WhenToday:
		return day
	case api.WhenWeek:
		return day.AddDate(0, 0, -(int(now.Weekday())+6)%7)
	case api.WhenMonth:
		return time.Date(y, m, 1, 0, 0, 0, 0, now.Location())
	case api.WhenYear:
		return time.Date(y, 1, 1, 0, 0, 0, 0, now.Location())
	default:
		return time.Time{}
	}
}

// batchMonths counts the batches by the month they start in, in loc,
// newest month first, or oldest first when ascending.
func batchMonths(briefs []c.BatchBrief, ascending bool, loc *time.Location) []api.BatchMonth {
	counts := map[int64]int{}
	for _, b := range briefs {
		y, m, _ := b.StartedAt.In(loc).Date()
		counts[time.Date(y, m, 1, 0, 0, 0, 0, loc).UnixMilli()]++
	}
	out := make([]api.BatchMonth, 0, len(counts))
	for start, n := range counts {
		out = append(out, api.BatchMonth{StartMs: start, Batches: n})
	}
	slices.SortFunc(out, func(a, b api.BatchMonth) int {
		if ascending {
			return cmp.Compare(a.StartMs, b.StartMs)
		}
		return cmp.Compare(b.StartMs, a.StartMs)
	})
	return out
}

// batchSites counts the batches by site, in the order of the site list,
// then those with none; a site with none, or not in the list, is left out.
func batchSites(briefs []c.BatchBrief) []api.BatchSiteCount {
	counts := map[string]int{}
	for _, b := range briefs {
		counts[b.Site]++
	}
	out := []api.BatchSiteCount{}
	for _, site := range sites.All() {
		if n := counts[site.ID]; n > 0 {
			out = append(out, api.BatchSiteCount{Site: site.ID, Name: site.Name, Batches: n})
		}
	}
	if n := counts[""]; n > 0 {
		out = append(out, api.BatchSiteCount{Site: api.SiteUnknown, Batches: n})
	}
	return out
}
