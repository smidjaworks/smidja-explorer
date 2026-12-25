package libtest

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

var (
	ctx = context.Background()
	t0  = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
)

func p(s string) string { return filepath.FromSlash(s) }

// oldestFirst is the order the files were added in.
var oldestFirst = []c.SortBy{{Key: c.SortCreated, Ascending: true}}

func entry(name string, size int64, created time.Time) c.ScanEntry {
	return c.ScanEntry{Name: name, Kind: c.KindImage, Size: size, CreatedAt: created, ModifiedAt: created}
}

// fill makes /lib/a with a.png, b.png and /lib/a/deep with c.png, created in
// that order, and returns their IDs.
func fill(t *testing.T, l Store) (a, b, cc c.FileID) {
	t.Helper()
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{
		entry("a.png", 30, t0),
		entry("b.png", 10, t0.Add(time.Hour)),
	}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a/deep"), []c.ScanEntry{entry("c.png", 20, t0.Add(2*time.Hour))}))
	ids := query(t, l, c.Query{Order: oldestFirst})
	if len(ids) != 3 {
		t.Fatalf("want 3 files, got %v", ids)
	}
	return ids[0], ids[1], ids[2]
}

// FileNames lists a folder's files on disk, hidden ones too, by ID, with
// their names only: not those below it, missing or deleted.
func testFileNamesAreTheFolderOnDisk(t *testing.T, l Store) {
	hidden := entry("h.png", 5, t0)
	hidden.Hidden = true
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 1, t0), hidden, entry("m.png", 2, t0), entry("d.png", 3, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a/deep"), []c.ScanEntry{entry("c.png", 4, t0)}))
	dir, err := l.DirByPath(ctx, p("/lib/a"))
	testkit.Must(t, err)
	byName := map[string]c.FileID{}
	for _, id := range query(t, l, c.Query{Dirs: []c.DirID{dir.ID}, ShowHidden: true}) {
		byName[fileOf(t, l, id).Name] = id
	}
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{byName["m.png"]}))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{byName["d.png"]}, t0))
	got, err := l.FileNames(ctx, dir.ID)
	testkit.Must(t, err)
	want := []c.FileName{{ID: byName["a.png"], Name: "a.png"}, {ID: byName["h.png"], Name: "h.png"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("names %+v, want %+v", got, want)
	}
}

// ScanState lists a folder's files with what they were last listed with,
// missing and deleted ones marked, by ID: not those below it, and not a
// row set aside.
func testScanStateIsWhatWasListed(t *testing.T, l Store) {
	at := t0.Add(time.Hour)
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 1, t0), entry("m.png", 2, at), entry("d.png", 3, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a/deep"), []c.ScanEntry{entry("c.png", 4, t0)}))
	dir, err := l.DirByPath(ctx, p("/lib/a"))
	testkit.Must(t, err)
	byName := map[string]c.FileID{}
	for _, id := range query(t, l, c.Query{Dirs: []c.DirID{dir.ID}}) {
		byName[fileOf(t, l, id).Name] = id
	}
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{byName["m.png"]}))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{byName["d.png"]}, t0))
	got, err := l.ScanState(ctx, dir.ID)
	testkit.Must(t, err)
	want := []c.ScanKnown{
		{ID: byName["a.png"], Name: "a.png", Size: 1, ModifiedAt: t0},
		{ID: byName["m.png"], Name: "m.png", Size: 2, ModifiedAt: at, Missing: true},
		{ID: byName["d.png"], Name: "d.png", Size: 3, ModifiedAt: t0, Deleted: true},
	}
	if len(got) != len(want) {
		t.Fatalf("state %+v, want %+v", got, want)
	}
	for i := range want {
		if g, w := got[i], want[i]; g.ID != w.ID || g.Name != w.Name || g.Size != w.Size || !g.ModifiedAt.Equal(w.ModifiedAt) ||
			g.Missing != w.Missing || g.Deleted != w.Deleted {
			t.Errorf("file %d: %+v, want %+v", i, g, w)
		}
	}
	testkit.Must(t, l.SetFileAside(ctx, byName["m.png"]))
	got, err = l.ScanState(ctx, dir.ID)
	testkit.Must(t, err)
	if len(got) != 2 {
		t.Errorf("a row set aside is listed: %+v", got)
	}
}

// saveMerge stores one merge result for a file, as the merge job does.
func saveMerge(l Store, file c.FileID, r c.MergeResult) error {
	_, err := l.SaveMerges(ctx, []c.MergeOutput{{File: file, Result: r}})
	return err
}

// setOrigin stores the origin Windows recorded for a file, as reading its
// sources does.
func setOrigin(l Store, file c.FileID, o c.Origin) error {
	return l.SaveSourceRead(ctx, c.SourceRead{File: file, Origin: o, HasOrigin: true})
}

