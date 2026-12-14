package libtest

import (
	"encoding/json"
	"slices"
	"testing"

	"reflib/internal/search"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Full-text search (ADR 0045): the index kept in step with every write of
// the text it holds, its rows found by words, in the scope asked for, and
// ranked by the best match.

var searchTests = map[string]func(*testing.T, Store){
	"SearchIndexIsKeptInStep":            testSearchIndexIsKeptInStep,
	"SearchIndexFollowsTheTags":          testSearchIndexFollowsTheTags,
	"SearchIndexDropsAPurgedFile":        testSearchIndexDropsAPurgedFile,
	"SearchIndexLeavesAFolderTakenOut":   testSearchIndexLeavesAFolderTakenOut,
	"SearchIndexKeepsAFileMarkedAgain":   testSearchIndexKeepsAFileMarkedAgain,
	"SearchIndexWritesAChunkAtOnce":      testSearchIndexWritesAChunkAtOnce,
	"SearchIndexIsMadeAgain":             testSearchIndexIsMadeAgain,
	"SearchFindsWordsInTheirScope":       testSearchFindsWordsInTheirScope,
	"SearchWordsPrefixesPhrasesAndMinus": testSearchWordsPrefixesPhrasesAndMinus,
	"SearchTagSetsAndBestMatch":          testSearchTagSetsAndBestMatch,
	"SearchFindsJapaneseAndChinese":      testSearchFindsJapaneseAndChinese,
	"PunctuationIsSearchedAsText":        testPunctuationIsSearchedAsText,
	"TheSameLibraryMarkMarksNothing":     testTheSameLibraryMarkMarksNothing,
}

// words is the words of a search as the field's syntax reads them.
func words(text string) []c.SearchWord { return search.Parse(text).Words }

// library fills the store and makes /lib a library folder: a.png and b.png
// in /lib/a, c.png in /lib/a/deep. The index then covers all three.
func library(t *testing.T, l Store) (a, b, cc c.FileID) {
	t.Helper()
	a, b, cc = fill(t, l)
	lib, err := l.EnsureDir(ctx, p("/lib"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetLibrary(ctx, lib.ID, true))
	indexAll(t, l)
	return a, b, cc
}

// indexAll does what the indexer does until nothing is due.
func indexAll(t *testing.T, l Store) {
	t.Helper()
	for range 100 {
		n, err := search.IndexChunk(ctx, l, 50)
		testkit.Must(t, err)
		if n == 0 {
			return
		}
	}
	t.Fatal("the index never settled")
}

// due is the due files of the library, by ID.
func due(t *testing.T, l Store) []c.FileID {
	t.Helper()
	got, err := l.SearchDue(ctx, 1000)
	testkit.Must(t, err)
	var out []c.FileID
	for _, d := range got {
		if d.InLibrary {
			out = append(out, d.File)
		}
	}
	slices.Sort(out)
	return out
}

// found is the files a search of the whole library finds, by ID.
func found(t *testing.T, l Store, text string) []c.FileID {
	t.Helper()
	got := query(t, l, c.Query{Words: words(text), WholeLibrary: true})
	slices.Sort(got)
	return got
}

func coverage(t *testing.T, l Store, files, indexed int) {
	t.Helper()
	got, err := l.SearchCoverage(ctx)
	testkit.Must(t, err)
	if got.Files != files || got.Indexed != indexed {
		t.Errorf("coverage %+v, want %d of %d", got, indexed, files)
	}
}

func rawTags(file c.FileID, texts ...string) c.Evidence {
	tags := []c.RawTag{}
	for _, t := range texts {
		tags = append(tags, c.RawTag{Text: t, Score: 1})
	}
	payload, _ := json.Marshal(tags)
	return c.Evidence{File: file, Producer: c.ProducerSidecar, Model: "txt", Kind: c.EvidenceRawTags, Payload: payload}
}

func testSearchIndexIsKeptInStep(t *testing.T, l Store) {
	a, b, cc := library(t, l)
	testkit.Same(t, "nothing due once indexed", due(t, l), nil)
	coverage(t, l, 3, 3)

	testkit.Must(t, l.SetNote(ctx, 0, a, "Golden armor at dusk"))
	testkit.Same(t, "a note marks the file", due(t, l), []c.FileID{a})
	coverage(t, l, 3, 2)
	indexAll(t, l)
	testkit.Same(t, "a word of the note", found(t, l, "golden"), []c.FileID{a})

	dir, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	testkit.Must(t, l.MoveFile(ctx, b, dir.ID, "dragonKnight.png", c.KindImage))
	testkit.Same(t, "a rename marks the file", due(t, l), []c.FileID{b})
	indexAll(t, l)
	testkit.Same(t, "a word of the name, split at the case change", found(t, l, "knight"), []c.FileID{b})

	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{rawTags(cc, "hatsune_miku", "vocaloid")}))
	testkit.Same(t, "a sidecar marks the file", due(t, l), []c.FileID{cc})
	meta, _ := json.Marshal(map[string]string{"png.Title": "Ärmor study"})
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{{File: a, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: meta}}))
	src, err := l.PutSource(ctx, c.Source{Site: "pixiv", PostURL: "https://example.com/1", Caption: "Moonlit study"})
	testkit.Must(t, err)
	testkit.Must(t, l.LinkSource(ctx, b, src))
	testkit.Same(t, "metadata and a source mark theirs", due(t, l), []c.FileID{a, b, cc})
	indexAll(t, l)
	testkit.Same(t, "a sidecar's tag", found(t, l, "miku"), []c.FileID{cc})
	testkit.Same(t, "a title without its diacritics", found(t, l, "armor"), []c.FileID{a})
	testkit.Same(t, "a post's caption", found(t, l, "moonlit"), []c.FileID{b})
	testkit.Same(t, "the words of several fields", found(t, l, "study"), []c.FileID{a, b})
	coverage(t, l, 3, 3)
}

