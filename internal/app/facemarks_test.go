package app

import (
	"errors"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/faces"

	c "reflib/internal/contracts"
)

// The owner's marks on a picture's faces (ADR 0065 §8, board 156), through
// the scheduler's fakes: Not a face takes a face out of everything at once
// and It is a face or an undo brings it back; a face drawn is read and
// joins the picture's faces, and stays when the detector looks again.

// markRig is a rig whose person anna has five example pictures of one face
// each and a sixth picture suggested for her, all looked at and read.
func markRig(t *testing.T) (*modelRig, *Classifier, []c.FileID, c.TagID) {
	t.Helper()
	r, cl := matchRig(t, 40)
	one := r.oneFace(t, 6)
	anna := r.person(t, "anna", one[:5]...)
	r.drain(t)
	r.alike(t, one...)
	must(t, cl.pass(tctx))
	must(t, cl.pass(tctx))
	return r, cl, one, anna
}

func onlyFace(t *testing.T, tags *TagService, file c.FileID) api.FileFace {
	t.Helper()
	got, err := tags.FileFaces(int64(file))
	must(t, err)
	if len(got.Faces) != 1 {
		t.Fatalf("the faces of file %d: %+v; want one", file, got)
	}
	return got.Faces[0]
}

func TestAFaceMarkedNotAFaceLeavesEverythingUntilTakenBack(t *testing.T) {
	t.Parallel()
	r, cl, one, anna := markRig(t)
	tags := NewTagService(r.core)
	f := onlyFace(t, tags, one[5])
	if f.Suggested != int64(anna) {
		t.Fatalf("before: the face is suggested as %d; want anna", f.Suggested)
	}
	must(t, tags.NotFace(int64(one[5]), f.Box))
	got, err := tags.FileFaces(int64(one[5]))
	must(t, err)
	if len(got.Faces) != 0 || len(got.NotFaces) != 1 || !c.FaceBox(got.NotFaces[0]).SameFace(c.FaceBox(f.Box)) {
		t.Fatalf("after Not a face: %+v; want no face and one marked", got)
	}
	if len(got.NotFacesMs) != 1 || time.Since(time.UnixMilli(got.NotFacesMs[0])) > time.Minute {
		t.Errorf("when it was marked: %v; want now (board 212, Marked by you)", got.NotFacesMs)
	}
	must(t, cl.pass(tctx))
	if have, err := r.lib.EvidenceOf(tctx, c.ProducerFaceMatch, []c.FileID{one[5]}); err != nil || len(have[one[5]]) != 0 {
		t.Errorf("the match's evidence of the picture after Not a face: %+v, %v; want none", have[one[5]], err)
	}
	// An example's face marked: the tag loses it, the tag stays on the picture.
	must(t, tags.NotFace(int64(one[0]), onlyFace(t, tags, one[0]).Box))
	must(t, cl.pass(tctx))
	if used, err := tags.FacesUsed(int64(anna), 0, 0); err != nil || used.Total != 4 {
		t.Errorf("anna's example faces after one is marked: %+v, %v; want 4", used, err)
	}
	must(t, tags.IsFace(int64(one[5]), got.NotFaces[0]))
	if back := onlyFace(t, tags, one[5]); !back.Read || back.Number != f.Number {
		t.Errorf("after It is a face: %+v; want the face back, read, by its number", back)
	}
}

