package meaning

import (
	"context"
	"fmt"
	"testing"

	"reflib/internal/classify"
	"reflib/internal/models/modeltest"
)

func TestTheSameSentenceAgainIsNotEmbeddedAgain(t *testing.T) {
	emb := modeltest.NewFakeEmbedder(imageInfo())
	src := ImageSpace{
		Embedder: emb, Scale: classify.Scale{Logit: 10, Bias: -5},
		Vectors: heldWith(t, "a knight", 4), Remember: &Sentences{},
	}
	ctx := context.Background()
	first, err := src.Rank(ctx, "a knight", nil, 3)
	if err != nil {
		t.Fatal(err)
	}
	again, err := src.Rank(ctx, "a knight", nil, 3)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(emb.Batches()); n != 1 {
		t.Errorf("the sentence was embedded %d times, want once", n)
	}
	if len(again) != len(first) || again[0] != first[0] {
		t.Errorf("the remembered vector found %+v, the first %+v", again, first)
	}
	if _, err := src.Rank(ctx, "a horse", nil, 3); err != nil {
		t.Fatal(err)
	}
	if n := len(emb.Batches()); n != 2 {
		t.Errorf("another sentence: %d embeds, want 2", n)
	}
}

func TestAFailedEmbedIsNotRemembered(t *testing.T) {
	emb := modeltest.NewFakeEmbedder(imageInfo())
	emb.Fail["a knight"] = fmt.Errorf("cut")
	kept := &Sentences{}
	src := ImageSpace{Embedder: emb, Scale: classify.Scale{Logit: 10}, Vectors: heldWith(t, "a knight", 2), Remember: kept}
	if _, err := src.Rank(context.Background(), "a knight", nil, 3); err == nil {
		t.Fatal("no error")
	}
	if _, ok := kept.Get(imageInfo().ID, "a knight"); ok {
		t.Error("a failed embed was remembered")
	}
}

func TestSentencesKeepTheLastUsedPerModel(t *testing.T) {
	var s Sentences
	s.Put("a", "first", []float32{1})
	s.Put("b", "first", []float32{2})
	if v, ok := s.Get("b", "first"); !ok || v[0] != 2 {
		t.Errorf("model b's sentence: %v %v", v, ok)
	}
	for i := range RememberedSentences - 2 {
		s.Put("a", fmt.Sprint("filler ", i), []float32{0})
	}
	// Model a's "first" is now the oldest; reading it makes b's the oldest.
	if _, ok := s.Get("a", "first"); !ok {
		t.Fatal("dropped too soon")
	}
	s.Put("a", "one more", []float32{0})
	if _, ok := s.Get("b", "first"); ok {
		t.Error("the sentence used longest ago was kept past the limit")
	}
	if _, ok := s.Get("a", "first"); !ok {
		t.Error("the sentence read last was dropped")
	}
}
