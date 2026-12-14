package libtest

import (
	"errors"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The owner's answers that two faces are not the same person (ADR 0070
// §4): kept by the faces' pictures and boxes, once, with undo.
var faceApartTests = map[string]func(*testing.T, Store){
	"FacesApartAreKeptOnceEitherWayRound": testFacesApartAreKeptOnceEitherWayRound,
	"FacesApartRefuseWhatIsNotTwoFaces":   testFacesApartRefuseWhatIsNotTwoFaces,
	"FacesApartFollowTheirFiles":          testFacesApartFollowTheirFiles,
	"FacesApartAreStepsOfUndo":            testFacesApartAreStepsOfUndo,
}

func spot(f c.FileID, box c.FaceBox) c.FaceSpot { return c.FaceSpot{File: f, Box: box} }

func apartOf(t *testing.T, l Store) []c.FaceApart {
	t.Helper()
	got, err := l.FacesApart(ctx)
	testkit.Must(t, err)
	return got
}

func sameApart(t *testing.T, what string, got []c.FaceApart, want ...c.FaceApart) {
	t.Helper()
	testkit.Same(t, what, got, want)
}

func testFacesApartAreKeptOnceEitherWayRound(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	a, b := files[0], files[1]
	odd := c.FaceBox{X: 0.1234567891, Y: 0.2, W: 0.2, H: 0.3}
	testkit.Must(t, l.SetFacesApart(ctx, 0, []c.FaceApart{
		{A: spot(b, faceRight), B: spot(a, odd)},
		{A: spot(a, faceLeft), B: spot(a, faceRight)},
	}))
	// The same two faces again, the other way round and as another
	// detector boxes them: kept once.
	testkit.Must(t, l.SetFacesApart(ctx, 0, []c.FaceApart{{A: spot(a, faceLeftAgain), B: spot(b, faceRight)}}))
	sameApart(t, "the answers", apartOf(t, l),
		c.FaceApart{A: spot(a, faceLeft), B: spot(a, faceRight)},
		c.FaceApart{A: spot(a, odd.Rounded()), B: spot(b, faceRight)},
	)
}

func testFacesApartRefuseWhatIsNotTwoFaces(t *testing.T, l Store) {
	files := libFiles(t, l, 1)
	a := files[0]
	for what, p := range map[string]c.FaceApart{
		"a box outside the picture": {A: spot(a, c.FaceBox{X: 0.9, Y: 0.1, W: 0.2, H: 0.2}), B: spot(a, faceLeft)},
		"one face twice":            {A: spot(a, faceLeft), B: spot(a, faceLeftAgain)},
	} {
		if err := l.SetFacesApart(ctx, 0, []c.FaceApart{p}); !errors.Is(err, c.ErrBadTagFace) {
			t.Errorf("%s: %v; want ErrBadTagFace", what, err)
		}
	}
	unknown := c.FaceApart{A: spot(a, faceLeft), B: spot(a+1000, faceLeft)}
	good := c.FaceApart{A: spot(a, faceLeft), B: spot(a, faceRight)}
	if err := l.SetFacesApart(ctx, 0, []c.FaceApart{good, unknown}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v; want ErrNoRow", err)
	}
	sameApart(t, "after the refusals", apartOf(t, l))
}

func testFacesApartFollowTheirFiles(t *testing.T, l Store) {
	files := libFiles(t, l, 3)
	a, b, cc := files[0], files[1], files[2]
	testkit.Must(t, l.SetFacesApart(ctx, 0, []c.FaceApart{{A: spot(a, faceLeft), B: spot(cc, faceRight)}}))
	testkit.Must(t, l.MergeDuplicate(ctx, 0, a, b)) // a's copy goes; its answers go to b
	sameApart(t, "after a's copy is removed", apartOf(t, l), c.FaceApart{A: spot(b, faceLeft), B: spot(cc, faceRight)})
}

func testFacesApartAreStepsOfUndo(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	a, b := f.files[0], f.files[1]
	roundTrip(t, l, f.files, "faces.apart", func(s c.StepID) error {
		return l.SetFacesApart(ctx, s, []c.FaceApart{
			{A: spot(a, faceLeft), B: spot(b, faceRight)},
			{A: spot(a, faceRight), B: spot(b, faceRight)},
		})
	})
	roundTrip(t, l, f.files, "dupes.remove", func(s c.StepID) error { return l.MergeDuplicate(ctx, s, a, b) })
}
