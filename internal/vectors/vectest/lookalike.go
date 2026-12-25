package vectest

import (
	"errors"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
	"reflib/internal/vectors"
)

// The tests of the look-alike groups' storage (ADR 0047 §7).
var lookalikeTests = map[string]func(*testing.T, c.VectorStore){
	"CellsComeBackAtHalfPrecision":    testCellsComeBackAtHalfPrecision,
	"PutCellsReplacesAModelsCells":    testPutCellsReplacesAModelsCells,
	"NeighboursComeBackByFile":        testNeighboursComeBackByFile,
	"PutNeighboursReplacesAFilesList": testPutNeighboursReplacesAFilesList,
	"ANewVectorDropsTheFilesOwnList":  testANewVectorDropsTheFilesOwnList,
	"EachNeighboursStopsAtAnError":    testEachNeighboursStopsAtAnError,
	"NeighboursOfTheFilesGiven":       testNeighboursOfTheFilesGiven,
	"GroupsLargestFirstAndPaged":      testGroupsLargestFirstAndPaged,
	"GroupOfGivesTheMembers":          testGroupOfGivesTheMembers,
	"ReplaceGroupsDropsTheOldOnes":    testReplaceGroupsDropsTheOldOnes,
}

// neighboursOf is every neighbour list of a model, as EachNeighbours gives
// them.
func neighboursOf(t *testing.T, s c.VectorStore, model string) []c.Neighbours {
	t.Helper()
	var out []c.Neighbours
	testkit.Must(t, s.EachNeighbours(ctx, model, func(n c.Neighbours) error {
		out = append(out, n)
		return nil
	}))
	return out
}

func sameNeighbours(a, b c.Neighbours) bool {
	return a.File == b.File && a.Cell == b.Cell && slices.Equal(a.List, b.List)
}

func wantCells(t *testing.T, s c.VectorStore, model string, want ...[]float32) {
	t.Helper()
	got, err := s.Cells(ctx, model)
	if err != nil || !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("cells of %s: %v, %v; want %v", model, got, err, want)
	}
}

func testCellsComeBackAtHalfPrecision(t *testing.T, s c.VectorStore) {
	wantCells(t, s, modelA)
	centres := [][]float32{{1, 0}, {0.1, 0.7071068}, {0, -1}}
	testkit.Must(t, s.PutCells(ctx, modelA, centres))
	testkit.Must(t, s.PutCells(ctx, modelB, [][]float32{{0, 0, 1}}))
	wantCells(t, s, modelA, []float32{1, 0}, vectors.Rounded(centres[1]), []float32{0, -1})
	wantCells(t, s, modelB, []float32{0, 0, 1})
	centres[0][0] = 9 // the caller's buffer is not the store's
	wantCells(t, s, modelA, []float32{1, 0}, vectors.Rounded(centres[1]), []float32{0, -1})
}

func testPutCellsReplacesAModelsCells(t *testing.T, s c.VectorStore) {
	testkit.Must(t, s.PutCells(ctx, modelA, [][]float32{{1}, {2}, {3}}))
	testkit.Must(t, s.PutCells(ctx, modelA, [][]float32{{4}}))
	wantCells(t, s, modelA, []float32{4})
	testkit.Must(t, s.PutCells(ctx, modelA, nil))
	wantCells(t, s, modelA)
}

func testNeighboursComeBackByFile(t *testing.T, s c.VectorStore) {
	if lists := neighboursOf(t, s, modelA); len(lists) != 0 {
		t.Errorf("an empty store has %v", lists)
	}
	three := c.Neighbours{File: 3, Cell: 7, List: []c.Neighbour{{File: 1, Similarity: 0.95}, {File: 2, Similarity: 0.1}}}
	one := c.Neighbours{File: 1, Cell: 0, List: []c.Neighbour{{File: 1 << 40, Similarity: 1}}}
	testkit.Must(t, s.PutNeighbours(ctx, modelA, []c.Neighbours{three, one}))
	testkit.Must(t, s.PutNeighbours(ctx, modelB, []c.Neighbours{{File: 2}}))
	got := neighboursOf(t, s, modelA)
	want := []c.Neighbours{one, vectors.RoundedNeighbours(three)}
	if !slices.EqualFunc(got, want, sameNeighbours) {
		t.Errorf("neighbours:\n got %+v\nwant %+v", got, want)
	}
	if got[1].List[0].Similarity == 0.95 {
		t.Errorf("a similarity was kept at full precision")
	}
}

