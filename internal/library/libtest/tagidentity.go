package libtest

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// tagIdentityTests are the store methods of tag identity (ADR 0049 §11);
// Run runs them with the rest.
var tagIdentityTests = map[string]func(*testing.T, Store){
	"AnAliasIsRefusedNeverMoved":        testAnAliasIsRefusedNeverMoved,
	"AnAliasKeepsItsOriginAndCheck":     testAnAliasKeepsItsOriginAndCheck,
	"ACharacterHasAnyNumberOfSeries":    testACharacterHasAnyNumberOfSeries,
	"SeriesFollowTheKindsAndTheMerge":   testSeriesFollowTheKindsAndTheMerge,
	"RelatedCountsConfirmedLibraryTags": testRelatedCountsConfirmedLibraryTags,
	"NameKindsAreReplacedWhole":         testNameKindsAreReplacedWhole,
	"NameKindsMarkTheFilesTheyChange":   testNameKindsMarkTheFilesTheyChange,
	"ANewNameKeepsItsKindSource":        testANewNameKeepsItsKindSource,
	"CheckAgainOutlivesTheMerge":        testCheckAgainOutlivesTheMerge,
	"SourceAuthorsAreListedOnce":        testSourceAuthorsAreListedOnce,
}

// typedTag makes a tag of a kind.
func typedTag(t *testing.T, l Store, kind c.TagType, name string) c.TagID {
	t.Helper()
	id, err := l.PutTag(ctx, 0, c.Tag{Type: kind, Name: name})
	testkit.Must(t, err)
	return id
}

func testAnAliasIsRefusedNeverMoved(t *testing.T, l Store) {
	shenhe := typedTag(t, l, c.TagCharacter, "Shenhe")
	xyz := typedTag(t, l, c.TagArtist, "xyz")
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "申鶴", Tag: shenhe, Origin: c.AliasManual}))

	err := l.PutAlias(ctx, 0, c.Alias{Text: "申鶴", Tag: xyz, Origin: c.AliasReview})
	var taken *c.AliasTakenError
	if !errors.Is(err, c.ErrAliasTaken) || !errors.As(err, &taken) || taken.Tag != shenhe {
		t.Errorf("an alias of another tag: %v, want ErrAliasTaken naming %d", err, shenhe)
	}
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "申鶴", Tag: shenhe, Origin: c.AliasImport}))
	got, err := l.Aliases(ctx)
	testkit.Must(t, err)
	if len(got) != 1 || got[0].Tag != shenhe || got[0].Origin != c.AliasManual {
		t.Errorf("aliases %+v: the alias stays with its tag, as it was made", got)
	}
	if err := l.PutAlias(ctx, 0, c.Alias{Text: "x", Tag: 999}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an alias of no tag: %v", err)
	}
}

func testAnAliasKeepsItsOriginAndCheck(t *testing.T, l Store) {
	l.SetClock(func() time.Time { return t0 })
	shenhe := typedTag(t, l, c.TagCharacter, "Shenhe")
	old := typedTag(t, l, c.TagCharacter, "shenhe (genshin impact)")
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "shenhe genshin", Tag: shenhe, Origin: c.AliasReview, Site: "danbooru"}))
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "シェンヘ", Tag: shenhe}))
	testkit.Must(t, l.CheckAlias(ctx, 0, "シェンヘ"))
	if err := l.CheckAlias(ctx, 0, "nobody"); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("checking an unknown alias: %v", err)
	}
	testkit.Must(t, l.MergeTags(ctx, 0, old, shenhe))
	got, err := l.Aliases(ctx)
	testkit.Must(t, err)
	want := []c.Alias{
		{Text: "shenhe (genshin impact)", Tag: shenhe, Origin: c.AliasMerge},
		{Text: "shenhe genshin", Tag: shenhe, Origin: c.AliasReview, Site: "danbooru"},
		{Text: "シェンヘ", Tag: shenhe, CheckedAt: t0},
	}
	if len(got) != len(want) {
		t.Fatalf("aliases %+v, want %+v", got, want)
	}
	for i, a := range got {
		w := want[i]
		if a.Text != w.Text || a.Tag != w.Tag || a.Origin != w.Origin || a.Site != w.Site || !a.CheckedAt.Equal(w.CheckedAt) {
			t.Errorf("alias %d: %+v, want %+v", i, a, w)
		}
	}
}