func query(t *testing.T, l Store, q c.Query) []c.FileID {
	t.Helper()
	ids, err := l.QueryIDs(ctx, q)
	testkit.Must(t, err)
	return ids
}

func testDirsAndLibraryFlag(t *testing.T, l Store) {
	deep, err := l.EnsureDir(ctx, p("/lib/a/deep"))
	testkit.Must(t, err)
	again, _ := l.EnsureDir(ctx, p("/LIB/A/deep"))
	if again.ID != deep.ID {
		t.Errorf("a path that differs only by case made a second folder")
	}
	a, _ := l.EnsureDir(ctx, p("/lib/a"))
	if deep.Parent != a.ID {
		t.Errorf("deep's parent is %d, want %d", deep.Parent, a.ID)
	}
	testkit.Must(t, l.SetLibrary(ctx, a.ID, true))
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
	testkit.Must(t, err)
	a, _ := l.EnsureDir(ctx, p("/lib/a"))
	b, _ := l.EnsureDir(ctx, p("/lib/b"))
	testkit.Must(t, l.SetLibrary(ctx, b.ID, true))
	testkit.Must(t, l.SetLibrary(ctx, a.ID, true))
	got, err := l.LibraryDirs(ctx)
	testkit.Must(t, err)
	if len(got) != 2 || got[0].ID != a.ID || got[1].ID != b.ID || !got[0].Library {
		t.Errorf("marked folders, by path: %+v", got)
	}
	testkit.Must(t, l.SetLibrary(ctx, a.ID, false))
	if got, _ := l.LibraryDirs(ctx); len(got) != 1 || got[0].ID != b.ID {
		t.Errorf("after unmarking a: %+v", got)
	}
}

func testMarkDirsMissingTakesEverythingBelow(t *testing.T, l Store) {
	_, _, _ = fill(t, l)
	a, _ := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, l.MarkDirsMissing(ctx, []c.DirID{a.ID}))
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
	testkit.Must(t, err)
	root, err := l.EnsureDir(ctx, `\host\share`)
	testkit.Must(t, err)
	if below.Parent != root.ID {
		t.Errorf("the share root was stored twice: parent %d, root %d", below.Parent, root.ID)
	}
}

func testRescanKeepsProbeUnlessTheFileChanged(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	testkit.Must(t, l.SetProbe(ctx, a, c.ProbeInfo{Width: 100, MD5: "aa", Format: "png"}))
	testkit.Must(t, l.SetProbe(ctx, b, c.ProbeInfo{Width: 200, Height: 50, MD5: "bb", PHash: 7, Format: "png"}))
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a}))
	evidence := func(file c.FileID, producer string) c.Evidence {
		return c.Evidence{File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: producer, Kind: c.EvidenceMetadata, Payload: []byte(`{}`)}
	}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		evidence(a, c.ProducerMetadata), evidence(b, c.ProducerMetadata),
		evidence(b, c.ProducerTagger), evidence(b, c.ProducerSidecar), evidence(b, c.ProducerManual),
	}))

	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{
		entry("a.png", 30, t0),                // unchanged
		entry("b.png", 11, t0.Add(time.Hour)), // size changed
	}))
	files, _ := l.Files(ctx, []c.FileID{a, b})
	if !files[0].Probed || files[0].Width != 100 || files[0].Missing {
		t.Errorf("unchanged file lost its probe or stayed missing: %+v", files[0])
	}
	if files[1].Probed || files[1].ProbeInfo != (c.ProbeInfo{}) {
		t.Errorf("changed file kept its probe: %+v", files[1])
	}
	checkContentEvidence(t, l, a, b)
	if path, _ := l.Path(ctx, a); path != p("/lib/a/a.png") {
		t.Errorf("path: %s", path)
	}
}

