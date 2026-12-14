package origins

import (
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// When starts at local midnight; a week on Monday, Sunday too.
func TestWhenFrom(t *testing.T) {
	t.Parallel()
	loc := time.FixedZone("here", 3600)
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, loc) }
	wed := time.Date(2026, 12, 2, 15, 4, 0, 0, loc)
	sun := time.Date(2026, 12, 6, 23, 0, 0, 0, loc)
	cases := []struct {
		when string
		now  time.Time
		want time.Time
	}{
		{api.WhenToday, wed, day(12, 2)},
		{api.WhenWeek, wed, day(11, 30)},
		{api.WhenWeek, sun, day(11, 30)},
		{api.WhenMonth, wed, day(12, 1)},
		{api.WhenYear, wed, day(1, 1)},
		{api.WhenAll, wed, time.Time{}},
		{"", wed, time.Time{}},
	}
	for _, tc := range cases {
		if got := whenFrom(tc.when, tc.now); !got.Equal(tc.want) {
			t.Errorf("%q on %v: %v, want %v", tc.when, tc.now, got, tc.want)
		}
	}
}

// Months count the batches by their local month, in the list's order.
func TestBatchMonths(t *testing.T) {
	t.Parallel()
	loc := time.FixedZone("here", 2*3600)
	at := func(m time.Month, d, h int) time.Time { return time.Date(2026, m, d, h, 0, 0, 0, time.UTC) }
	briefs := []c.BatchBrief{{StartedAt: at(10, 31, 23)}, {StartedAt: at(11, 2, 1)}, {StartedAt: at(10, 3, 1)}}
	nov := time.Date(2026, 11, 1, 0, 0, 0, 0, loc).UnixMilli()
	oct := time.Date(2026, 10, 1, 0, 0, 0, 0, loc).UnixMilli()
	got := batchMonths(briefs, false, loc)
	if len(got) != 2 || got[0] != (api.BatchMonth{StartMs: nov, Batches: 2}) || got[1] != (api.BatchMonth{StartMs: oct, Batches: 1}) {
		t.Errorf("newest first %+v", got)
	}
	if up := batchMonths(briefs, true, loc); len(up) != 2 || up[0].StartMs != oct {
		t.Errorf("oldest first %+v", up)
	}
}

// The tab's summary counts what the query picks and every batch by site;
// its rows are named as the sidebar's.
func TestSourceServiceBatchList(t *testing.T) {
	t.Parallel()
	ctx := tctx
	k := newRig(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	root := filepath.Join(t.TempDir(), "Refs")
	d, err := k.Lib.EnsureDir(ctx, root)
	must(t, err)
	must(t, k.Lib.SetLibrary(ctx, d.ID, true))
	entries := []c.ScanEntry{{Name: "a.png", Kind: c.KindImage, Size: 1}, {Name: "b.png", Kind: c.KindImage, Size: 1}}
	must(t, k.Lib.UpsertScan(ctx, root, entries))
	files, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}})
	must(t, err)
	started := time.Date(2025, 3, 4, 12, 0, 0, 0, time.Local)
	_, err = k.Lib.CreateBatch(ctx, c.Batch{Site: "pixiv", Dir: d.ID, StartedAt: started}, files[:1])
	must(t, err)
	_, err = k.Lib.CreateBatch(ctx, c.Batch{Dir: d.ID, StartedAt: started.Add(time.Hour)}, files[1:])
	must(t, err)

	svc := NewSourceService(k.Origins)
	sum, err := svc.BatchSummary(api.BatchListQuery{Find: "PIX"})
	must(t, err)
	month := time.Date(2025, 3, 1, 0, 0, 0, 0, time.Local).UnixMilli()
	if sum.Total != 1 || sum.All != 2 || len(sum.Months) != 1 || sum.Months[0] != (api.BatchMonth{StartMs: month, Batches: 1}) {
		t.Errorf("summary %+v", sum)
	}
	if len(sum.Sites) != 2 || sum.Sites[0].Name != "Pixiv" || sum.Sites[1].Site != api.SiteUnknown {
		t.Errorf("sites %+v", sum.Sites)
	}
	if flat, _ := svc.BatchSummary(api.BatchListQuery{Sort: api.BatchSortFiles}); len(flat.Months) != 0 || flat.Total != 2 {
		t.Errorf("sorted by files %+v", flat)
	}
	rows, err := svc.BatchList(api.BatchListQuery{Find: "refs"}, 0, 10)
	must(t, err)
	if len(rows) != 2 || rows[0].Place != "Refs" || rows[0].StartMs <= rows[1].StartMs {
		t.Errorf("rows %+v", rows)
	}
	if len(rows[0].Pictures) != 1 || rows[0].Pictures[0] != int64(files[1]) {
		t.Errorf("the small pictures %+v, want %d", rows[0].Pictures, files[1])
	}
}
