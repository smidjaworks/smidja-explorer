package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The faces as the viewer and the tag's panel read them (boards 146 and
// 147), through the scheduler's fakes.

// alike gives the files' first faces vectors of one person: the fake's
// are a hash's, alike in nothing.
func (r *modelRig) alike(t *testing.T, files ...c.FileID) {
	t.Helper()
	for i, f := range files {
		v, _ := vectors.Normalised([]float32{1, 0.05 * float32(i), 0, 0, 0, 0, 0, 0})
		must(t, r.vecs.PutVector(tctx, sfaceID, f, c.ViewRef{Kind: c.ViewFace, Index: 1}, v))
	}
}

func TestAFilesFacesComeWithTheAnswersAndTheSuggestion(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 40, 30)
	r.core.Vectors = r.vecs
	reads := embedderInfo(siglipID)
	reads.Inputs = append(reads.Inputs, c.ViewText)
	r.install(t, reads, c.RoleEmbedderImage)
	cl := NewClassifier(r.lib, r.vecs, vectors.NewLoader(r.vecs))
	r.core.UseClassifier(cl)
	tags := NewTagService(r.core)
	one := r.oneFace(t, 6)
	if slices.Index(r.files, one[5]) >= 30 {
		t.Fatal("the rig's sixth picture of one face is no photo")
	}
	if got, err := tags.FileFaces(int64(one[0])); err != nil || got.State != api.FacesOff {
		t.Fatalf("with no tag switched on: %+v, %v", got, err)
	}
	anna := r.person(t, "anna", one[:5]...)
	if got, err := tags.FileFaces(int64(one[5])); err != nil || got.State != api.FacesWaiting || got.Detector != yunetID {
		t.Fatalf("a photo not looked at yet: %+v, %v", got, err)
	}
	if got, err := tags.FileFaces(int64(r.files[39])); err != nil || got.State != api.FacesNotPhoto {
		t.Fatalf("a picture that is no photo: %+v, %v", got, err)
	}
	r.drain(t)
	r.alike(t, one...)
	must(t, cl.pass(tctx))
	must(t, cl.pass(tctx)) // the faces read are scored after the rule is fitted
	got, err := tags.FileFaces(int64(one[5]))
	must(t, err)
	want := r.facesIn(t, one[5])[0]
	if got.State != api.FacesReady || got.Width != 640 || got.Height != 480 || len(got.Faces) != 1 {
		t.Fatalf("the photo's faces: %+v", got)
	}
	f := got.Faces[0]
	if f.Number != 1 || !c.FaceBox(f.Box).SameFace(want.Box()) || !f.Counts || !f.Read || len(f.Answers) != 0 {
		t.Errorf("the face: %+v", f)
	}
	if f.Suggested != int64(anna) || f.SuggestedScore < 0.5 {
		t.Errorf("the match's suggestion for the face: %d at %v", f.Suggested, f.SuggestedScore)
	}
	must(t, tags.SetFace(int64(one[5]), int64(anna), f.Box, "no"))
	got, err = tags.FileFaces(int64(one[5]))
	must(t, err)
	f = got.Faces[0]
	if len(f.Answers) != 1 || f.Answers[0].Tag != int64(anna) || f.Answers[0].Answer != "no" || f.Suggested != 0 {
		t.Errorf("the face after the owner's no: %+v", f)
	}
}

func TestTheFacesATagIsRecognisedBy(t *testing.T) {
	t.Parallel()
	r, cl := matchRig(t, 40)
	one := r.oneFace(t, 5)
	none := r.files[slices.IndexFunc(r.files, func(f c.FileID) bool { return len(r.facesIn(t, f)) == 0 })]
	anna := r.person(t, "anna", append(slices.Clone(one), none)...)
	tags := NewTagService(r.core)
	got, err := tags.FacesUsed(int64(anna), 0, 0)
	must(t, err)
	if got.Pictures != 6 || got.Total != 0 || len(got.Pending) != 6 {
		t.Fatalf("before the pictures are looked at: %+v", got)
	}
	r.drain(t)
	must(t, cl.pass(tctx))
	got, err = tags.FacesUsed(int64(anna), 0, 3)
	must(t, err)
	if got.Pictures != 6 || got.Total != 5 || len(got.Faces) != 3 || !slices.Equal(got.NoFace, []int64{int64(none)}) || len(got.Pending) != 0 {
		t.Fatalf("the faces used: %+v", got)
	}
	slices.Sort(one)
	first := got.Faces[0]
	if first.File.ID != int64(one[0]) || first.Number != 1 || first.Width != 640 || first.Said ||
		!c.FaceBox(first.Box).SameFace(r.facesIn(t, one[0])[0].Box()) {
		t.Errorf("the first face used: %+v", first)
	}
	if got, err = tags.FacesUsed(int64(anna), 3, 3); err != nil || len(got.Faces) != 2 {
		t.Errorf("the second page: %+v, %v", got, err)
	}
	if _, err := tags.FacesUsed(9999, 0, 0); err == nil {
		t.Error("an unknown tag has faces")
	}
}