func testQuery(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	dirA, _ := l.EnsureDir(ctx, p("/lib/a"))

	testkit.Same(t, "default is newest first", query(t, l, c.Query{}), []c.FileID{cc, b, a})
	testkit.Same(t, "one folder", query(t, l, c.Query{Dirs: []c.DirID{dirA.ID}, Order: oldestFirst}), []c.FileID{a, b})
	testkit.Same(t, "expanded", query(t, l, c.Query{Dirs: []c.DirID{dirA.ID}, Recursive: true, Order: oldestFirst}), []c.FileID{a, b, cc})
	testkit.Same(t, "by size", query(t, l, c.Query{Order: []c.SortBy{{Key: c.SortSize, Ascending: true}}}), []c.FileID{b, cc, a})
	testkit.Same(t, "by text", query(t, l, c.Query{Words: words("B.PN")}), []c.FileID{b})
	testkit.Same(t, "by kind", query(t, l, c.Query{Kinds: []c.MediaKind{c.KindVideo}}), nil)
	testkit.Same(t, "by extension", query(t, l, c.Query{Exts: []string{"png", "kra"}, Order: oldestFirst}), []c.FileID{a, b, cc})
	testkit.Same(t, "by another extension", query(t, l, c.Query{Exts: []string{"kra"}}), nil)

	tag, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "tree"})
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, tag, c.TagConfirmed))
	testkit.Must(t, saveMerge(l, b, c.MergeResult{Assignments: []c.TagAssignment{{Tag: tag, Confidence: 0.5}}}))
	testkit.Same(t, "confirmed only by default", query(t, l, c.Query{AllTags: []c.TagID{tag}}), []c.FileID{a})
	testkit.Same(t, "with suggestions", query(t, l, c.Query{AnyTags: []c.TagID{tag}, TagStates: []c.TagState{c.TagConfirmed, c.TagSuggested}}), []c.FileID{b, a})
	testkit.Same(t, "without the tag", query(t, l, c.Query{NoTags: []c.TagID{tag}, Order: oldestFirst}), []c.FileID{b, cc})
	testkit.Same(t, "needs review", query(t, l, c.Query{NeedsReview: true}), []c.FileID{b})

	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{cc}))
	testkit.Same(t, "missing files are left out", query(t, l, c.Query{Order: oldestFirst}), []c.FileID{a, b})
	testkit.Same(t, "missing filter", query(t, l, c.Query{Missing: true}), []c.FileID{cc})

	if _, err := l.QueryIDs(ctx, c.Query{SimilarTo: a}); !errors.Is(err, c.ErrNotSupported) {
		t.Errorf("similarity: got %v, want c.ErrNotSupported", err)
	}
}

func testDeletedFilesAreHiddenUntilFoundAgain(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, a, "keep me"))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{a}, t0.Add(24*time.Hour)))
	testkit.Must(t, l.MarkDeleted(ctx, nil, t0))

	testkit.Same(t, "a deleted file is left out", query(t, l, c.Query{Order: oldestFirst}), []c.FileID{b, cc})
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a}))
	testkit.Same(t, "and is not among the missing ones", query(t, l, c.Query{Missing: true}), nil)
	files, _ := l.Files(ctx, []c.FileID{a})
	if len(files) != 1 || !files[0].DeletedAt.Equal(t0.Add(24*time.Hour)) || files[0].Note != "keep me" {
		t.Fatalf("the deleted row lost something: %+v", files)
	}

	// Restored from the recycle bin: the next listing finds it at its path.
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 30, t0)}))
	testkit.Same(t, "a file found again is shown", query(t, l, c.Query{Order: oldestFirst}), []c.FileID{a, b, cc})
	files, _ = l.Files(ctx, []c.FileID{a})
	if !files[0].DeletedAt.IsZero() || files[0].Note != "keep me" {
		t.Errorf("the restored file: %+v", files[0])
	}
}

func testSettingsAreKeptByKey(t *testing.T, l Store) {
	if _, ok, err := l.Setting(ctx, "allowDelete"); ok || err != nil {
		t.Fatalf("a setting never written: ok=%v err=%v", ok, err)
	}
	testkit.Must(t, l.PutSetting(ctx, "allowDelete", "true"))
	testkit.Must(t, l.PutSetting(ctx, "theme", `"dark"`))
	testkit.Must(t, l.PutSetting(ctx, "allowDelete", "false"))
	if v, ok, err := l.Setting(ctx, "allowDelete"); v != "false" || !ok || err != nil {
		t.Errorf("allowDelete = %q, %v, %v", v, ok, err)
	}
	if v, _, _ := l.Setting(ctx, "theme"); v != `"dark"` {
		t.Errorf("theme = %q", v)
	}
}

func testSuggestionsNeverTouchTheOwnersDecisions(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	yes, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "yes"})
	no, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "no"})
	old, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "old"})
	fresh, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "fresh"})
	if dup, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "Fresh"}); dup != fresh {
		t.Errorf("the same name made a second tag")
	}
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, yes, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, no, c.TagRejected))
	testkit.Must(t, saveMerge(l, a, c.MergeResult{Assignments: []c.TagAssignment{{Tag: old}}}))

	testkit.Must(t, saveMerge(l, a, c.MergeResult{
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
	items, _ := l.ReviewItems(ctx, "", -1)
	if len(items) != 1 || items[0].File != a {
		t.Fatalf("review items: %+v", items)
	}
	testkit.Must(t, l.ResolveReview(ctx, items[0].ID))
}

func testEvidenceIsReplacedByIdentity(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	row := c.Evidence{File: a, Producer: c.ProducerTagger, Model: "m1", Kind: c.EvidenceRawTags, Payload: []byte(`[1]`)}
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{row}))
	row.Payload = []byte(`[2]`)
	other := row
	other.Model = "m2"
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{row, other}))
	ev, _ := l.EvidenceFor(ctx, a)
	if len(ev) != 2 || string(ev[0].Payload) != `[2]` {
		t.Errorf("evidence: %+v", ev)
	}
}

