package vectest

import (
	"reflect"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
	"reflib/internal/vectors"
)

// The tests of the groups of the faces no one is named for (ADR 0070 §5).
var faceGroupTests = map[string]func(*testing.T, c.VectorStore){
	"FaceListsComeBackAtHalfPrecision": testFaceListsComeBackAtHalfPrecision,
	"FaceListsAreReplacedAndDropped":   testFaceListsAreReplacedAndDropped,
	"FaceGroupsAreReplacedWhole":       testFaceGroupsAreReplacedWhole,
	"FaceGroupsGoWithTheirPictures":    testFaceGroupsGoWithTheirPictures,
	"FaceGroupsGoWithTheirRecogniser":  testFaceGroupsGoWithTheirRecogniser,
}

func ref(file c.FileID, face int) c.FaceRef { return c.FaceRef{File: file, Face: face} }

func listOf(face c.FaceRef, near ...c.FaceRef) c.FaceNeighbours {
	n := c.FaceNeighbours{Face: face, List: []c.FaceNeighbour{}}
	for i, f := range near {
		n.List = append(n.List, c.FaceNeighbour{Face: f, Similarity: 0.9 - 0.1234567*float32(i)})
	}
	return n
}

func faceLists(t *testing.T, s c.VectorStore, model string) []c.FaceNeighbours {
	t.Helper()
	out := []c.FaceNeighbours{}
	testkit.Must(t, s.EachFaceNeighbours(ctx, model, func(n c.FaceNeighbours) error {
		out = append(out, n)
		return nil
	}))
	return out
}

func wantLists(t *testing.T, s c.VectorStore, model string, want ...c.FaceNeighbours) {
	t.Helper()
	rounded := make([]c.FaceNeighbours, len(want))
	for i, n := range want {
		rounded[i] = vectors.RoundedFaceNeighbours(n)
	}
	if got := faceLists(t, s, model); !reflect.DeepEqual(got, rounded) {
		t.Errorf("the lists of %s:\n got %+v\nwant %+v", model, got, rounded)
	}
}

func faceGroups(t *testing.T, s c.VectorStore, model string) []c.FaceGroup {
	t.Helper()
	got, err := s.FaceGroups(ctx, model)
	testkit.Must(t, err)
	return got
}

func testFaceListsComeBackAtHalfPrecision(t *testing.T, s c.VectorStore) {
	b := listOf(ref(2, 1), ref(1, 3), ref(9, 64))
	a := listOf(ref(1, 3), ref(2, 1))
	testkit.Must(t, s.PutFaceNeighbours(ctx, recA, []c.FaceNeighbours{b, a}, nil))
	wantLists(t, s, recA, a, b)
	wantLists(t, s, recB)
}

func testFaceListsAreReplacedAndDropped(t *testing.T, s c.VectorStore) {
	a, b := listOf(ref(1, 1), ref(2, 1)), listOf(ref(2, 1), ref(1, 1))
	testkit.Must(t, s.PutFaceNeighbours(ctx, recA, []c.FaceNeighbours{a, b}, nil))
	a2, d := listOf(ref(1, 1), ref(3, 2)), listOf(ref(3, 2), ref(1, 1))
	testkit.Must(t, s.PutFaceNeighbours(ctx, recA, []c.FaceNeighbours{a2, d}, []c.FaceRef{ref(2, 1), ref(7, 7)}))
	wantLists(t, s, recA, a2, d)
}