func testSearchIndexFollowsTheTags(t *testing.T, l Store) {
	a, b, _ := library(t, l)
	rim, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	testkit.Must(t, err)
	testkit.Must(t, saveMerge(l, b, c.MergeResult{Assignments: []c.TagAssignment{{Tag: rim, Confidence: 0.9}}}))
	testkit.Same(t, "a suggestion is not indexed", due(t, l), nil)

	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, rim, c.TagConfirmed))
	testkit.Same(t, "a confirmed tag marks the file", due(t, l), []c.FileID{a})
	indexAll(t, l)
	testkit.Same(t, "the tag's name", found(t, l, "rim"), []c.FileID{a})

	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "halo", Tag: rim}))
	testkit.Same(t, "an alias marks the tag's files", due(t, l), []c.FileID{a})
	indexAll(t, l)
	testkit.Same(t, "the alias", found(t, l, "halo"), []c.FileID{a})

	_, err = l.PutTag(ctx, 0, c.Tag{ID: rim, Type: c.TagGeneral, Name: "edge light"})
	testkit.Must(t, err)
	testkit.Same(t, "a rename marks the tag's files", due(t, l), []c.FileID{a})
	indexAll(t, l)
	testkit.Same(t, "the new name", found(t, l, "edge"), []c.FileID{a})
	testkit.Same(t, "not the old one", found(t, l, "rim"), nil)

	testkit.Must(t, l.TakeOff(ctx, 0, []c.FileID{a}, rim))
	testkit.Same(t, "a tag taken off marks the file", due(t, l), []c.FileID{a})
	indexAll(t, l)
	testkit.Same(t, "the tag is gone from the index", found(t, l, "edge"), nil)

	glow, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "glow"})
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, glow, c.TagConfirmed))
	indexAll(t, l)
	testkit.Must(t, l.MergeTags(ctx, 0, glow, rim))
	testkit.Same(t, "a merge marks the files", due(t, l), []c.FileID{b})
	indexAll(t, l)
	testkit.Same(t, "the tag merged into", found(t, l, "edge"), []c.FileID{b})
	testkit.Same(t, "the old name, now an alias", found(t, l, "glow"), []c.FileID{b})
	testkit.Must(t, l.DeleteTag(ctx, 0, rim))
	testkit.Same(t, "a deleted tag marks its files", due(t, l), []c.FileID{b})
	indexAll(t, l)
	testkit.Same(t, "a deleted tag is not found", found(t, l, "edge"), nil)
}

