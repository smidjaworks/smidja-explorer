package libtest

import (
	"errors"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The faces of groups of strangers the owner hid (ADR 0070 §4): kept by
// their pictures and boxes, once, taken back by the same face, with undo.
var faceHiddenTests = map[string]func(*testing.T, Store){
	"FacesHiddenAreKeptOnce":        testFacesHiddenAreKeptOnce,
	"FacesHiddenRefuseWhatIsNoFace": testFacesHiddenRefuseWhatIsNoFace,
	"FacesHiddenAreTakenBackByFace": testFacesHiddenAreTakenBackByFace,
	"FacesHiddenFollowTheirFiles":   testFacesHiddenFollowTheirFiles,
	"FacesHiddenAreStepsOfUndo":     testFacesHiddenAreStepsOfUndo,
}

func hiddenOf(t *testing.T, l Store) []c.FaceSpot {
	t.Helper()
	got, err := l.FacesHidden(ctx)
	testkit.Must(t, err)
	return got
}

func sameHidden(t *testing.T, what string, got []c.FaceSpot, want ...c.FaceSpot) {
	t.Helper()
	testkit.Same(t, what, got, want)
}

func testFacesHiddenAreKeptOnce(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	a, b := files[0], files[1]
	odd := c.FaceBox{X: 0.1234567891, Y: 0.2, W: 0.2, H: 0.3}
	testkit.Must(t, l.SetFacesHidden(ctx, 0, []c.FaceSpot{spot(b, odd), spot(a, faceRight), spot(a, faceLeft)}))
	// The same face again, as another detector boxes it: kept once.
	testkit.Must(t, l.SetFacesHidden(ctx, 0, []c.FaceSpot{spot(a, faceLeftAgain)}))
	sameHidden(t, "the faces hidden", hiddenOf(t, l), spot(a, faceLeft), spot(a, faceRight), spot(b, odd.Rounded()))
}

func testFacesHiddenRefuseWhatIsNoFace(t *testing.T, l Store) {
	files := libFiles(t, l, 1)
	a := files[0]
	outside := spot(a, c.FaceBox{X: 0.9, Y: 0.1, W: 0.2, H: 0.2})
	if err := l.SetFacesHidden(ctx, 0, []c.FaceSpot{outside}); !errors.Is(err, c.ErrBadTagFace) {
		t.Errorf("a box outside the picture: %v; want ErrBadTagFace", err)
	}
	if err := l.SetFacesHidden(ctx, 0, []c.FaceSpot{spot(a, faceLeft), spot(a+1000, faceLeft)}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v; want ErrNoRow", err)
	}
	sameHidden(t, "after the refusals", hiddenOf(t, l))
}

func testFacesHiddenAreTakenBackByFace(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	a, b := files[0], files[1]
	testkit.Must(t, l.SetFacesHidden(ctx, 0, []c.FaceSpot{spot(a, faceLeft), spot(a, faceRight), spot(b, faceLeft)}))
	// The face as another detector boxes it, and one never hidden.
	testkit.Must(t, l.ClearFacesHidden(ctx, 0, []c.FaceSpot{spot(a, faceLeftAgain), spot(b, faceRight)}))
	sameHidden(t, "after one is taken back", hiddenOf(t, l), spot(a, faceRight), spot(b, faceLeft))
}

func testFacesHiddenFollowTheirFiles(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	a, b := files[0], files[1]
	testkit.Must(t, l.SetFacesHidden(ctx, 0, []c.FaceSpot{spot(a, faceLeft)}))
	testkit.Must(t, l.MergeDuplicate(ctx, 0, a, b)) // a's copy goes; its answers go to b
	sameHidden(t, "after a's copy is removed", hiddenOf(t, l), spot(b, faceLeft))
}

func testFacesHiddenAreStepsOfUndo(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	a, b := f.files[0], f.files[1]
	roundTrip(t, l, f.files, "faces.hide", func(s c.StepID) error {
		return l.SetFacesHidden(ctx, s, []c.FaceSpot{spot(a, faceLeft), spot(b, faceRight)})
	})
	testkit.Must(t, l.SetFacesHidden(ctx, 0, []c.FaceSpot{spot(a, faceLeft), spot(b, faceRight)}))
	roundTrip(t, l, f.files, "faces.show", func(s c.StepID) error {
		return l.ClearFacesHidden(ctx, s, []c.FaceSpot{spot(a, faceLeft)})
	})
	roundTrip(t, l, f.files, "dupes.remove", func(s c.StepID) error { return l.MergeDuplicate(ctx, s, a, b) })
}
