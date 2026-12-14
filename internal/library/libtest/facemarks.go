package libtest

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The owner's marks on a picture's faces (ADR 0065 §8): not a face and a
// face drawn, kept by picture, kind and box, one a face and kind, the
// points of a face drawn kept as given, when each was made, taken away by
// the same face, with their picture and with undo.
var faceMarkTests = map[string]func(*testing.T, Store){
	"FaceMarksAreOneAFaceAndKind":      testFaceMarksAreOneAFaceAndKind,
	"FaceMarksKeepTheDrawnFacesPoints": testFaceMarksKeepTheDrawnFacesPoints,
	"FaceMarksRefuseWhatIsNoMark":      testFaceMarksRefuseWhatIsNoMark,
	"FaceMarksAreClearedByFace":        testFaceMarksAreClearedByFace,
	"FaceMarksFollowTheirFiles":        testFaceMarksFollowTheirFiles,
	"FaceMarksAreStepsOfUndo":          testFaceMarksAreStepsOfUndo,
	"FaceMarkFilesAreByKind":           testFaceMarkFilesAreByKind,
	"FaceMarksKeepWhenTheyWereMade":    testFaceMarksKeepWhenTheyWereMade,
}

func notFace(f c.FileID, box c.FaceBox) c.FaceMark {
	return c.FaceMark{File: f, Kind: c.FaceNotFace, Box: box}
}

func drawnFace(f c.FileID, box c.FaceBox) c.FaceMark {
	return c.FaceMark{File: f, Kind: c.FaceDrawn, Box: box}
}

func marksOf(t *testing.T, l Store, files ...c.FileID) map[c.FileID][]c.FaceMark {
	t.Helper()
	got, err := l.FaceMarks(ctx, files)
	testkit.Must(t, err)
	return got
}

func testFaceMarksAreOneAFaceAndKind(t *testing.T, l Store) {
	files := libFiles(t, l, 3)
	a, b := files[0], files[1]
	odd := c.FaceBox{X: 0.1234567891, Y: 0.2, W: 0.2, H: 0.3}
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(a, faceRight)))
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(a, faceLeft)))
	testkit.Must(t, l.SetFaceMark(ctx, 0, drawnFace(b, odd)))
	// The same face again, as another detector boxes it: it replaces the
	// first; a mark of the other kind on it stands beside.
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(a, faceLeftAgain)))
	testkit.Must(t, l.SetFaceMark(ctx, 0, drawnFace(a, faceLeft)))
	want := map[c.FileID][]c.FaceMark{
		a: {drawnFace(a, faceLeft), notFace(a, faceLeftAgain), notFace(a, faceRight)},
		b: {drawnFace(b, odd.Rounded())},
	}
	testkit.Same(t, "the marks", marksOf(t, l, a, b, files[2]), want)
	testkit.Same(t, "the marks of one file", marksOf(t, l, b), map[c.FileID][]c.FaceMark{b: want[b]})
}

func testFaceMarksKeepTheDrawnFacesPoints(t *testing.T, l Store) {
	files := libFiles(t, l, 1)
	a := files[0]
	pts := [c.FacePoints]c.FacePoint{{X: 0.21, Y: 0.3}, {X: 0.29, Y: 0.3}, {X: 0.25, Y: 0.35}, {X: 0.22, Y: 0.4}, {X: 0.28, Y: 0.4000000001}}
	m := drawnFace(a, faceLeft)
	m.Points = &pts
	testkit.Must(t, l.SetFaceMark(ctx, 0, m))
	got := marksOf(t, l, a)[a]
	if len(got) != 1 || got[0].Points == nil || *got[0].Points != pts {
		t.Fatalf("a face drawn with its points: %+v; want the points %v as given", got, pts)
	}
}

func testFaceMarksRefuseWhatIsNoMark(t *testing.T, l Store) {
	files := libFiles(t, l, 1)
	a := files[0]
	pts := [c.FacePoints]c.FacePoint{}
	withPoints := notFace(a, faceLeft)
	withPoints.Points = &pts
	for what, m := range map[string]c.FaceMark{
		"a box outside the picture": notFace(a, c.FaceBox{X: 0.9, Y: 0.1, W: 0.2, H: 0.2}),
		"no kind":                   {File: a, Box: faceLeft},
		"points on not a face":      withPoints,
	} {
		if err := l.SetFaceMark(ctx, 0, m); !errors.Is(err, c.ErrBadTagFace) {
			t.Errorf("%s: %v; want ErrBadTagFace", what, err)
		}
	}
	if err := l.SetFaceMark(ctx, 0, notFace(a+1000, faceLeft)); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v; want ErrNoRow", err)
	}
	testkit.Same(t, "after the refusals", marksOf(t, l, a), nil)
}