func TestFindPicturesWithThisFace(t *testing.T) {
	t.Parallel()
	r, _ := matchRig(t, 40)
	one := r.oneFace(t, 4)
	r.person(t, "anna", one[0])
	look := lookalikes.NewLookalikes(r.core.Base)
	look.SimilarFace = r.core.findSimilarFace // as UseLookalikes hands it
	svc := lookalikes.NewLookalikeService(look)
	if _, err := svc.FindSimilarFace(tctx, api.FaceQuery{File: int64(one[0]), Face: 1}); reason(err) != api.ReasonFaceNotRead {
		t.Fatalf("a face not read yet: %v", err)
	}
	r.drain(t)
	r.alike(t, one...)
	got, err := svc.FindSimilarFace(tctx, api.FaceQuery{File: int64(one[0]), Face: 1})
	must(t, err)
	if len(got.Files) < 3 || len(got.Faces) != len(got.Files) || len(got.Similarity) != len(got.Files) {
		t.Fatalf("the pictures found: %d files, %d faces", len(got.Files), len(got.Faces))
	}
	for i, row := range got.Files[:3] {
		f := c.FileID(row.ID)
		if !slices.Contains(one[1:], f) || got.Similarity[i] < 0.9 || !c.FaceBox(got.Faces[i]).SameFace(r.facesIn(t, f)[0].Box()) {
			t.Errorf("place %d: file %d at %v, face %+v", i, f, got.Similarity[i], got.Faces[i])
		}
	}
	if slices.ContainsFunc(got.Files, func(row api.FileRow) bool { return row.ID == int64(one[0]) }) {
		t.Error("the picture asked about is among those found")
	}
	must(t, r.lib.SetActive(tctx, c.RoleRecogniserFace, ""))
	must(t, r.roles.Rebuild(tctx))
	if _, err := svc.FindSimilarFace(tctx, api.FaceQuery{File: int64(one[0]), Face: 1}); reason(err) != api.ReasonNoFaceModels {
		t.Errorf("without a recogniser: %v", err)
	}
}

// A picture a face model failed on for good says so, and is not said to
// wait (board 147).
func TestAPictureAFaceModelFailedOnSaysSo(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 40, 40)
	r.core.Vectors = r.vecs
	tags := NewTagService(r.core)
	r.person(t, "Mira Hoshi")
	one := r.oneFace(t, 2)
	unseen, unread := one[0], one[1]
	r.describe.running() // the registry makes the fakes
	for file, fails := range map[c.FileID]map[string]error{unseen: r.detector.Fail, unread: r.recognisers[sfaceID].Fail} {
		path, err := r.lib.Path(tctx, file)
		must(t, err)
		fails[path] = &c.WorkerError{Code: c.ErrDecodeFailed, Message: "not an image"}
	}
	if got, err := tags.FileFaces(int64(unseen)); err != nil || got.State != api.FacesWaiting || got.Reason != "" {
		t.Fatalf("before its turn: %+v, %v", got, err)
	}
	r.drain(t)
	got, err := tags.FileFaces(int64(unseen))
	if err != nil || got.State != api.FacesFailed || got.Reason != c.ErrDecodeFailed || len(got.Faces) != 0 {
		t.Errorf("the picture the detector failed on: %+v, %v", got, err)
	}
	got, err = tags.FileFaces(int64(unread))
	if err != nil || got.State != api.FacesReady || got.Reason != c.ErrDecodeFailed || len(got.Faces) != 1 {
		t.Fatalf("the picture the recogniser failed on: %+v, %v", got, err)
	}
	if f := got.Faces[0]; !f.Counts || f.Read || !f.Failed {
		t.Errorf("its face: %+v, want one that counts, not read and not to be", f)
	}
	for _, f := range r.files {
		got, err := tags.FileFaces(int64(f))
		must(t, err)
		if f == unseen || f == unread {
			continue
		}
		if got.State != api.FacesReady || got.Reason != "" || slices.ContainsFunc(got.Faces, func(x api.FileFace) bool { return x.Failed }) {
			t.Errorf("a picture no model failed on: %+v", got)
		}
	}
}
