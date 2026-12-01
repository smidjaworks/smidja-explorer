package libtest

import (
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The list of batches (design board 52): find, site, a span of starts,
// each order both ways round, pages, and the briefs a list counts.

// filesIn scans n files into a folder and reads them as from a site.
func filesIn(t *testing.T, l Store, dir, site string, n int) ([]c.FileID, c.DirID) {
	t.Helper()
	entries := []c.ScanEntry{}
	for i := range n {
		entries = append(entries, entry(string(rune('a'+i))+".png", 1, t0))
	}
	must(t, l.UpsertScan(ctx, p(dir), entries))
	d, err := l.DirByPath(ctx, p(dir))
	must(t, err)
	ids := query(t, l, c.Query{Dirs: []c.DirID{d.ID}, Order: oldestFirst})
	for _, id := range ids {
		read(t, l, id, "v1", site, "")
	}
	return ids, d.ID
}

// fourBatches saves four batches an hour apart and returns their IDs by
// start: a labelled Pixiv one in armor with 2 files, one of no site in
// faces with 1, a Twitter one in armor with 3, a labelled Pixiv one in
// faces with 1.
func fourBatches(t *testing.T, l Store) []c.BatchID {
	t.Helper()
	markLibrary(t, l, "/lib")
	armor, ad := filesIn(t, l, "/lib/armor", "pixiv", 5)
	faces, fd := filesIn(t, l, "/lib/faces", "", 2)
	at := func(h int) time.Time { return t0.Add(time.Duration(h) * time.Hour) }
	must(t, l.SaveBatches(ctx, nil, []c.BatchGroup{
		{Site: "pixiv", Dir: ad, StartedAt: at(1), Files: armor[0:2]},
		{Dir: fd, StartedAt: at(2), Files: faces[0:1]},
		{Site: "twitter", Dir: ad, StartedAt: at(3), Files: armor[2:5]},
		{Site: "pixiv", Dir: fd, StartedAt: at(4), Files: faces[1:2]},
	}))
	all, err := l.BatchList(ctx, c.BatchQuery{Ascending: true})
	must(t, err)
	ids := mapIDs(all)
	if len(ids) != 4 {
		t.Fatalf("batches %+v", all)
	}
	must(t, l.LabelBatch(ctx, 0, ids[0], "Ärmor refs"))
	must(t, l.LabelBatch(ctx, 0, ids[3], "Hands"))
	return ids
}

func mapIDs(bs []c.Batch) []c.BatchID {
	out := []c.BatchID{}
	for _, b := range bs {
		out = append(out, b.ID)
	}
	return out
}

func testBatchListsFindFilterAndSort(t *testing.T, l Store) {
	b := fourBatches(t, l)
	cases := []struct {
		name string
		q    c.BatchQuery
		want []c.BatchID
	}{
		{"newest first", c.BatchQuery{}, []c.BatchID{b[3], b[2], b[1], b[0]}},
		{"oldest first", c.BatchQuery{Order: c.BatchByDate, Ascending: true}, []c.BatchID{b[0], b[1], b[2], b[3]}},
		{"most files first", c.BatchQuery{Order: c.BatchByFiles}, []c.BatchID{b[2], b[0], b[3], b[1]}},
		{"by site", c.BatchQuery{Order: c.BatchBySite, Ascending: true}, []c.BatchID{b[0], b[3], b[2], b[1]}},
		{"by site the other way", c.BatchQuery{Order: c.BatchBySite}, []c.BatchID{b[2], b[3], b[0], b[1]}},
		{"by name", c.BatchQuery{Order: c.BatchByName, Ascending: true}, []c.BatchID{b[2], b[1], b[3], b[0]}},
		{"a label folded", c.BatchQuery{Find: "ärmor"}, []c.BatchID{b[0]}},
		{"the folder of a batch with no label", c.BatchQuery{Find: "armor"}, []c.BatchID{b[2]}},
		{"a site's name", c.BatchQuery{Find: "pix", FindSites: []string{"pixiv"}}, []c.BatchID{b[3], b[0]}},
		{"a site", c.BatchQuery{Site: "pixiv"}, []c.BatchID{b[3], b[0]}},
		{"no site", c.BatchQuery{Site: c.SiteUnknown}, []c.BatchID{b[1]}},
		{"a span", c.BatchQuery{From: t0.Add(2 * time.Hour), To: t0.Add(4 * time.Hour)}, []c.BatchID{b[2], b[1]}},
		{"a page", c.BatchQuery{Offset: 1, Limit: 2}, []c.BatchID{b[2], b[1]}},
	}
	for _, tc := range cases {
		got, err := l.BatchList(ctx, tc.q)
		must(t, err)
		if ids := mapIDs(got); !slices.Equal(ids, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, ids, tc.want)
		}
	}
	checkBriefs(t, l)
}

// checkBriefs: the briefs are the site and start of each batch picked.
func checkBriefs(t *testing.T, l Store) {
	t.Helper()
	briefs, err := l.BatchBriefs(ctx, c.BatchQuery{Site: "pixiv", Limit: 1})
	must(t, err)
	slices.SortFunc(briefs, func(a, b c.BatchBrief) int { return a.StartedAt.Compare(b.StartedAt) })
	want := []c.BatchBrief{{Site: "pixiv", StartedAt: t0.Add(time.Hour)}, {Site: "pixiv", StartedAt: t0.Add(4 * time.Hour)}}
	if len(briefs) != 2 || briefs[0].Site != want[0].Site || !briefs[0].StartedAt.Equal(want[0].StartedAt) ||
		!briefs[1].StartedAt.Equal(want[1].StartedAt) {
		t.Errorf("briefs %+v, want %+v", briefs, want)
	}
	all, err := l.BatchBriefs(ctx, c.BatchQuery{})
	must(t, err)
	if len(all) != 4 {
		t.Errorf("every brief: %+v", all)
	}
}
