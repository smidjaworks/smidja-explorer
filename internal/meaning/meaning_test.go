package meaning

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"

	"reflib/internal/classify"
	"reflib/internal/models/modeltest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

func scored(files ...c.FileID) []Scored {
	out := make([]Scored, len(files))
	for i, f := range files {
		out[i] = Scored{File: f, Score: 1 - float64(i)/10}
	}
	return out
}

func filesOf(fused []Fused) []c.FileID {
	out := make([]c.FileID, len(fused))
	for i, f := range fused {
		out[i] = f.File
	}
	return out
}

func TestOneSourceKeepsItsOwnOrderAndEstimates(t *testing.T) {
	got := Join([][]Scored{scored(5, 3, 9)}, 10)
	if want := []c.FileID{5, 3, 9}; !reflect.DeepEqual(filesOf(got), want) {
		t.Fatalf("order %v, want %v", filesOf(got), want)
	}
	if got[0].Estimate != 1 || got[1].Estimate != 0.9 || got[0].Fused != 1.0/61 {
		t.Errorf("first two %+v %+v", got[0], got[1])
	}
}

func TestAFileMissingFromOneSourceStillCounts(t *testing.T) {
	// 7 is second in both; 1 is first in one and missing from the other.
	images := scored(1, 7, 2)
	descriptions := scored(4, 7, 9)
	got := Join([][]Scored{images, descriptions}, 10)
	if got[0].File != 7 {
		t.Fatalf("a file in both does not lead: %v", filesOf(got))
	}
	if !containsFile(got, 1) || !containsFile(got, 9) || len(got) != 5 {
		t.Errorf("a file of one source is lost: %v", filesOf(got))
	}
	if want := 2.0 / 62; math.Abs(got[0].Fused-want) > 1e-12 {
		t.Errorf("fused %v, want %v", got[0].Fused, want)
	}
}

func containsFile(fused []Fused, f c.FileID) bool {
	for _, x := range fused {
		if x.File == f {
			return true
		}
	}
	return false
}

func TestTiesGoToTheHigherEstimateThenTheFile(t *testing.T) {
	a := []Scored{{File: 3, Score: 0.2}}
	b := []Scored{{File: 2, Score: 0.8}}
	d := []Scored{{File: 1, Score: 0.8}}
	got := filesOf(Join([][]Scored{a, b, d}, 10))
	if want := []c.FileID{1, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("order %v, want %v", got, want)
	}
}

func TestTheBestEstimateAmongTheSourcesIsKept(t *testing.T) {
	got := Join([][]Scored{{{File: 1, Score: 0.3}}, {{File: 1, Score: 0.7}}}, 10)
	if len(got) != 1 || got[0].Estimate != 0.7 {
		t.Errorf("%+v", got)
	}
}

func TestEachRankingThatFoundAFileKeepsItsOwnEstimate(t *testing.T) {
	got := Join([][]Scored{{{File: 1, Score: 0.3}, {File: 2, Score: 0.2}}, {{File: 1, Score: 0.7}}}, 10)
	byFile := map[c.FileID][]Ranked{}
	for _, f := range got {
		byFile[f.File] = f.By
	}
	if want := []Ranked{{0, 0.3}, {1, 0.7}}; !reflect.DeepEqual(byFile[1], want) {
		t.Errorf("file 1 by %+v, want %+v", byFile[1], want)
	}
	if want := []Ranked{{0, 0.2}}; !reflect.DeepEqual(byFile[2], want) {
		t.Errorf("file 2 by %+v, want only the ranking that found it, %+v", byFile[2], want)
	}
}

func TestJoinStopsAtTheLimit(t *testing.T) {
	if got := Join([][]Scored{scored(1, 2, 3)}, 2); len(got) != 2 {
		t.Errorf("%d files", len(got))
	}
	if got := Join([][]Scored{scored(1, 2, 3)}, -1); len(got) != 0 {
		t.Errorf("%d files under a limit below zero", len(got))
	}
}

// listSource ranks its files whatever the sentence, those the scope keeps.
type listSource struct {
	files []Scored
	err   error
	asked []int
}

func (s *listSource) Name() string { return "list" }

func (s *listSource) Rank(_ context.Context, _ string, scope Scope, limit int) ([]Scored, error) {
	s.asked = append(s.asked, limit)
	var out []Scored
	for _, f := range s.files {
		if (scope == nil || scope(f.File)) && len(out) < limit {
			out = append(out, f)
		}
	}
	return out, s.err
}

func TestSearchAsksEverySourceInTheScopeAndJoins(t *testing.T) {
	one, two := &listSource{files: scored(1, 2, 3)}, &listSource{files: scored(3, 4)}
	odd := func(f c.FileID) bool { return f%2 == 1 }
	got, err := Search(context.Background(), []Source{one, two}, "a knight", odd, 200)
	if err != nil {
		t.Fatal(err)
	}
	if want := []c.FileID{3, 1}; !reflect.DeepEqual(filesOf(got), want) {
		t.Errorf("found %v, want %v", filesOf(got), want)
	}
	if one.asked[0] != 200 || two.asked[0] != 200 {
		t.Errorf("limits asked %v %v", one.asked, two.asked)
	}
}

