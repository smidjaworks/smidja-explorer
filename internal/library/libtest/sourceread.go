package libtest

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// sourceTests are the tests of the reading of sources and the batches
// (ADR 0043); Run runs them with the rest.
var sourceTests = map[string]func(*testing.T, Store){
	"SourceReadReplacesWhatItFound":   testSourceReadReplacesWhatItFound,
	"SourceReadsAreVersionedAndReset": testSourceReadsAreVersionedAndReset,
	"SitesAreCounted":                 testSitesAreCounted,
	"SourcesGivenToAFileOutliveARead": testSourcesGivenToAFileOutliveARead,
	"ALinkGivenAndReadStaysGiven":     testALinkGivenAndReadStaysGiven,
	"AReadFillsAnAuthorNotKnown":      testAReadFillsAnAuthorNotKnown,
	"DerivedSourcesAreShared":         testDerivedSourcesAreShared,
	"BatchesAreSavedAndPaged":         testBatchesAreSavedAndPaged,
	"BatchPagesCountFilesOnDisk":      testBatchPagesCountFilesOnDisk,
	"BatchItemsReachWholeBatches":     testBatchItemsReachWholeBatches,
	"BatchListsFindFilterAndSort":     testBatchListsFindFilterAndSort,
	"BatchPicturesAreTheFirstFour":    testBatchPicturesAreTheFirstFour,
	"LabelledBatchesAreKept":          testLabelledBatchesAreKept,
	"OnlyLibraryFilesAreShown":        testOnlyLibraryFilesAreShown,
	"ALibraryFolderTakenOutHides":     testALibraryFolderTakenOutHides,
}

// markLibrary makes a folder a library folder.
func markLibrary(t *testing.T, l Store, path string) c.DirID {
	t.Helper()
	d, err := l.EnsureDir(ctx, p(path))
	testkit.Must(t, err)
	testkit.Must(t, l.SetLibrary(ctx, d.ID, true))
	return d.ID
}

// libraryView is what the sidebar shows: the site counts and the batches.
func libraryView(t *testing.T, l Store) ([]c.SiteCount, []c.Batch) {
	t.Helper()
	counts, err := l.SiteCounts(ctx, c.NsfwAll)
	testkit.Must(t, err)
	page, total, err := l.BatchPage(ctx, 0, -1, c.NsfwAll)
	testkit.Must(t, err)
	if total != len(page) {
		t.Errorf("total %d, page %d", total, len(page))
	}
	return counts, page
}

