package libtest

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

var (
	ctx = context.Background()
	t0  = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
)

func p(s string) string { return filepath.FromSlash(s) }

func entry(name string, size int64, created time.Time) c.ScanEntry {
	return c.ScanEntry{Name: name, Kind: c.KindImage, Size: size, CreatedAt: created, ModifiedAt: created}
}

// fill makes /lib/a with a.png, b.png and /lib/a/deep with c.png, created in
// that order, and returns their IDs.
func fill(t *testing.T, l Store) (a, b, cc c.FileID) {
	t.Helper()
	must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{
		entry("a.png", 30, t0),
		entry("b.png", 10, t0.Add(time.Hour)),
	}))
	must(t, l.UpsertScan(ctx, p("/lib/a/deep"), []c.ScanEntry{entry("c.png", 20, t0.Add(2*time.Hour))}))
	ids := query(t, l, c.Query{Ascending: true})
	if len(ids) != 3 {
		t.Fatalf("want 3 files, got %v", ids)
	}
	return ids[0], ids[1], ids[2]
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func query(t *testing.T, l Store, q c.Query) []c.FileID {
	t.Helper()
	ids, err := l.QueryIDs(ctx, q)
	must(t, err)
	return ids
}

func same(t *testing.T, what string, got, want []c.FileID) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func testDirsAndLibraryFlag(t *testing.T, l Store) {
	deep, err := l.EnsureDir(ctx, p("/lib/a/deep"))
	must(t, err)
	again, _ := l.EnsureDir(ctx, p("/LIB/A/deep"))
	if again.ID != deep.ID {
		t.Errorf("a path that differs only by case made a second folder")
	}
	a, _ := l.EnsureDir(ctx, p("/lib/a"))
	if deep.Parent != a.ID {
		t.Errorf("deep's parent is %d, want %d", deep.Parent, a.ID)
	}
	must(t, l.SetLibrary(ctx, a.ID, true))
	deep, _ = l.Dir(ctx, deep.ID)
	lib, _ := l.EnsureDir(ctx, p("/lib"))
	if !deep.Library || lib.Library {
		t.Errorf("library flag: below=%v above=%v, want true and false", deep.Library, lib.Library)
	}
	kids, _ := l.ChildDirs(ctx, a.ID)
	if len(kids) != 1 || kids[0].ID != deep.ID {
		t.Errorf("children of a: %+v", kids)
	}
}

func testLibraryDirsAreTheMarkedFoldersOnly(t *testing.T, l Store) {
	if got, err := l.LibraryDirs(ctx); err != nil || len(got) != 0 {
		t.Fatalf("an empty store lists %v, %v", got, err)
	}
	_, err := l.EnsureDir(ctx, p("/lib/b/deep"))
	must(t, err)
	a, _ := l.EnsureDir(ctx, p("/lib/a"))
	b, _ := l.EnsureDir(ctx, p("/lib/b"))
	must(t, l.SetLibrary(ctx, b.ID, true))
	must(t, l.SetLibrary(ctx, a.ID, true))
	got, err := l.LibraryDirs(ctx)
	must(t, err)
	if len(got) != 2 || got[0].ID != a.ID || got[1].ID != b.ID || !got[0].Library {
		t.Errorf("marked folders, by path: %+v", got)
	}
	must(t, l.SetLibrary(ctx, a.ID, false))
	if got, _ := l.LibraryDirs(ctx); len(got) != 1 || got[0].ID != b.ID {
		t.Errorf("after unmarking a: %+v", got)
	}
}

func testMarkDirsMissingTakesEverythingBelow(t *testing.T, l Store) {
	_, _, _ = fill(t, l)
	a, _ := l.EnsureDir(ctx, p("/lib/a"))
	must(t, l.MarkDirsMissing(ctx, []c.DirID{a.ID}))
	if got := query(t, l, c.Query{}); len(got) != 0 {
		t.Errorf("files still present: %v", got)
	}
	if got := query(t, l, c.Query{Missing: true}); len(got) != 3 {
		t.Errorf("missing files: %v, want 3", got)
	}
	kids, _ := l.ChildDirs(ctx, a.ID)
	if len(kids) != 1 || !kids[0].Missing {
		t.Errorf("the folder below is not marked: %+v", kids)
	}
	if again, _ := l.EnsureDir(ctx, p("/lib/a")); again.Missing {
		t.Errorf("EnsureDir did not clear the mark")
	}
}

