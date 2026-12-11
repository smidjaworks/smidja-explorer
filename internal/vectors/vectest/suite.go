// Package vectest is the set of tests every contracts.VectorStore must pass.
// The in-memory store and the SQLite one both run it, so a test written
// against the fake holds for the real store.
package vectest

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
	"reflib/internal/vectors"
)

var ctx = context.Background()

// Run runs every test, each against a new, empty store from open.
func Run(t *testing.T, open func(t *testing.T) c.VectorStore) {
	tests := map[string]func(*testing.T, c.VectorStore){
		"AnEmptyStore":                    testAnEmptyStore,
		"VectorsComeBackAtHalfPrecision":  testVectorsComeBackAtHalfPrecision,
		"ModelsAreKeptApart":              testModelsAreKeptApart,
		"ViewsOfAFileAreKeptApart":        testViewsOfAFileAreKeptApart,
		"PutReplacesTheSameView":          testPutReplacesTheSameView,
		"HasVectors":                      testHasVectors,
		"CountFilesWithVectors":           testCountFilesWithVectors,
		"DeleteModelDataTakesOneModel":    testDeleteModelDataTakesOneModel,
		"DeleteFileVectorsTakesAllModels": testDeleteFileVectorsTakesAllModels,
		"EachVectorStopsAtAnError":        testEachVectorStopsAtAnError,
		"TheStoreKeepsItsOwnCopy":         testTheStoreKeepsItsOwnCopy,
		"EachVectorHandsANewSliceEach":    testEachVectorHandsANewSliceEach,
		"ModelBytesAreSummedByModel":      testModelBytesAreSummedByModel,
	}
	suite.Run(t, open, tests, upkeepTests, lookalikeTests, tagTests, faceTests, faceGroupTests, layoutTests)
}

// Two models of different sizes, as after a model change.
const (
	modelA = "siglip2-base"
	modelB = "siglip2-large"
)

var (
	whole  = c.ViewRef{Kind: c.ViewImage}
	frame1 = c.ViewRef{Kind: c.ViewImage, Index: 1, TimeMs: 1500}
	frame2 = c.ViewRef{Kind: c.ViewImage, Index: 2, TimeMs: 3000}
	text1  = c.ViewRef{Kind: c.ViewText, Index: 1}
)

// stored is one vector as EachVector reports it.
type stored struct {
	File c.FileID
	View c.ViewRef
	Vec  []float32
}

func put(t *testing.T, s c.VectorStore, model string, file c.FileID, view c.ViewRef, vec ...float32) {
	t.Helper()
	if err := s.PutVector(ctx, model, file, view, vec); err != nil {
		t.Fatalf("put %s %d %+v: %v", model, file, view, err)
	}
}

// all returns every vector of a model, by file, view kind and view index.
func all(t *testing.T, s c.VectorStore, model string) []stored {
	t.Helper()
	var out []stored
	err := s.EachVector(ctx, model, func(file c.FileID, view c.ViewRef, vec []float32) error {
		out = append(out, stored{file, view, vec})
		return nil
	})
	if err != nil {
		t.Fatalf("each %s: %v", model, err)
	}
	slices.SortFunc(out, func(a, b stored) int {
		return cmp.Or(
			cmp.Compare(a.File, b.File),
			cmp.Compare(a.View.Kind, b.View.Kind),
			cmp.Compare(a.View.Index, b.View.Index),
		)
	})
	return out
}

func wantAll(t *testing.T, s c.VectorStore, model string, want ...stored) {
	t.Helper()
	got := all(t, s, model)
	same := slices.EqualFunc(got, want, func(a, b stored) bool {
		return a.File == b.File && a.View == b.View && slices.Equal(a.Vec, b.Vec)
	})
	if !same {
		t.Errorf("vectors of %s:\n got %+v\nwant %+v", model, got, want)
	}
	if n, err := s.CountVectors(ctx, model); err != nil || n != len(want) {
		t.Errorf("count of %s: %d, %v; want %d", model, n, err, len(want))
	}
}

func testAnEmptyStore(t *testing.T, s c.VectorStore) {
	wantAll(t, s, modelA)
	has, err := s.HasVectors(ctx, modelA, []c.FileID{1, 2})
	if err != nil || has[1] || has[2] {
		t.Errorf("has: %v, %v", has, err)
	}
	if err := s.DeleteModelData(ctx, modelA); err != nil {
		t.Errorf("deleting a model that has no vectors: %v", err)
	}
	if err := s.DeleteFileVectors(ctx, []c.FileID{1}); err != nil {
		t.Errorf("deleting the vectors of a file that has none: %v", err)
	}
	if err := s.DeleteFileVectors(ctx, nil); err != nil {
		t.Errorf("deleting the vectors of no files: %v", err)
	}
}