func testSearchIndexDropsAPurgedFile(t *testing.T, l Store) {
	a, _, _ := library(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, a, "unicorn"))
	indexAll(t, l)
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a}))
	removed, err := l.RemoveMissing(ctx, []c.FileID{a})
	testkit.Must(t, err)
	testkit.Same(t, "purged", removed, []c.FileID{a})
	testkit.Same(t, "nothing due for a purged file", due(t, l), nil)
	coverage(t, l, 2, 2)
	testkit.Same(t, "a purged file is not found", query(t, l, c.Query{Words: words("unicorn"), Missing: true}), nil)
}

func testSearchIndexLeavesAFolderTakenOut(t *testing.T, l Store) {
	a, b, cc := library(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, a, "unicorn"))
	testkit.Must(t, l.SetNote(ctx, 0, cc, "unicorn"))
	indexAll(t, l)
	lib, err := l.EnsureDir(ctx, p("/lib"))
	testkit.Must(t, err)
	deep, err := l.EnsureDir(ctx, p("/lib/a/deep"))
	testkit.Must(t, err)

	testkit.Must(t, l.SetExcluded(ctx, deep.ID, c.ExcludedBySetting))
	indexAll(t, l)
	testkit.Same(t, "an excluded folder's files leave the index", found(t, l, "unicorn"), []c.FileID{a})
	testkit.Same(t, "outside the library a note is not searched", query(t, l, c.Query{Words: words("unicorn"), Dirs: []c.DirID{deep.ID}}), nil)
	testkit.Same(t, "the name still is", query(t, l, c.Query{Words: words("c.pn"), Dirs: []c.DirID{deep.ID}}), []c.FileID{cc})

	testkit.Must(t, l.SetLibrary(ctx, lib.ID, false))
	indexAll(t, l)
	coverage(t, l, 0, 0)
	testkit.Same(t, "a folder taken out leaves the index", query(t, l, c.Query{Words: words("unicorn")}), nil)

	testkit.Must(t, l.SetLibrary(ctx, lib.ID, true))
	testkit.Must(t, l.SetExcluded(ctx, deep.ID, ""))
	testkit.Same(t, "back in the library, its files are due", due(t, l), []c.FileID{a, b, cc})
	indexAll(t, l)
	testkit.Same(t, "and found again", found(t, l, "unicorn"), []c.FileID{a, cc})
}

func testSearchIndexKeepsAFileMarkedAgain(t *testing.T, l Store) {
	a, _, _ := library(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, a, "first"))
	listed, err := l.SearchDue(ctx, 10)
	testkit.Must(t, err)
	testkit.Must(t, l.SetNote(ctx, 0, a, "second")) // while the indexer writes the row of "first"
	doc := search.Build(search.Input{File: c.File{ID: a, ScanEntry: c.ScanEntry{Name: "a.png"}, Note: "first"}}).Doc(a)
	testkit.Must(t, l.SaveSearch(ctx, listed, []c.SearchDoc{doc}))
	testkit.Same(t, "a file marked again stays due", due(t, l), []c.FileID{a})
	indexAll(t, l)
	testkit.Same(t, "its last text is found", found(t, l, "second"), []c.FileID{a})
	testkit.Same(t, "not the one before", found(t, l, "first"), nil)
}

// A chunk's rows are written together: each file's own text, quotes and
// accents kept, and no row for a file purged after it was listed; every
// mark listed is taken off.
func testSearchIndexWritesAChunkAtOnce(t *testing.T, l Store) {
	a, b, cc := library(t, l)
	notes := map[c.FileID]string{a: `the "golden" armour`, b: "Ünïcode café", cc: `back\slash 'gold'`}
	for id, note := range notes {
		testkit.Must(t, l.SetNote(ctx, 0, id, note))
	}
	listed, err := l.SearchDue(ctx, 10)
	testkit.Must(t, err)
	if len(listed) != 3 {
		t.Fatalf("%d listed; want 3", len(listed))
	}
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{cc}))
	_, err = l.RemoveMissing(ctx, []c.FileID{cc}) // purged while the indexer builds the rows
	testkit.Must(t, err)
	var docs []c.SearchDoc
	for _, id := range []c.FileID{a, b, cc} {
		in := search.Input{File: c.File{ID: id, ScanEntry: c.ScanEntry{Name: "x.png"}, Note: notes[id]}}
		docs = append(docs, search.Build(in).Doc(id))
	}
	testkit.Must(t, l.SaveSearch(ctx, listed, docs))
	testkit.Same(t, "nothing due", due(t, l), nil)
	testkit.Same(t, "a quoted word", found(t, l, "golden"), []c.FileID{a})
	testkit.Same(t, "accents", found(t, l, "unicode"), []c.FileID{b})
	testkit.Same(t, "the purged file has no row", found(t, l, "gold"), nil)
	coverage(t, l, 2, 2)
}