func testPutNeighboursReplacesAFilesList(t *testing.T, s c.VectorStore) {
	testkit.Must(t, s.PutNeighbours(ctx, modelA, []c.Neighbours{
		{File: 1, Cell: 1, List: []c.Neighbour{{File: 2, Similarity: 0.5}}},
		{File: 2, Cell: 1, List: []c.Neighbour{{File: 1, Similarity: 0.5}}},
	}))
	testkit.Must(t, s.PutNeighbours(ctx, modelA, []c.Neighbours{{File: 1, Cell: 2, List: []c.Neighbour{{File: 3, Similarity: 0.25}}}}))
	got := neighboursOf(t, s, modelA)
	want := []c.Neighbours{
		{File: 1, Cell: 2, List: []c.Neighbour{{File: 3, Similarity: 0.25}}},
		{File: 2, Cell: 1, List: []c.Neighbour{{File: 1, Similarity: 0.5}}},
	}
	if !slices.EqualFunc(got, want, sameNeighbours) {
		t.Errorf("neighbours:\n got %+v\nwant %+v", got, want)
	}
}

// A vector put again leaves the file without its list, which was found
// with the one before; the other files and models keep theirs.
func testANewVectorDropsTheFilesOwnList(t *testing.T, s c.VectorStore) {
	two := c.Neighbours{File: 2, Cell: 1, List: []c.Neighbour{{File: 1, Similarity: 0.5}}}
	testkit.Must(t, s.PutNeighbours(ctx, modelA, []c.Neighbours{{File: 1, Cell: 1, List: []c.Neighbour{{File: 2, Similarity: 0.5}}}, two}))
	testkit.Must(t, s.PutNeighbours(ctx, modelB, []c.Neighbours{{File: 1, Cell: 3}}))
	put(t, s, modelA, 1, c.ViewRef{Kind: c.ViewImage}, 1, 0)
	if got := neighboursOf(t, s, modelA); !slices.EqualFunc(got, []c.Neighbours{two}, sameNeighbours) {
		t.Errorf("the lists after file 1's new vector: %+v; want file 2's alone", got)
	}
	if got := neighboursOf(t, s, modelB); len(got) != 1 {
		t.Errorf("the other model's lists: %+v; want file 1's", got)
	}
}

func testEachNeighboursStopsAtAnError(t *testing.T, s c.VectorStore) {
	testkit.Must(t, s.PutNeighbours(ctx, modelA, []c.Neighbours{{File: 1}, {File: 2}, {File: 3}}))
	stop := errors.New("stop")
	calls := 0
	err := s.EachNeighbours(ctx, modelA, func(c.Neighbours) error {
		calls++
		return stop
	})
	if !errors.Is(err, stop) || calls != 1 {
		t.Errorf("got %v after %d calls; want the function's error after 1", err, calls)
	}
}

func testNeighboursOfTheFilesGiven(t *testing.T, s c.VectorStore) {
	one := c.Neighbours{File: 1, Cell: 2, List: []c.Neighbour{{File: 3, Similarity: 0.25}}}
	three := c.Neighbours{File: 3, Cell: 2, List: []c.Neighbour{{File: 1, Similarity: 0.25}}}
	testkit.Must(t, s.PutNeighbours(ctx, modelA, []c.Neighbours{three, one, {File: 2}}))
	testkit.Must(t, s.PutNeighbours(ctx, modelB, []c.Neighbours{{File: 4}}))
	got, err := s.NeighboursOf(ctx, modelA, []c.FileID{3, 4, 1})
	if want := []c.Neighbours{one, three}; err != nil || !slices.EqualFunc(got, want, sameNeighbours) {
		t.Errorf("the lists of 3, 4 and 1:\n got %+v, %v\nwant %+v", got, err, want)
	}
	if got, err := s.NeighboursOf(ctx, modelA, nil); err != nil || len(got) != 0 {
		t.Errorf("the lists of no file: %+v, %v", got, err)
	}
}

func wantGroups(t *testing.T, s c.VectorStore, offset, limit int, want ...c.LookalikeGroup) {
	t.Helper()
	got, err := s.Groups(ctx, modelA, offset, limit)
	same := func(a, b c.LookalikeGroup) bool {
		return a.Medoid == b.Medoid && a.Size == b.Size && a.Alike == b.Alike && a.Tau == b.Tau && len(a.Members) == 0
	}
	if err != nil || !slices.EqualFunc(got, want, same) {
		t.Errorf("groups from %d, %d at most: %+v, %v; want %+v", offset, limit, got, err, want)
	}
}

