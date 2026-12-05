package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The match by face through the scheduler's fakes: what the tag's panel
// reads (board 146), and what Review's Why says of a face.

// matchRig is the face rig with the classifier running the match.
func matchRig(t *testing.T, n int) (*modelRig, *Classifier) {
	t.Helper()
	r := faceRig(t, n, n)
	r.core.Vectors = r.vecs
	reads := embedderInfo(siglipID) // the classifier embeds the built-in tags' descriptions
	reads.Inputs = append(reads.Inputs, c.ViewText)
	r.install(t, reads, c.RoleEmbedderImage)
	cl := NewClassifier(r.lib, r.vecs, vectors.NewLoader(r.vecs))
	r.core.UseClassifier(cl)
	return r, cl
}

// oneFace are the first n of the rig's files in which the fake detector
// finds one face that counts.
func (r *modelRig) oneFace(t *testing.T, n int) []c.FileID {
	t.Helper()
	var out []c.FileID
	for _, f := range r.files {
		if len(r.facesIn(t, f)) == 1 && len(out) < n {
			out = append(out, f)
		}
	}
	if len(out) < n {
		t.Fatalf("the rig has %d pictures of one face, want %d", len(out), n)
	}
	return out
}

func faceStateOf(t *testing.T, r *modelRig, tag c.TagID) (api.FaceScoring, api.TagFaceScoring) {
	t.Helper()
	st, err := NewTagService(r.core).Scoring()
	must(t, err)
	i := slices.IndexFunc(st.Faces.Tags, func(x api.TagFaceScoring) bool { return x.Tag == int64(tag) })
	if i < 0 {
		t.Fatalf("the tag is not among those recognised by face: %+v", st.Faces)
	}
	return st.Faces, st.Faces.Tags[i]
}

func TestThePanelReadsHowATagStandsByFace(t *testing.T) {
	r, cl := matchRig(t, 40)
	examples := r.oneFace(t, 6)
	anna := r.person(t, "anna", examples[:4]...)
	all, got := faceStateOf(t, r, anna)
	if got.State != api.FaceStateFinding || got.Pictures != 4 || got.Pending != 4 || all.Looked != 0 || all.MinFaces != 5 {
		t.Fatalf("before a picture is looked at: %+v of %+v", got, all)
	}
	r.drain(t)
	must(t, cl.pass(tctx))
	all, got = faceStateOf(t, r, anna)
	if got.State != api.FaceStateFew || got.Gave != 4 || got.Examples != 4 || got.Pending != 0 || got.Rule != "" {
		t.Fatalf("four example faces: %+v", got)
	}
	if all.Looked != 40 || all.Detector != yunetID || all.Recogniser != sfaceID || all.Waiting != 0 {
		t.Errorf("what the detector looked at: %+v", all)
	}
	if want := 0.6 / 0.85; all.SuggestsAt < want-0.001 || all.SuggestsAt > want+0.001 {
		t.Errorf("a face alone suggests from %v, want %v", all.SuggestsAt, want)
	}
	must(t, NewTagService(r.core).SetFace(int64(examples[4]), int64(anna), api.FaceBox(r.facesIn(t, examples[4])[0].Box()), "yes"))
	must(t, cl.pass(tctx))
	_, got = faceStateOf(t, r, anna)
	if got.State != api.FaceStateMatching || got.Rule != string(c.RuleCentroid) || got.RulePositives != 5 || got.Due {
		t.Fatalf("five example faces: %+v", got)
	}
}

func TestExamplesReadAfterTheAnswerFitTheRule(t *testing.T) {
	r, cl := matchRig(t, 40)
	anna := r.person(t, "anna", r.oneFace(t, 5)...)
	must(t, cl.pass(tctx)) // the answers' ticket, before a face is found: no rule
	if _, got := faceStateOf(t, r, anna); got.State != api.FaceStateFinding || got.Rule != "" || got.Due {
		t.Fatalf("before the examples are looked at: %+v", got)
	}
	r.drain(t) // the faces read mark the tag due again
	if _, got := faceStateOf(t, r, anna); !got.Due || got.Examples != 5 {
		t.Fatalf("the examples read: %+v", got)
	}
	must(t, cl.pass(tctx))
	if _, got := faceStateOf(t, r, anna); got.State != api.FaceStateMatching || got.RulePositives != 5 {
		t.Fatalf("after the pass: %+v", got)
	}
}

func TestWithoutARecogniserTheTagWaitsForTheModels(t *testing.T) {
	r, _ := matchRig(t, 8)
	anna := r.person(t, "anna", r.files[0])
	must(t, r.lib.SetActive(tctx, c.RoleRecogniserFace, ""))
	must(t, r.roles.Rebuild(tctx))
	all, got := faceStateOf(t, r, anna)
	if got.State != api.FaceStateModels || all.Recogniser != "" || all.Detector != yunetID {
		t.Fatalf("no recogniser in its role: %+v of %+v", got, all)
	}
}

func TestWhyNamesTheFaceThatMatched(t *testing.T) {
	r, cl := matchRig(t, 40)
	examples := r.oneFace(t, 5)
	anna := r.person(t, "anna", examples...)
	r.drain(t)
	for i, f := range examples { // one person: the fake's vectors are a hash's, alike in nothing
		v, _ := vectors.Normalised([]float32{1, 0.05 * float32(i), 0, 0, 0, 0, 0, 0})
		must(t, r.vecs.PutVector(tctx, sfaceID, f, c.ViewRef{Kind: c.ViewFace, Index: 1}, v))
	}
	must(t, cl.pass(tctx))
	file := examples[0]
	have, err := r.lib.EvidenceOf(tctx, c.ProducerFaceMatch, []c.FileID{file})
	must(t, err)
	m, ok := classify.MatchedFaces(have[file], sfaceID)[anna]
	if !ok {
		t.Fatalf("an example is not matched by its own rule: %+v", have[file])
	}
	e, err := NewReviewService(r.core).explain(tctx, file)
	must(t, err)
	pieces := e.evidence(anna, e.byTag[anna].Pieces)
	i := slices.IndexFunc(pieces, func(p api.Evidence) bool { return p.Producer == c.ProducerFaceMatch })
	if i < 0 {
		t.Fatalf("the merge does not count the face: %+v", pieces)
	}
	p := pieces[i]
	want := r.facesIn(t, file)[0].Box()
	if p.Model != sfaceID || p.Rule != string(c.RuleCentroid) || p.Positives != 5 || !c.FaceBox(p.Face).SameFace(want) || p.Raw != m.P {
		t.Errorf("the face's piece: %+v, the face %+v", p, want)
	}
	if got := NewReviewService(r.core).Sources(); got.Recogniser != sfaceID {
		t.Errorf("the sources of Found from: %+v", got)
	}
}