func testShareRootIsOneFolder(t *testing.T, l Store) {
	if filepath.VolumeName(`\host\share`) == "" {
		t.Skip("no share paths on this system")
	}
	below, err := l.EnsureDir(ctx, `\host\share\pics`)
	must(t, err)
	root, err := l.EnsureDir(ctx, `\host\share`)
	must(t, err)
	if below.Parent != root.ID {
		t.Errorf("the share root was stored twice: parent %d, root %d", below.Parent, root.ID)
	}
}

func testRescanKeepsProbeUnlessTheFileChanged(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	must(t, l.SetProbe(ctx, a, c.ProbeInfo{Width: 100}))
	must(t, l.SetProbe(ctx, b, c.ProbeInfo{Width: 200}))
	must(t, l.MarkMissing(ctx, []c.FileID{a}))

	must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{
		entry("a.png", 30, t0),                // unchanged
		entry("b.png", 11, t0.Add(time.Hour)), // size changed
	}))
	files, _ := l.Files(ctx, []c.FileID{a, b})
	if !files[0].Probed || files[0].Width != 100 || files[0].Missing {
		t.Errorf("unchanged file lost its probe or stayed missing: %+v", files[0])
	}
	if files[1].Probed {
		t.Errorf("changed file is still marked probed")
	}
	if path, _ := l.Path(ctx, a); path != p("/lib/a/a.png") {
		t.Errorf("path: %s", path)
	}
}

func testQuery(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	dirA, _ := l.EnsureDir(ctx, p("/lib/a"))

	same(t, "default is newest first", query(t, l, c.Query{}), []c.FileID{cc, b, a})
	same(t, "one folder", query(t, l, c.Query{Dirs: []c.DirID{dirA.ID}, Ascending: true}), []c.FileID{a, b})
	same(t, "expanded", query(t, l, c.Query{Dirs: []c.DirID{dirA.ID}, Recursive: true, Ascending: true}), []c.FileID{a, b, cc})
	same(t, "by size", query(t, l, c.Query{Sort: c.SortSize, Ascending: true}), []c.FileID{b, cc, a})
	same(t, "by text", query(t, l, c.Query{Text: "B.PN"}), []c.FileID{b})
	same(t, "by kind", query(t, l, c.Query{Kinds: []c.MediaKind{c.KindVideo}}), nil)

	tag, err := l.PutTag(ctx, c.Tag{Type: c.TagGeneral, Name: "tree"})
	must(t, err)
	must(t, l.SetState(ctx, []c.FileID{a}, tag, c.TagConfirmed))
	must(t, l.ReplaceSuggestions(ctx, b, c.MergeResult{Assignments: []c.TagAssignment{{Tag: tag, Confidence: 0.5}}}))
	same(t, "confirmed only by default", query(t, l, c.Query{AllTags: []c.TagID{tag}}), []c.FileID{a})
	same(t, "with suggestions", query(t, l, c.Query{AnyTags: []c.TagID{tag}, TagStates: []c.TagState{c.TagConfirmed, c.TagSuggested}}), []c.FileID{b, a})
	same(t, "without the tag", query(t, l, c.Query{NoTags: []c.TagID{tag}, Ascending: true}), []c.FileID{b, cc})
	same(t, "needs review", query(t, l, c.Query{NeedsReview: true}), []c.FileID{b})

	must(t, l.MarkMissing(ctx, []c.FileID{cc}))
	same(t, "missing files are left out", query(t, l, c.Query{Ascending: true}), []c.FileID{a, b})
	same(t, "missing filter", query(t, l, c.Query{Missing: true}), []c.FileID{cc})

	if _, err := l.QueryIDs(ctx, c.Query{SimilarTo: a}); !errors.Is(err, c.ErrNotSupported) {
		t.Errorf("similarity: got %v, want c.ErrNotSupported", err)
	}
}

