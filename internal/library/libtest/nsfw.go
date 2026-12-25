package libtest

import (
	"errors"
	"maps"
	"reflect"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The marks NSFW (ADR 0079).

var nsfwTests = map[string]func(*testing.T, Store){
	"TheTagNsfwComesWithTheApp":         testTheTagNsfwComesWithTheApp,
	"TheNameNsfwIsTheAppsTag":           testTheNameNsfwIsTheAppsTag,
	"OnlyAConfirmedTagCounts":           testOnlyAConfirmedTagCounts,
	"AMarkedFolderCountsAtAnyDepth":     testAMarkedFolderCountsAtAnyDepth,
	"MarkedFoldersAreUndone":            testMarkedFoldersAreUndone,
	"NsfwLeavesEveryCount":              testNsfwLeavesEveryCount,
	"NsfwLeavesTheReview":               testNsfwLeavesTheReview,
	"NsfwLeavesTheBatchesAndSites":      testNsfwLeavesTheBatchesAndSites,
	"NsfwLeavesTheFolders":              testNsfwLeavesTheFolders,
	"AMarkGoesWithAMoveInTheApp":        testAMarkGoesWithAMoveInTheApp,
	"AMarkedFileRenamedOutsideStays":    testAMarkedFileRenamedOutsideStays,
	"AMarkedFolderRenamedOutsideStays":  testAMarkedFolderRenamedOutsideStays,
	"AFileTakenFromAMarkedFolderLeaves": testAFileTakenFromAMarkedFolderLeaves,
	"AttachingKeepsAFoldersMark":        testAttachingKeepsAFoldersMark,
	"NsfwTwinsFindARenamedFolder":       testNsfwTwinsFindARenamedFolder,
	"NsfwAtKnowsThePaths":               testNsfwAtKnowsThePaths,
	"PruneKeepsAMarkedFolder":           testPruneKeepsAMarkedFolder,
}

func nsfwTag(t *testing.T, l Store) c.TagID {
	t.Helper()
	id, err := l.NsfwTag(ctx)
	testkit.Must(t, err)
	return id
}

// markFiles marks files NSFW themselves.
func markFiles(t *testing.T, l Store, files ...c.FileID) {
	t.Helper()
	testkit.Must(t, l.SetState(ctx, 0, files, nsfwTag(t, l), c.TagConfirmed))
}

// markDir marks a folder NSFW and returns its ID.
func markDir(t *testing.T, l Store, path string) c.DirID {
	t.Helper()
	d, err := l.EnsureDir(ctx, p(path))
	testkit.Must(t, err)
	testkit.Must(t, l.SetDirsNsfw(ctx, 0, []c.DirID{d.ID}, true))
	return d.ID
}

// counting says why the files count as NSFW.
func counting(t *testing.T, l Store, files ...c.FileID) map[c.FileID]c.FileNsfw {
	t.Helper()
	got, err := l.NsfwOf(ctx, files)
	testkit.Must(t, err)
	return got
}

func testTheTagNsfwComesWithTheApp(t *testing.T, l Store) {
	id := nsfwTag(t, l)
	tag := tagByID(t, l)[id]
	if tag.Type != c.TagMeta || tag.Name != c.NsfwName || tag.Builtin != c.TagNsfw {
		t.Errorf("the tag is %+v", tag)
	}
	other := makeTags(t, l, "other")[0]
	for what, err := range map[string]error{
		"renamed":         putErr(l, c.Tag{ID: id, Type: c.TagMeta, Name: "adult"}),
		"given a kind":    putErr(l, c.Tag{ID: id, Type: c.TagGeneral, Name: c.NsfwName}),
		"merged into one": l.MergeTags(ctx, 0, id, other),
		"deleted":         l.DeleteTag(ctx, 0, id),
	} {
		if !errors.Is(err, c.ErrBuiltinTag) {
			t.Errorf("%s: %v, want %v", what, err, c.ErrBuiltinTag)
		}
	}
	if err := putErr(l, c.Tag{ID: other, Type: c.TagGeneral, Name: "Nsfw"}); !errors.Is(err, c.ErrTagTaken) {
		t.Errorf("another tag took the name: %v", err)
	}
	if _, err := l.DeleteEmptyTags(ctx, 0, nil); err != nil || tagByID(t, l)[id].Name != c.NsfwName {
		t.Errorf("the tag went with the empty ones: %v", err)
	}
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "adult", Tag: id}))
	if got := aliasesOf(t, l); got["adult"] != id {
		t.Errorf("its other names: %v", got)
	}
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: c.NsfwKey, Tag: id}))
	if got := aliasesOf(t, l); len(got) != 1 {
		t.Errorf("its own name was stored as another: %v", got)
	}
}