// Files outside the library folders, or in an excluded folder, are never
// counted, grouped or given a batch (ADR 0043).
func testOnlyLibraryFilesAreShown(t *testing.T, l Store) {
	inside, d := timed(t, l, "pixiv", 0, 1)
	testkit.Must(t, l.UpsertScan(ctx, p("/elsewhere"), []c.ScanEntry{entry("o.png", 1, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/t/skip"), []c.ScanEntry{entry("s.png", 1, t0)}))
	outside := scanOne(t, l, "/elsewhere", "o.png", 1, "")
	skipped := scanOne(t, l, "/lib/t/skip", "s.png", 1, "")
	read(t, l, outside, "v1", "pixiv", "")
	read(t, l, skipped, "v1", "pixiv", "")
	markLibrary(t, l, "/lib")
	sub, err := l.DirByPath(ctx, p("/lib/t/skip"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetExcluded(ctx, sub.ID, c.ExcludedBySetting))
	testkit.Must(t, l.SaveBatches(ctx, nil, []c.BatchGroup{group(0, d, inside...), group(0, 0, outside), group(0, sub.ID, skipped)}))

	counts, page := libraryView(t, l)
	if want := []c.SiteCount{{Site: "pixiv", Files: 2}}; !slices.Equal(counts, want) {
		t.Errorf("counts %+v", counts)
	}
	if len(page) != 1 || page[0].FileCount != 2 {
		t.Errorf("batches %+v", page)
	}
	items, err := l.BatchItems(ctx, time.Time{}, time.Time{})
	testkit.Must(t, err)
	if len(items) != 2 || items[0].File != inside[0] || items[1].File != inside[1] {
		t.Errorf("items %+v", items)
	}
	for _, f := range []c.FileID{outside, skipped} {
		if b := batchOf(t, l, f); b.ID != 0 {
			t.Errorf("file %d outside the library has batch %+v", f, b)
		}
	}
}

// A folder taken out of the library leaves the sites and batches at once;
// put back, it shows again with its labels.
func testALibraryFolderTakenOutHides(t *testing.T, l Store) {
	f, d := timed(t, l, "pixiv", 0, 1)
	root := markLibrary(t, l, "/lib")
	testkit.Must(t, l.SaveBatches(ctx, nil, []c.BatchGroup{group(0, d, f...)}))
	b := batchOf(t, l, f[0])
	testkit.Must(t, l.LabelBatch(ctx, 0, b.ID, "trip"))
	read(t, l, f[0], "v1", "pixiv", "https://www.pixiv.net/artworks/1")
	testkit.Same(t, "by site, in the library", query(t, l, c.Query{Site: "pixiv"}), f[:1])
	testkit.Must(t, l.SetLibrary(ctx, root, false))
	counts, page := libraryView(t, l)
	if len(counts) != 0 || len(page) != 0 || batchOf(t, l, f[0]).ID != 0 {
		t.Errorf("after taking it out: %+v %+v", counts, page)
	}
	testkit.Same(t, "by site, taken out", query(t, l, c.Query{Site: "pixiv"}), nil)
	testkit.Same(t, "by batch, taken out", query(t, l, c.Query{Batch: b.ID}), nil)
	// A grouping meanwhile does not touch what is outside.
	testkit.Must(t, l.SaveBatches(ctx, []c.BatchID{b.ID}, nil))
	testkit.Must(t, l.SetLibrary(ctx, root, true))
	counts, page = libraryView(t, l)
	if want := []c.SiteCount{{Site: "pixiv", Files: 2}}; !slices.Equal(counts, want) || len(page) != 1 || page[0].ID != b.ID || page[0].Label != "trip" || page[0].FileCount != 2 {
		t.Errorf("put back: %+v %+v", counts, page)
	}
	testkit.Same(t, "by batch, put back", query(t, l, c.Query{Batch: b.ID, Order: oldestFirst}), f)
}

// claimRow is one evidence row of a source producer.
func claimRow(producer string, site string) c.Evidence {
	payload, _ := json.Marshal(c.SourceClaim{Site: site, Confidence: 0.5})
	return c.Evidence{Producer: producer, Kind: c.EvidenceSource, Payload: payload}
}

// read saves a read of a file that settled on site, with one source when
// post is not empty.
func read(t *testing.T, l Store, file c.FileID, version, site, post string) {
	t.Helper()
	r := c.SourceRead{File: file, Version: version, Site: site, Confidence: 0.9}
	if post != "" {
		r.Sources = []c.Source{{Site: site, PostURL: post}}
	}
	testkit.Must(t, l.SaveSourceRead(ctx, r))
}

// producersOf are the producers of a file's evidence, sorted.
func producersOf(t *testing.T, l Store, file c.FileID) []string {
	t.Helper()
	ev, err := l.EvidenceFor(ctx, file)
	testkit.Must(t, err)
	out := []string{}
	for _, e := range ev {
		out = append(out, e.Producer)
	}
	slices.Sort(out)
	return out
}

func testSourceReadReplacesWhatItFound(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	markLibrary(t, l, "/lib")
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{{File: a, Producer: c.ProducerManual, Kind: c.EvidenceRawTags, Payload: []byte("[]")}}))
	fetched, err := l.PutSource(ctx, c.Source{Site: "pixiv", PostURL: "https://p.test/1", FetchedAt: t0})
	testkit.Must(t, err)
	testkit.Must(t, l.LinkSource(ctx, a, fetched))
	o := c.Origin{Zone: 3, HostURL: "https://i.pximg.net/1_p0.png", ReferrerURL: "https://www.pixiv.net/artworks/1"}
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{
		File: a, Version: "v1", Origin: o, HasOrigin: true, Site: "pixiv", Confidence: 0.97,
		Sources:  []c.Source{{Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/1", Author: "x"}},
		Evidence: []c.Evidence{claimRow(c.ProducerOrigin, "pixiv"), claimRow(c.ProducerFilename, "pixiv")},
	}))
	if got, ok, _ := l.OriginOf(ctx, a); !ok || got != o {
		t.Errorf("origin %+v %v", got, ok)
	}
	if s, ok, _ := l.SiteOf(ctx, a); !ok || s.Site != "pixiv" || s.Confidence != 0.97 || s.Version != "v1" || s.ReadAt.IsZero() {
		t.Errorf("site %+v %v", s, ok)
	}
	if got := producersOf(t, l, a); !slices.Equal(got, []string{c.ProducerFilename, c.ProducerManual, c.ProducerOrigin}) {
		t.Errorf("evidence %v", got)
	}
	if src, _ := l.SourcesOf(ctx, a); len(src) != 2 || src[1].Author != "x" {
		t.Errorf("sources %+v", src)
	}
	testkit.Same(t, "by site", query(t, l, c.Query{Site: "pixiv"}), []c.FileID{a})

	// Read again with nothing found: the origin, the derived source and the
	// read's evidence go; the owner's evidence and the fetched source stay.
	read(t, l, a, "v1", "", "")
	if _, ok, _ := l.OriginOf(ctx, a); ok {
		t.Error("the origin stayed")
	}
	if got := producersOf(t, l, a); !slices.Equal(got, []string{c.ProducerManual}) {
		t.Errorf("evidence %v", got)
	}
	if src, _ := l.SourcesOf(ctx, a); len(src) != 1 || src[0].ID != fetched {
		t.Errorf("sources %+v", src)
	}
	testkit.Same(t, "not known", query(t, l, c.Query{Site: c.SiteUnknown}), []c.FileID{a})
	if err := l.SaveSourceRead(ctx, c.SourceRead{File: 9999, Version: "v1"}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

// What an import brought and what a removed copy had is on no disk any
// more: a read that finds nothing leaves it, and takes back only what an
// earlier read of the same file found.
func testSourcesGivenToAFileOutliveARead(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	imported, kept := scanOne(t, l, "/lib", "a.png", 10, "m0"), scanOne(t, l, "/lib", "b.png", 10, "m1")
	removed := scanOne(t, l, "/lib", "c.png", 10, "m1")
	origin := c.Origin{Zone: 3, HostURL: "https://i.pximg.net/1.png"}
	_, err := l.ImportFiles(ctx, 0, []c.ImportFile{{
		File: imported, Origin: &origin, Sources: []c.Source{{Site: "pixiv", PostURL: "https://pixiv.net/1", Author: "x"}},
	}})
	testkit.Must(t, err)
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{
		File: removed, Version: "v1", Origin: origin, HasOrigin: true, Site: "pixiv", Confidence: 0.9,
		Sources: []c.Source{{Site: "pixiv", PostURL: "https://pixiv.net/2"}},
	}))
	read(t, l, kept, "v1", "x", "https://x.com/a/status/1")
	testkit.Must(t, l.MergeDuplicate(ctx, 0, removed, kept))

	for range 2 { // each read replaces only the one before it
		read(t, l, imported, "v2", "", "")
		read(t, l, kept, "v2", "", "")
	}
	for file, post := range map[c.FileID]string{imported: "https://pixiv.net/1", kept: "https://pixiv.net/2"} {
		if got, err := l.SourcesOf(ctx, file); err != nil || len(got) != 1 || got[0].PostURL != post {
			t.Errorf("sources of %d after its reads: %+v, %v; want %s alone", file, got, err, post)
		}
		if got, ok, err := l.OriginOf(ctx, file); err != nil || !ok || got != origin {
			t.Errorf("origin of %d after its reads: %+v %v %v", file, got, ok, err)
		}
	}
}

// A post a read links and an import or a removed copy names too was given:
// it stays once a read no longer finds it, whichever came first.
func testALinkGivenAndReadStaysGiven(t *testing.T, l Store) {
	const post = "https://pixiv.net/1"
	given := []c.ImportFile{{Sources: []c.Source{{Site: "pixiv", PostURL: post}}}}
	first, later := scanOne(t, l, "/lib", "a.png", 10, "m1"), scanOne(t, l, "/lib", "b.png", 10, "m2")
	kept, removed := scanOne(t, l, "/lib", "c.png", 10, "m3"), scanOne(t, l, "/lib", "d.png", 10, "m3")
	importFor := func(file c.FileID) {
		given[0].File = file
		_, err := l.ImportFiles(ctx, 0, given)
		testkit.Must(t, err)
	}
	importFor(first)
	for _, f := range []c.FileID{first, later, kept, removed} {
		read(t, l, f, "v1", "pixiv", post)
	}
	importFor(later)
	testkit.Must(t, l.MergeDuplicate(ctx, 0, removed, kept))
	for name, f := range map[string]c.FileID{"given first": first, "read first": later, "both copies": kept} {
		read(t, l, f, "v2", "", "")
		if got, err := l.SourcesOf(ctx, f); err != nil || len(got) != 1 {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}

// A post first read without an author takes the one a later read names; a
// name it has, and a post fetched from its site, stay as they are.
func testAReadFillsAnAuthorNotKnown(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	by := func(file c.FileID, version, post, author string) string {
		t.Helper()
		testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{
			File: file, Version: version, Site: "pixiv", Confidence: 0.9,
			Sources: []c.Source{{Site: "pixiv", PostURL: post, Author: author}},
		}))
		got, err := l.SourcesOf(ctx, file)
		testkit.Must(t, err)
		if len(got) != 1 {
			t.Fatalf("sources %+v", got)
		}
		return got[0].Author
	}
	const post, fetched = "https://pixiv.net/1", "https://pixiv.net/2"
	testkit.Same(t, "none known", by(a, "v1", post, ""), "")
	testkit.Same(t, "named by a later read", by(a, "v2", post, "painter"), "painter")
	testkit.Same(t, "another name", by(b, "v1", post, "other"), "painter")
	testkit.Same(t, "no name", by(b, "v2", post, ""), "painter")
	_, err := l.PutSource(ctx, c.Source{Site: "pixiv", PostURL: fetched, FetchedAt: t0})
	testkit.Must(t, err)
	testkit.Same(t, "a post fetched", by(b, "v3", fetched, "other"), "")
}

func testSourceReadsAreVersionedAndReset(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	all := []c.FileID{a, b, cc}
	unread := func(version string) []c.FileID {
		got, err := l.SourcesUnread(ctx, version, all)
		testkit.Must(t, err)
		return got
	}
	testkit.Same(t, "none read", unread("v1"), all)
	read(t, l, a, "v1", "pixiv", "")
	read(t, l, cc, "v1", "", "")
	testkit.Same(t, "two read", unread("v1"), []c.FileID{b})
	testkit.Same(t, "another version", unread("v2"), all)
	testkit.Must(t, l.ResetSourceReads(ctx, []c.FileID{a, b}))
	testkit.Same(t, "after a reset", unread("v1"), []c.FileID{a, b})
	if s, ok, _ := l.SiteOf(ctx, a); !ok || s.Site != "pixiv" || s.Version != "" {
		t.Errorf("a reset keeps the site: %+v %v", s, ok)
	}
	if _, ok, _ := l.SiteOf(ctx, b); ok {
		t.Error("a file never read has a site")
	}
	sites, err := l.SitesOf(ctx, []c.FileID{a, b, cc, 9999})
	testkit.Must(t, err)
	if len(sites) != 2 || sites[a].Site != "pixiv" || sites[a].Version != "" || sites[cc].Version != "v1" {
		t.Errorf("sites of several files: %+v; want a (pixiv) and c, not b nor an unknown file", sites)
	}
	if one, _, _ := l.SiteOf(ctx, cc); one != sites[cc] {
		t.Errorf("SitesOf says %+v, SiteOf %+v", sites[cc], one)
	}
}

func testSitesAreCounted(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	a, b, cc := fill(t, l)
	read(t, l, a, "v1", "pixiv", "https://www.pixiv.net/artworks/1")
	read(t, l, b, "v1", "pixiv", "https://www.pixiv.net/artworks/2")
	read(t, l, cc, "v1", "", "")
	counts, err := l.SiteCounts(ctx, c.NsfwAll)
	testkit.Must(t, err)
	if want := []c.SiteCount{{Site: "", Files: 1}, {Site: "pixiv", Files: 2}}; !slices.Equal(counts, want) {
		t.Errorf("counts %+v", counts)
	}
	gone(t, l, b)
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{cc}, t0))
	counts, err = l.SiteCounts(ctx, c.NsfwAll)
	testkit.Must(t, err)
	if want := []c.SiteCount{{Site: "pixiv", Files: 1}}; !slices.Equal(counts, want) {
		t.Errorf("counts without the missing and deleted %+v", counts)
	}
}

func testDerivedSourcesAreShared(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	markLibrary(t, l, "/lib")
	post := "https://www.pixiv.net/artworks/9"
	read(t, l, a, "v1", "pixiv", post)
	read(t, l, b, "v1", "pixiv", post)
	sa, _ := l.SourcesOf(ctx, a)
	sb, _ := l.SourcesOf(ctx, b)
	if len(sa) != 1 || len(sb) != 1 || sa[0].ID != sb[0].ID {
		t.Fatalf("a post is stored once: %+v %+v", sa, sb)
	}
	read(t, l, a, "v1", "", "")
	if sb, _ = l.SourcesOf(ctx, b); len(sb) != 1 || sb[0].PostURL != post {
		t.Errorf("a source another file links stays: %+v", sb)
	}
	testkit.Same(t, "by site", query(t, l, c.Query{Site: "pixiv"}), []c.FileID{b})
}

// timed lists files in /lib/t created at the given minutes after t0, reads
// them with site, and returns their IDs and the folder.
func timed(t *testing.T, l Store, site string, minutes ...int) ([]c.FileID, c.DirID) {
	t.Helper()
	entries := []c.ScanEntry{}
	for i, m := range minutes {
		entries = append(entries, entry(string(rune('a'+i))+".png", 1, t0.Add(time.Duration(m)*time.Minute)))
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/t"), entries))
	d, err := l.DirByPath(ctx, p("/lib/t"))
	testkit.Must(t, err)
	ids := query(t, l, c.Query{Dirs: []c.DirID{d.ID}, Order: oldestFirst})
	for _, id := range ids {
		read(t, l, id, "v1", site, "")
	}
	return ids, d.ID
}

// group is a batch group of files from the first to the last.
func group(id c.BatchID, dir c.DirID, files ...c.FileID) c.BatchGroup {
	return c.BatchGroup{ID: id, Site: "pixiv", Dir: dir, StartedAt: t0, EndedAt: t0.Add(time.Minute), Files: files}
}

// batchOf is the batch a file is in, 0 for none.
func batchOf(t *testing.T, l Store, f c.FileID) c.Batch {
	t.Helper()
	b, ok, err := l.BatchOf(ctx, f, c.NsfwAll)
	testkit.Must(t, err)
	if !ok {
		return c.Batch{}
	}
	return b
}

func testBatchesAreSavedAndPaged(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	f, d := timed(t, l, "pixiv", 0, 1, 30)
	testkit.Must(t, l.SaveBatches(ctx, nil, []c.BatchGroup{group(0, d, f[0], f[1]), {Site: "pixiv", Dir: d, StartedAt: t0.Add(30 * time.Minute), Files: []c.FileID{f[2]}}}))
	page, total, err := l.BatchPage(ctx, 0, 10, c.NsfwAll)
	testkit.Must(t, err)
	if total != 2 || len(page) != 2 || page[0].FileCount != 1 || page[1].FileCount != 2 || page[1].Dir != d || page[1].Site != "pixiv" {
		t.Fatalf("page %+v, total %d", page, total)
	}
	if !page[1].StartedAt.Equal(t0) || !page[1].EndedAt.Equal(t0.Add(time.Minute)) {
		t.Errorf("times %+v", page[1])
	}
	if part, total, _ := l.BatchPage(ctx, 1, 1, c.NsfwAll); total != 2 || len(part) != 1 || part[0].ID != page[1].ID {
		t.Errorf("second page %+v", part)
	}
	if b := batchOf(t, l, f[0]); b.ID != page[1].ID {
		t.Errorf("batch of the first %+v", b)
	}
	if b, ok, err := l.Batch(ctx, page[1].ID, c.NsfwAll); err != nil || !ok || b != page[1] {
		t.Errorf("batch by ID %+v, %v, %v; want %+v", b, ok, err, page[1])
	}
	if _, ok, err := l.Batch(ctx, 9999, c.NsfwAll); err != nil || ok {
		t.Errorf("an unknown batch by ID: %v, %v", ok, err)
	}
	testkit.Same(t, "by batch", query(t, l, c.Query{Batch: page[1].ID, Order: oldestFirst}), f[:2])
	a := scanOne(t, l, "/lib/other", "a.png", 1, "")
	if b := batchOf(t, l, a); b.ID != 0 {
		t.Errorf("a file in none: %+v", b)
	}
	if err := l.LabelBatch(ctx, 0, 9999, "x"); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown batch: %v", err)
	}
}

// A page of batches counts each batch's files on disk, not deleted; a
// batch left with none is not listed or counted, and the pages newest
// first add up to the total.
func testBatchPagesCountFilesOnDisk(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	f, d := timed(t, l, "pixiv", 0, 1, 2, 3, 4)
	at := func(m int) time.Time { return t0.Add(time.Duration(m) * time.Hour) }
	groups := []c.BatchGroup{
		{Site: "pixiv", Dir: d, StartedAt: at(1), Files: f[0:2]},
		{Site: "pixiv", Dir: d, StartedAt: at(2), Files: f[2:3]},
		{Site: "pixiv", Dir: d, StartedAt: at(3), Files: f[3:5]},
	}
	testkit.Must(t, l.SaveBatches(ctx, nil, groups))
	testkit.Must(t, l.MarkMissing(ctx, f[0:1]))
	testkit.Must(t, l.MarkDeleted(ctx, f[2:3], t0))
	testkit.Must(t, l.MarkMissing(ctx, f[4:5]))
	page, total, err := l.BatchPage(ctx, 0, 10, c.NsfwAll)
	testkit.Must(t, err)
	if total != 2 || len(page) != 2 || page[0].FileCount != 1 || page[1].FileCount != 1 || !page[0].StartedAt.Equal(at(3)) || !page[1].StartedAt.Equal(at(1)) {
		t.Fatalf("page %+v, total %d", page, total)
	}
	first, total, err := l.BatchPage(ctx, 0, 1, c.NsfwAll)
	testkit.Must(t, err)
	rest, _, err := l.BatchPage(ctx, 1, 1, c.NsfwAll)
	testkit.Must(t, err)
	if total != 2 || len(first) != 1 || len(rest) != 1 || first[0] != page[0] || rest[0] != page[1] {
		t.Errorf("pages of one: %+v, %+v, total %d", first, rest, total)
	}
	if b, ok, err := l.Batch(ctx, page[1].ID, c.NsfwAll); err != nil || !ok || b.FileCount != 1 {
		t.Errorf("batch by ID %+v, %v, %v", b, ok, err)
	}
}

func testBatchItemsReachWholeBatches(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	f, d := timed(t, l, "pixiv", 0, 5, 40)
	items, err := l.BatchItems(ctx, time.Time{}, time.Time{})
	testkit.Must(t, err)
	if len(items) != 3 || items[0].File != f[0] || items[2].File != f[2] || items[0].Site != "pixiv" || items[0].Dir != d || items[0].Batch != 0 {
		t.Fatalf("items %+v", items)
	}
	testkit.Must(t, l.SaveBatches(ctx, nil, []c.BatchGroup{group(0, d, f[0], f[1]), group(0, d, f[2])}))
	items, err = l.BatchItems(ctx, t0.Add(4*time.Minute), t0.Add(6*time.Minute))
	testkit.Must(t, err)
	if len(items) != 2 || items[0].File != f[0] || items[1].File != f[1] || items[0].Batch == 0 {
		t.Errorf("a window reaches its whole batch: %+v", items)
	}
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{f[1]}, t0))
	if items, _ = l.BatchItems(ctx, time.Time{}, time.Time{}); len(items) != 2 {
		t.Errorf("a deleted file: %+v", items)
	}
}