func testDeletedFilesAreHiddenUntilFoundAgain(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	must(t, l.SetNote(ctx, a, "keep me"))
	must(t, l.MarkDeleted(ctx, []c.FileID{a}, t0.Add(24*time.Hour)))
	must(t, l.MarkDeleted(ctx, nil, t0))

	same(t, "a deleted file is left out", query(t, l, c.Query{Ascending: true}), []c.FileID{b, cc})
	must(t, l.MarkMissing(ctx, []c.FileID{a}))
	same(t, "and is not among the missing ones", query(t, l, c.Query{Missing: true}), nil)
	files, _ := l.Files(ctx, []c.FileID{a})
	if len(files) != 1 || !files[0].DeletedAt.Equal(t0.Add(24*time.Hour)) || files[0].Note != "keep me" {
		t.Fatalf("the deleted row lost something: %+v", files)
	}

	// Restored from the recycle bin: the next listing finds it at its path.
	must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 30, t0)}))
	same(t, "a file found again is shown", query(t, l, c.Query{Ascending: true}), []c.FileID{a, b, cc})
	files, _ = l.Files(ctx, []c.FileID{a})
	if !files[0].DeletedAt.IsZero() || files[0].Note != "keep me" {
		t.Errorf("the restored file: %+v", files[0])
	}
}

func testSettingsAreKeptByKey(t *testing.T, l Store) {
	if _, ok, err := l.Setting(ctx, "allowDelete"); ok || err != nil {
		t.Fatalf("a setting never written: ok=%v err=%v", ok, err)
	}
	must(t, l.PutSetting(ctx, "allowDelete", "true"))
	must(t, l.PutSetting(ctx, "theme", `"dark"`))
	must(t, l.PutSetting(ctx, "allowDelete", "false"))
	if v, ok, err := l.Setting(ctx, "allowDelete"); v != "false" || !ok || err != nil {
		t.Errorf("allowDelete = %q, %v, %v", v, ok, err)
	}
	if v, _, _ := l.Setting(ctx, "theme"); v != `"dark"` {
		t.Errorf("theme = %q", v)
	}
}

func testSuggestionsNeverTouchTheOwnersDecisions(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	yes, _ := l.PutTag(ctx, c.Tag{Type: c.TagGeneral, Name: "yes"})
	no, _ := l.PutTag(ctx, c.Tag{Type: c.TagGeneral, Name: "no"})
	old, _ := l.PutTag(ctx, c.Tag{Type: c.TagGeneral, Name: "old"})
	fresh, _ := l.PutTag(ctx, c.Tag{Type: c.TagGeneral, Name: "fresh"})
	if dup, _ := l.PutTag(ctx, c.Tag{Type: c.TagGeneral, Name: "Fresh"}); dup != fresh {
		t.Errorf("the same name made a second tag")
	}
	must(t, l.SetState(ctx, []c.FileID{a}, yes, c.TagConfirmed))
	must(t, l.SetState(ctx, []c.FileID{a}, no, c.TagRejected))
	must(t, l.ReplaceSuggestions(ctx, a, c.MergeResult{Assignments: []c.TagAssignment{{Tag: old}}}))

	must(t, l.ReplaceSuggestions(ctx, a, c.MergeResult{
		Assignments: []c.TagAssignment{{Tag: yes}, {Tag: no}, {Tag: fresh}},
		Review:      []c.ReviewItem{{Kind: c.ReviewUnresolved}},
	}))
	got := map[c.TagID]c.TagState{}
	as, _ := l.Assignments(ctx, a)
	for _, x := range as {
		got[x.Tag] = x.State
	}
	want := map[c.TagID]c.TagState{yes: c.TagConfirmed, no: c.TagRejected, fresh: c.TagSuggested}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("assignments: got %v, want %v", got, want)
	}
	items, _ := l.ReviewItems(ctx, "", 0)
	if len(items) != 1 || items[0].File != a {
		t.Fatalf("review items: %+v", items)
	}
	must(t, l.ResolveReview(ctx, items[0].ID))
}

func testEvidenceIsReplacedByIdentity(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	row := c.Evidence{File: a, Producer: c.ProducerTagger, Model: "m1", Kind: c.EvidenceRawTags, Payload: []byte(`[1]`)}
	must(t, l.PutEvidence(ctx, []c.Evidence{row}))
	row.Payload = []byte(`[2]`)
	other := row
	other.Model = "m2"
	must(t, l.PutEvidence(ctx, []c.Evidence{row, other}))
	ev, _ := l.EvidenceFor(ctx, a)
	if len(ev) != 2 || string(ev[0].Payload) != `[2]` {
		t.Errorf("evidence: %+v", ev)
	}
}