func putErr(l Store, t c.Tag) error {
	_, err := l.PutTag(ctx, 0, t)
	return err
}

func testTheNameNsfwIsTheAppsTag(t *testing.T, l Store) {
	id := nsfwTag(t, l)
	for _, kind := range []c.TagType{c.TagGeneral, c.TagMeta, c.TagArtist} {
		got, err := l.PutTag(ctx, 0, c.Tag{Type: kind, Name: "nsfw"})
		if err != nil || got != id {
			t.Errorf("a new %s tag nsfw is %d, %v; want %d", kind, got, err, id)
		}
		if got, err := l.TagNamed(ctx, kind, "NSFW"); err != nil || got != id {
			t.Errorf("the %s tag named NSFW is %d, %v; want %d", kind, got, err, id)
		}
	}
	other := makeTags(t, l, "other")[0]
	var taken *c.AliasTakenError
	if err := l.PutAlias(ctx, 0, c.Alias{Text: c.NsfwKey, Tag: other}); !errors.As(err, &taken) || taken.Tag != id {
		t.Errorf("another tag took the word: %v", err)
	}
}

func testOnlyAConfirmedTagCounts(t *testing.T, l Store) {
	ids := libFiles(t, l, 3)
	tag := nsfwTag(t, l)
	_, err := l.SaveMerges(ctx, []c.MergeOutput{{File: ids[0], Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(tag, 0.9)}}}})
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, ids[1:2], tag, c.TagRejected))
	markFiles(t, l, ids[2])
	if got, want := counting(t, l, ids...), (map[c.FileID]c.FileNsfw{ids[2]: {Own: true}}); !maps.Equal(got, want) {
		t.Errorf("counting: %v, want %v", got, want)
	}
	testkit.Same(t, "shown", query(t, l, c.Query{Nsfw: c.NsfwHide, Order: oldestFirst}), ids[:2])
	testkit.Same(t, "alone", query(t, l, c.Query{Nsfw: c.NsfwOnly}), ids[2:])
	if got := query(t, l, c.Query{}); len(got) != 3 {
		t.Errorf("a query that does not ask leaves some out: %v", got)
	}
	testkit.Must(t, l.TakeOff(ctx, 0, ids[2:], tag))
	if got := counting(t, l, ids...); len(got) != 0 {
		t.Errorf("after the tag is off: %v", got)
	}
}

