package vectest

import (
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// The tests of the tags' vectors (board 111).
var tagTests = map[string]func(*testing.T, c.VectorStore){
	"TagVectorsComeBackByTag":         testTagVectorsComeBackByTag,
	"TagVectorsAreReplacedAndDeleted": testTagVectorsAreReplacedAndDeleted,
	"TagVectorsGoWithTheirModel":      testTagVectorsGoWithTheirModel,
}

func putTags(t *testing.T, s c.VectorStore, model string, vecs ...c.TagVector) {
	t.Helper()
	if err := s.PutTagVectors(ctx, model, vecs); err != nil {
		t.Fatal(err)
	}
}

func tagVectors(t *testing.T, s c.VectorStore, model string) []c.TagVector {
	t.Helper()
	got, err := s.TagVectors(ctx, model)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func testTagVectorsComeBackByTag(t *testing.T, s c.VectorStore) {
	putTags(t, s, modelA, c.TagVector{Tag: 7, Hash: 70, Vec: []float32{0.1, 1}}, c.TagVector{Tag: 3, Hash: 4000000000, Vec: []float32{1, 0}})
	putTags(t, s, modelB, c.TagVector{Tag: 7, Hash: 1, Vec: []float32{0, 1, 0}})
	got := tagVectors(t, s, modelA)
	if len(got) != 2 || got[0].Tag != 3 || got[0].Hash != 4000000000 || got[1].Tag != 7 ||
		!slices.Equal(got[1].Vec, vectors.Rounded([]float32{0.1, 1})) {
		t.Errorf("model A's tags: %+v; want 3 then 7, at half precision, the hash whole", got)
	}
	if b := tagVectors(t, s, modelB); len(b) != 1 || len(b[0].Vec) != 3 {
		t.Errorf("model B's tags: %+v", b)
	}
	if none := tagVectors(t, s, "other"); len(none) != 0 {
		t.Errorf("a model with none: %+v", none)
	}
}

func testTagVectorsAreReplacedAndDeleted(t *testing.T, s c.VectorStore) {
	putTags(t, s, modelA, c.TagVector{Tag: 1, Hash: 1, Vec: []float32{1, 0}}, c.TagVector{Tag: 2, Hash: 2, Vec: []float32{0, 1}})
	putTags(t, s, modelA, c.TagVector{Tag: 1, Hash: 9, Vec: []float32{0, 1}})
	if err := s.DeleteTagVectors(ctx, modelA, []c.TagID{2, 99}); err != nil {
		t.Fatal(err)
	}
	got := tagVectors(t, s, modelA)
	if len(got) != 1 || got[0].Hash != 9 || !slices.Equal(got[0].Vec, []float32{0, 1}) {
		t.Errorf("after a put again and a delete: %+v; want tag 1 with hash 9 alone", got)
	}
	if err := s.DeleteTagVectors(ctx, modelA, nil); err != nil {
		t.Errorf("deleting none: %v", err)
	}
}

func testTagVectorsGoWithTheirModel(t *testing.T, s c.VectorStore) {
	putTags(t, s, modelA, c.TagVector{Tag: 1, Hash: 1, Vec: []float32{1, 0}})
	putTags(t, s, modelB, c.TagVector{Tag: 1, Hash: 1, Vec: []float32{1, 0}})
	wantModels(t, s, modelA, modelB)
	if err := s.DeleteModelData(ctx, modelA); err != nil {
		t.Fatal(err)
	}
	if a := tagVectors(t, s, modelA); len(a) != 0 {
		t.Errorf("model A's tags after its data went: %+v", a)
	}
	wantModels(t, s, modelB)
}
