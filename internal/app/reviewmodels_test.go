package app

import (
	"encoding/json"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/classify"

	c "reflib/internal/contracts"
)

// Review's words for the models' evidence (boards 4 and 39): the model by
// its ID with its own score, the classifier's rule and examples, the
// series a tagger proposes for a new character, and the general names
// waiting for the 20-file gate.

func TestATaggersNewCharacterComesWithItsSeriesAndItsModel(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.labelRows(t, pixaiID, r.files, []int32{2}, []uint16{800}) // hatsune_miku
	r.mergeAll(t)
	review := NewReviewService(r.core)
	page, err := review.Groups(tctx, string(c.ReviewUnresolved), api.ReviewQuery{}, 0, 50)
	must(t, err)
	var series []string
	for _, g := range page.Groups {
		if g.Name == "hatsune miku" {
			series = g.Series
		}
		if g.Series == nil {
			t.Errorf("a group without a nil-free series: %+v", g)
		}
	}
	if !slices.Equal(series, []string{"vocaloid"}) {
		t.Fatalf("the series proposed: %v in %+v", series, page.Groups)
	}
	got, err := review.FileReview(int64(r.files[0]))
	must(t, err)
	for _, e := range got.Entries {
		if e.Name != "hatsune miku" {
			continue
		}
		if !slices.Equal(e.Series, []string{"vocaloid"}) {
			t.Errorf("the entry's series: %v", e.Series)
		}
		ev := e.Candidates[0].Evidence[0]
		if ev.Producer != c.ProducerTagger || ev.Model != pixaiID || ev.Raw != 0.8 || ev.Score != 0.72 {
			t.Errorf("the tagger's evidence: %+v", ev)
		}
		return
	}
	t.Errorf("no new name on the file: %+v", got.Entries)
}

func TestTheClassifiersEvidenceNamesItsRuleAndExamples(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	ctx := tctx
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	tag, err := r.lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	must(t, err)
	must(t, r.lib.PutClassifierRule(ctx, c.ClassifierRule{
		Tag: tag, Model: siglipID, Kind: c.RuleCentroid, Weights: make([]float32, 8), Positives: 12, Negatives: 3, Version: classify.Version,
	}))
	payload, _ := json.Marshal(c.TagScores{Tags: []c.TagID{tag}, Scores: []uint16{900}})
	must(t, r.lib.PutEvidence(ctx, []c.Evidence{{
		File: r.files[0], View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerClassifier,
		Model: classify.EvidenceModel(c.RuleCentroid, siglipID), Kind: c.EvidenceTagScores, Payload: payload,
	}}))
	r.mergeAll(t)
	got, err := NewReviewService(r.core).FileReview(int64(r.files[0]))
	must(t, err)
	for _, e := range got.Entries {
		if len(e.Candidates) == 0 || e.Candidates[0].Tag != int64(tag) {
			continue
		}
		ev := e.Candidates[0].Evidence[0]
		if ev.Producer != c.ProducerClassifier || ev.Model != siglipID || ev.Rule != string(c.RuleCentroid) ||
			ev.Positives != 12 || ev.Negatives != 3 || ev.Raw != 0.9 {
			t.Errorf("the classifier's evidence: %+v", ev)
		}
		return
	}
	t.Errorf("rim light is not on the file: %+v", got.Entries)
}

func TestTheGeneralNamesUnderTheGateAreCountedAsWaiting(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	ctx := tctx
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.labelRows(t, pixaiID, r.files[:2], []int32{2, 4, 5}, []uint16{900, 900, 900}) // a character and two general names
	r.labelRows(t, pixaiID, r.files[2:], []int32{4}, []uint16{900})
	review := NewReviewService(r.core)
	census := NewCensus(r.lib, r.roles.Registry)
	told := 0
	census.Counted = func() { told++ }
	must(t, census.Run(ctx, taggerRules(r.roles.Registry())))
	counts, err := review.Counts()
	must(t, err)
	if counts.Waiting != 2 || told != 1 {
		t.Fatalf("waiting %d, told %d; want 2 general names", counts.Waiting, told)
	}
	_, err = r.lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "new thing"})
	must(t, err)
	must(t, census.Run(ctx, taggerRules(r.roles.Registry())))
	if counts, _ := review.Counts(); counts.Waiting != 1 {
		t.Errorf("a name a tag has is not waiting: %d", counts.Waiting)
	}
}

// Found from names each tagger and the image model's two rules, and keeps
// the groups of each (board 60).
func TestFoundFromSplitsTheTaggersAndTheRules(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	ctx := tctx
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.labelRows(t, pixaiID, r.files[1:], []int32{2}, []uint16{800}) // hatsune_miku
	tag, err := r.lib.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	must(t, err)
	must(t, r.lib.PutClassifierRule(ctx, c.ClassifierRule{
		Tag: tag, Model: siglipID, Kind: c.RuleCentroid, Weights: make([]float32, 8), Positives: 12, Version: classify.Version,
	}))
	payload, _ := json.Marshal(c.TagScores{Tags: []c.TagID{tag}, Scores: []uint16{900}})
	must(t, r.lib.PutEvidence(ctx, []c.Evidence{{
		File: r.files[0], View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerClassifier,
		Model: classify.EvidenceModel(c.RuleCentroid, siglipID), Kind: c.EvidenceTagScores, Payload: payload,
	}}))
	r.mergeAll(t)
	review := NewReviewService(r.core)
	if got := review.Sources(); !slices.Equal(got.Taggers, []string{pixaiID}) || got.Embedder != siglipID {
		t.Errorf("the sources: %+v", got)
	}
	groups := func(from string) int {
		t.Helper()
		n := 0
		for _, kind := range []c.ReviewKind{c.ReviewSuggested, c.ReviewUnsure, c.ReviewUnresolved} {
			page, err := review.Groups(tctx, string(kind), api.ReviewQuery{From: from}, 0, 50)
			must(t, err)
			n += page.Total
		}
		return n
	}
	tagged := groups(api.FromTagger)
	cases := map[string]int{
		api.FromExamples:                     1,
		api.FromDescription:                  0,
		api.FromTaggerModel + pixaiID:        tagged,
		api.FromTaggerModel + "another-v1.0": 0,
	}
	if tagged == 0 {
		t.Fatal("no group from the tagger")
	}
	for from, want := range cases {
		if got := groups(from); got != want {
			t.Errorf("found from %q: %d groups, want %d", from, got, want)
		}
	}
}