func testFaceMarksAreClearedByFace(t *testing.T, l Store) {
	files := libFiles(t, l, 1)
	a := files[0]
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(a, faceLeft)))
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(a, faceRight)))
	testkit.Must(t, l.SetFaceMark(ctx, 0, drawnFace(a, faceLeft)))
	// The face as another detector boxes it, of one kind only.
	testkit.Must(t, l.ClearFaceMark(ctx, 0, a, c.FaceNotFace, faceLeftAgain))
	testkit.Must(t, l.ClearFaceMark(ctx, 0, a, c.FaceDrawn, faceRight)) // none: no error
	want := map[c.FileID][]c.FaceMark{a: {drawnFace(a, faceLeft), notFace(a, faceRight)}}
	testkit.Same(t, "after one is cleared", marksOf(t, l, a), want)
}

func testFaceMarksFollowTheirFiles(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	a, b := files[0], files[1]
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(a, faceLeft)))
	testkit.Must(t, l.MergeDuplicate(ctx, 0, a, b)) // a's copy goes; its marks go to b
	testkit.Same(t, "after a's copy is removed", marksOf(t, l, a, b), map[c.FileID][]c.FaceMark{b: {notFace(b, faceLeft)}})
}

func testFaceMarksAreStepsOfUndo(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	a, b := f.files[0], f.files[1]
	roundTrip(t, l, f.files, "faces.notFace", func(s c.StepID) error { return l.SetFaceMark(ctx, s, notFace(a, faceLeft)) })
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(a, faceLeft)))
	roundTrip(t, l, f.files, "faces.isFace", func(s c.StepID) error {
		return l.ClearFaceMark(ctx, s, a, c.FaceNotFace, faceLeft)
	})
	roundTrip(t, l, f.files, "faces.draw", func(s c.StepID) error { return l.SetFaceMark(ctx, s, drawnFace(b, faceRight)) })
	roundTrip(t, l, f.files, "faces.notFace", func(s c.StepID) error {
		m := notFace(b, faceLeft)
		m.At = time.Unix(0, 1765400000123456789)
		return l.SetFaceMark(ctx, s, m)
	})
	roundTrip(t, l, f.files, "dupes.remove", func(s c.StepID) error { return l.MergeDuplicate(ctx, s, a, b) })
}

func testFaceMarkFilesAreByKind(t *testing.T, l Store) {
	files := libFiles(t, l, 3)
	a, b, d := files[0], files[1], files[2]
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(b, faceLeft)))
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(b, faceRight)))
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(a, faceRight)))
	testkit.Must(t, l.SetFaceMark(ctx, 0, drawnFace(d, faceLeft)))
	got, err := l.FaceMarkFiles(ctx, c.FaceNotFace)
	testkit.Must(t, err)
	if !reflect.DeepEqual(got, []c.FileID{a, b}) {
		t.Errorf("the files marked not a face: %v; want %v, each once, by ID", got, []c.FileID{a, b})
	}
	testkit.Must(t, l.ClearFaceMark(ctx, 0, a, c.FaceNotFace, faceRight))
	got, err = l.FaceMarkFiles(ctx, c.FaceDrawn)
	testkit.Must(t, err)
	if !reflect.DeepEqual(got, []c.FileID{d}) {
		t.Errorf("the files with a face drawn: %v; want %v", got, []c.FileID{d})
	}
	got, err = l.FaceMarkFiles(ctx, c.FaceNotFace)
	testkit.Must(t, err)
	if !reflect.DeepEqual(got, []c.FileID{b}) {
		t.Errorf("after a's mark is cleared: %v; want %v", got, []c.FileID{b})
	}
}

func testFaceMarksKeepWhenTheyWereMade(t *testing.T, l Store) {
	files := libFiles(t, l, 1)
	a := files[0]
	at := time.Unix(0, 1765400000123456789)
	m := notFace(a, faceLeft)
	m.At = at
	testkit.Must(t, l.SetFaceMark(ctx, 0, m))
	testkit.Must(t, l.SetFaceMark(ctx, 0, notFace(a, faceRight)))
	got := marksOf(t, l, a)[a]
	if len(got) != 2 || !got[0].At.Equal(at) || !got[1].At.IsZero() {
		t.Fatalf("the marks %+v; want the first made at %v, the second's time not known", got, at)
	}
	later := at.Add(time.Hour)
	m.At = later
	testkit.Must(t, l.SetFaceMark(ctx, 0, m))
	if got := marksOf(t, l, a)[a]; len(got) != 2 || !got[0].At.Equal(later) {
		t.Errorf("the same face marked again: %+v; want it made at %v", got, later)
	}
}