func testGroupsLargestFirstAndPaged(t *testing.T, s c.VectorStore) {
	wantGroups(t, s, 0, 10)
	testkit.Must(t, s.ReplaceGroups(ctx, modelA, []c.LookalikeGroup{
		{Medoid: 20, Members: []c.FileID{20, 21, 22}, Alike: 0.875, Tau: 0.85},
		{Medoid: 11, Members: []c.FileID{10, 11, 12, 13}, Alike: 0.9, Tau: 0.87},
		{Medoid: 5, Members: []c.FileID{5, 6, 7}, Alike: 0.8125, Tau: 0.85},
	}))
	testkit.Must(t, s.ReplaceGroups(ctx, modelB, []c.LookalikeGroup{{Medoid: 1, Members: []c.FileID{1, 2, 3, 4, 5}}}))
	wantGroups(t, s, 0, 10,
		c.LookalikeGroup{Medoid: 11, Size: 4, Alike: 0.9, Tau: 0.87},
		c.LookalikeGroup{Medoid: 5, Size: 3, Alike: 0.8125, Tau: 0.85},
		c.LookalikeGroup{Medoid: 20, Size: 3, Alike: 0.875, Tau: 0.85})
	wantGroups(t, s, 1, 1, c.LookalikeGroup{Medoid: 5, Size: 3, Alike: 0.8125, Tau: 0.85})
	wantGroups(t, s, 3, 5)
	// The rule of every limit (contracts.Library): none for 0, all for a
	// negative limit.
	wantGroups(t, s, 0, 0)
	wantGroups(t, s, 1, -1,
		c.LookalikeGroup{Medoid: 5, Size: 3, Alike: 0.8125, Tau: 0.85},
		c.LookalikeGroup{Medoid: 20, Size: 3, Alike: 0.875, Tau: 0.85})
}

func testGroupOfGivesTheMembers(t *testing.T, s c.VectorStore) {
	testkit.Must(t, s.ReplaceGroups(ctx, modelA, []c.LookalikeGroup{
		{Medoid: 11, Members: []c.FileID{13, 11, 10}, Alike: 0.875, Tau: 0.89},
		{Medoid: 5, Members: []c.FileID{5, 6, 7}},
	}))
	g, ok, err := s.GroupOf(ctx, modelA, 13)
	if err != nil || !ok || g.Medoid != 11 || g.Size != 3 || g.Alike != 0.875 || g.Tau != 0.89 || !slices.Equal(g.Members, []c.FileID{10, 11, 13}) {
		t.Errorf("the group of 13: %+v, %v, %v", g, ok, err)
	}
	all, err := s.GroupFiles(ctx, modelA)
	if err != nil || len(all) != 2 || !slices.Equal(all[11], []c.FileID{10, 11, 13}) || !slices.Equal(all[5], []c.FileID{5, 6, 7}) {
		t.Errorf("the files of every group: %v, %v", all, err)
	}
	if all, err := s.GroupFiles(ctx, modelB); err != nil || len(all) != 0 {
		t.Errorf("the files of another model's groups: %v, %v", all, err)
	}
	if g, ok, err := s.GroupOf(ctx, modelA, 99); err != nil || ok {
		t.Errorf("a file in no group: %+v, %v, %v", g, ok, err)
	}
	if g, ok, err := s.GroupOf(ctx, modelB, 13); err != nil || ok {
		t.Errorf("another model's group: %+v, %v, %v", g, ok, err)
	}
}

func testReplaceGroupsDropsTheOldOnes(t *testing.T, s c.VectorStore) {
	testkit.Must(t, s.ReplaceGroups(ctx, modelA, []c.LookalikeGroup{{Medoid: 1, Members: []c.FileID{1, 2, 3}}}))
	testkit.Must(t, s.ReplaceGroups(ctx, modelA, []c.LookalikeGroup{{Medoid: 3, Members: []c.FileID{3, 4, 5}}}))
	wantGroups(t, s, 0, 10, c.LookalikeGroup{Medoid: 3, Size: 3})
	if _, ok, _ := s.GroupOf(ctx, modelA, 1); ok {
		t.Errorf("file 1 kept its old group")
	}
	testkit.Must(t, s.ReplaceGroups(ctx, modelA, nil))
	wantGroups(t, s, 0, 10)
}