func testPruneKeepsWhatCannotBeMadeAgain(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	testkit.Must(t, l.UpsertScan(ctx, p("/keep/noted"), []c.ScanEntry{entry("n.png", 1, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/drop/plain"), []c.ScanEntry{entry("p.png", 1, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/x"), []c.ScanEntry{entry("x.png", 1, t0)}))
	ids := query(t, l, c.Query{Order: []c.SortBy{{Key: c.SortName, Ascending: true}}}) // n, p, x
	testkit.Must(t, l.SetNote(ctx, 0, ids[0], "mine"))
	lib, _ := l.EnsureDir(ctx, p("/lib"))
	testkit.Must(t, l.SetLibrary(ctx, lib.ID, true))

	now = t0.Add(48 * time.Hour)
	_, err := l.EnsureDir(ctx, p("/recent"))
	testkit.Must(t, err)
	removed, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	testkit.Same(t, "removed", removed, []c.FileID{ids[1]})
	testkit.Same(t, "left", query(t, l, c.Query{Order: []c.SortBy{{Key: c.SortName, Ascending: true}}}), []c.FileID{ids[0], ids[2]})
	if hasDir(t, l, "drop", "plain") {
		t.Errorf("the pruned folder is still stored")
	}
	if !hasDir(t, l, "recent") {
		t.Errorf("a folder visited after the cutoff was pruned")
	}
}

func testSources(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	markLibrary(t, l, "/lib") // sites and batches cover the library folders only

	sid, err := l.PutSource(ctx, c.Source{Site: "example.test", PostURL: "https://example.test/post/1"})
	testkit.Must(t, err)
	if again, _ := l.PutSource(ctx, c.Source{Site: "example.test", PostURL: "https://example.test/post/1", Author: "x"}); again != sid {
		t.Errorf("the same post was stored twice")
	}
	testkit.Must(t, l.LinkSource(ctx, a, sid))
	testkit.Must(t, l.LinkSource(ctx, a, sid))
	src, _ := l.SourcesOf(ctx, a)
	if len(src) != 1 || src[0].Author != "x" {
		t.Errorf("sources: %+v", src)
	}
	testkit.Same(t, "by site", query(t, l, c.Query{Site: "EXAMPLE.test"}), []c.FileID{a})

	bid, _ := l.CreateBatch(ctx, c.Batch{Site: "example.test"}, []c.FileID{a, b, 999})
	testkit.Must(t, l.LabelBatch(ctx, 0, bid, "trip"))
	bs, _ := l.Batches(ctx)
	if len(bs) != 1 || bs[0].FileCount != 2 || bs[0].Label != "trip" {
		t.Errorf("batches: %+v", bs)
	}
	testkit.Same(t, "by batch", query(t, l, c.Query{Batch: bid, Order: oldestFirst}), []c.FileID{a, b})
}

// hasDir walks the stored tree from the roots along the given names.
func hasDir(t *testing.T, l Store, names ...string) bool {
	t.Helper()
	at, err := l.EnsureDir(ctx, p("/"))
	testkit.Must(t, err)
	for _, name := range names {
		kids, err := l.ChildDirs(ctx, at.ID)
		testkit.Must(t, err)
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
	testkit.Must(t, l.SetProbe(ctx, b, c.ProbeInfo{Width: 10, Format: "png"}))
	testkit.Same(t, "unprobed", query(t, l, c.Query{Unprobed: true, Order: oldestFirst}), []c.FileID{a, cc})
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 30, t0), entry("b.png", 99, t0.Add(time.Hour))}))
	testkit.Same(t, "a changed file is unprobed again", query(t, l, c.Query{Unprobed: true, Order: oldestFirst}), []c.FileID{a, b, cc})
}

