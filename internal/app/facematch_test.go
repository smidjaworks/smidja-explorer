package app

import (
	"slices"
	"testing"

	"reflib/internal/classify"
	"reflib/internal/models/modeltest"

	c "reflib/internal/contracts"
)

// The match by face (ADR 0065 §7) on the classifier's rig: pictures with
// faces put as a detector would, and their vectors as a recogniser's.

const (
	faceDetector   = "yunet-fake"
	faceRecogniser = "sface-fake"
	// The rig's photos are its files from facePhotos on: the first annaIn
	// show Anna, each of the next two Anna beside someone else, the rest
	// other people.
	facePhotos = 100
	annaIn     = 8
	photoCount = 60
)

// faceMatchRig is the classifier's rig with faces in photoCount files and
// a person tag recognised by face.
type faceMatchRig struct {
	*classifyRig
	anna   c.TagID
	photos []c.FileID
	centre []float32
}

// The boxes of a picture's first and second face.
var (
	firstBox  = modeltest.FaceAt(0.1, 0.1, 0.2, 0.9)
	secondBox = modeltest.FaceAt(0.6, 0.5, 0.2, 0.8)
)

func newFaceMatchRig(t *testing.T) *faceMatchRig {
	t.Helper()
	r := &faceMatchRig{classifyRig: newClassifyRig(t)}
	r.photos = r.files[facePhotos : facePhotos+photoCount]
	r.centre = r.gen.Centre()
	for i, f := range r.photos {
		found := c.FileFaces{Width: 640, Height: 480, Faces: []c.Face{firstBox}}
		vecs := [][]float32{r.gen.Image()}
		if i < annaIn+2 {
			vecs[0] = r.gen.At(r.centre, 0.8)
		}
		if i >= annaIn && i < annaIn+2 {
			found.Faces, vecs = append(found.Faces, secondBox), append(vecs, r.gen.Image())
		}
		r.putFaces(t, f, found, vecs)
	}
	var err error
	r.anna, err = r.lib.PutTag(r.ctx, 0, c.Tag{Type: c.TagPerson, Name: "anna"})
	must(t, err)
	must(t, r.lib.SetTagByFace(r.ctx, 0, r.anna, true))
	r.k.Faces = NewFaceMatch(r.lib, r.vecs)
	r.k.Faces.Models = func() (FaceModels, bool) { return FaceModels{Detector: faceDetector, Recogniser: faceRecogniser}, true }
	return r
}

func (r *faceMatchRig) putFaces(t *testing.T, f c.FileID, found c.FileFaces, vecs [][]float32) {
	t.Helper()
	must(t, r.vecs.PutFaces(r.ctx, faceDetector, f, found))
	for n, v := range vecs {
		must(t, r.vecs.PutVector(r.ctx, faceRecogniser, f, c.ViewRef{Kind: c.ViewFace, Index: n + 1}, v))
	}
}

func (r *faceMatchRig) confirm(t *testing.T, files ...c.FileID) {
	t.Helper()
	must(t, r.lib.SettleTags(r.ctx, 0, files, []c.TagDecision{{Tag: r.anna, State: c.TagConfirmed}}))
}

// matched are the files with face_match evidence for Anna, by ID, with
// the match of each.
func (r *faceMatchRig) matched(t *testing.T) map[c.FileID]classify.MatchedFace {
	t.Helper()
	have, err := r.lib.EvidenceOf(r.ctx, c.ProducerFaceMatch, r.files)
	must(t, err)
	out := map[c.FileID]classify.MatchedFace{}
	for f, rows := range have {
		if m, ok := classify.MatchedFaces(rows, faceRecogniser)[r.anna]; ok {
			out[f] = m
		}
	}
	return out
}

func (r *faceMatchRig) faceRule(t *testing.T) (c.ClassifierRule, bool) {
	t.Helper()
	rules, err := r.lib.ClassifierRules(r.ctx, faceRecogniser)
	must(t, err)
	i := slices.IndexFunc(rules, func(x c.ClassifierRule) bool { return x.Tag == r.anna })
	if i < 0 {
		return c.ClassifierRule{}, false
	}
	return rules[i], true
}