func TestSearchFailsWithASource(t *testing.T) {
	broken := &listSource{err: errors.New("no card")}
	if _, err := Search(context.Background(), []Source{broken}, "x", nil, 10); err == nil {
		t.Error("no error")
	}
}

const dim = 16

func imageInfo() c.ModelInfo {
	return c.ModelInfo{
		ID: "fake-embedder-v1", Name: "Fake embedder", Producer: c.ProducerEmbedder,
		FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage, c.ViewText},
		Dim: dim, Trust: 1, Licence: c.Licence{SPDX: "Apache-2.0"},
	}
}

// heldWith is the vectors held for the model: file 1 is the sentence's own
// vector, file 2 its opposite, the rest other keys'.
func heldWith(t *testing.T, sentence string, files int) func(context.Context, string) (*vectors.Loaded, error) {
	t.Helper()
	ctx := context.Background()
	store := vectors.NewMemory()
	for f := 1; f <= files; f++ {
		vec := modeltest.Vector("other "+string(rune('a'+f)), dim)
		switch f {
		case 1:
			vec = modeltest.Vector(sentence, dim)
		case 2:
			vec = modeltest.Vector(sentence, dim)
			for i := range vec {
				vec[i] = -vec[i]
			}
		}
		if err := store.PutVector(ctx, "fake-embedder-v1", c.FileID(f), c.ViewRef{Kind: c.ViewImage}, vec); err != nil {
			t.Fatal(err)
		}
	}
	loader := vectors.NewLoader(store)
	return loader.Get
}

func TestTheImageSpaceSourceRanksByTheSentenceWithTheModelsEstimate(t *testing.T) {
	scale := classify.Scale{Logit: 10, Bias: -5}
	src := ImageSpace{Embedder: modeltest.NewFakeEmbedder(imageInfo()), Scale: scale, Vectors: heldWith(t, "a knight", 6)}
	got, err := src.Rank(context.Background(), "a knight", nil, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].File != 1 {
		t.Fatalf("found %+v", got)
	}
	if want := 1 / (1 + math.Exp(-5)); math.Abs(got[0].Score-want) > 1e-3 {
		t.Errorf("estimate %v, want %v", got[0].Score, want)
	}
	for _, s := range got {
		if s.File == 2 {
			t.Error("the opposite picture is among the best three")
		}
	}
}

func TestTheImageSpaceSourceKeepsToTheScope(t *testing.T) {
	src := ImageSpace{
		Embedder: modeltest.NewFakeEmbedder(imageInfo()), Scale: classify.Scale{Logit: 10, Bias: -5},
		Vectors: heldWith(t, "a knight", 6),
	}
	got, err := src.Rank(context.Background(), "a knight", func(f c.FileID) bool { return f != 1 }, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || containsScored(got, 1) {
		t.Errorf("found %+v", got)
	}
}

func containsScored(s []Scored, f c.FileID) bool {
	for _, x := range s {
		if x.File == f {
			return true
		}
	}
	return false
}

func TestTheImageSpaceSourceFailsWithTheEmbedder(t *testing.T) {
	emb := modeltest.NewFakeEmbedder(imageInfo())
	emb.Fail["a knight"] = errors.New("cut")
	src := ImageSpace{Embedder: emb, Scale: classify.Scale{Logit: 10}, Vectors: heldWith(t, "a knight", 2)}
	if _, err := src.Rank(context.Background(), "a knight", nil, 10); err == nil {
		t.Error("no error")
	}
}

func TestReadsTextNeedsImagesTextAndACalibration(t *testing.T) {
	info := imageInfo()
	if !ReadsText(info, classify.Scale{Logit: 100, Bias: -16}) {
		t.Error("a calibrated model of images and text does not read text")
	}
	if ReadsText(info, classify.Scale{}) {
		t.Error("a model without a calibration reads text")
	}
	info.Inputs = []c.ViewKind{c.ViewImage}
	if ReadsText(info, classify.Scale{Logit: 100}) {
		t.Error("a model of images only reads text")
	}
}

func TestFitsAsksTheEmbedder(t *testing.T) {
	plain := ImageSpace{Embedder: modeltest.NewFakeEmbedder(imageInfo())}
	if !plain.Fits(context.Background(), "a very long sentence indeed") {
		t.Error("an embedder without a limit cuts")
	}
	emb := modeltest.NewFakeEmbedder(imageInfo())
	emb.TextLimit = 5
	cut := ImageSpace{Embedder: emb}
	if cut.Fits(context.Background(), "a knight") || !cut.Fits(context.Background(), "dusk") {
		t.Error("the embedder's limit is not asked")
	}
}
