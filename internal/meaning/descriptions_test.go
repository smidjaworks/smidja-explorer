package meaning

import (
	"context"
	"math"
	"testing"

	"reflib/internal/classify"
	"reflib/internal/models/modeltest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// textInfo is a text model's: it reads the descriptions' text only.
func textInfo() c.ModelInfo {
	info := imageInfo()
	info.Inputs = []c.ViewKind{c.ViewText}
	return info
}

func TestTheDescriptionsSourceRanksByTheSentenceWithTheCosine(t *testing.T) {
	src := Descriptions{Embedder: modeltest.NewFakeEmbedder(textInfo()), Vectors: heldWith(t, "a knight at dusk", 6)}
	got, err := src.Rank(context.Background(), "a knight at dusk", nil, 6)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 6 || got[0].File != 1 || math.Abs(got[0].Score-1) > 1e-2 {
		t.Fatalf("found %+v; want file 1 first at about 1", got)
	}
	for _, s := range got {
		if s.Score < 0 || s.Score > 1 {
			t.Errorf("an estimate outside 0 to 1: %+v", s)
		}
		if s.File == 2 && s.Score != 0 {
			t.Errorf("the opposite description is not at 0: %+v", s)
		}
	}
}

func TestTheDescriptionsSourceUsesACalibration(t *testing.T) {
	src := Descriptions{
		Embedder: modeltest.NewFakeEmbedder(textInfo()), Scale: classify.Scale{Logit: 10, Bias: -5},
		Vectors: heldWith(t, "a knight", 3),
	}
	got, err := src.Rank(context.Background(), "a knight", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if want := 1 / (1 + math.Exp(-5)); len(got) != 1 || math.Abs(got[0].Score-want) > 1e-3 {
		t.Errorf("found %+v, want file 1 at %v", got, want)
	}
}

// Both sources joined (ADR 0059 §4): a picture the image vectors rank low
// is found by its description, and one found well by both leads.
func TestDescriptionsAndImagesAreJoined(t *testing.T) {
	ctx := context.Background()
	const sentence = "a lighthouse in fog"
	images := vectors.NewMemory()
	texts := vectors.NewMemory()
	put := func(s *vectors.Memory, f c.FileID, key string) {
		t.Helper()
		if err := s.PutVector(ctx, "fake-embedder-v1", f, c.ViewRef{Kind: c.ViewText}, modeltest.Vector(key, dim)); err != nil {
			t.Fatal(err)
		}
	}
	put(images, 1, sentence) // both find 1
	put(texts, 1, sentence)
	put(images, 2, "something else")
	put(texts, 2, sentence) // only its description finds 2
	put(images, 3, "a third thing")
	put(texts, 3, "a fourth thing")
	img := ImageSpace{
		Embedder: modeltest.NewFakeEmbedder(imageInfo()), Scale: classify.Scale{Logit: 10, Bias: -5},
		Vectors: vectors.NewLoader(images).Get,
	}
	desc := Descriptions{Embedder: modeltest.NewFakeEmbedder(textInfo()), Vectors: vectors.NewLoader(texts).Get}
	got, err := Search(ctx, []Source{img, desc}, sentence, nil, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].File != 1 || !containsFile(got, 2) {
		t.Fatalf("joined %v; want 1 first and 2 found", filesOf(got))
	}
	if got[0].Estimate < got[len(got)-1].Estimate {
		t.Errorf("the badge is not the best estimate: %+v", got)
	}
}

// The sentence is embedded with the text model's instruction for queries
// before it; Fits counts the instruction too.
func TestTheDescriptionsSourcePutsTheQueryPrefixFirst(t *testing.T) {
	const prefix = "Instruct: find it\nQuery: "
	emb := modeltest.NewFakeEmbedder(textInfo())
	src := Descriptions{Embedder: emb, Prefix: prefix, Vectors: heldWith(t, prefix+"a knight", 4)}
	got, err := src.Rank(context.Background(), "a knight", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].File != 1 || got[0].Score < 0.99 {
		t.Errorf("found %+v; the prefix was not put first", got)
	}
	emb.TextLimit = 5
	if src.Fits(context.Background(), "a") {
		t.Error("the prefix is not counted")
	}
}