func testSearchIndexIsMadeAgain(t *testing.T, l Store) {
	a, b, cc := library(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, b, "unicorn"))
	indexAll(t, l)
	testkit.Must(t, l.ResetSearch(ctx))
	testkit.Same(t, "an emptied index finds no note", found(t, l, "unicorn"), nil)
	testkit.Same(t, "every file is due", due(t, l), []c.FileID{a, b, cc})
	coverage(t, l, 3, 0)
	indexAll(t, l)
	testkit.Same(t, "made again", found(t, l, "unicorn"), []c.FileID{b})
	coverage(t, l, 3, 3)
}

func testSearchFindsWordsInTheirScope(t *testing.T, l Store) {
	a, b, cc := library(t, l)
	for _, id := range []c.FileID{a, b, cc} {
		testkit.Must(t, l.SetNote(ctx, 0, id, "unicorn"))
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/other"), []c.ScanEntry{entry("unicorn.png", 5, t0)}))
	indexAll(t, l)
	dirA, err := l.EnsureDir(ctx, p("/lib/a"))
	testkit.Must(t, err)
	other, err := l.EnsureDir(ctx, p("/other"))
	testkit.Must(t, err)
	outside := query(t, l, c.Query{Dirs: []c.DirID{other.ID}})
	q := c.Query{Words: words("unicorn"), Dirs: []c.DirID{dirA.ID}, Order: oldestFirst}
	testkit.Same(t, "this folder", query(t, l, q), []c.FileID{a, b})
	q.Recursive, q.InLibrary = true, true
	testkit.Same(t, "and below", query(t, l, q), []c.FileID{a, b, cc})
	testkit.Same(t, "the whole library", query(t, l, c.Query{Words: words("unicorn"), WholeLibrary: true, Order: oldestFirst}), []c.FileID{a, b, cc})
	testkit.Same(t, "outside the library by name", query(t, l, c.Query{Words: words("unic"), Dirs: []c.DirID{other.ID}}), outside)
	everywhere := query(t, l, c.Query{Words: words("unicorn")})
	slices.Sort(everywhere)
	testkit.Same(t, "everywhere", everywhere, append([]c.FileID{a, b, cc}, outside...))
}

func testSearchWordsPrefixesPhrasesAndMinus(t *testing.T, l Store) {
	a, b, cc := library(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, a, "golden armor"))
	testkit.Must(t, l.SetNote(ctx, 0, b, "armory of gold"))
	testkit.Must(t, l.SetNote(ctx, 0, cc, "ＧＯＬＤＥＮ ARMOR"))
	indexAll(t, l)
	testkit.Same(t, "whole words", found(t, l, "armor"), []c.FileID{a, cc})
	testkit.Same(t, "a prefix", found(t, l, "arm*"), []c.FileID{a, b, cc})
	testkit.Same(t, "a phrase", found(t, l, `"golden armor"`), []c.FileID{a, cc})
	testkit.Same(t, "both words", found(t, l, "gold armory"), []c.FileID{b})
	testkit.Same(t, "without a word", found(t, l, "arm* -golden"), []c.FileID{b})
	testkit.Same(t, "not even in the name", found(t, l, "-b.png"), []c.FileID{a, cc})
	testkit.Same(t, "a word in no file", found(t, l, "dragon"), nil)
}

