package vectest

import (
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
	"reflib/internal/vectors"
)

// The tests of reading by file, the models, the model switch and the sweep.
var upkeepTests = map[string]func(*testing.T, c.VectorStore){
	"GetVectorsByFile":                testGetVectorsByFile,
	"ModelsListsWhatHasData":          testModelsListsWhatHasData,
	"FilesOfPagesThroughAModel":       testFilesOfPagesThroughAModel,
	"ASwitchKeepsTheOldModelUntilEnd": testASwitchKeepsTheOldModelUntilEnd,
	"DeleteModelDataTakesEveryTable":  testDeleteModelDataTakesEveryTable,
	"DeleteFileVectorsTakesEveryRow":  testDeleteFileVectorsTakesEveryRow,
	"FileIDsCoverEveryTable":          testFileIDsCoverEveryTable,
	"SpaceAndCompact":                 testSpaceAndCompact,
}

func testGetVectorsByFile(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, whole, 0.1, 1)
	put(t, s, modelA, 1, frame1, 2, 2)
	put(t, s, modelA, 2, whole, 3, 3)
	put(t, s, modelB, 3, whole, 4, 4)
	got, err := s.GetVectors(ctx, modelA, []c.FileID{1, 3, 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got[1]) != 2 {
		t.Fatalf("got %+v; want the two views of file 1 alone", got)
	}
	views := slices.Clone(got[1])
	slices.SortFunc(views, func(a, b c.ViewVector) int { return a.View.Index - b.View.Index })
	if views[0].View != whole || !slices.Equal(views[0].Vec, vectors.Rounded([]float32{0.1, 1})) ||
		views[1].View != frame1 || !slices.Equal(views[1].Vec, []float32{2, 2}) {
		t.Errorf("the views of file 1: %+v", views)
	}
	if none, err := s.GetVectors(ctx, modelA, nil); err != nil || len(none) != 0 {
		t.Errorf("asking for no files: %v, %v", none, err)
	}
}

func wantModels(t *testing.T, s c.VectorStore, want ...string) {
	t.Helper()
	got, err := s.Models(ctx)
	if err != nil || !slices.Equal(got, want) && len(got)+len(want) > 0 {
		t.Errorf("models: %v, %v; want %v", got, err, want)
	}
}

func testModelsListsWhatHasData(t *testing.T, s c.VectorStore) {
	wantModels(t, s)
	put(t, s, modelB, 1, whole, 1)
	testkit.Must(t, s.PutCells(ctx, "cells-only", [][]float32{{1, 0}}))
	put(t, s, modelA, 2, whole, 1)
	wantModels(t, s, "cells-only", modelA, modelB)
	testkit.Must(t, s.DeleteModelData(ctx, modelA))
	testkit.Must(t, s.DeleteModelData(ctx, "cells-only"))
	wantModels(t, s, modelB)
}

func wantFilesOf(t *testing.T, s c.VectorStore, model string, after c.FileID, limit int, want ...c.FileID) {
	t.Helper()
	got, err := s.FilesOf(ctx, model, after, limit)
	if err != nil || !slices.Equal(got, want) && len(got)+len(want) > 0 {
		t.Errorf("files of %s after %d, %d at most: %v, %v; want %v", model, after, limit, got, err, want)
	}
}

func testFilesOfPagesThroughAModel(t *testing.T, s c.VectorStore) {
	for _, f := range []c.FileID{5, 2, 9, 7} {
		put(t, s, modelA, f, whole, 1)
	}
	put(t, s, modelA, 7, frame1, 1) // two views: still one file
	put(t, s, modelB, 3, whole, 1)
	wantFilesOf(t, s, modelA, 0, 2, 2, 5)
	wantFilesOf(t, s, modelA, 5, 2, 7, 9)
	wantFilesOf(t, s, modelA, 9, 2)
	wantFilesOf(t, s, modelB, 0, 10, 3)
	// The rule of every limit (contracts.Library): none for 0, all for a
	// negative limit.
	wantFilesOf(t, s, modelA, 0, 0)
	wantFilesOf(t, s, modelA, 0, -1, 2, 5, 7, 9)
}

// A new model's vectors are written beside the old one's, which stay whole
// and are read as before until the switch ends; then the old one's data
// goes and the new one's stays (ADR 0027, 0047 §6).
func testASwitchKeepsTheOldModelUntilEnd(t *testing.T, s c.VectorStore) {
	for f := c.FileID(1); f <= 4; f++ {
		put(t, s, modelA, f, whole, float32(f))
	}
	testkit.Must(t, s.PutCells(ctx, modelA, [][]float32{{1}}))
	put(t, s, modelB, 1, whole, 0, 1) // the re-embed under way
	put(t, s, modelB, 2, whole, 0, 2)
	wantAll(t, s, modelA,
		stored{1, whole, []float32{1}}, stored{2, whole, []float32{2}},
		stored{3, whole, []float32{3}}, stored{4, whole, []float32{4}})
	if cells, err := s.Cells(ctx, modelA); err != nil || len(cells) != 1 {
		t.Errorf("the old model's cells during the switch: %v, %v", cells, err)
	}
	put(t, s, modelB, 3, whole, 0, 3)
	put(t, s, modelB, 4, whole, 0, 4)
	testkit.Must(t, s.DeleteModelData(ctx, modelA)) // the new one is promoted
	wantAll(t, s, modelA)
	wantAll(t, s, modelB,
		stored{1, whole, []float32{0, 1}}, stored{2, whole, []float32{0, 2}},
		stored{3, whole, []float32{0, 3}}, stored{4, whole, []float32{0, 4}})
	wantModels(t, s, modelB)
}