func testAMarkedFolderCountsAtAnyDepth(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	deep, _ := l.DirByPath(ctx, p("/lib/a/deep"))
	lib := markDir(t, l, "/lib/a")
	if got := counting(t, l, a, b, cc); got[a] != (c.FileNsfw{By: lib}) || got[cc] != (c.FileNsfw{By: lib}) {
		t.Errorf("by the folder: %v", got)
	}
	testkit.Must(t, l.SetDirsNsfw(ctx, 0, []c.DirID{deep.ID}, true))
	if got := counting(t, l, cc)[cc]; got.By != deep.ID {
		t.Errorf("by the nearest folder: %v, want %d", got, deep.ID)
	}
	d, err := l.Dir(ctx, deep.ID)
	testkit.Must(t, err)
	if !d.Nsfw || d.NsfwBy != deep.ID {
		t.Errorf("the marked folder: %+v", d)
	}
	testkit.Must(t, l.SetDirsNsfw(ctx, 0, []c.DirID{deep.ID}, false))
	kids, err := l.ChildDirs(ctx, lib)
	testkit.Must(t, err)
	if len(kids) != 1 || kids[0].Nsfw || kids[0].NsfwBy != lib {
		t.Errorf("a folder below a marked one: %+v", kids)
	}
	ensured, err := l.EnsureDirs(ctx, []string{p("/lib/a/new"), p("/lib/out")})
	testkit.Must(t, err)
	if ensured[0].NsfwBy != lib || ensured[1].NsfwBy != 0 {
		t.Errorf("new folders: %+v", ensured)
	}
	testkit.Same(t, "shown", query(t, l, c.Query{Nsfw: c.NsfwHide}), nil)
	if got := query(t, l, c.Query{Nsfw: c.NsfwOnly, Dirs: []c.DirID{deep.ID}}); len(got) != 1 {
		t.Errorf("alone, in the folder: %v", got)
	}
	marked, err := l.NsfwDirs(ctx)
	testkit.Must(t, err)
	if len(marked) != 1 || marked[0].ID != lib {
		t.Errorf("marked folders: %+v", marked)
	}
	if err := l.SetDirsNsfw(ctx, 0, []c.DirID{lib, 9999}, false); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown folder: %v", err)
	}
	if d, _ := l.Dir(ctx, lib); !d.Nsfw {
		t.Error("a failed write took the mark off")
	}
}

func testMarkedFoldersAreUndone(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	d, _ := l.DirByPath(ctx, p("/lib/a"))
	step := newStep(t, l, "nsfw.mark")
	testkit.Must(t, l.SetDirsNsfw(ctx, step, []c.DirID{d.ID}, true))
	_, err := l.UndoStep(ctx, step)
	testkit.Must(t, err)
	if got := counting(t, l, a); len(got) != 0 {
		t.Errorf("after the undo: %v", got)
	}
	_, err = l.RedoStep(ctx, step)
	testkit.Must(t, err)
	if got := counting(t, l, a); got[a].By != d.ID {
		t.Errorf("after the redo: %v", got)
	}
}

// With marked files left out, each count is that of a library without them.
func testNsfwLeavesEveryCount(t *testing.T, l Store) {
	lib := markLibrary(t, l, "/lib")
	a, b, cc := fill(t, l)
	tags := makeTags(t, l, "x", "y")
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a, b, cc}, tags[0], c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a, cc}, tags[1], c.TagConfirmed))
	col, err := l.CreateCollection(ctx, 0, "poses")
	testkit.Must(t, err)
	_, err = l.AddToCollection(ctx, 0, col.ID, []c.FileID{a, b, cc})
	testkit.Must(t, err)
	makeSeq(t, l, "knight", []c.SequenceStep{{File: a}, {File: b}})
	markFiles(t, l, a)
	markDir(t, l, "/lib/a/deep")

	for name, q := range map[string]c.Query{
		"every file":  {Nsfw: c.NsfwHide},
		"the library": {Nsfw: c.NsfwHide, WholeLibrary: true},
		"one folder":  {Nsfw: c.NsfwHide, Dirs: []c.DirID{lib}, Recursive: true},
	} {
		got, err := l.CountTagsIn(ctx, q)
		testkit.Must(t, err)
		if want := map[c.TagID]int{tags[0]: 1}; !maps.Equal(got, want) {
			t.Errorf("%s: tags %v, want %v", name, got, want)
		}
		uses, err := l.CountTagUsesIn(ctx, q)
		testkit.Must(t, err)
		if want := map[c.TagID]c.TagUse{tags[0]: {Confirmed: 1}}; !maps.Equal(uses, want) {
			t.Errorf("%s: uses %v, want %v", name, uses, want)
		}
	}
	only, err := l.CountTagsIn(ctx, c.Query{Nsfw: c.NsfwOnly})
	testkit.Must(t, err)
	if want := map[c.TagID]int{tags[0]: 2, tags[1]: 2, nsfwTag(t, l): 1}; !maps.Equal(only, want) {
		t.Errorf("alone: %v, want %v", only, want)
	}
	cols, err := l.Collections(ctx, c.NsfwHide)
	testkit.Must(t, err)
	if len(cols) != 2 || cols[1].Files != 1 {
		t.Errorf("collections: %+v", cols)
	}
	if n, err := l.CountSequences(ctx, c.NsfwHide); err != nil || n != (c.SequenceCounts{}) {
		t.Errorf("sequences of one shown step: %+v, %v", n, err)
	}
	related, err := l.Related(ctx, tags[0], c.NsfwHide)
	testkit.Must(t, err)
	if len(related) != 0 {
		t.Errorf("related: %v", related)
	}
}