func testACharacterHasAnyNumberOfSeries(t *testing.T, l Store) {
	stay, fgo := typedTag(t, l, c.TagSeries, "Fate/stay night"), typedTag(t, l, c.TagSeries, "Fate/Grand Order")
	saber, rin := typedTag(t, l, c.TagCharacter, "Saber"), typedTag(t, l, c.TagCharacter, "Rin")
	coat := typedTag(t, l, c.TagGeneral, "coat")
	testkit.Must(t, l.SetSeries(ctx, 0, saber, []c.TagID{fgo, stay, fgo}))
	testkit.Must(t, l.SetSeries(ctx, 0, rin, []c.TagID{stay}))

	both := []c.TagID{min(stay, fgo), max(stay, fgo)}
	if got := tagByID(t, l)[saber].Series; !slices.Equal(got, both) {
		t.Errorf("Saber's series %v, want %v", got, both)
	}
	series, err := l.Series(ctx, []c.TagID{saber, rin, coat})
	testkit.Must(t, err)
	if want := map[c.TagID][]c.TagID{saber: both, rin: {stay}}; !reflect.DeepEqual(series, want) {
		t.Errorf("series %v, want %v", series, want)
	}
	chars, err := l.Characters(ctx, stay)
	testkit.Must(t, err)
	if want := []c.TagID{min(saber, rin), max(saber, rin)}; !slices.Equal(chars, want) {
		t.Errorf("characters of stay night %v, want %v", chars, want)
	}
	for name, err := range map[string]error{
		"a general tag's series": l.SetSeries(ctx, 0, coat, []c.TagID{stay}),
		"a general tag as one":   l.SetSeries(ctx, 0, rin, []c.TagID{coat}),
		"an unknown series":      l.SetSeries(ctx, 0, rin, []c.TagID{999}),
	} {
		if !errors.Is(err, c.ErrNoRow) {
			t.Errorf("%s: %v, want ErrNoRow", name, err)
		}
	}
	testkit.Must(t, l.SetSeries(ctx, 0, saber, nil))
	if got := tagByID(t, l)[saber].Series; got != nil {
		t.Errorf("cleared, Saber has %v", got)
	}
}

func testSeriesFollowTheKindsAndTheMerge(t *testing.T, l Store) {
	stay, fate := typedTag(t, l, c.TagSeries, "stay night"), typedTag(t, l, c.TagSeries, "Fate")
	fgo := typedTag(t, l, c.TagSeries, "FGO")
	saber, rin := typedTag(t, l, c.TagCharacter, "Saber"), typedTag(t, l, c.TagCharacter, "Rin")
	testkit.Must(t, l.SetSeries(ctx, 0, saber, []c.TagID{stay, fgo}))
	testkit.Must(t, l.SetSeries(ctx, 0, rin, []c.TagID{stay, fate}))

	testkit.Must(t, l.MergeTags(ctx, 0, stay, fate)) // stay night's characters go to Fate
	testkit.Must(t, l.DeleteTag(ctx, 0, fgo))
	series, err := l.Series(ctx, []c.TagID{saber, rin})
	testkit.Must(t, err)
	if want := map[c.TagID][]c.TagID{saber: {fate}, rin: {fate}}; !reflect.DeepEqual(series, want) {
		t.Errorf("after the merge and the delete: %v, want %v", series, want)
	}
	_, err = l.PutTag(ctx, 0, c.Tag{ID: rin, Type: c.TagPerson, Name: "Rin"})
	testkit.Must(t, err)
	if chars, _ := l.Characters(ctx, fate); !slices.Equal(chars, []c.TagID{saber}) {
		t.Errorf("a character that became a person kept its series: %v", chars)
	}
	_, err = l.PutTag(ctx, 0, c.Tag{ID: fate, Type: c.TagMeta, Name: "Fate", Series: []c.TagID{fgo}})
	testkit.Must(t, err)
	if series, _ := l.Series(ctx, []c.TagID{saber}); len(series) != 0 {
		t.Errorf("a series that became meta kept its characters: %v", series)
	}
	if got := tagByID(t, l)[fate].Series; got != nil {
		t.Errorf("PutTag wrote series: %v", got)
	}
}