func TestNotAFaceIsAStepOfUndo(t *testing.T) {
	t.Parallel()
	r, _, one, _ := markRig(t)
	tags := NewTagService(r.core)
	f := onlyFace(t, tags, one[5])
	must(t, tags.NotFace(int64(one[5]), f.Box))
	if _, err := newUndo(r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	if back := onlyFace(t, tags, one[5]); back.Number != f.Number {
		t.Errorf("after the undo: %+v", back)
	}
	if err := tags.NotFace(int64(one[5]), api.FaceBox{X: 0.9, Y: 0.9, W: 0.05, H: 0.05}); reason(err) != api.ReasonFaceGone {
		t.Errorf("Not a face where no face is: %v; want %s", err, api.ReasonFaceGone)
	}
}

// emptyPhoto is a photo of the rig the detector looked at and found no
// face in.
func emptyPhoto(t *testing.T, r *modelRig) c.FileID {
	t.Helper()
	for _, f := range r.looked(t) {
		if len(r.facesIn(t, f)) == 0 {
			return f
		}
	}
	t.Fatal("the rig has no photo without a face")
	return 0
}

func TestAFaceDrawnIsReadAndJoinsThePicturesFaces(t *testing.T) {
	t.Parallel()
	r, _, one, _ := markRig(t)
	tags := NewTagService(r.core)
	photo := emptyPhoto(t, r)
	box := api.FaceBox{X: 0.3, Y: 0.3, W: 0.2, H: 0.25}
	n, err := tags.DrawFace(int64(photo), box)
	if err != nil || n != 1 {
		t.Fatalf("draw a face: number %d, %v; want 1", n, err)
	}
	f := onlyFace(t, tags, photo)
	if !f.Drawn || f.ByBox || !f.Counts || f.Read || !c.FaceBox(f.Box).SameFace(c.FaceBox(box)) {
		t.Fatalf("the face drawn: %+v; want drawn, its points found, counting, not read yet", f)
	}
	r.drain(t)
	if f = onlyFace(t, tags, photo); !f.Read {
		t.Errorf("the face drawn after the recogniser's turn: %+v; want read", f)
	}
	// The detector looks again: the face drawn stays, after its faces.
	info := detectorInfo(yunetID)
	_, err = r.describe.foundRows(tctx, info, photo, []answer{{found: c.FileFaces{Width: 640, Height: 480}}}, time.Now())
	must(t, err)
	if again := onlyFace(t, tags, photo); !again.Drawn {
		t.Errorf("after the detector looked again: %+v", again)
	}
	// Refused: too small, on a face found, on a picture not looked at.
	small := api.FaceBox{X: 0.6, Y: 0.6, W: 0.03, H: 0.03}
	if _, err := tags.DrawFace(int64(photo), small); reason(err) != api.ReasonFaceTooSmall {
		t.Errorf("a box too small: %v", err)
	}
	if _, err := tags.DrawFace(int64(one[0]), onlyFace(t, tags, one[0]).Box); reason(err) != api.ReasonFaceThere {
		t.Errorf("a box on a face found: %v", err)
	}
	must(t, r.vecs.DeleteFileVectors(tctx, []c.FileID{r.files[39]})) // as if never looked at
	if _, err := tags.DrawFace(int64(r.files[39]), box); reason(err) != api.ReasonFaceNotLooked {
		t.Errorf("a picture not looked at: %v", err)
	}
}

func TestAFaceDrawnIsRemovedAndBroughtBackByUndo(t *testing.T) {
	t.Parallel()
	r, _, _, _ := markRig(t)
	tags := NewTagService(r.core)
	photo := emptyPhoto(t, r)
	path, err := r.lib.Path(tctx, photo)
	must(t, err)
	r.detector.Fail[path] = errors.New("no face in it") // the detector finds none inside the box
	box := api.FaceBox{X: 0.3, Y: 0.3, W: 0.2, H: 0.25}
	_, err = tags.DrawFace(int64(photo), box)
	must(t, err)
	f := onlyFace(t, tags, photo)
	if !f.ByBox {
		t.Errorf("a face drawn the detector found nothing in: %+v; want read by its box", f)
	}
	must(t, tags.RemoveFace(int64(photo), f.Box))
	if got, err := tags.FileFaces(int64(photo)); err != nil || len(got.Faces) != 0 || len(got.NotFaces) != 0 {
		t.Fatalf("after Remove this box: %+v, %v; want nothing", got, err)
	}
	if _, err := newUndo(r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	if back := onlyFace(t, tags, photo); !back.Drawn || back.Number != f.Number {
		t.Errorf("after the undo: %+v; want the face drawn back", back)
	}
	found, err := r.vecs.Faces(tctx, yunetID, []c.FileID{photo})
	must(t, err)
	if len(found[photo].Faces) != 1 || found[photo].Faces[0].Points != faces.Centred(c.FaceBox(box)) {
		t.Errorf("vectors.db after a removal and its undo: %+v; want the one face drawn, by its box", found[photo])
	}
}

func TestTheMarkedFacesAreReadAsDeclined(t *testing.T) {
	t.Parallel()
	r, _, one, _ := markRig(t)
	tags := NewTagService(r.core)
	must(t, tags.NotFace(int64(one[5]), onlyFace(t, tags, one[5]).Box))
	found, err := markedFaces(tctx, r.vecs, r.lib, yunetID, one)
	must(t, err)
	declined := declinedOf(found)
	if !declined[c.FaceRef{File: one[5], Face: 1}] || len(declined) != 1 {
		t.Errorf("the faces declined: %v; want the sixth picture's", declined)
	}
	vecs, err := r.vecs.GetVectors(tctx, sfaceID, one)
	must(t, err)
	dropDeclined(vecs, declined)
	if len(vecs[one[5]]) != 0 || len(vecs[one[0]]) == 0 {
		t.Errorf("the vectors left: %v of the sixth, %v of the first", len(vecs[one[5]]), len(vecs[one[0]]))
	}
	if slices.ContainsFunc(r.core.mustCensus(t).every(), func(ref c.FaceRef) bool { return ref.File == one[5] }) {
		t.Error("the census has the face marked not a face")
	}
}

// mustCensus is the census of the core's faces.
func (k *Core) mustCensus(t *testing.T) *faceCensus {
	t.Helper()
	cen, err := k.faceCensus(tctx)
	must(t, err)
	if cen == nil {
		t.Fatal("no census")
	}
	return cen
}