// sortedFolder makes /sort with files of two kinds and several types, all
// added at the same time, and returns their IDs by name.
func sortedFolder(t *testing.T, l Store) map[string]c.FileID {
	t.Helper()
	file := func(name string, kind c.MediaKind, size int64) c.ScanEntry {
		return c.ScanEntry{Name: name, Kind: kind, Size: size, CreatedAt: t0, ModifiedAt: t0}
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/sort"), []c.ScanEntry{
		file("b.PNG", c.KindImage, 30),
		file("a.jpg", c.KindImage, 10),
		file("c.mp4", c.KindVideo, 20),
		file("d.png", c.KindImage, 10),
		file("README", c.KindOther, 5),
	}))
	ids := query(t, l, c.Query{Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	names := []string{"a.jpg", "b.PNG", "c.mp4", "d.png", "README"}
	out := map[string]c.FileID{}
	for i, id := range ids {
		out[names[i]] = id
	}
	return out
}

func testQueryByKeys(t *testing.T, l Store) {
	f := sortedFolder(t, l)
	by := func(order ...c.SortBy) []c.FileID { return query(t, l, c.Query{Order: order}) }
	testkit.Same(t, "by file type, A to Z", by(c.SortBy{Key: c.SortExt, Ascending: true}, c.SortBy{Key: c.SortName, Ascending: true}),
		[]c.FileID{f["README"], f["a.jpg"], f["c.mp4"], f["b.PNG"], f["d.png"]})
	testkit.Same(t, "kind, then largest first", by(c.SortBy{Key: c.SortKind, Ascending: true}, c.SortBy{Key: c.SortSize}),
		[]c.FileID{f["b.PNG"], f["d.png"], f["a.jpg"], f["README"], f["c.mp4"]})
	testkit.Same(t, "a tie falls to the ID, in the last key's direction",
		by(c.SortBy{Key: c.SortSize, Ascending: true}),
		[]c.FileID{f["README"], f["a.jpg"], f["d.png"], f["c.mp4"], f["b.PNG"]})
	testkit.Same(t, "a key used twice counts once, and a fourth key is left out",
		by(c.SortBy{Key: c.SortKind, Ascending: true}, c.SortBy{Key: c.SortKind}, c.SortBy{Key: c.SortSize},
			c.SortBy{Key: c.SortCreated}, c.SortBy{Key: c.SortName}),
		[]c.FileID{f["b.PNG"], f["d.png"], f["a.jpg"], f["README"], f["c.mp4"]})
}

// testQueryDated: the files in the order of QueryIDs, each with the date of
// the order's first key, or none when that key is not a date.
func testQueryDated(t *testing.T, l Store) {
	changed := t0.Add(24 * time.Hour)
	testkit.Must(t, l.UpsertScan(ctx, p("/dated"), []c.ScanEntry{
		{Name: "old.png", Kind: c.KindImage, Size: 1, CreatedAt: t0, ModifiedAt: changed},
		{Name: "new.png", Kind: c.KindImage, Size: 2, CreatedAt: t0.Add(time.Hour), ModifiedAt: t0},
	}))
	check := func(what string, order []c.SortBy, want []time.Time) {
		t.Helper()
		q := c.Query{Order: order}
		got, err := l.QueryDated(ctx, q)
		testkit.Must(t, err)
		ids := query(t, l, q)
		if len(got) != len(ids) || len(got) != len(want) {
			t.Fatalf("%s: %d dated, %d IDs, want %d", what, len(got), len(ids), len(want))
		}
		for i, d := range got {
			if d.ID != ids[i] || !d.At.Equal(want[i]) {
				t.Errorf("%s: %d is %d at %v, want %d at %v", what, i, d.ID, d.At, ids[i], want[i])
			}
		}
	}
	check("added, newest first", []c.SortBy{{Key: c.SortCreated}}, []time.Time{t0.Add(time.Hour), t0})
	check("changed, oldest first", []c.SortBy{{Key: c.SortModified, Ascending: true}, {Key: c.SortName}}, []time.Time{t0, changed})
	check("by name, no dates", []c.SortBy{{Key: c.SortName, Ascending: true}}, []time.Time{{}, {}})
}

func testDirOrder(t *testing.T, l Store) {
	d, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	if len(d.Order) != 0 {
		t.Fatalf("a new folder has an order: %v", d.Order)
	}
	want := []c.SortBy{{Key: c.SortKind, Ascending: true}, {Key: c.SortCreated}}
	testkit.Must(t, l.SetDirOrder(ctx, d.ID, append(want, c.SortBy{Key: "nonsense"})))
	got, err := l.Dir(ctx, d.ID)
	testkit.Must(t, err)
	if !reflect.DeepEqual(got.Order, want) {
		t.Errorf("stored %v, read back %v", want, got.Order)
	}
	parent, err := l.EnsureDir(ctx, p("/lib"))
	testkit.Must(t, err)
	if kids, _ := l.ChildDirs(ctx, parent.ID); len(kids) != 1 || !reflect.DeepEqual(kids[0].Order, want) {
		t.Errorf("the folder in its parent's list: %+v", kids)
	}
	if len(parent.Order) != 0 {
		t.Errorf("the parent took the order: %v", parent.Order)
	}
	testkit.Must(t, l.SetDirOrder(ctx, d.ID, nil))
	if got, _ := l.Dir(ctx, d.ID); len(got.Order) != 0 {
		t.Errorf("after giving it back to the default: %v", got.Order)
	}
	if err := l.SetDirOrder(ctx, 9999, want); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown folder: %v", err)
	}
}

