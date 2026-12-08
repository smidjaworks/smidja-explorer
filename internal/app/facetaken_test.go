package app

import (
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The faces a picture's tags name (ADR 0065 §7 and §8, board 147),
// through the scheduler's fakes: the face a confirmed tag's pick takes
// is the person's, until the owner answers or the tag leaves.

// faceOf is a file's face of the number, as the viewer reads it.
func faceOf(t *testing.T, tags *TagService, file c.FileID, number int) api.FileFace {
	t.Helper()
	got, err := tags.FileFaces(int64(file))
	must(t, err)
	if got.State != api.FacesReady || len(got.Faces) < number {
		t.Fatalf("file %d's faces: %+v", file, got)
	}
	return got.Faces[number-1]
}

// twoFaces gives a file two faces, the first with the vector of the
// direction a, the second of b: 0 is the people of alike, others are
// someone else.
func (r *modelRig) twoFaces(t *testing.T, file c.FileID, a, b int) {
	t.Helper()
	must(t, r.vecs.PutFaces(tctx, yunetID, file, c.FileFaces{Width: 640, Height: 480, Faces: []c.Face{firstBox, secondBox}}))
	for i, at := range []int{a, b} {
		v := make([]float32, 8)
		v[at] = 1
		must(t, r.vecs.PutVector(tctx, sfaceID, file, c.ViewRef{Kind: c.ViewFace, Index: i + 1}, v))
	}
}

func TestAConfirmedPicturesOneFaceIsThePersons(t *testing.T) {
	t.Parallel()
	r, cl := matchRig(t, 40)
	tags := NewTagService(r.core)
	one := r.oneFace(t, 6)
	anna := r.person(t, "anna", one[:5]...)
	r.drain(t)
	r.alike(t, one...)
	must(t, cl.pass(tctx))
	must(t, cl.pass(tctx))
	have, err := r.lib.EvidenceOf(tctx, c.ProducerFaceMatch, one[:1])
	must(t, err)
	if len(have[one[0]]) == 0 {
		t.Fatal("the match wrote nothing for a confirmed picture: the test of the doubled suggestion is empty")
	}
	f := faceOf(t, tags, one[0], 1)
	if f.Taken != int64(anna) || f.Suggested != 0 || len(f.Answers) != 0 {
		t.Fatalf("the one face of a confirmed picture: %+v", f)
	}
	if f := faceOf(t, tags, one[5], 1); f.Taken != 0 || f.Suggested != int64(anna) {
		t.Errorf("the face of a picture not confirmed: %+v", f)
	}
	if said, err := r.lib.TagFaces(tctx, anna); err != nil || len(said) != 0 {
		t.Errorf("answers stored for a face that was only taken: %+v, %v", said, err)
	}
	must(t, tags.SetFace(int64(one[0]), int64(anna), f.Box, "no"))
	if f := faceOf(t, tags, one[0], 1); f.Taken != 0 || f.Suggested != 0 {
		t.Errorf("after the owner's no: %+v", f)
	}
	must(t, tags.SetFace(int64(one[0]), int64(anna), f.Box, "yes"))
	if f := faceOf(t, tags, one[0], 1); f.Taken != 0 || len(f.Answers) != 1 || f.Answers[0].Answer != "yes" {
		t.Errorf("after the owner's yes: %+v", f)
	}
	must(t, tags.ClearFace(int64(one[0]), int64(anna), f.Box))
	if f := faceOf(t, tags, one[0], 1); f.Taken != int64(anna) {
		t.Errorf("after the answer was taken back: %+v", f)
	}
}

func TestAFaceIsNoOnesOnceTheTagLeavesOrItsSwitchIsOff(t *testing.T) {
	t.Parallel()
	r, _ := matchRig(t, 40)
	tags := NewTagService(r.core)
	one := r.oneFace(t, 2)
	anna := r.person(t, "anna", one...)
	r.person(t, "someone else") // keeps the faces looked for
	plain, err := r.lib.PutTag(tctx, 0, c.Tag{Type: c.TagPerson, Name: "no switch"})
	must(t, err)
	must(t, r.lib.SettleTags(tctx, 0, one, []c.TagDecision{{Tag: plain, State: c.TagConfirmed}}))
	r.drain(t)
	if f := faceOf(t, tags, one[0], 1); f.Taken != int64(anna) {
		t.Fatalf("the face of a confirmed picture, beside a person without the switch: %+v", f)
	}
	must(t, tags.TakeOff([]int64{int64(one[0])}, int64(anna)))
	if f := faceOf(t, tags, one[0], 1); f.Taken != 0 {
		t.Errorf("after the tag was taken off the picture: %+v", f)
	}
	must(t, r.lib.SetTagByFace(tctx, 0, anna, false))
	if f := faceOf(t, tags, one[1], 1); f.Taken != 0 {
		t.Errorf("with the tag's switch off: %+v", f)
	}
}

func TestAmongSeveralFacesTheOneClearlyNearestIsThePersons(t *testing.T) {
	t.Parallel()
	r, cl := matchRig(t, 40)
	tags := NewTagService(r.core)
	one := r.oneFace(t, 6)
	clear, unclear, early := one[3], one[4], one[5]
	anna := r.person(t, "anna", one[:5]...)
	r.person(t, "bea", one[0], early)
	r.drain(t)
	r.alike(t, one[:3]...)
	r.twoFaces(t, clear, 5, 0)
	r.twoFaces(t, unclear, 0, 0)
	r.twoFaces(t, early, 0, 5)
	for range 2 { // not due, then from what the fit kept
		if f := faceOf(t, tags, clear, 2); f.Taken != int64(anna) {
			t.Errorf("the face clearly nearest her examples: %+v", f)
		}
		if f := faceOf(t, tags, clear, 1); f.Taken != 0 {
			t.Errorf("the other face of that picture: %+v", f)
		}
		for n := 1; n <= 2; n++ {
			if f := faceOf(t, tags, unclear, n); f.Taken != 0 {
				t.Errorf("face %d of a picture where none is clearly nearer: %+v", n, f)
			}
			if f := faceOf(t, tags, early, n); f.Taken != 0 {
				t.Errorf("face %d of a picture of several, of a tag with one example: %+v", n, f)
			}
		}
		must(t, cl.pass(tctx))
	}
	if held, _, ok := r.core.FaceMatch.picks.get(r.faceModels(t), anna); !ok || held[clear] != 2 || len(held) != 4 {
		t.Errorf("what the fit kept of her pick: %v, %v", held, ok)
	}
	f := faceOf(t, tags, clear, 2)
	must(t, tags.SetFace(int64(clear), int64(anna), f.Box, "no"))
	for n := 1; n <= 2; n++ { // due: gathered again, and one face is left
		if f := faceOf(t, tags, clear, n); (f.Taken == int64(anna)) != (n == 1) {
			t.Errorf("face %d after the owner's no for the second: %+v", n, f)
		}
	}
}

func TestAFaceTwoTagsTakeIsTheOnesWhoseMatchIsHigher(t *testing.T) {
	t.Parallel()
	r, cl := matchRig(t, 40)
	tags := NewTagService(r.core)
	one := r.oneFace(t, 5)
	anna := r.person(t, "anna", one[0])
	bea := r.person(t, "bea", one...)
	r.drain(t)
	r.alike(t, one...)
	if f := faceOf(t, tags, one[0], 1); f.Taken != int64(anna) {
		t.Fatalf("a face two tags take, neither matched yet: %+v, want the lower ID's", f)
	}
	must(t, cl.pass(tctx))
	must(t, cl.pass(tctx))
	if f := faceOf(t, tags, one[0], 1); f.Taken != int64(bea) || f.Suggested != 0 {
		t.Errorf("a face two tags take, one with a rule that matches it: %+v", f)
	}
}

// faceModels are the rig's face models in their roles.
func (r *modelRig) faceModels(t *testing.T) FaceModels {
	t.Helper()
	m, ok := r.core.faceModels()
	if !ok {
		t.Fatal("the rig has no face models in their roles")
	}
	return m
}
