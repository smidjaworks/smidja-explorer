package libtest

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// tagman3Tests are the store methods of the tag manager's second half
// (ADR 0045 §9, board 38); Run runs them with the rest.
var tagman3Tests = map[string]func(*testing.T, Store){
	"SuggestedTagsAreCountedAndSpared":      testSuggestedTagsAreCountedAndSpared,
	"NotDuplicatesAreKeptAndDropped":        testNotDuplicatesAreKeptAndDropped,
	"NewNamesAreFilteredToSites":            testNewNamesAreFilteredToSites,
	"ReviewGroupsAreFilteredBySiteAndFrom":  testReviewGroupsAreFilteredBySiteAndFrom,
	"ReviewGroupsAreFilteredByModelAndRule": testReviewGroupsAreFilteredByModelAndRule,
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
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{ids[1]}, kafka, c.TagConfirmed))

	counts, err := l.SuggestedCounts(ctx, c.NsfwAll)
	testkit.Must(t, err)
	// Only the library's files count; a confirmed row is not a suggestion.
	if want := map[c.TagID]int{rin: 2, kafka: 1}; !reflect.DeepEqual(counts, want) {
		t.Errorf("suggested %v, want %v", counts, want)
	}
	gone, err := l.DeleteEmptyTags(ctx, 0, nil)
	testkit.Must(t, err)
	if want := []c.TagID{tmp}; !reflect.DeepEqual(gone, want) {
		t.Errorf("deleted %v, want %v: a tag only suggested is spared", gone, want)
	}
}

func testNotDuplicatesAreKeptAndDropped(t *testing.T, l Store) {
	tags := makeTags(t, l, "rim light", "rim lite", "aemeath", "aemeth", "other")
	rim, lite, aem, aemeth, other := tags[0], tags[1], tags[2], tags[3], tags[4]
	testkit.Must(t, l.SetNotDuplicate(ctx, 0, c.TagPair{A: lite, B: rim})) // either way round
	testkit.Must(t, l.SetNotDuplicate(ctx, 0, c.NewTagPair(rim, lite)))    // twice is once
	testkit.Must(t, l.SetNotDuplicate(ctx, 0, c.NewTagPair(aem, aemeth)))
	testkit.Must(t, l.SetNotDuplicate(ctx, 0, c.NewTagPair(other, aemeth)))
	if err := l.SetNotDuplicate(ctx, 0, c.NewTagPair(rim, 999)); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a pair with an unknown tag: %v", err)
	}
	if err := l.SetNotDuplicate(ctx, 0, c.NewTagPair(rim, rim)); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a tag paired with itself: %v", err)
	}
	pairs := func() []c.TagPair {
		t.Helper()
		got, err := l.NotDuplicates(ctx)
		testkit.Must(t, err)
		return got
	}
	want := []c.TagPair{c.NewTagPair(rim, lite), c.NewTagPair(aem, aemeth), c.NewTagPair(aemeth, other)}
	if got := pairs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("pairs %v, want %v", got, want)
	}
	testkit.Must(t, l.DeleteTag(ctx, 0, lite))
	// A merge drops the pairs of both tags: aemeath's with aemeth, and other's into it.
	testkit.Must(t, l.MergeTags(ctx, 0, other, aem))
	if got := pairs(); len(got) != 0 {
		t.Errorf("pairs left after a delete and a merge: %v", got)
	}
}

func testNewNamesAreFilteredToSites(t *testing.T, l Store) {
	ids, _ := reviewFixture(t, l) // neko on files 0 and 1, inu on file 2
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[1], Version: "v1", Site: c.SiteUnknown}))
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[2], Version: "v1", Site: "pixiv"}))
	sited := c.ReviewFilter{FromSites: true}
	groups, total, err := l.ReviewGroups(ctx, c.ReviewUnresolved, sited, 0, 10)
	testkit.Must(t, err)
	if total != 1 || len(groups) != 1 || groups[0].Key != "inu" || groups[0].Site != "pixiv" {
		t.Errorf("from sites %+v (%d), want inu alone", groups, total)
	}
	counts, err := l.ReviewCounts(ctx, c.NsfwAll)
	testkit.Must(t, err)
	if counts.NewNames != 2 || counts.NewNamesFromSites != 1 {
		t.Errorf("counts %+v", counts)
	}
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[0], Version: "v1", Site: "danbooru"}))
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
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[1], Version: "v1", Site: "danbooru"}))
	testkit.Must(t, l.SaveSourceRead(ctx, c.SourceRead{File: ids[2], Version: "v1", Site: "pixiv"}))
	total := func(kind c.ReviewKind, f c.ReviewFilter) int {
		t.Helper()
		_, n, err := l.ReviewGroups(ctx, kind, f, 0, 10)
		testkit.Must(t, err)
		return n
	}
	groups, _, err := l.ReviewGroups(ctx, c.ReviewUnresolved, c.ReviewFilter{Site: "danbooru"}, 0, 10)
	testkit.Must(t, err)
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