// checkContentEvidence: the unchanged file a keeps its evidence; the changed
// file b loses what was read from its bytes and keeps what came from beside
// it.
func checkContentEvidence(t *testing.T, l Store, a, b c.FileID) {
	t.Helper()
	producers := func(file c.FileID) []string {
		rows, err := l.EvidenceFor(ctx, file)
		testkit.Must(t, err)
		out := make([]string, 0, len(rows))
		for _, r := range rows {
			out = append(out, r.Producer)
		}
		slices.Sort(out)
		return out
	}
	if got := producers(a); !slices.Equal(got, []string{c.ProducerMetadata}) {
		t.Errorf("evidence of the unchanged file: %v", got)
	}
	if got := producers(b); !slices.Equal(got, []string{c.ProducerManual, c.ProducerSidecar}) {
		t.Errorf("evidence of the changed file: %v, want only the owner's and the sidecar's", got)
	}
}

// testMissingFilesAreRemovedByHand: a listing records when it saw each file;
// a missing file keeps that time; removing takes only missing rows, with
// what was stored for them.
func testMissingFilesAreRemovedByHand(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	files, _ := l.Files(ctx, []c.FileID{a, b})
	if files[0].SeenAt.IsZero() {
		t.Fatalf("a listed file has no time it was seen: %+v", files[0])
	}
	seen := files[0].SeenAt
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a}))
	testkit.Must(t, l.SetNote(ctx, 0, a, "gone"))
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{{File: a, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerSidecar, Kind: c.EvidenceRawTags, Payload: []byte(`[]`)}}))
	if f, _ := l.Files(ctx, []c.FileID{a}); !f[0].SeenAt.Equal(seen) {
		t.Errorf("a missing file lost when it was last seen: %v, want %v", f[0].SeenAt, seen)
	}

	gone, err := l.RemoveMissing(ctx, []c.FileID{a, b, 9999})
	testkit.Must(t, err)
	if !slices.Equal(gone, []c.FileID{a}) {
		t.Errorf("removed %v, want only the missing file %d", gone, a)
	}
	left, _ := l.Files(ctx, []c.FileID{a, b})
	if len(left) != 1 || left[0].ID != b {
		t.Errorf("rows after the removal: %+v", left)
	}
	if ev, _ := l.EvidenceFor(ctx, a); len(ev) != 0 {
		t.Errorf("the evidence of a removed file stayed: %+v", ev)
	}
	if gone, _ := l.RemoveMissing(ctx, nil); len(gone) != 0 {
		t.Errorf("removing nothing removed %v", gone)
	}
}

// testExistingFilesAreTheRowsThatAreLeft: a missing or deleted file still
// has its row; a removed one and one never stored have none.
func testExistingFilesAreTheRowsThatAreLeft(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	existing := func(ids ...c.FileID) []c.FileID {
		t.Helper()
		got, err := l.ExistingFiles(ctx, ids)
		testkit.Must(t, err)
		return got
	}
	testkit.Same(t, "nothing asked", existing(), nil)
	testkit.Same(t, "all there, in order of ID", existing(cc, 9999, a, b), []c.FileID{a, b, cc})
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a, b}))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{cc}, t0))
	testkit.Same(t, "missing and deleted", existing(a, b, cc), []c.FileID{a, b, cc})
	_, err := l.RemoveMissing(ctx, []c.FileID{a})
	testkit.Must(t, err)
	testkit.Same(t, "after a removal", existing(a, b, cc), []c.FileID{b, cc})
}

// testExcludedFolderLeavesTheLibrary: a mark takes a folder and everything
// below it out of the library, for the flag, the tree and a library query;
// clearing it brings them back. A library folder itself stays one.
func testExcludedFolderLeavesTheLibrary(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	root, _ := l.EnsureDir(ctx, p("/lib/a"))
	deep, _ := l.EnsureDir(ctx, p("/lib/a/deep"))
	below, _ := l.EnsureDir(ctx, p("/lib/a/deep/below"))
	testkit.Must(t, l.SetLibrary(ctx, root.ID, true))
	testkit.Must(t, l.SetExcluded(ctx, deep.ID, c.ExcludedByIgnore))

	for _, d := range []c.Dir{deep, below} {
		if got, _ := l.Dir(ctx, d.ID); got.Library {
			t.Errorf("%s is still in the library: %+v", d.Path, got)
		}
	}
	if kids, _ := l.ChildDirs(ctx, root.ID); len(kids) != 1 || kids[0].Library || kids[0].Excluded != c.ExcludedByIgnore {
		t.Errorf("the excluded child in the tree: %+v", kids)
	}
	if got, _ := l.Dir(ctx, root.ID); !got.Library {
		t.Errorf("the library folder left the library")
	}
	lib := query(t, l, c.Query{Dirs: []c.DirID{root.ID}, Recursive: true, InLibrary: true, Order: oldestFirst})
	if !slices.Equal(lib, []c.FileID{a, b}) {
		t.Errorf("library query: %v, want %v", lib, []c.FileID{a, b})
	}
	if all := query(t, l, c.Query{Dirs: []c.DirID{root.ID}, Recursive: true, Order: oldestFirst}); len(all) != 3 {
		t.Errorf("the expanded view leaves out an excluded folder: %v", all)
	}
	if got, _ := l.ExcludedDirs(ctx); len(got) != 1 || got[0].ID != deep.ID {
		t.Errorf("excluded folders: %+v", got)
	}

	testkit.Must(t, l.SetExcluded(ctx, deep.ID, ""))
	if got, _ := l.Dir(ctx, below.ID); !got.Library {
		t.Errorf("clearing the mark did not bring the folder back")
	}
	if lib := query(t, l, c.Query{Dirs: []c.DirID{root.ID}, Recursive: true, InLibrary: true}); !slices.Contains(lib, cc) {
		t.Errorf("library query after clearing: %v", lib)
	}
}