// Japanese, Chinese and Korean are held as overlapping pairs of
// characters: any part of a run is found, of one character too, and the
// same in both stores.
func testSearchFindsJapaneseAndChinese(t *testing.T, l Store) {
	a, b, cc := library(t, l)
	testkit.Must(t, l.SetNote(ctx, 0, a, "今日の初音ミクさん ｍｉｋｕ初音ミク"))
	testkit.Must(t, l.SetNote(ctx, 0, b, "黒い猫と白い犬"))
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{rawTags(cc, "中文搜索", "한국어 검색", "golden armor")}))
	indexAll(t, l)
	cases := []struct {
		query string
		want  []c.FileID
	}{
		{"初音ミク", []c.FileID{a}},        // kanji and katakana
		{"ミクさん", []c.FileID{a}},        // katakana and hiragana
		{"の", []c.FileID{a}},           // one character within a run
		{"猫", []c.FileID{b}},           // one character at the end of a pair
		{"犬", []c.FileID{b}},           // one character ending a run
		{"白い", []c.FileID{b}},          // two characters
		{"い", []c.FileID{b}},           // one, in two places
		{"黒い猫と白い犬が好き", nil},            // longer than the text
		{"猫と犬", nil},                   // not one after another
		{"miku初音", []c.FileID{a}},      // Latin and kanji in one word
		{"MIKU 初音ミク", []c.FileID{a}},   // two words, full-width folded in the text
		{"ｍｉｋｕ", []c.FileID{a}},        // full-width typed
		{`"miku 初音ミク"`, []c.FileID{a}}, // a phrase across the scripts
		{"搜索", []c.FileID{cc}},         // Chinese
		{"中文搜", []c.FileID{cc}},
		{"국어", []c.FileID{cc}}, // Korean
		{"初音* -猫", []c.FileID{a}},
		{"-の", []c.FileID{b, cc}},
		{"みく", nil}, // hiragana is not katakana
		{"golden", []c.FileID{cc}},
	}
	for _, tc := range cases {
		testkit.Same(t, tc.query, found(t, l, tc.query), tc.want)
	}
	best := []c.SortBy{{Key: c.SortMatch}}
	testkit.Same(t, "ranked", query(t, l, c.Query{Words: words("い"), Order: best}), []c.FileID{b})
}

func testSearchTagSetsAndBestMatch(t *testing.T, l Store) {
	a, b, cc := library(t, l)
	x, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagCharacter, Name: "x"})
	testkit.Must(t, err)
	y, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagSeries, Name: "x"})
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, x, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, y, c.TagConfirmed))
	testkit.Same(t, "one tag of a set", query(t, l, c.Query{TagSets: [][]c.TagID{{x, y}}, Order: oldestFirst}), []c.FileID{a, b})
	testkit.Same(t, "each set", query(t, l, c.Query{TagSets: [][]c.TagID{{x, y}, {y}}}), []c.FileID{b})

	testkit.Must(t, l.SetNote(ctx, 0, a, "armor and more words that make this note a long one"))
	testkit.Must(t, l.SetNote(ctx, 0, b, "armor armor armor"))
	dir, err := l.EnsureDir(ctx, p("/lib/a/deep"))
	testkit.Must(t, err)
	testkit.Must(t, l.MoveFile(ctx, cc, dir.ID, "armorless.png", c.KindImage))
	indexAll(t, l)
	best := []c.SortBy{{Key: c.SortMatch}}
	testkit.Same(t, "best match first, a name alone last", query(t, l, c.Query{Words: words("armor"), Order: best}), []c.FileID{b, a, cc})
	worst := []c.SortBy{{Key: c.SortMatch, Ascending: true}}
	testkit.Same(t, "turned round", query(t, l, c.Query{Words: words("armor"), Order: worst}), []c.FileID{cc, a, b})
	testkit.Same(t, "no words: the order after it", query(t, l, c.Query{Order: append(best, oldestFirst...)}), []c.FileID{a, b, cc})
}

// A folder's marks set again as they are make nothing due for the index,
// and an unknown folder's mark is an error.
func testTheSameLibraryMarkMarksNothing(t *testing.T, l Store) {
	library(t, l)
	lib, err := l.DirByPath(ctx, p("/lib"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetLibrary(ctx, lib.ID, true))
	testkit.Must(t, l.SetExcluded(ctx, lib.ID, ""))
	if got, err := l.SearchDue(ctx, 10); err != nil || len(got) != 0 {
		t.Errorf("setting a folder's marks again made %v due, %v", got, err)
	}
	if err := l.SetLibrary(ctx, 9999, true); err == nil {
		t.Error("an unknown folder is no error")
	}
}
