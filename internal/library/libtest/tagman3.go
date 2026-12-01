package libtest

import (
	"errors"
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

// tagman3Tests are the store methods of the tag manager's second half
// (ADR 0045 §9, board 38); Run runs them with the rest.
var tagman3Tests = map[string]func(*testing.T, Store){
	"SuggestedTagsAreCountedAndSpared":     testSuggestedTagsAreCountedAndSpared,
	"NotDuplicatesAreKeptAndDropped":       testNotDuplicatesAreKeptAndDropped,
	"NewNamesAreFilteredToSites":           testNewNamesAreFilteredToSites,
	"ReviewGroupsAreFilteredBySiteAndFrom": testReviewGroupsAreFilteredBySiteAndFrom,
}

func testSuggestedTagsAreCountedAndSpared(t *testing.T, l Store) {
	noSeeds(t, l)
	ids := libFiles(t, l, 2)
	outside := scanOne(t, l, "/elsewhere", "o.png", 1, "")
	tags := makeTags(t, l, "kagamine rin", "kafka", "tmp")
	rin, kafka, tmp := tags[0], tags[1], tags[2]
	_, err := l.SaveMerges(ctx, []c.MergeOutput{
		{File: ids[0], Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(rin, 0.9), suggestion(kafka, 0.8)}}},
		{File: ids[1], Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(rin, 0.7)}}},
		{File: outside, Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(rin, 0.9)}}},
	})
	must(t, err)
	must(t, l.SetState(ctx, 0, []c.FileID{ids[1]}, kafka, c.TagConfirmed))

	counts, err := l.SuggestedCounts(ctx)
	must(t, err)
	// Only the library's files count; a confirmed row is not a suggestion.
	if want := map[c.TagID]int{rin: 2, kafka: 1}; !reflect.DeepEqual(counts, want) {
		t.Errorf("suggested %v, want %v", counts, want)
	}
	gone, err := l.DeleteEmptyTags(ctx, 0)
	must(t, err)
	if want := []c.TagID{tmp}; !reflect.DeepEqual(gone, want) {
		t.Errorf("deleted %v, want %v: a tag only suggested is spared", gone, want)
	}
}

func testNotDuplicatesAreKeptAndDropped(t *testing.T, l Store) {
	tags := makeTags(t, l, "rim light", "rim lite", "aemeath", "aemeth", "other")
	rim, lite, aem, aemeth, other := tags[0], tags[1], tags[2], tags[3], tags[4]
	must(t, l.SetNotDuplicate(ctx, 0, c.TagPair{A: lite, B: rim})) // either way round
	must(t, l.SetNotDuplicate(ctx, 0, c.NewTagPair(rim, lite)))    // twice is once
	must(t, l.SetNotDuplicate(ctx, 0, c.NewTagPair(aem, aemeth)))
	must(t, l.SetNotDuplicate(ctx, 0, c.NewTagPair(other, aemeth)))
	if err := l.SetNotDuplicate(ctx, 0, c.NewTagPair(rim, 999)); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a pair with an unknown tag: %v", err)
	}
	if err := l.SetNotDuplicate(ctx, 0, c.NewTagPair(rim, rim)); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a tag paired with itself: %v", err)
	}
	pairs := func() []c.TagPair {
		t.Helper()
		got, err := l.NotDuplicates(ctx)
		must(t, err)
		return got
	}
	want := []c.TagPair{c.NewTagPair(rim, lite), c.NewTagPair(aem, aemeth), c.NewTagPair(aemeth, other)}
	if got := pairs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("pairs %v, want %v", got, want)
	}
	must(t, l.DeleteTag(ctx, 0, lite))
	// A merge drops the pairs of both tags: aemeath's with aemeth, and other's into it.
	must(t, l.MergeTags(ctx, 0, other, aem))
	if got := pairs(); len(got) != 0 {
		t.Errorf("pairs left after a delete and a merge: %v", got)
	}
}

func testNewNamesAreFilteredToSites(t *testing.T, l Store) {
	ids, _ := reviewFixture(t, l) // neko on files 0 and 1, inu on file 2
	must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[1], Version: "v1", Site: c.SiteUnknown}))
	must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[2], Version: "v1", Site: "pixiv"}))
	sited := c.ReviewFilter{FromSites: true}
	groups, total, err := l.ReviewGroups(ctx, c.ReviewUnresolved, sited, 0, 10)
	must(t, err)
	if total != 1 || len(groups) != 1 || groups[0].Key != "inu" || groups[0].Site != "pixiv" {
		t.Errorf("from sites %+v (%d), want inu alone", groups, total)
	}
	counts, err := l.ReviewCounts(ctx)
	must(t, err)
	if counts.NewNames != 2 || counts.NewNamesFromSites != 1 {
		t.Errorf("counts %+v", counts)
	}
	must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[0], Version: "v1", Site: "danbooru"}))
	if _, total, err = l.ReviewGroups(ctx, c.ReviewUnresolved, sited, 0, 10); err != nil || total != 2 {
		t.Errorf("with a site on neko's first file: %d, %v", total, err)
	}
	// The filter is for new names; the other kinds list as before.
	if _, total, err = l.ReviewGroups(ctx, c.ReviewSuggested, c.ReviewFilter{}, 0, 10); err != nil || total != 1 {
		t.Errorf("suggestions: %d, %v", total, err)
	}
}

// A site keeps the groups with a file from it; From the groups with a file
// whose evidence has one of the producers, for suggestions and items both.
func testReviewGroupsAreFilteredBySiteAndFrom(t *testing.T, l Store) {
	ids, _ := reviewFixture(t, l) // neko on files 0 and 1, inu on file 2
	must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[1], Version: "v1", Site: "danbooru"}))
	must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[2], Version: "v1", Site: "pixiv"}))
	total := func(kind c.ReviewKind, f c.ReviewFilter) int {
		t.Helper()
		_, n, err := l.ReviewGroups(ctx, kind, f, 0, 10)
		must(t, err)
		return n
	}
	groups, _, err := l.ReviewGroups(ctx, c.ReviewUnresolved, c.ReviewFilter{Site: "danbooru"}, 0, 10)
	must(t, err)
	if len(groups) != 1 || groups[0].Key != "neko" || groups[0].Files != 2 {
		t.Errorf("from danbooru %+v, want neko with both its files", groups)
	}
	sidecar, tagger := []string{c.ProducerSidecar}, []string{c.ProducerTagger}
	if n := total(c.ReviewSuggested, c.ReviewFilter{From: sidecar}); n != 1 {
		t.Errorf("suggestions from a sidecar: %d", n)
	}
	if n := total(c.ReviewSuggested, c.ReviewFilter{From: tagger}); n != 0 {
		t.Errorf("suggestions from a tagger: %d", n)
	}
	if n := total(c.ReviewConflict, c.ReviewFilter{From: sidecar}); n != 1 {
		t.Errorf("conflicts from a sidecar: %d", n)
	}
	if n := total(c.ReviewConflict, c.ReviewFilter{From: tagger}); n != 0 {
		t.Errorf("conflicts from a tagger: %d", n)
	}
}