func testDirShows(t *testing.T, l Store) {
	d, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	if d.Shows != "" {
		t.Fatalf("a new folder shows %q, want every kind", d.Shows)
	}
	testkit.Must(t, l.SetDirShows(ctx, d.ID, c.ShowsMedia))
	got, err := l.Dir(ctx, d.ID)
	testkit.Must(t, err)
	if got.Shows != c.ShowsMedia {
		t.Errorf("stored media, read back %q", got.Shows)
	}
	parent, err := l.EnsureDir(ctx, p("/lib"))
	testkit.Must(t, err)
	if kids, _ := l.ChildDirs(ctx, parent.ID); len(kids) != 1 || kids[0].Shows != c.ShowsMedia {
		t.Errorf("the folder in its parent's list: %+v", kids)
	}
	if parent.Shows != "" {
		t.Errorf("the parent took the filter: %q", parent.Shows)
	}
	if again, _ := l.EnsureDir(ctx, p("/lib/a")); again.Shows != c.ShowsMedia {
		t.Errorf("opened again: %q", again.Shows)
	}
	testkit.Must(t, l.SetDirShows(ctx, d.ID, "nonsense"))
	if got, _ := l.Dir(ctx, d.ID); got.Shows != "" {
		t.Errorf("an unknown filter is every kind: %q", got.Shows)
	}
	testkit.Must(t, l.SetDirShows(ctx, d.ID, c.ShowsOther))
	testkit.Must(t, l.SetDirShows(ctx, d.ID, ""))
	if got, _ := l.Dir(ctx, d.ID); got.Shows != "" {
		t.Errorf("after going back to every kind: %q", got.Shows)
	}
	if err := l.SetDirShows(ctx, 9999, c.ShowsImage); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown folder: %v", err)
	}
}

func testDirsModified(t *testing.T, l Store) {
	dirs, err := l.EnsureDirs(ctx, []string{p("/lib/a"), p("/lib/b")})
	testkit.Must(t, err)
	if !dirs[0].ModifiedAt.IsZero() {
		t.Fatalf("a folder no listing saw was modified %v", dirs[0].ModifiedAt)
	}
	when := t0.Add(1234 * time.Nanosecond)
	testkit.Must(t, l.SetDirsModified(ctx, map[c.DirID]time.Time{dirs[0].ID: when, 9999: when}))
	testkit.Must(t, l.SetDirsModified(ctx, nil))
	kids, err := l.ChildDirs(ctx, dirs[0].Parent)
	testkit.Must(t, err)
	if len(kids) != 2 || !kids[0].ModifiedAt.Equal(when) || !kids[1].ModifiedAt.IsZero() {
		t.Errorf("the folders in their parent's list: %+v", kids)
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), nil))
	if d, _ := l.EnsureDir(ctx, p("/lib/a")); !d.ModifiedAt.Equal(when) {
		t.Errorf("after a listing of the folder itself: %v, want %v", d.ModifiedAt, when)
	}
}

func testPruneSparesLibraryAndOpenFolders(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	for _, dir := range []string{"/lib/skip", "/tab/below", "/old"} {
		testkit.Must(t, l.UpsertScan(ctx, p(dir), []c.ScanEntry{entry("a.png", 1, t0)}))
	}
	lib, _ := l.EnsureDir(ctx, p("/lib"))
	testkit.Must(t, l.SetLibrary(ctx, lib.ID, true))
	skip, _ := l.EnsureDir(ctx, p("/lib/skip"))
	testkit.Must(t, l.SetExcluded(ctx, skip.ID, c.ExcludedByPattern))

	now = t0.Add(48 * time.Hour)
	removed, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), []string{p("/TAB")}) // any case
	testkit.Must(t, err)
	if len(removed) != 1 {
		t.Errorf("removed %v, want only the file of /old", removed)
	}
	for _, kept := range [][]string{{"lib", "skip"}, {"tab", "below"}} {
		if !hasDir(t, l, kept...) {
			t.Errorf("%v was pruned", kept)
		}
	}
	if hasDir(t, l, "old") {
		t.Errorf("/old is still stored")
	}
}

