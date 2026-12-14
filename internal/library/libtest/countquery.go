package libtest

import (
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The counts within a query: each is what the list it stands for has,
// without listing it.

var countQueryTests = map[string]func(*testing.T, Store){
	"CountsWithinAQueryAreTheListsCounted":     testCountsWithinAQueryAreTheListsCounted,
	"MissingInTheLibraryLeavesBrowsedFilesOut": testMissingInTheLibraryLeavesBrowsedFilesOut,
}

// CountQuery is len of QueryIDs, CountPalettesIn len of Palettes over them
// and CountFilesWithEvidenceIn len of FilesWithEvidence over them, for
// every query: places, kinds, hidden files, a missing and a deleted one.
func testCountsWithinAQueryAreTheListsCounted(t *testing.T, l Store) {
	root := libraryDir(t, l, "/lib")
	a := coloured(t, l, "a.png", pal(t, "#ff0000", 1000))
	b := hashed(t, l, "/lib", "b.png", 10, "", 0)
	sub := hashed(t, l, "/lib/sub", "c.png", 10, "", 0)
	testkit.Must(t, l.SetPalette(ctx, sub, pal(t)))
	gone := coloured(t, l, "gone.png", pal(t, "#0000ff", 1000))
	away := coloured(t, l, "away.png", pal(t, "#00ff00", 1000))
	hidden := entry("h.png", 5, t0)
	hidden.Hidden = true
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/sub"), []c.ScanEntry{entry("c.png", 10, t0), hidden, entry("notes.txt", 3, t0)}))
	all := query(t, l, c.Query{WholeLibrary: true, ShowHidden: true})
	for _, f := range all {
		if f != b {
			testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{caption(f, "florence"), caption(f, "florence")}))
		}
	}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{caption(b, "other")}))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{gone}, t0))
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{away}))
	queries := []c.Query{
		{WholeLibrary: true},
		{WholeLibrary: true, ShowHidden: true},
		{WholeLibrary: true, Kinds: []c.MediaKind{c.KindImage}},
		{Dirs: []c.DirID{root.ID}, Recursive: true, InLibrary: true},
		{Dirs: []c.DirID{root.ID}},
		{Only: []c.FileID{a, sub, gone}},
		{Missing: true},
		{Colours: []c.ColourTerm{{Lab: lab(t, "#ff0000")}}},
	}
	for _, q := range queries {
		countsAreTheLists(t, l, q)
	}
	whole := c.Query{WholeLibrary: true}
	if n, err := l.CountPalettesIn(ctx, whole); err != nil || n != 2 {
		t.Errorf("palettes in the library: %d, %v, want 2 (a and c)", n, err)
	}
	if n, err := l.CountFilesWithEvidenceIn(ctx, c.ProducerCaptioner, "florence", whole); err != nil || n != 3 {
		t.Errorf("described in the library: %d, %v, want 3 (a, c and notes)", n, err)
	}
}

// countsAreTheLists holds the three counts of q to the lists.
func countsAreTheLists(t *testing.T, l Store, q c.Query) {
	t.Helper()
	ids := query(t, l, q)
	if n, err := l.CountQuery(ctx, q); err != nil || n != len(ids) {
		t.Errorf("%+v: CountQuery %d, %v; QueryIDs has %d", q, n, err, len(ids))
	}
	palettes, err := l.Palettes(ctx, ids)
	testkit.Must(t, err)
	if n, err := l.CountPalettesIn(ctx, q); err != nil || n != len(palettes) {
		t.Errorf("%+v: CountPalettesIn %d, %v; Palettes has %d", q, n, err, len(palettes))
	}
	for _, model := range []string{"florence", "other", "none"} {
		with, err := l.FilesWithEvidence(ctx, c.ProducerCaptioner, model, ids)
		testkit.Must(t, err)
		if n, err := l.CountFilesWithEvidenceIn(ctx, c.ProducerCaptioner, model, q); err != nil || n != len(with) {
			t.Errorf("%+v, %s: CountFilesWithEvidenceIn %d, %v; FilesWithEvidence has %d", q, model, n, err, len(with))
		}
	}
}

// caption is a description of the file by the model.
func caption(file c.FileID, model string) c.Evidence {
	return c.Evidence{File: file, Producer: c.ProducerCaptioner, Model: model, Kind: c.EvidenceCaption, Payload: []byte(`{"text":"a picture"}`)}
}

// Missing with WholeLibrary lists the missing files of the library folders
// only: a folder outside them that was browsed has rows too, and a file
// gone from it is marked missing, but it is not the library's to list.
func testMissingInTheLibraryLeavesBrowsedFilesOut(t *testing.T, l Store) {
	libraryDir(t, l, "/lib")
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/sub"), []c.ScanEntry{entry("in.png", 1, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/elsewhere"), []c.ScanEntry{entry("out.png", 2, t0)}))
	inside := query(t, l, c.Query{WholeLibrary: true})
	all := query(t, l, c.Query{})
	testkit.Must(t, l.MarkMissing(ctx, all))
	testkit.Same(t, "missing in the library", query(t, l, c.Query{Missing: true, WholeLibrary: true}), inside)
	if got := query(t, l, c.Query{Missing: true}); len(got) != 2 {
		t.Errorf("missing anywhere: %v, want both", got)
	}
	countsAreTheLists(t, l, c.Query{Missing: true, WholeLibrary: true})
}
