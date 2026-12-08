package app

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	"reflib/internal/api"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// How a tag is scored and "Find images for this tag" through the tag
// service (boards 27 and 38), on the classifier's rig.

// tagService is the rig's classifier behind a tag service, with the
// embedding model in its role.
func (r *classifyRig) tagService(t *testing.T) *TagService {
	t.Helper()
	core := NewCore(r.lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	t.Cleanup(core.TagsChanged.Close)
	core.Classifier = r.k
	must(t, r.lib.PutModel(r.ctx, c.InstalledModel{ID: classifyModel, Role: c.RoleEmbedderImage, Manifest: json.RawMessage(`{}`), State: c.ModelReady}))
	must(t, r.lib.SetActive(r.ctx, c.RoleEmbedderImage, classifyModel))
	return NewTagService(core)
}

// examples confirms the tag on the first five of its files and rejects it
// on the sixth, and fits its rule.
func (r *classifyRig) examples(t *testing.T) {
	t.Helper()
	must(t, r.lib.SetState(r.ctx, 0, r.files[:5], r.tag, c.TagConfirmed))
	must(t, r.lib.SetState(r.ctx, 0, r.files[5:6], r.tag, c.TagRejected))
	must(t, r.lib.MarkClassifierDue(r.ctx, []c.TagID{r.tag}))
	r.pass(t)
}

func TestScoringSaysHowEachTagIsScored(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	tags := r.tagService(t)
	r.examples(t)
	got, err := tags.Scoring()
	must(t, err)
	if got.Embedder != classifyModel || got.MinExamples != 5 {
		t.Fatalf("state %+v", got)
	}
	byTag := map[int64]api.TagScoring{}
	for _, s := range got.Tags {
		byTag[s.Tag] = s
	}
	miku := byTag[int64(r.tag)]
	if miku.Rule != string(c.RuleCentroid) || miku.Positives != 5 || miku.Negatives != 1 || miku.FittedMs == 0 || miku.Due {
		t.Errorf("the tag with examples: %+v", miku)
	}
	if math.Abs(miku.SuggestsAt-0.6/0.9) > 1e-9 {
		t.Errorf("an example rule suggests from %v", miku.SuggestsAt)
	}
	photo := byTag[int64(r.medium(t, "photo"))]
	if photo.Rule != string(c.RulePhrase) || photo.SuggestsAt != 1 {
		t.Errorf("a medium from its phrase: %+v", photo)
	}
	must(t, r.lib.MarkClassifierDue(r.ctx, []c.TagID{r.tag}))
	got, err = tags.Scoring()
	must(t, err)
	for _, s := range got.Tags {
		if s.Tag == int64(r.tag) && !s.Due {
			t.Error("a tag marked due is not fitting again")
		}
	}
}

func TestScoringWithoutAnEmbedderIsEmpty(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	got, err := NewTagService(core).Scoring()
	if err != nil || got.Embedder != "" || len(got.Tags) != 0 {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestFindImagesRanksByTheExamplesWithoutTheAnsweredFiles(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	tags := r.tagService(t)
	r.examples(t)
	got, err := tags.FindImages(tctx, int64(r.tag), 4)
	must(t, err)
	if got.From != matchFromExamples || len(got.Files) != 4 || len(got.Similarity) != 4 || got.Images != rigFiles {
		t.Fatalf("found %+v", got)
	}
	near := map[int64]bool{}
	for _, f := range r.files[6:tagFiles] {
		near[int64(f)] = true
	}
	for i, row := range got.Files {
		if !near[row.ID] {
			t.Errorf("file %d (%s) is not one of the tag's own unanswered files", i, row.Name)
		}
		if s := got.Similarity[i]; s < 0 || s > 1 || (i > 0 && s > got.Similarity[i-1]) {
			t.Errorf("the scores are not best first in 0 to 1: %v", got.Similarity)
		}
	}
}

func TestFindImagesFromADescriptionAndTheRefusals(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	tags := r.tagService(t)
	must(t, r.lib.SetTagDescription(r.ctx, 0, r.tag, "a girl with long teal twin tails"))
	got, err := tags.FindImages(tctx, int64(r.tag), 0)
	must(t, err)
	if got.From != matchFromDescription || len(got.Files) != tagMatchLimit {
		t.Errorf("from the description before its rule: %s, %d files", got.From, len(got.Files))
	}
	plain, err := r.lib.PutTag(r.ctx, 0, c.Tag{Type: c.TagGeneral, Name: "coat"})
	must(t, err)
	_, err = tags.FindImages(tctx, int64(plain), 5)
	var apiErr *api.APIError
	if !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonTagNotDescribed {
		t.Errorf("a tag with neither: %v", err)
	}
	tags.core.Classifier = nil
	if _, err := tags.FindImages(tctx, int64(r.tag), 5); !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonNoEmbedder {
		t.Errorf("no classifier: %v", err)
	}
}