func testLabelledBatchesAreKept(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	f, d := timed(t, l, "pixiv", 0, 1, 2)
	testkit.Must(t, l.SaveBatches(ctx, nil, []c.BatchGroup{group(0, d, f[0], f[1]), group(0, d, f[2])}))
	one, two := batchOf(t, l, f[0]).ID, batchOf(t, l, f[2]).ID
	testkit.Must(t, l.LabelBatch(ctx, 0, one, "trip"))
	items, _ := l.BatchItems(ctx, time.Time{}, time.Time{})
	if !items[0].Labelled || items[2].Labelled {
		t.Errorf("items %+v", items)
	}
	// A grouping that would merge them leaves the labelled batch as it is.
	testkit.Must(t, l.SaveBatches(ctx, []c.BatchID{one, two}, []c.BatchGroup{group(one, d, f...)}))
	if b := batchOf(t, l, f[0]); b.ID != one || b.FileCount != 2 || b.Label != "trip" {
		t.Errorf("the labelled batch %+v", b)
	}
	moved := batchOf(t, l, f[2])
	if moved.ID == 0 || moved.ID == one || moved.FileCount != 1 {
		t.Errorf("the other file %+v", moved)
	}
	if _, total, _ := l.BatchPage(ctx, 0, -1, c.NsfwAll); total != 2 {
		t.Errorf("%d batches", total)
	}
	// A batch the grouping keeps keeps its ID; one it does not is deleted.
	testkit.Must(t, l.SaveBatches(ctx, []c.BatchID{moved.ID}, []c.BatchGroup{group(moved.ID, d, f[2])}))
	if b := batchOf(t, l, f[2]); b.ID != moved.ID {
		t.Errorf("kept %+v", b)
	}
	testkit.Must(t, l.LabelBatch(ctx, 0, one, ""))
	testkit.Must(t, l.SaveBatches(ctx, []c.BatchID{one, moved.ID}, []c.BatchGroup{group(one, d, f...)}))
	page, total, _ := l.BatchPage(ctx, 0, -1, c.NsfwAll)
	if total != 1 || page[0].ID != one || page[0].FileCount != 3 {
		t.Errorf("merged once the label went: %+v", page)
	}
}