func testPruneKeepsWhatCannotBeMadeAgain(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	must(t, l.UpsertScan(ctx, p("/keep/noted"), []c.ScanEntry{entry("n.png", 1, t0)}))
	must(t, l.UpsertScan(ctx, p("/drop/plain"), []c.ScanEntry{entry("p.png", 1, t0)}))
	must(t, l.UpsertScan(ctx, p("/lib/x"), []c.ScanEntry{entry("x.png", 1, t0)}))
	ids := query(t, l, c.Query{Sort: c.SortName, Ascending: true}) // n, p, x
	must(t, l.SetNote(ctx, ids[0], "mine"))
	lib, _ := l.EnsureDir(ctx, p("/lib"))
	must(t, l.SetLibrary(ctx, lib.ID, true))

	now = t0.Add(48 * time.Hour)
	_, err := l.EnsureDir(ctx, p("/recent"))
	must(t, err)
	removed, err := l.PruneVisited(ctx, t0.Add(24*time.Hour))
	must(t, err)
	same(t, "removed", removed, []c.FileID{ids[1]})
	same(t, "left", query(t, l, c.Query{Sort: c.SortName, Ascending: true}), []c.FileID{ids[0], ids[2]})
	if hasDir(t, l, "drop", "plain") {
		t.Errorf("the pruned folder is still stored")
	}
	if !hasDir(t, l, "recent") {
		t.Errorf("a folder visited after the cutoff was pruned")
	}
}

func testSources(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	must(t, l.SetOrigin(ctx, a, c.Origin{ReferrerURL: "https://example.test/post/1"}))
	must(t, l.SetOrigin(ctx, b, c.Origin{HostURL: "https://example.test/b.png"}))
	todo, _ := l.FilesToEnrich(ctx, 10)
	same(t, "to enrich", todo, []c.FileID{a})

	sid, err := l.PutSource(ctx, c.Source{Site: "example.test", PostURL: "https://example.test/post/1"})
	must(t, err)
	if again, _ := l.PutSource(ctx, c.Source{Site: "example.test", PostURL: "https://example.test/post/1", Author: "x"}); again != sid {
		t.Errorf("the same post was stored twice")
	}
	must(t, l.LinkSource(ctx, a, sid))
	must(t, l.LinkSource(ctx, a, sid))
	src, _ := l.SourcesOf(ctx, a)
	if len(src) != 1 || src[0].Author != "x" {
		t.Errorf("sources: %+v", src)
	}
	todo, _ = l.FilesToEnrich(ctx, 10)
	same(t, "to enrich after linking", todo, nil)
	same(t, "by site", query(t, l, c.Query{Site: "EXAMPLE.test"}), []c.FileID{a})

	bid, _ := l.CreateBatch(ctx, c.Batch{Site: "example.test"}, []c.FileID{a, b, 999})
	must(t, l.LabelBatch(ctx, bid, "trip"))
	bs, _ := l.Batches(ctx)
	if len(bs) != 1 || bs[0].FileCount != 2 || bs[0].Label != "trip" {
		t.Errorf("batches: %+v", bs)
	}
	same(t, "by batch", query(t, l, c.Query{Batch: bid, Ascending: true}), []c.FileID{a, b})
}

// hasDir walks the stored tree from the roots along the given names.
func hasDir(t *testing.T, l Store, names ...string) bool {
	t.Helper()
	at, err := l.EnsureDir(ctx, p("/"))
	must(t, err)
	for _, name := range names {
		kids, err := l.ChildDirs(ctx, at.ID)
		must(t, err)
		next := c.Dir{}
		for _, k := range kids {
			if strings.EqualFold(k.Name, name) {
				next = k
			}
		}
		if next.ID == 0 {
			return false
		}
		at = next
	}
	return true
}

// testQueryUnprobed: the backlog asks for the files the worker has not read.
func testQueryUnprobed(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	must(t, l.SetProbe(ctx, b, c.ProbeInfo{Width: 10, Format: "png"}))
	same(t, "unprobed", query(t, l, c.Query{Unprobed: true, Ascending: true}), []c.FileID{a, cc})
	must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 30, t0), entry("b.png", 99, t0.Add(time.Hour))}))
	same(t, "a changed file is unprobed again", query(t, l, c.Query{Unprobed: true, Ascending: true}), []c.FileID{a, b, cc})
}