func testNsfwLeavesTheReview(t *testing.T, l Store) {
	ids := libFiles(t, l, 3)
	tags := makeTags(t, l, "x", "y")
	item := c.ReviewItem{Kind: c.ReviewUnresolved, Type: c.TagGeneral, Key: "neko", Score: 0.8, Proposed: &c.Tag{Type: c.TagGeneral, Name: "neko"}}
	out := []c.MergeOutput{
		{File: ids[0], Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(tags[0], 0.5)}}},
		{File: ids[1], Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(tags[0], 0.5), suggestion(tags[1], 0.5)}, Review: []c.ReviewItem{item}}},
	}
	_, err := l.SaveMerges(ctx, out)
	testkit.Must(t, err)
	markFiles(t, l, ids[1])

	counts, err := l.ReviewCounts(ctx, c.NsfwHide)
	testkit.Must(t, err)
	if want := (c.ReviewCounts{Suggested: 1, Files: 1}); counts != want {
		t.Errorf("counts: %+v, want %+v", counts, want)
	}
	groups, total, err := l.ReviewGroups(ctx, c.ReviewSuggested, c.ReviewFilter{Nsfw: c.NsfwHide}, 0, 10)
	testkit.Must(t, err)
	if total != 1 || len(groups) != 1 || groups[0].Files != 1 || groups[0].Sample != ids[0] {
		t.Errorf("suggestions: %d of %+v", total, groups)
	}
	if groups, total, err := l.ReviewGroups(ctx, c.ReviewUnresolved, c.ReviewFilter{Nsfw: c.NsfwHide}, 0, 10); err != nil || total != 0 || len(groups) != 0 {
		t.Errorf("new names: %d of %+v, %v", total, groups, err)
	}
	suggested, err := l.SuggestedCounts(ctx, c.NsfwHide)
	testkit.Must(t, err)
	if want := map[c.TagID]int{tags[0]: 1}; !maps.Equal(suggested, want) {
		t.Errorf("suggested: %v, want %v", suggested, want)
	}
}