func testSentLog(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	testkit.Must(t, l.RecordSent(ctx, c.SentRecord{File: a, Producer: "tagger", Host: "api.example.test", What: "image", At: t0}))
	testkit.Must(t, l.RecordSent(ctx, c.SentRecord{File: b, Producer: "tagger", Host: "api.example.test", What: "md5", At: t0}))
	testkit.Must(t, l.RecordSent(ctx, c.SentRecord{File: a, Producer: "sources", Host: "pixiv.net", What: "post url", At: t0.Add(time.Hour)}))
	if err := l.RecordSent(ctx, c.SentRecord{File: 999, Producer: "tagger", Host: "x", What: "image"}); err == nil {
		t.Errorf("a record of an unknown file was stored")
	}
	got, err := l.SentFor(ctx, a)
	testkit.Must(t, err)
	if len(got) != 2 || got[0].What != "image" || got[1].Host != "pixiv.net" || !got[1].At.Equal(t0.Add(time.Hour)) || got[0].File != a {
		t.Errorf("sent for a: %+v", got)
	}
	if none, _ := l.SentFor(ctx, 999); len(none) != 0 {
		t.Errorf("sent for an unknown file: %+v", none)
	}
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a}))
	_, err = l.RemoveMissing(ctx, []c.FileID{a})
	testkit.Must(t, err)
	if gone, _ := l.SentFor(ctx, a); len(gone) != 0 {
		t.Errorf("the log outlived its file: %+v", gone)
	}
	if kept, _ := l.SentFor(ctx, b); len(kept) != 1 {
		t.Errorf("sent for b: %+v", kept)
	}
}

// Many records go in one call, an unknown file's left out; the summary
// counts each file once per host since a time; the prune drops only the
// older rows (ADR 0028).
func testSentManySummaryAndPrune(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	day := 24 * time.Hour
	testkit.Must(t, l.RecordSents(ctx, []c.SentRecord{
		{File: a, Producer: "mcp", Host: "Claude Desktop", What: "facts", At: t0},
		{File: a, Producer: "mcp", Host: "Claude Desktop", What: "thumbnail", At: t0.Add(day)},
		{File: b, Producer: "mcp", Host: "Claude Desktop", What: "facts", At: t0.Add(day)},
		{File: cc, Producer: "mcp", Host: "Claude Code", What: "tags", At: t0.Add(2 * day)},
		{File: b, Producer: "tagger", Host: "api.example.test", What: "image", At: t0.Add(day)},
		{File: 999, Producer: "mcp", Host: "Claude Code", What: "facts", At: t0},
	}))
	if got, _ := l.SentFor(ctx, a); len(got) != 2 || got[1].What != "thumbnail" {
		t.Errorf("sent for a: %+v", got)
	}
	sum, err := l.SentSummary(ctx, "mcp", t0)
	testkit.Must(t, err)
	want := []c.SentCount{{Host: "Claude Desktop", Files: 2}, {Host: "Claude Code", Files: 1}}
	if !slices.Equal(sum, want) {
		t.Errorf("summary: %+v, want %+v", sum, want)
	}
	if later, _ := l.SentSummary(ctx, "mcp", t0.Add(2*day)); len(later) != 1 || later[0].Host != "Claude Code" {
		t.Errorf("summary since the third day: %+v", later)
	}
	n, err := l.PruneSent(ctx, t0.Add(day))
	testkit.Must(t, err)
	if n != 1 {
		t.Errorf("pruned %d rows, want the one before the second day", n)
	}
	if got, _ := l.SentFor(ctx, a); len(got) != 1 || got[0].What != "thumbnail" {
		t.Errorf("after the prune, sent for a: %+v", got)
	}
	testkit.Must(t, l.RecordSents(ctx, nil))
}

// NotUnder leaves out a folder and everything below it, and nothing else.
func testQueryNotUnder(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	top, err := l.DirByPath(ctx, p("/lib/a"))
	testkit.Must(t, err)
	deep, err := l.DirByPath(ctx, p("/lib/a/deep"))
	testkit.Must(t, err)
	all := c.Query{Dirs: []c.DirID{top.ID}, Recursive: true, InLibrary: true, Order: oldestFirst}
	if got := query(t, l, all); !slices.Equal(got, []c.FileID{a, b, cc}) {
		t.Fatalf("every file: %v", got)
	}
	all.NotUnder = []c.DirID{deep.ID}
	if got := query(t, l, all); !slices.Equal(got, []c.FileID{a, b}) {
		t.Errorf("without the deep folder: %v", got)
	}
	all.NotUnder = []c.DirID{top.ID}
	if got := query(t, l, all); len(got) != 0 {
		t.Errorf("without the top folder: %v", got)
	}
	if got := query(t, l, c.Query{Only: []c.FileID{a, cc}, NotUnder: []c.DirID{deep.ID}}); !slices.Equal(got, []c.FileID{a}) {
		t.Errorf("only a and c, without the deep folder: %v", got)
	}
}
