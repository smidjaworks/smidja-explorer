package vectest

import (
	"errors"
	"math"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
	"reflib/internal/vectors"
)

// The tests of the pictures' faces and of their vectors (ADR 0065 §5).
var faceTests = map[string]func(*testing.T, c.VectorStore){
	"FaceViewsAreKeptAsAnyView":           testFaceViewsAreKeptAsAnyView,
	"FacesComeBackByNumber":               testFacesComeBackByNumber,
	"PutFacesReplacesTheDetectorsOwn":     testPutFacesReplacesTheDetectorsOwn,
	"PutFacesTakesThePicturesFaceVectors": testPutFacesTakesThePicturesFaceVectors,
	"BadFacesAreRefusedWhole":             testBadFacesAreRefusedWhole,
	"ThePicturesSizeComesBackWithFaces":   testThePicturesSizeComesBackWithItsFaces,
	"FacesSeenAndCounted":                 testFacesSeenAndCounted,
	"FacesGoWithTheirFile":                testFacesGoWithTheirFile,
	"FacesGoWithTheirDetector":            testFacesGoWithTheirDetector,
	"ADetectorIsAModelWithFilesAndBytes":  testADetectorIsAModelWithFilesAndBytes,
	"AFaceDrawnIsKeptAsDrawn":             testAFaceDrawnIsKeptAsDrawn,
	"AFaceAddedKeepsTheOthersAndVectors":  testAFaceAddedKeepsTheOthersAndVectors,
	"AFaceIsAddedOnlyToAPictureLookedAt":  testAFaceIsAddedOnlyToAPictureLookedAt,
}

// A detector, another after a model change, and two recognisers.
const (
	detector  = "scrfd"
	detector2 = "yunet"
	recA      = "arcface"
	recB      = "adaface"
)

var (
	face1 = c.ViewRef{Kind: c.ViewFace, Index: 1}
	face2 = c.ViewRef{Kind: c.ViewFace, Index: 2}
)

// aFace is a face told apart by n, with numbers a half would not keep.
func aFace(n int) c.Face {
	f := c.Face{X: 0.1 * float64(n), Y: 1.0 / 3, W: 0.123456789, H: 0.2, Score: 1 - 0.01*float64(n)}
	for i := range f.Points {
		f.Points[i] = c.FacePoint{X: f.X + 0.01*float64(i), Y: f.Y + 1.0/7}
	}
	return f
}

// The size of the picture every test's detector read.
const picW, picH = 1600, 900

func found(faces ...c.Face) c.FileFaces {
	return c.FileFaces{Width: picW, Height: picH, Faces: faces}
}

func putFaces(t *testing.T, s c.VectorStore, model string, file c.FileID, faces ...c.Face) {
	t.Helper()
	if err := s.PutFaces(ctx, model, file, found(faces...)); err != nil {
		t.Fatalf("put faces %s %d: %v", model, file, err)
	}
}