func testNsfwLeavesTheBatchesAndSites(t *testing.T, l Store) {
	lib := markLibrary(t, l, "/lib")
	a, b, cc := fill(t, l)
	for _, id := range []c.FileID{a, b, cc} {
		read(t, l, id, "v1", "pixiv", "")
	}
	mixed, err := l.CreateBatch(ctx, c.Batch{Dir: lib, StartedAt: t0}, []c.FileID{a, b})
	testkit.Must(t, err)
	alone, err := l.CreateBatch(ctx, c.Batch{Dir: lib, StartedAt: t0.Add(time.Hour)}, []c.FileID{cc})
	testkit.Must(t, err)
	markFiles(t, l, a)
	markDir(t, l, "/lib/a/deep")

	page, total, err := l.BatchPage(ctx, 0, 10, c.NsfwHide)
	testkit.Must(t, err)
	if total != 1 || len(page) != 1 || page[0].ID != mixed || page[0].FileCount != 1 {
		t.Errorf("page: %d of %+v", total, page)
	}
	list, err := l.BatchList(ctx, c.BatchQuery{Nsfw: c.NsfwHide})
	testkit.Must(t, err)
	briefs, err := l.BatchBriefs(ctx, c.BatchQuery{Nsfw: c.NsfwHide})
	testkit.Must(t, err)
	if !reflect.DeepEqual(list, page) || len(briefs) != 1 {
		t.Errorf("list %+v, briefs %+v", list, briefs)
	}
	if _, ok, err := l.Batch(ctx, alone, c.NsfwHide); ok || err != nil {
		t.Errorf("a batch of marked files alone is listed: %v", err)
	}
	if _, ok, err := l.BatchOf(ctx, cc, c.NsfwHide); ok || err != nil {
		t.Errorf("its file says so: %v", err)
	}
	pictures, err := l.BatchPictures(ctx, []c.BatchID{mixed, alone}, 4, c.NsfwHide)
	testkit.Must(t, err)
	if want := map[c.BatchID][]c.FileID{mixed: {b}}; !reflect.DeepEqual(pictures, want) {
		t.Errorf("pictures: %v, want %v", pictures, want)
	}
	sites, err := l.SiteCounts(ctx, c.NsfwHide)
	testkit.Must(t, err)
	if want := []c.SiteCount{{Site: "pixiv", Files: 1}}; !reflect.DeepEqual(sites, want) {
		t.Errorf("sites: %v, want %v", sites, want)
	}
	described, err := l.CountDescriptions(ctx, "m", []string{"png"}, c.NsfwHide)
	testkit.Must(t, err)
	if described.Images != 1 || described.None != 1 {
		t.Errorf("descriptions: %+v", described)
	}
	if got, err := l.Descriptions(ctx, c.DescriptionScan{State: c.DescribedNone, Exts: []string{"png"}, Nsfw: c.NsfwHide, Limit: 9}); err != nil || got.Total != 1 || got.Files[0] != b {
		t.Errorf("not described: %+v, %v", got, err)
	}
}

func testNsfwLeavesTheFolders(t *testing.T, l Store) {
	fill(t, l)
	dirA, _ := l.DirByPath(ctx, p("/lib/a"))
	deep := markDir(t, l, "/lib/a/deep")
	ids := []c.DirID{dirA.ID, deep}
	kids, err := l.HasChildren(ctx, ids, true, c.NsfwHide)
	testkit.Must(t, err)
	if len(kids) != 0 {
		t.Errorf("a folder with only a marked one below it can be opened: %v", kids)
	}
	if kids, _ := l.HasChildren(ctx, ids, true, c.NsfwAll); !kids[dirA.ID] {
		t.Error("while they are shown it can")
	}
	counts, err := l.FileCounts(ctx, ids, true, false, c.NsfwHide)
	testkit.Must(t, err)
	if want := map[c.DirID]int{dirA.ID: 2}; !maps.Equal(counts, want) {
		t.Errorf("files: %v, want %v", counts, want)
	}
}

func testAMarkGoesWithAMoveInTheApp(t *testing.T, l Store) {
	_, _, cc := fill(t, l)
	deep := markDir(t, l, "/lib/a/deep")
	out, _ := l.EnsureDir(ctx, p("/lib/other"))
	testkit.Must(t, l.MoveDir(ctx, deep, out.ID, "renamed"))
	if got := counting(t, l, cc)[cc]; got.By != deep {
		t.Errorf("after the move: %v", got)
	}
	if d, _ := l.DirByPath(ctx, p("/lib/other/renamed")); !d.Nsfw {
		t.Errorf("the folder lost its mark: %+v", d)
	}
}