func testFaceGroupsAreReplacedWhole(t *testing.T, s c.VectorStore) {
	small := c.FaceGroup{Face: ref(5, 1), Size: 3, Members: []c.FaceRef{ref(5, 1), ref(4, 2), ref(6, 1)}, Alike: 0.7123}
	large := c.FaceGroup{Face: ref(2, 1), Size: 4, Members: []c.FaceRef{ref(1, 1), ref(2, 1), ref(3, 1), ref(3, 2)}, Alike: 0.81}
	testkit.Must(t, s.ReplaceFaceGroups(ctx, recA, []c.FaceGroup{{Face: ref(9, 1), Size: 3, Members: []c.FaceRef{ref(9, 1), ref(9, 2), ref(9, 3)}}}))
	testkit.Must(t, s.ReplaceFaceGroups(ctx, recA, []c.FaceGroup{small, large}))
	small.Members = []c.FaceRef{ref(4, 2), ref(5, 1), ref(6, 1)}
	small.Alike, large.Alike = vectors.FromHalf(vectors.ToHalf(small.Alike)), vectors.FromHalf(vectors.ToHalf(large.Alike))
	if got := faceGroups(t, s, recA); !reflect.DeepEqual(got, []c.FaceGroup{large, small}) {
		t.Errorf("the groups:\n got %+v\nwant %+v", got, []c.FaceGroup{large, small})
	}
	if got := faceGroups(t, s, recB); len(got) != 0 {
		t.Errorf("another recogniser's groups: %+v", got)
	}
}

// A picture's lists and places go when it goes, and when its faces are
// put again, whose numbers named them; a group whose representative goes
// goes whole.
func testFaceGroupsGoWithTheirPictures(t *testing.T, s c.VectorStore) {
	testkit.Must(t, s.PutFaceNeighbours(ctx, recA, []c.FaceNeighbours{
		listOf(ref(1, 1), ref(2, 1)), listOf(ref(2, 1), ref(1, 1)), listOf(ref(3, 1), ref(1, 1)), listOf(ref(4, 1), ref(3, 1)),
	}, nil))
	keep := c.FaceGroup{Face: ref(3, 1), Size: 3, Members: []c.FaceRef{ref(1, 1), ref(3, 1), ref(4, 1)}}
	lose := c.FaceGroup{Face: ref(2, 1), Size: 3, Members: []c.FaceRef{ref(2, 1), ref(5, 1), ref(6, 1)}}
	testkit.Must(t, s.ReplaceFaceGroups(ctx, recA, []c.FaceGroup{keep, lose}))
	wantFileIDs(t, s, 0, -1, 1, 2, 3, 4, 5, 6)
	testkit.Must(t, s.DeleteFileVectors(ctx, []c.FileID{2}))
	putFaces(t, s, detector, 1, aFace(1))
	wantLists(t, s, recA, listOf(ref(3, 1), ref(1, 1)), listOf(ref(4, 1), ref(3, 1)))
	keep.Members, keep.Size = []c.FaceRef{ref(3, 1), ref(4, 1)}, 2
	if got := faceGroups(t, s, recA); !reflect.DeepEqual(got, []c.FaceGroup{keep}) {
		t.Errorf("the groups after pictures went:\n got %+v\nwant %+v", got, []c.FaceGroup{keep})
	}
}

func testFaceGroupsGoWithTheirRecogniser(t *testing.T, s c.VectorStore) {
	g := c.FaceGroup{Face: ref(1, 1), Size: 3, Members: []c.FaceRef{ref(1, 1), ref(2, 1), ref(3, 1)}}
	for _, model := range []string{recA, recB} {
		testkit.Must(t, s.PutFaceNeighbours(ctx, model, []c.FaceNeighbours{listOf(ref(1, 1), ref(2, 1))}, nil))
		testkit.Must(t, s.ReplaceFaceGroups(ctx, model, []c.FaceGroup{g}))
	}
	models, err := s.Models(ctx)
	testkit.Must(t, err)
	if !reflect.DeepEqual(models, []string{recB, recA}) && !reflect.DeepEqual(models, []string{recA, recB}) {
		t.Errorf("the models: %v", models)
	}
	testkit.Must(t, s.DeleteModelData(ctx, recA))
	wantLists(t, s, recA)
	if len(faceGroups(t, s, recA)) != 0 || len(faceGroups(t, s, recB)) != 1 {
		t.Errorf("after recA's data went: %+v and %+v", faceGroups(t, s, recA), faceGroups(t, s, recB))
	}
}