func facesOf(t *testing.T, s c.VectorStore, model string, files ...c.FileID) map[c.FileID]c.FileFaces {
	t.Helper()
	got, err := s.Faces(ctx, model, files)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// wantFaces holds the detector's faces of one file; nil means not looked at.
func wantFaces(t *testing.T, s c.VectorStore, model string, file c.FileID, want []c.Face) {
	t.Helper()
	got, seen := facesOf(t, s, model, file)[file]
	if seen != (want != nil) || !slices.Equal(got.Faces, want) || seen && (got.Width != picW || got.Height != picH) {
		t.Errorf("faces of file %d by %s: %+v, looked at %v; want %+v", file, model, got, seen, want)
	}
}

func testFaceViewsAreKeptAsAnyView(t *testing.T, s c.VectorStore) {
	put(t, s, modelA, 1, whole, 1, 0)
	put(t, s, recA, 1, face1, 0.1, 1)
	put(t, s, recA, 1, face2, 2, 2)
	put(t, s, recA, 2, face1, 3, 3)
	put(t, s, recB, 1, face1, 4, 4, 4)
	put(t, s, recA, 1, face2, 5, 5) // the same face again: replaced
	wantAll(t, s, recA,
		stored{1, face1, vectors.Rounded([]float32{0.1, 1})},
		stored{1, face2, []float32{5, 5}},
		stored{2, face1, []float32{3, 3}})
	wantAll(t, s, modelA, stored{1, whole, []float32{1, 0}})
	got, err := s.GetVectors(ctx, recA, []c.FileID{1})
	if err != nil || len(got[1]) != 2 {
		t.Fatalf("the face vectors of file 1: %+v, %v", got, err)
	}
	views := slices.Clone(got[1])
	slices.SortFunc(views, func(a, b c.ViewVector) int { return a.View.Index - b.View.Index })
	if views[0].View != face1 || views[1].View != face2 || !slices.Equal(views[1].Vec, []float32{5, 5}) {
		t.Errorf("the views of file 1: %+v", views)
	}
	if has, err := s.HasVectors(ctx, recA, []c.FileID{1, 2, 3}); err != nil || !has[1] || !has[2] || has[3] {
		t.Errorf("has: %v, %v", has, err)
	}
	testkit.Must(t, s.DeleteFileVectors(ctx, []c.FileID{2}))
	testkit.Must(t, s.DeleteModelData(ctx, recB))
	wantAll(t, s, recA, stored{1, face1, vectors.Rounded([]float32{0.1, 1})}, stored{1, face2, []float32{5, 5}})
	wantAll(t, s, recB)
	wantAll(t, s, modelA, stored{1, whole, []float32{1, 0}})
}

func testFacesComeBackByNumber(t *testing.T, s c.VectorStore) {
	three := []c.Face{aFace(3), aFace(1), aFace(2)} // the detector's order, not sorted
	putFaces(t, s, detector, 1, three...)
	putFaces(t, s, detector, 2)
	putFaces(t, s, detector2, 3, aFace(4))
	wantFaces(t, s, detector, 1, three)
	wantFaces(t, s, detector, 2, []c.Face{}) // looked at, none found
	wantFaces(t, s, detector, 3, nil)        // another detector's
	wantFaces(t, s, detector, 4, nil)
	got := facesOf(t, s, detector, 1, 2, 3, 4)
	if len(got) != 2 || len(got[1].Faces) != 3 || len(got[2].Faces) != 0 {
		t.Errorf("faces of four files: %+v; want file 1's three and file 2's none", got)
	}
	if none := facesOf(t, s, detector); len(none) != 0 {
		t.Errorf("asking for no files: %+v", none)
	}
	got[1].Faces[0].X = 9 // the caller changes what it was given
	three[1].X = 9        // and what it gave
	wantFaces(t, s, detector, 1, []c.Face{aFace(3), aFace(1), aFace(2)})
}

func testPutFacesReplacesTheDetectorsOwn(t *testing.T, s c.VectorStore) {
	putFaces(t, s, detector, 1, aFace(1), aFace(2), aFace(3))
	putFaces(t, s, detector2, 1, aFace(5))
	putFaces(t, s, detector, 2, aFace(6))
	putFaces(t, s, detector, 1, aFace(4))
	wantFaces(t, s, detector, 1, []c.Face{aFace(4)})
	wantFaces(t, s, detector2, 1, []c.Face{aFace(5)})
	wantFaces(t, s, detector, 2, []c.Face{aFace(6)})
	putFaces(t, s, detector, 1)
	wantFaces(t, s, detector, 1, []c.Face{})
	wantFaces(t, s, detector2, 1, []c.Face{aFace(5)})
}

// A face's vector is named by the face's number: once the picture's faces
// are put again the numbers mean other faces, so the vectors go with them.
func testPutFacesTakesThePicturesFaceVectors(t *testing.T, s c.VectorStore) {
	putFaces(t, s, detector, 1, aFace(1), aFace(2))
	putFaces(t, s, detector, 2, aFace(3))
	put(t, s, modelA, 1, whole, 1)
	put(t, s, recA, 1, face1, 1)
	put(t, s, recA, 1, face2, 2)
	put(t, s, recB, 1, face1, 3)
	put(t, s, recA, 2, face1, 4)
	putFaces(t, s, detector, 1, aFace(2))
	wantAll(t, s, recA, stored{2, face1, []float32{4}})
	wantAll(t, s, recB)
	wantAll(t, s, modelA, stored{1, whole, []float32{1}})
	put(t, s, recA, 1, face1, 5)
	putFaces(t, s, detector, 1) // none found this time
	wantAll(t, s, recA, stored{2, face1, []float32{4}})
}

func badFaces() map[string]c.FileFaces {
	with := func(change func(*c.Face)) c.FileFaces {
		f := aFace(1)
		change(&f)
		return found(aFace(2), f)
	}
	return map[string]c.FileFaces{
		"too many":             found(slices.Repeat([]c.Face{aFace(1)}, c.MaxFacesPerFile+1)...),
		"a picture of no size": {Faces: []c.Face{aFace(1)}},
		"no width, no faces":   {Height: picH},
		"a height below 0":     {Width: picW, Height: -1, Faces: []c.Face{aFace(1)}},
		"a box not a number":   with(func(f *c.Face) { f.X = math.NaN() }),
		"a box left of 0":      with(func(f *c.Face) { f.X = -0.01 }),
		"a box past the right": with(func(f *c.Face) { f.X, f.W = 0.9, 0.2 }),
		"a box past the foot":  with(func(f *c.Face) { f.Y, f.H = 0.5, 0.6 }),
		"a box without width":  with(func(f *c.Face) { f.W = 0 }),
		"an endless height":    with(func(f *c.Face) { f.H = math.Inf(1) }),
		"a score over 1":       with(func(f *c.Face) { f.Score = 1.5 }),
		"a score below 0":      with(func(f *c.Face) { f.Score = -0.1 }),
		"a point not a number": with(func(f *c.Face) { f.Points[4].Y = math.NaN() }),
		"an endless point":     with(func(f *c.Face) { f.Points[0].X = math.Inf(-1) }),
	}
}

func testBadFacesAreRefusedWhole(t *testing.T, s c.VectorStore) {
	putFaces(t, s, detector, 1, aFace(1))
	put(t, s, recA, 1, face1, 1)
	for name, faces := range badFaces() {
		if err := s.PutFaces(ctx, detector, 1, faces); !errors.Is(err, c.ErrBadFaces) {
			t.Errorf("%s: %v; want ErrBadFaces", name, err)
		}
		if err := s.PutFaces(ctx, detector, 2, faces); !errors.Is(err, c.ErrBadFaces) {
			t.Errorf("%s, a file not looked at: %v; want ErrBadFaces", name, err)
		}
	}
	wantFaces(t, s, detector, 1, []c.Face{aFace(1)})
	wantFaces(t, s, detector, 2, nil)
	wantAll(t, s, recA, stored{1, face1, []float32{1}})

	// The most allowed, a box that is the whole picture, and points
	// outside it are kept.
	edge := c.Face{W: 1, H: 1, Score: 1}
	edge.Points[0] = c.FacePoint{X: -0.2, Y: 1.3}
	most := slices.Repeat([]c.Face{edge}, c.MaxFacesPerFile)
	putFaces(t, s, detector, 2, most...)
	wantFaces(t, s, detector, 2, most)
}

// The size is each look's own, and a later look's replaces it.
func testThePicturesSizeComesBackWithItsFaces(t *testing.T, s c.VectorStore) {
	testkit.Must(t, s.PutFaces(ctx, detector, 1, c.FileFaces{Width: 4000, Height: 3000, Faces: []c.Face{aFace(1)}}))
	testkit.Must(t, s.PutFaces(ctx, detector, 2, c.FileFaces{Width: 1, Height: 7}))
	testkit.Must(t, s.PutFaces(ctx, detector2, 1, c.FileFaces{Width: 640, Height: 480}))
	got := facesOf(t, s, detector, 1, 2)
	if got[1].Width != 4000 || got[1].Height != 3000 || len(got[1].Faces) != 1 {
		t.Errorf("file 1: %+v; want 4000 by 3000 with a face", got[1])
	}
	if got[2].Width != 1 || got[2].Height != 7 || len(got[2].Faces) != 0 {
		t.Errorf("file 2, without a face: %+v; want 1 by 7", got[2])
	}
	if other := facesOf(t, s, detector2, 1)[1]; other.Width != 640 || other.Height != 480 {
		t.Errorf("the other detector's look at file 1: %+v; want 640 by 480", other)
	}
	testkit.Must(t, s.PutFaces(ctx, detector, 1, c.FileFaces{Width: 800, Height: 600, Faces: []c.Face{aFace(1)}}))
	if again := facesOf(t, s, detector, 1)[1]; again.Width != 800 || again.Height != 600 {
		t.Errorf("file 1 looked at again: %+v; want 800 by 600", again)
	}
}

func testFacesSeenAndCounted(t *testing.T, s c.VectorStore) {
	if n, err := s.CountFaces(ctx, detector); err != nil || n != (c.FaceCounts{}) {
		t.Errorf("an empty store: %+v, %v", n, err)
	}
	putFaces(t, s, detector, 1, aFace(1), aFace(2))
	putFaces(t, s, detector, 2)
	putFaces(t, s, detector, 3, aFace(3))
	putFaces(t, s, detector2, 4, aFace(4))
	seen, err := s.FacesSeen(ctx, detector, []c.FileID{1, 2, 4, 5})
	if err != nil || len(seen) != 2 || seen[1] != 2 {
		t.Errorf("seen: %v, %v; want file 1 with 2 and file 2 with 0", seen, err)
	}
	if n, looked := seen[2]; !looked || n != 0 {
		t.Errorf("file 2, looked at without a face: %d, %v", n, looked)
	}
	if none, err := s.FacesSeen(ctx, detector, nil); err != nil || len(none) != 0 {
		t.Errorf("asking about no files: %v, %v", none, err)
	}
	want := c.FaceCounts{Files: 3, WithFaces: 2, Faces: 3}
	if n, err := s.CountFaces(ctx, detector); err != nil || n != want {
		t.Errorf("counts: %+v, %v; want %+v", n, err, want)
	}
	putFaces(t, s, detector, 1) // looked at again: none
	want = c.FaceCounts{Files: 3, WithFaces: 1, Faces: 1}
	if n, err := s.CountFaces(ctx, detector); err != nil || n != want {
		t.Errorf("counts after a second look: %+v, %v; want %+v", n, err, want)
	}
}

func testFacesGoWithTheirFile(t *testing.T, s c.VectorStore) {
	putFaces(t, s, detector, 1, aFace(1))
	putFaces(t, s, detector, 2)
	putFaces(t, s, detector2, 2, aFace(2))
	putFaces(t, s, detector, 3, aFace(3))
	put(t, s, recA, 1, face1, 1)
	put(t, s, recA, 3, face1, 3)
	wantFileIDs(t, s, 0, -1, 1, 2, 3)
	testkit.Must(t, s.DeleteFileVectors(ctx, []c.FileID{1, 2}))
	wantFaces(t, s, detector, 1, nil)
	wantFaces(t, s, detector, 2, nil)
	wantFaces(t, s, detector2, 2, nil)
	wantFaces(t, s, detector, 3, []c.Face{aFace(3)})
	wantAll(t, s, recA, stored{3, face1, []float32{3}})
	wantFileIDs(t, s, 0, -1, 3)
	if n, err := s.CountFaces(ctx, detector); err != nil || n != (c.FaceCounts{Files: 1, WithFaces: 1, Faces: 1}) {
		t.Errorf("counts after the files went: %+v, %v", n, err)
	}
}

// A detector's faces and looks go with its data, and the face vectors of
// the pictures only it looked at; a picture the new detector has looked at
// keeps the vectors made from the new one's faces.
func testFacesGoWithTheirDetector(t *testing.T, s c.VectorStore) {
	putFaces(t, s, detector, 1, aFace(1))
	putFaces(t, s, detector, 2, aFace(2))
	putFaces(t, s, detector, 3)
	putFaces(t, s, detector2, 2, aFace(4)) // the new detector, under way
	put(t, s, recA, 1, face1, 1)
	put(t, s, recA, 2, face1, 2)
	put(t, s, modelA, 1, whole, 7)
	wantModels(t, s, recA, detector, modelA, detector2)
	testkit.Must(t, s.DeleteModelData(ctx, detector))
	for file := c.FileID(1); file <= 3; file++ {
		wantFaces(t, s, detector, file, nil)
	}
	if n, err := s.CountFaces(ctx, detector); err != nil || n != (c.FaceCounts{}) {
		t.Errorf("counts after the detector went: %+v, %v", n, err)
	}
	wantFaces(t, s, detector2, 2, []c.Face{aFace(4)})
	wantAll(t, s, recA, stored{2, face1, []float32{2}})
	wantAll(t, s, modelA, stored{1, whole, []float32{7}})
	wantModels(t, s, recA, modelA, detector2)
	wantFileIDs(t, s, 0, -1, 1, 2)

	// A recogniser's data going leaves the faces.
	testkit.Must(t, s.DeleteModelData(ctx, recA))
	wantFaces(t, s, detector2, 2, []c.Face{aFace(4)})
}

func testADetectorIsAModelWithFilesAndBytes(t *testing.T, s c.VectorStore) {
	putFaces(t, s, detector, 5)
	wantModels(t, s, detector) // a look alone is data of the model's
	putFaces(t, s, detector, 2, aFace(1), aFace(2))
	putFaces(t, s, detector, 9, aFace(3))
	putFaces(t, s, detector2, 7)
	put(t, s, recA, 2, face1, 1, 0)
	wantFilesOf(t, s, detector, 0, 2, 2, 5)
	wantFilesOf(t, s, detector, 5, 2, 9)
	wantFilesOf(t, s, detector, 0, -1, 2, 5, 9)
	wantFilesOf(t, s, detector, 0, 0)
	wantFilesOf(t, s, recA, 0, -1, 2)
	got, err := s.ModelBytes(ctx)
	if err != nil || len(got) != 2 || got[detector] != 3*vectors.FaceBytes || got[recA] != 2*vectors.BytesPerDim {
		t.Errorf("bytes by model: %v, %v; want the detector's three faces and the recogniser's vector", got, err)
	}
	if n, err := s.CountVectors(ctx, detector); err != nil || n != 0 {
		t.Errorf("a detector's vectors: %d, %v; want none", n, err)
	}
}

// A face the owner drew is kept among the detector's, as drawn; what the
// app says of a face as it reads it (Declined) is never kept.
func testAFaceDrawnIsKeptAsDrawn(t *testing.T, s c.VectorStore) {
	drawn, said := aFace(2), aFace(1)
	drawn.Drawn, said.Declined = true, true
	putFaces(t, s, detector, 1, said, drawn)
	kept := aFace(1)
	wantFaces(t, s, detector, 1, []c.Face{kept, drawn})
}

// A face drawn is added after the picture's faces: theirs and their
// vectors stay, and the look counts it.
func testAFaceAddedKeepsTheOthersAndVectors(t *testing.T, s c.VectorStore) {
	putFaces(t, s, detector, 1, aFace(1))
	put(t, s, recA, 1, face1, 1, 0)
	drawn := aFace(3)
	drawn.Drawn = true
	n, err := s.AddFace(ctx, detector, 1, drawn)
	if err != nil || n != 2 {
		t.Fatalf("add a face: number %d, %v; want 2", n, err)
	}
	wantFaces(t, s, detector, 1, []c.Face{aFace(1), drawn})
	wantAll(t, s, recA, stored{1, face1, []float32{1, 0}})
	if seen, err := s.FacesSeen(ctx, detector, []c.FileID{1}); err != nil || seen[1] != 2 {
		t.Errorf("the faces seen: %v, %v; want 2", seen, err)
	}
}

// A face is added only to a picture the detector looked at, and only one
// it would keep.
func testAFaceIsAddedOnlyToAPictureLookedAt(t *testing.T, s c.VectorStore) {
	if _, err := s.AddFace(ctx, detector, 9, aFace(1)); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a picture not looked at: %v; want ErrNoRow", err)
	}
	putFaces(t, s, detector, 1)
	bad := aFace(1)
	bad.W = 2
	if _, err := s.AddFace(ctx, detector, 1, bad); !errors.Is(err, c.ErrBadFaces) {
		t.Errorf("a face outside the picture: %v; want ErrBadFaces", err)
	}
	wantFaces(t, s, detector, 1, []c.Face{})
}