// A marked file renamed outside the app is listed as a new one before it is
// recognised by its content: it is marked from the start, whichever of the
// two the app sees first.
func testAMarkedFileRenamedOutsideStays(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	markFiles(t, l, a, b)
	testkit.Must(t, l.MarkGone(ctx, nil, []c.FileID{a}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/new"), []c.ScanEntry{entry("a2.png", 30, t0), entry("b2.png", 10, t0.Add(time.Hour)), entry("z.png", 99, t0)}))
	got := shownNames(t, l)
	if want := map[string]bool{"b2.png": true, "c.png": true, "z.png": true}; !maps.Equal(got, want) {
		t.Errorf("gone, then found: shown %v, want %v", got, want)
	}
	testkit.Must(t, l.MarkGone(ctx, nil, []c.FileID{b}))
	got = shownNames(t, l)
	if want := map[string]bool{"c.png": true, "z.png": true}; !maps.Equal(got, want) {
		t.Errorf("found, then gone: shown %v, want %v", got, want)
	}
}

// shownNames are the names of the files that do not count.
func shownNames(t *testing.T, l Store) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, id := range query(t, l, c.Query{Nsfw: c.NsfwHide}) {
		out[fileOf(t, l, id).Name] = true
	}
	return out
}

func testAMarkedFolderRenamedOutsideStays(t *testing.T, l Store) {
	fill(t, l)
	deep := markDir(t, l, "/lib/a/deep")
	testkit.Must(t, l.MarkGone(ctx, []c.DirID{deep}, nil))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a/renamed"), []c.ScanEntry{entry("c.png", 20, t0.Add(2*time.Hour))}))
	if got := shownNames(t, l); got["c.png"] {
		t.Errorf("a file of a renamed folder shows: %v", got)
	}
}

// A file taken out of a marked folder that stands has left it, as in the app.
func testAFileTakenFromAMarkedFolderLeaves(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	markDir(t, l, "/lib/a")
	testkit.Must(t, l.MarkGone(ctx, nil, []c.FileID{a}))
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/out"), []c.ScanEntry{entry("a.png", 30, t0)}))
	if got := shownNames(t, l); !got["a.png"] {
		t.Errorf("the file taken out is hidden: %v", got)
	}
}

func testAttachingKeepsAFoldersMark(t *testing.T, l Store) {
	old := scanOne(t, l, "/lib/marked", "a.png", 10, "m1")
	dir := markDir(t, l, "/lib/marked")
	testkit.Must(t, l.MarkGone(ctx, []c.DirID{dir}, nil))
	found := scanOne(t, l, "/lib/elsewhere", "a.png", 11, "m1") // another size: not marked from the start
	testkit.Must(t, l.AttachFile(ctx, found, old))
	if got := counting(t, l, old)[old]; !got.Own {
		t.Errorf("a file of a marked folder that went, found again: %v", got)
	}
}

func testNsfwTwinsFindARenamedFolder(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	entries := []c.ScanEntry{fileOf(t, l, a).ScanEntry, fileOf(t, l, b).ScanEntry, entry("other.png", 1, t0)}
	if got, err := l.NsfwTwins(ctx, entries); err != nil || len(got) != 0 {
		t.Errorf("with nothing marked: %v, %v", got, err)
	}
	lib := markDir(t, l, "/lib")
	got, err := l.NsfwTwins(ctx, entries)
	testkit.Must(t, err)
	if len(got) != 1 || got[0].Files != 2 || got[0].Dir.Name != "a" || got[0].Dir.NsfwBy != lib {
		t.Errorf("twins: %+v", got)
	}
}

func testPruneKeepsAMarkedFolder(t *testing.T, l Store) {
	fill(t, l)
	deep := markDir(t, l, "/lib/a/deep")
	_, err := l.PruneVisited(ctx, time.Now().Add(time.Hour), nil)
	testkit.Must(t, err)
	if _, err := l.Dir(ctx, deep); err != nil {
		t.Errorf("a marked folder was pruned: %v", err)
	}
}

// A path is known by the marked folder it is in, with a row or without, and
// by a tagged file there, deleted or not.
func testNsfwAtKnowsThePaths(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	path := func(id c.FileID) string {
		at, err := l.Path(ctx, id)
		testkit.Must(t, err)
		return at
	}
	own, plain := path(a), path(b)
	markFiles(t, l, a)
	markDir(t, l, "/lib/a/deep")
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{a}, t0))
	in := p("/lib/a/deep/Nudes/a.png")
	got, err := l.NsfwAt(ctx, []string{plain, own, p("/lib/a/deep"), in, p("/lib/a/deep 2/a.png")})
	testkit.Must(t, err)
	if want := (map[string]bool{own: true, p("/lib/a/deep"): true, in: true}); !maps.Equal(got, want) {
		t.Fatalf("counts at %v, want %v", got, want)
	}
}
