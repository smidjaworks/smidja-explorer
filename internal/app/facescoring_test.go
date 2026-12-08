package app

import (
	"context"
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
	t.Parallel()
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
	t.Parallel()
	r, cl := matchRig(t, 40)
	anna := r.person(t, "anna", r.oneFace(t, 5)...)
	must(t, cl.pass(tctx)) // the answers' ticket, before a face is found: no rule
	if _, got := faceStateOf(t, r, anna); got.State != api.FaceStateFinding || got.Rule != "" || got.Due {
		t.Fatalf("before the examples are looked at: %+v", got)
	}
	r.drain(t) // the faces read mark the tag due again
	if _, got := faceStateOf(t, r, anna); !got.Due || got.Pictures != 5 || got.Pending != 5 {
		t.Fatalf("the examples read, the numbers of the last fit until the next: %+v", got)
	}
	must(t, cl.pass(tctx))
	if _, got := faceStateOf(t, r, anna); got.State != api.FaceStateMatching || got.RulePositives != 5 || got.Examples != 5 || got.Pending != 0 {
		t.Fatalf("after the pass: %+v", got)
	}
}

func TestWithoutARecogniserTheTagWaitsForTheModels(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

// gathers counts the reads that gather a tag's pictures and their faces.
type gathers struct{ n int }

// gatheringLib counts the library's reads a gathering makes.
type gatheringLib struct {
	c.Library
	seen *gathers
}

func (l gatheringLib) QueryIDs(ctx context.Context, q c.Query) ([]c.FileID, error) {
	l.seen.n++
	return l.Library.QueryIDs(ctx, q)
}

func (l gatheringLib) TagFaces(ctx context.Context, tag c.TagID) ([]c.TagFace, error) {
	l.seen.n++
	return l.Library.TagFaces(ctx, tag)
}

// gatheringVecs counts the vector store's reads a gathering makes.
type gatheringVecs struct {
	c.VectorStore
	seen *gathers
}

func (v gatheringVecs) Faces(ctx context.Context, model string, files []c.FileID) (map[c.FileID]c.FileFaces, error) {
	v.seen.n++
	return v.VectorStore.Faces(ctx, model, files)
}

func (v gatheringVecs) GetVectors(ctx context.Context, model string, files []c.FileID) (map[c.FileID][]c.ViewVector, error) {
	v.seen.n++
	return v.VectorStore.GetVectors(ctx, model, files)
}

func (v gatheringVecs) EachVector(ctx context.Context, model string, fn func(c.FileID, c.ViewRef, []float32) error) error {
	v.seen.n++
	return v.VectorStore.EachVector(ctx, model, fn)
}

// The panel's read gathers no tag's pictures: a fitted tag's numbers are
// those its fit recorded, a tag not fitted yet has one count.
func TestThePanelsReadGathersNoTagsPictures(t *testing.T) {
	t.Parallel()
	r, cl := matchRig(t, 40)
	examples := r.oneFace(t, 8)
	anna := r.person(t, "anna", examples[:5]...)
	r.drain(t)
	must(t, cl.pass(tctx))
	bea := r.person(t, "bea", examples[5:]...) // switched on, not fitted yet
	seen := &gathers{}
	r.core.Lib, r.core.Vectors = gatheringLib{r.core.Lib, seen}, gatheringVecs{r.core.Vectors, seen}
	r.core.FaceMatch.lib, r.core.FaceMatch.vecs = r.core.Lib, r.core.Vectors
	_, got := faceStateOf(t, r, anna)
	if got.State != api.FaceStateMatching || got.Pictures != 5 || got.Gave != 5 || got.Examples != 5 || got.Pending != 0 {
		t.Errorf("the fitted tag, from its last fit: %+v", got)
	}
	_, got = faceStateOf(t, r, bea)
	if got.State != api.FaceStateFinding || got.Pictures != 3 || got.Pending != 3 || got.Examples != 0 || !got.Due {
		t.Errorf("the tag not fitted yet, from one count: %+v", got)
	}
	if seen.n != 0 {
		t.Errorf("the panel's read gathered pictures or faces %d times, want none", seen.n)
	}
	if _, err := NewTagService(r.core).FacesUsed(int64(anna), 0, 10); err != nil || seen.n == 0 {
		t.Errorf("the faces a tag is recognised by are gathered when asked for: %d reads, %v", seen.n, err)
	}
}

// How many pictures the detector has still to look at, and the recogniser
// to read, are counted in the library, less those that failed for good.
func TestThePanelCountsThePicturesStillToLookAtAndToRead(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 12, 8)
	r.core.Vectors = r.vecs
	left := func() api.FaceScoring {
		t.Helper()
		r.core.faceLeft.forget()
		st, err := NewTagService(r.core).Scoring()
		must(t, err)
		return st.Faces
	}
	if got := left(); got.Due != 0 || got.ToRead != 0 {
		t.Fatalf("with no tag switched on: %+v", got)
	}
	r.person(t, "Mira Hoshi", r.files[10]) // an example that is no photo
	if got := left(); got.Due != 9 || got.ToRead != 0 || got.Looked != 0 {
		t.Fatalf("the eight photos and the example: %+v", got)
	}
	bad, err := r.lib.Path(tctx, r.files[2])
	must(t, err)
	r.describe.running() // the registry makes the fake
	r.detector.Fail[bad] = &c.WorkerError{Code: c.ErrDecodeFailed, Message: "not an image"}
	r.drain(t)
	if got := left(); got.Due != 0 || got.ToRead != 0 || got.Looked != 8 || got.Waiting != 0 {
		t.Fatalf("all looked at but the one that failed for good: %+v", got)
	}
	must(t, r.lib.DeleteEvidence(tctx, r.files[0], c.ProducerFaceRecogniser, sfaceID))
	must(t, r.lib.DeleteEvidence(tctx, r.files[1], c.ProducerFaceDetector, yunetID))
	st, err := NewTagService(r.core).Scoring()
	must(t, err)
	if st.Faces.Due != 0 || st.Faces.ToRead != 0 {
		t.Errorf("counted again within the time a count is kept: %+v", st.Faces)
	}
	if got := left(); got.Due != 1 || got.ToRead != 1 {
		t.Errorf("one picture to look at again and one to read: %+v", got)
	}
}