func testRelatedCountsConfirmedLibraryTags(t *testing.T, l Store) {
	ids := libFiles(t, l, 4)
	outside := scanOne(t, l, "/elsewhere", "o.png", 1, "")
	shenhe := typedTag(t, l, c.TagCharacter, "Shenhe")
	xyz, abc := typedTag(t, l, c.TagArtist, "xyz"), typedTag(t, l, c.TagArtist, "abc")
	ganyu := typedTag(t, l, c.TagCharacter, "Ganyu")
	testkit.Must(t, l.SetState(ctx, 0, append([]c.FileID{outside}, ids[:3]...), shenhe, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{ids[0], ids[1], outside}, xyz, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{ids[2]}, abc, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{ids[2]}, ganyu, c.TagRejected))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{ids[3]}, ganyu, c.TagConfirmed)) // not with Shenhe
	testkit.Must(t, saveMerge(l, ids[1], c.MergeResult{Assignments: []c.TagAssignment{suggestion(abc, 0.9)}}))

	got, err := l.Related(ctx, shenhe, c.NsfwAll)
	testkit.Must(t, err)
	want := []c.TagCooccurrence{{Tag: xyz, Files: 2}, {Tag: abc, Files: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("related to Shenhe %+v, want %+v: confirmed on both, library files only", got, want)
	}
	if got, err := l.Related(ctx, 999, c.NsfwAll); err != nil || len(got) != 0 {
		t.Errorf("an unknown tag: %+v, %v", got, err)
	}
}