// fillLookalike stores a cell, a neighbour list and a group of files 1 and
// 2 for model.
func fillLookalike(t *testing.T, s c.VectorStore, model string) {
	t.Helper()
	testkit.Must(t, s.PutCells(ctx, model, [][]float32{{1, 0}}))
	testkit.Must(t, s.PutNeighbours(ctx, model, []c.Neighbours{
		{File: 1, List: []c.Neighbour{{File: 2, Similarity: 0.9}}},
		{File: 2, List: []c.Neighbour{{File: 1, Similarity: 0.9}}},
	}))
	testkit.Must(t, s.ReplaceGroups(ctx, model, []c.LookalikeGroup{{Medoid: 1, Members: []c.FileID{1, 2}}}))
}

func testDeleteModelDataTakesEveryTable(t *testing.T, s c.VectorStore) {
	fillLookalike(t, s, modelA)
	fillLookalike(t, s, modelB)
	testkit.Must(t, s.DeleteModelData(ctx, modelA))
	if cells, _ := s.Cells(ctx, modelA); len(cells) != 0 {
		t.Errorf("cells left: %v", cells)
	}
	if lists := neighboursOf(t, s, modelA); len(lists) != 0 {
		t.Errorf("neighbours left: %v", lists)
	}
	if groups, _ := s.Groups(ctx, modelA, 0, 10); len(groups) != 0 {
		t.Errorf("groups left: %v", groups)
	}
	if cells, _ := s.Cells(ctx, modelB); len(cells) != 1 || len(neighboursOf(t, s, modelB)) != 2 {
		t.Errorf("the other model lost its cells or neighbours")
	}
	if g, ok, err := s.GroupOf(ctx, modelB, 2); err != nil || !ok || g.Medoid != 1 {
		t.Errorf("the other model's group: %+v, %v, %v", g, ok, err)
	}
}

func testDeleteFileVectorsTakesEveryRow(t *testing.T, s c.VectorStore) {
	fillLookalike(t, s, modelA)
	put(t, s, modelA, 2, whole, 1)
	testkit.Must(t, s.DeleteFileVectors(ctx, []c.FileID{2}))
	wantAll(t, s, modelA)
	lists := neighboursOf(t, s, modelA)
	if len(lists) != 1 || lists[0].File != 1 {
		t.Errorf("neighbour lists after file 2 went: %+v", lists)
	}
	if _, ok, _ := s.GroupOf(ctx, modelA, 2); ok {
		t.Errorf("file 2 is still in a group")
	}
	if g, ok, _ := s.GroupOf(ctx, modelA, 1); !ok || !slices.Equal(g.Members, []c.FileID{1}) {
		t.Errorf("file 1's group: %+v, %v", g, ok)
	}
	wantFileIDs(t, s, 0, -1, 1)
}

func wantFileIDs(t *testing.T, s c.VectorStore, after c.FileID, limit int, want ...c.FileID) {
	t.Helper()
	got, err := s.FileIDs(ctx, after, limit)
	if err != nil || !slices.Equal(got, want) && len(got)+len(want) > 0 {
		t.Errorf("file IDs after %d, %d at most: %v, %v; want %v", after, limit, got, err, want)
	}
}

func testFileIDsCoverEveryTable(t *testing.T, s c.VectorStore) {
	wantFileIDs(t, s, 0, 10)
	put(t, s, modelA, 4, whole, 1)
	put(t, s, modelB, 4, whole, 1)
	testkit.Must(t, s.PutNeighbours(ctx, modelA, []c.Neighbours{{File: 6}}))
	testkit.Must(t, s.ReplaceGroups(ctx, modelB, []c.LookalikeGroup{{Medoid: 8, Members: []c.FileID{8, 3}}}))
	wantFileIDs(t, s, 0, -1, 3, 4, 6, 8)
	wantFileIDs(t, s, 0, 2, 3, 4)
	wantFileIDs(t, s, 4, 2, 6, 8)
	wantFileIDs(t, s, 8, 2)
}

func testSpaceAndCompact(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, whole, make([]float32, 64)...)
	space, err := s.Space(ctx)
	if err != nil || space.Bytes < 128 || space.Free < 0 || space.Free > space.Bytes {
		t.Errorf("space: %+v, %v", space, err)
	}
	testkit.Must(t, s.DeleteModelData(ctx, modelA))
	free, err := s.Compact(ctx, 1<<20)
	if err != nil || free < 0 {
		t.Errorf("compact: %d free, %v", free, err)
	}
}