func TestFiveExampleFacesFindThePersonInTheOtherPictures(t *testing.T) {
	r := newFaceMatchRig(t)
	r.confirm(t, r.photos[:4]...)
	r.pass(t)
	if _, ok := r.faceRule(t); ok {
		t.Fatal("a rule from four faces")
	}
	if got := r.matched(t); len(got) != 0 {
		t.Fatalf("evidence without a rule: %v", got)
	}
	r.confirm(t, r.photos[4])
	r.pass(t)
	rule, ok := r.faceRule(t)
	if !ok || rule.Kind != c.RuleCentroid || rule.Positives != 5 {
		t.Fatalf("the rule from five faces: %+v, %v", rule, ok)
	}
	got := r.matched(t)
	for _, f := range r.photos[5 : annaIn+2] {
		m, ok := got[f]
		if !ok || m.P < 0.5 || !m.Box.SameFace(firstBox.Box()) {
			t.Errorf("file %d, which shows her: %+v, %v", f, m, ok)
		}
	}
	strangers := 0
	for _, f := range r.photos[annaIn+2:] {
		if _, ok := got[f]; ok {
			strangers++
		}
	}
	if strangers > 2 {
		t.Errorf("%d of %d pictures of other people matched", strangers, photoCount-annaIn-2)
	}
	for f := range got {
		if !slices.Contains(r.photos, f) {
			t.Errorf("file %d has no face and is matched", f)
		}
	}
}

func TestAPictureOfSeveralGivesTheFaceNearestTheExamples(t *testing.T) {
	r := newFaceMatchRig(t)
	both := r.photos[annaIn]
	r.confirm(t, append(slices.Clone(r.photos[:4]), both)...)
	r.pass(t)
	g, err := r.k.Faces.gather(r.ctx, FaceModels{Detector: faceDetector, Recogniser: faceRecogniser}, r.anna)
	must(t, err)
	n := g.counts()
	if n.pictures != 5 || n.gave != 5 || n.faces != 5 || n.waiting+n.unclear+n.noFace+n.pending != 0 {
		t.Fatalf("the examples: %+v", n)
	}
	last := g.picked.Examples[len(g.picked.Examples)-1]
	if g.confirmed[last.Picture] != both || g.numbers[last.Picture][last.Face] != 1 {
		t.Errorf("the face taken from the picture of two: %+v", last)
	}
}

func TestSwitchingATagOffTakesItsRuleAndItsEvidence(t *testing.T) {
	r := newFaceMatchRig(t)
	r.confirm(t, r.photos[:5]...)
	r.pass(t)
	if len(r.matched(t)) == 0 {
		t.Fatal("nothing matched")
	}
	must(t, r.lib.SetTagByFace(r.ctx, 0, r.anna, false))
	r.pass(t) // no ticket: the pass finds the rule left behind and marks its tag
	r.pass(t)
	if _, ok := r.faceRule(t); ok {
		t.Error("the rule is kept with the switch off")
	}
	if got := r.matched(t); len(got) != 0 {
		t.Errorf("evidence kept with the switch off: %v", got)
	}
}

func TestNewFacesAreScoredAsTheyAreRead(t *testing.T) {
	r := newFaceMatchRig(t)
	r.confirm(t, r.photos[:5]...)
	r.pass(t)
	fresh := r.files[10]
	r.putFaces(t, fresh, c.FileFaces{Width: 640, Height: 480, Faces: []c.Face{firstBox, secondBox}},
		[][]float32{r.gen.Image(), r.gen.At(r.centre, 0.8)})
	r.k.Faces.Enqueue([]c.FileID{fresh})
	r.pass(t)
	m, ok := r.matched(t)[fresh]
	if !ok || !m.Box.SameFace(secondBox.Box()) {
		t.Fatalf("the new picture's match: %+v, %v", m, ok)
	}
	// Its faces found again, none of them: the evidence goes.
	must(t, r.vecs.PutFaces(r.ctx, faceDetector, fresh, c.FileFaces{Width: 640, Height: 480}))
	r.k.Faces.Enqueue([]c.FileID{fresh})
	r.pass(t)
	if _, ok := r.matched(t)[fresh]; ok {
		t.Error("the evidence of a face that is gone is kept")
	}
}

func TestAFaceSaidNotToBeThePersonIsANegative(t *testing.T) {
	r := newFaceMatchRig(t)
	both := r.photos[annaIn]
	r.confirm(t, append(slices.Clone(r.photos[:5]), both)...)
	must(t, r.lib.SetTagFace(r.ctx, 0, c.TagFace{File: both, Tag: r.anna, Box: secondBox.Box(), Answer: c.FaceNo}))
	stranger := r.photos[annaIn+5]
	must(t, r.lib.SetTagFace(r.ctx, 0, c.TagFace{File: stranger, Tag: r.anna, Box: firstBox.Box(), Answer: c.FaceNo}))
	must(t, r.lib.MarkClassifierDue(r.ctx, []c.TagID{r.anna}))
	r.pass(t)
	rule, ok := r.faceRule(t)
	if !ok || rule.Positives != 6 || rule.Negatives != 2 {
		t.Fatalf("the rule: %+v, %v", rule, ok)
	}
}