// fromModels is a suggestion of the tag by producers.
func fromModels(tag c.TagID, producers ...string) c.TagAssignment {
	return c.TagAssignment{Tag: tag, Confidence: 0.8, Producers: producers}
}

// ruleEvidence is the classifier's evidence on a file by a rule, scoring
// the tags.
func ruleEvidence(file c.FileID, rule c.RuleKind, tags ...c.TagID) c.Evidence {
	payload, _ := json.Marshal(c.TagScores{Tags: tags, Scores: make([]uint16, len(tags))})
	return c.Evidence{File: file, Producer: c.ProducerClassifier, Model: string(rule) + ":siglip", Kind: c.EvidenceTagScores, Payload: payload}
}

// Models keep the groups with a file a tagger by one of them read; Rules
// the groups whose tag the classifier scored on a file by one of them
// (board 60), for suggestions and items both.
func testReviewGroupsAreFilteredByModelAndRule(t *testing.T, l Store) {
	ids := libFiles(t, l, 3)
	tags := makeTags(t, l, "described", "exampled", "tagged", "unsure")
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		ruleEvidence(ids[0], c.RulePhrase, tags[0]),
		ruleEvidence(ids[0], c.RuleCentroid, tags[1]),
		{File: ids[1], Producer: c.ProducerTagger, Model: "tagger-a", Kind: c.EvidenceRawTags, Payload: []byte(`[]`)},
		ruleEvidence(ids[2], c.RuleLinear, tags[3]),
	}))
	unsure := c.ReviewItem{
		Kind: c.ReviewUnsure, Type: c.TagGeneral, Key: c.ReviewKey(tags[3:4]), Score: 0.5,
		Candidates: []c.TagAssignment{fromModels(tags[3], c.ProducerClassifier)},
	}
	_, err := l.SaveMerges(ctx, []c.MergeOutput{
		{File: ids[0], Result: c.MergeResult{Assignments: []c.TagAssignment{
			fromModels(tags[0], c.ProducerClassifier), fromModels(tags[1], c.ProducerClassifier),
		}}},
		{File: ids[1], Result: c.MergeResult{Assignments: []c.TagAssignment{fromModels(tags[2], c.ProducerTagger)}}},
		{File: ids[2], Result: c.MergeResult{Review: []c.ReviewItem{unsure}}},
	})
	testkit.Must(t, err)
	keys := func(kind c.ReviewKind, f c.ReviewFilter) []string {
		t.Helper()
		groups, _, err := l.ReviewGroups(ctx, kind, f, 0, 10)
		testkit.Must(t, err)
		out := []string{}
		for _, g := range groups {
			out = append(out, g.Key)
		}
		return out
	}
	classifier, tagger := []string{c.ProducerClassifier}, []string{c.ProducerTagger}
	examples := []c.RuleKind{c.RuleCentroid, c.RuleLinear}
	cases := []struct {
		name string
		kind c.ReviewKind
		f    c.ReviewFilter
		want []string
	}{
		{"description", c.ReviewSuggested, c.ReviewFilter{From: classifier, Rules: []c.RuleKind{c.RulePhrase}}, []string{c.ReviewKey(tags[0:1])}},
		{"examples", c.ReviewSuggested, c.ReviewFilter{From: classifier, Rules: examples}, []string{c.ReviewKey(tags[1:2])}},
		{"tagger a", c.ReviewSuggested, c.ReviewFilter{From: tagger, Models: []string{"tagger-a"}}, []string{c.ReviewKey(tags[2:3])}},
		{"tagger b", c.ReviewSuggested, c.ReviewFilter{From: tagger, Models: []string{"tagger-b"}}, []string{}},
		{"unsure by examples", c.ReviewUnsure, c.ReviewFilter{From: classifier, Rules: examples}, []string{unsure.Key}},
		{"unsure by description", c.ReviewUnsure, c.ReviewFilter{From: classifier, Rules: []c.RuleKind{c.RulePhrase}}, []string{}},
	}
	for _, tc := range cases {
		if got := keys(tc.kind, tc.f); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