func testVectorsComeBackAtHalfPrecision(t *testing.T, s c.VectorStore) {
	exact := []float32{1, -0.5, 0.25, 0}                 // halves have these exactly
	rounded := []float32{0.1, -1.0 / 3, 0.7071068, 1e-9} // and not these
	put(t, s, modelA, 1, whole, exact...)
	put(t, s, modelA, 2, whole, rounded...)
	wantAll(t, s, modelA,
		stored{1, whole, exact},
		stored{2, whole, vectors.Rounded(rounded)},
	)
	got := all(t, s, modelA)[1].Vec
	for i, want := range rounded {
		if diff := got[i] - want; diff > 1.0/4096 || diff < -1.0/4096 {
			t.Errorf("number %d: %g came back as %g", i, want, got[i])
		}
	}
}

func testModelsAreKeptApart(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, whole, 1, 0)
	put(t, s, modelB, 1, whole, 0, 1, 0) // another model, another size
	put(t, s, modelB, 2, whole, 0, 0, 1)
	wantAll(t, s, modelA, stored{1, whole, []float32{1, 0}})
	wantAll(t, s, modelB, stored{1, whole, []float32{0, 1, 0}}, stored{2, whole, []float32{0, 0, 1}})
	wantAll(t, s, "unknown")
}

func testViewsOfAFileAreKeptApart(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, whole, 1)
	put(t, s, modelA, 1, frame1, 2)
	put(t, s, modelA, 1, frame2, 3)
	put(t, s, modelA, 1, text1, 4)
	wantAll(t, s, modelA,
		stored{1, whole, []float32{1}},
		stored{1, frame1, []float32{2}},
		stored{1, frame2, []float32{3}},
		stored{1, text1, []float32{4}},
	)
}

func testPutReplacesTheSameView(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, frame1, 1, 1)
	put(t, s, modelA, 1, whole, 5, 5)
	put(t, s, modelA, 1, frame1, 2, 2)
	wantAll(t, s, modelA, stored{1, whole, []float32{5, 5}}, stored{1, frame1, []float32{2, 2}})

	// The same frame, found at another time: still one view, with the new time.
	moved := c.ViewRef{Kind: c.ViewImage, Index: 1, TimeMs: 1700}
	put(t, s, modelA, 1, moved, 3, 3)
	wantAll(t, s, modelA, stored{1, whole, []float32{5, 5}}, stored{1, moved, []float32{3, 3}})
}

func testHasVectors(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, whole, 1)
	put(t, s, modelA, 3, frame1, 1)
	put(t, s, modelA, 3, frame2, 1)
	put(t, s, modelB, 2, whole, 1)
	has, err := s.HasVectors(ctx, modelA, []c.FileID{1, 2, 3, 4})
	if err != nil {
		t.Fatal(err)
	}
	if !has[1] || has[2] || !has[3] || has[4] {
		t.Errorf("has: %v, want 1 and 3", has)
	}
	if has, err := s.HasVectors(ctx, modelA, nil); err != nil || len(has) != 0 {
		t.Errorf("asking about no files: %v, %v", has, err)
	}
	if has, err := s.HasVectors(ctx, modelA, []c.FileID{2}); err != nil || has[2] || has[1] {
		t.Errorf("asking about file 2 alone: %v, %v", has, err)
	}
}

// CountFilesWithVectors is how many files HasVectors finds: a file with
// two views once, a file given twice once.
func testCountFilesWithVectors(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, whole, 1)
	put(t, s, modelA, 3, frame1, 1)
	put(t, s, modelA, 3, frame2, 1)
	put(t, s, modelB, 2, whole, 1)
	for _, files := range [][]c.FileID{{1, 2, 3, 4}, nil, {2}, {3, 1, 3}, {4}} {
		has, err := s.HasVectors(ctx, modelA, files)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := s.CountFilesWithVectors(ctx, modelA, files); err != nil || n != len(has) {
			t.Errorf("%v: counted %d, %v; HasVectors has %d", files, n, err, len(has))
		}
	}
	if n, err := s.CountFilesWithVectors(ctx, modelB, []c.FileID{1, 2, 3}); err != nil || n != 1 {
		t.Errorf("model B: %d, %v, want 1", n, err)
	}
	// More files than one part of an IN list holds (sqlitedb.Chunk).
	var many []c.FileID
	for f := c.FileID(100); f < 700; f++ {
		put(t, s, modelB, f, whole, 1)
		many = append(many, f, f)
	}
	if n, err := s.CountFilesWithVectors(ctx, modelB, many); err != nil || n != 600 {
		t.Errorf("model B, 600 files each given twice: %d, %v", n, err)
	}
}