func testNameKindsAreReplacedWhole(t *testing.T, l Store) {
	testkit.Must(t, l.PutNameKinds(ctx, []c.NameKind{
		{Key: "xyz", Kind: c.TagArtist, Files: 34},
		{Key: "xyz", Kind: c.TagCharacter, Files: 2},
		{Key: "xyz", Kind: c.TagGeneral, Files: 2},
		{Key: "old", Kind: c.TagGeneral, Files: 5},
		{Key: "none", Kind: c.TagArtist},
	}, c.NamesDue{}))
	got, err := l.NameKinds(ctx, []string{"xyz", "none", "other"})
	testkit.Must(t, err)
	want := map[string][]c.NameKind{"xyz": {
		{Key: "xyz", Kind: c.TagArtist, Files: 34},
		{Key: "xyz", Kind: c.TagCharacter, Files: 2},
		{Key: "xyz", Kind: c.TagGeneral, Files: 2},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("name kinds %+v, want %+v", got, want)
	}
	testkit.Must(t, l.PutNameKinds(ctx, []c.NameKind{{Key: "new", Kind: c.TagPerson, Files: 3}}, c.NamesDue{}))
	got, err = l.NameKinds(ctx, []string{"xyz", "old", "new"})
	testkit.Must(t, err)
	if want := map[string][]c.NameKind{"new": {{Key: "new", Kind: c.TagPerson, Files: 3}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("after a new census %+v, want %+v", got, want)
	}
}

// The files of the names whose guessed kind a census changed are marked
// for the merge with it.
func testNameKindsMarkTheFilesTheyChange(t *testing.T, l Store) {
	ids := libFiles(t, l, 3)
	item := func(key string) c.MergeResult {
		return c.MergeResult{Review: []c.ReviewItem{{Kind: c.ReviewUnresolved, Type: c.TagGeneral, Key: key, Score: 0.8, Proposed: &c.Tag{Type: c.TagGeneral, Name: key}}}}
	}
	mergeAll(t, l)
	testkit.Must(t, saveMerge(l, ids[0], item("lena")))
	testkit.Must(t, saveMerge(l, ids[1], item("other")))
	mira := makeTags(t, l, "Mira")[0]
	testkit.Must(t, saveMerge(l, ids[2], c.MergeResult{Assignments: []c.TagAssignment{suggestion(mira, 0.9)}}))
	kinds := []c.NameKind{{Key: "lena", Kind: c.TagPerson, Files: 3}}
	testkit.Must(t, l.PutNameKinds(ctx, kinds, c.NamesDue{Tags: []c.TagID{mira}, Keys: []string{"lena"}}))
	for i, want := range []bool{true, false, true} {
		if due, err := l.IsMergeDue(ctx, ids[i]); err != nil || due != want {
			t.Errorf("file %d due for the merge: %v, %v; want %v", i, due, err, want)
		}
	}
}

func testANewNameKeepsItsKindSource(t *testing.T, l Store) {
	ids := libFiles(t, l, 1)
	item := c.ReviewItem{
		Kind: c.ReviewUnresolved, Type: c.TagArtist, Key: "xyz", Score: 0.8, KindSource: c.KindStated,
		Proposed: &c.Tag{Type: c.TagCharacter, Name: "Saber", Series: []c.TagID{4, 9}},
	}
	testkit.Must(t, saveMerge(l, ids[0], c.MergeResult{Review: []c.ReviewItem{item}}))
	got, err := l.ReviewItems(ctx, c.ReviewUnresolved, -1)
	testkit.Must(t, err)
	if len(got) != 1 || got[0].KindSource != c.KindStated || !slices.Equal(got[0].Proposed.Series, []c.TagID{4, 9}) {
		t.Errorf("review items %+v", got)
	}
}

// recheckItem is a Check again item of the tag on a file, about an other
// name.
func recheckItem(file c.FileID, tag c.TagID, alias string) c.ReviewItem {
	return c.ReviewItem{
		File: file, Kind: c.ReviewRecheck, Type: c.TagCharacter, Key: c.ReviewKey([]c.TagID{tag}), Score: 1,
		Candidates: []c.TagAssignment{{File: file, Tag: tag, State: c.TagConfirmed, Confidence: 1}},
		Raw:        []c.RawTag{{Text: alias, Score: 1}},
	}
}

func testCheckAgainOutlivesTheMerge(t *testing.T, l Store) {
	ids := libFiles(t, l, 3)
	shenhe := typedTag(t, l, c.TagCharacter, "Shenhe")
	testkit.Must(t, l.SetState(ctx, 0, ids, shenhe, c.TagConfirmed))
	testkit.Must(t, l.PutRecheck(ctx, []c.ReviewItem{
		recheckItem(ids[0], shenhe, "xyz"), recheckItem(ids[1], shenhe, "xyz"), recheckItem(999, shenhe, "xyz"),
	}))
	testkit.Must(t, l.PutRecheck(ctx, []c.ReviewItem{recheckItem(ids[1], shenhe, "xyz")})) // replaces its own
	testkit.Must(t, saveMerge(l, ids[0], c.MergeResult{}))
	_, err := l.SaveMerges(ctx, []c.MergeOutput{{File: ids[1]}})
	testkit.Must(t, err)

	counts, err := l.ReviewCounts(ctx, c.NsfwAll)
	testkit.Must(t, err)
	if want := (c.ReviewCounts{Recheck: 2, Files: 2}); counts != want {
		t.Errorf("counts %+v, want %+v: the merge keeps Check again", counts, want)
	}
	groups, total, err := l.ReviewGroups(ctx, c.ReviewRecheck, c.ReviewFilter{}, 0, 10)
	testkit.Must(t, err)
	want := []c.ReviewGroup{{
		Kind: c.ReviewRecheck, Key: c.ReviewKey([]c.TagID{shenhe}), Type: c.TagCharacter, Name: "xyz",
		Files: 2, Score: 1, Sample: ids[0],
	}}
	if total != 1 || !reflect.DeepEqual(groups, want) {
		t.Errorf("groups %+v (%d), want %+v", groups, total, want)
	}
	testkit.Must(t, l.ResolveRecheck(ctx, ids[:1], shenhe))
	files, err := l.ReviewGroupFiles(ctx, c.ReviewRecheck, c.ReviewKey([]c.TagID{shenhe}))
	testkit.Must(t, err)
	if len(files) != 1 || files[0].File != ids[1] {
		t.Errorf("after the answer on one file: %+v", files)
	}
}

func testSourceAuthorsAreListedOnce(t *testing.T, l Store) {
	for _, s := range []c.Source{
		{Site: "pixiv", PostURL: "https://p/1", Author: "xyz", AuthorHandle: "xyz_art"},
		{Site: "pixiv", PostURL: "https://p/2", Author: "xyz"},
		{Site: "x", PostURL: "https://x/1", AuthorHandle: "abc"},
		{Site: "x", PostURL: "https://x/2"},
	} {
		_, err := l.PutSource(ctx, s)
		testkit.Must(t, err)
	}
	got, err := l.SourceAuthors(ctx)
	testkit.Must(t, err)
	if want := []string{"abc", "xyz", "xyz_art"}; !slices.Equal(got, want) {
		t.Errorf("authors %v, want %v", got, want)
	}
}