func testDeleteModelDataTakesOneModel(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, whole, 1)
	put(t, s, modelA, 2, whole, 2)
	put(t, s, modelB, 1, whole, 3)
	if err := s.DeleteModelData(ctx, modelA); err != nil {
		t.Fatal(err)
	}
	wantAll(t, s, modelA)
	wantAll(t, s, modelB, stored{1, whole, []float32{3}})
}

func testDeleteFileVectorsTakesAllModels(t *testing.T, s c.VectorStore) {
	for file := c.FileID(1); file <= 3; file++ {
		put(t, s, modelA, file, whole, float32(file))
		put(t, s, modelA, file, frame1, float32(file))
		put(t, s, modelB, file, whole, float32(file))
	}
	if err := s.DeleteFileVectors(ctx, []c.FileID{1, 3, 99}); err != nil {
		t.Fatal(err)
	}
	wantAll(t, s, modelA, stored{2, whole, []float32{2}}, stored{2, frame1, []float32{2}})
	wantAll(t, s, modelB, stored{2, whole, []float32{2}})
}

func testEachVectorStopsAtAnError(t *testing.T, s c.VectorStore) {
	for file := c.FileID(1); file <= 5; file++ {
		put(t, s, modelA, file, whole, 1)
	}
	stop := errors.New("stop")
	calls := 0
	err := s.EachVector(ctx, modelA, func(c.FileID, c.ViewRef, []float32) error {
		calls++
		if calls == 2 {
			return stop
		}
		return nil
	})
	if !errors.Is(err, stop) || calls != 2 {
		t.Errorf("got %v after %d calls; want the function's error after 2", err, calls)
	}
	wantAll(t, s, modelA, // and the store still works
		stored{1, whole, []float32{1}}, stored{2, whole, []float32{1}}, stored{3, whole, []float32{1}},
		stored{4, whole, []float32{1}}, stored{5, whole, []float32{1}})
}

func testTheStoreKeepsItsOwnCopy(t *testing.T, s c.VectorStore) {
	vec := []float32{1, 2}
	if err := s.PutVector(ctx, modelA, 1, whole, vec); err != nil {
		t.Fatal(err)
	}
	vec[0] = 9                      // the caller reuses its buffer
	all(t, s, modelA)[0].Vec[1] = 9 // and changes what it was given
	wantAll(t, s, modelA, stored{1, whole, []float32{1, 2}})
}

// A caller of EachVector keeps each vector without a copy: no slice is
// handed twice.
func testEachVectorHandsANewSliceEach(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, whole, 1, 2)
	put(t, s, modelA, 2, whole, 3, 4)
	put(t, s, modelA, 2, frame1, 5, 6)
	var kept [][]float32
	err := s.EachVector(ctx, modelA, func(_ c.FileID, _ c.ViewRef, vec []float32) error {
		kept = append(kept, vec)
		return nil
	})
	if err != nil || len(kept) != 3 {
		t.Fatalf("each: %d vectors, %v", len(kept), err)
	}
	for i := range kept {
		kept[i][0] = float32(10 + i)
	}
	for i, vec := range kept {
		if vec[0] != float32(10+i) {
			t.Errorf("vector %d was written over by another: %v", i, vec)
		}
	}
}

func testModelBytesAreSummedByModel(t *testing.T, s c.VectorStore) {
	if got, err := s.ModelBytes(ctx); err != nil || len(got) != 0 {
		t.Errorf("an empty store: %v, %v", got, err)
	}
	put(t, s, modelA, 1, whole, 1, 0, 0, 0)
	put(t, s, modelA, 1, frame1, 0, 1, 0, 0)
	put(t, s, modelA, 2, whole, 0, 0, 1, 0)
	put(t, s, modelB, 1, whole, 1, 0)
	got, err := s.ModelBytes(ctx)
	if err != nil || len(got) != 2 || got[modelA] != 3*4*vectors.BytesPerDim || got[modelB] != 2*vectors.BytesPerDim {
		t.Errorf("bytes by model: %v, %v", got, err)
	}
	if err := s.DeleteModelData(ctx, modelB); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ModelBytes(ctx); err != nil || len(got) != 1 || got[modelB] != 0 {
		t.Errorf("after model B went: %v, %v", got, err)
	}
}
