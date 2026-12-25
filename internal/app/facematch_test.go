package app

import (
	"slices"
	"strings"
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

// faceScale is the tests' recogniser's calibration: a half at a cosine of
// 0.5 to the examples' centre.
var faceScale = classify.Scale{Logit: 8, Bias: -4}

// faceMeasuredWith is how many examples the tests' calibration counts as
// measured with.
const faceMeasuredWith = 5

// faceGroupCut is the fake recogniser's cut for the groups of faces.
const faceGroupCut = 0.5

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
	r.k.Faces.Models = func() (FaceModels, bool) {
		return FaceModels{Detector: faceDetector, Recogniser: faceRecogniser, Scale: faceScale, MeasuredWith: faceMeasuredWith}, true
	}
	return r
}

func (r *faceMatchRig) putFaces(t *testing.T, f c.FileID, found c.FileFaces, vecs [][]float32) {
	t.Helper()
	putFaces(t, r.vecs, faceDetector, faceRecogniser, f, found, vecs)
}

// putFaces stores the faces the detector found in a file and the
// recogniser's vectors of them, the first vector the first face's.
func putFaces(t *testing.T, store c.VectorStore, detector, recogniser string, f c.FileID, found c.FileFaces, vecs [][]float32) {
	t.Helper()
	must(t, store.PutFaces(tctx, detector, f, found))
	for n, v := range vecs {
		must(t, store.PutVector(tctx, recogniser, f, c.ViewRef{Kind: c.ViewFace, Index: n + 1}, v))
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
	t.Parallel()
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
	t.Parallel()
	r := newFaceMatchRig(t)
	both := r.photos[annaIn]
	r.confirm(t, append(slices.Clone(r.photos[:4]), both)...)
	r.pass(t)
	g, err := r.k.Faces.gather(r.ctx, FaceModels{Detector: faceDetector, Recogniser: faceRecogniser, Scale: faceScale}, r.anna)
	must(t, err)
	n := g.counts()
	if n.Pictures != 5 || n.Gave != 5 || n.Faces != 5 || n.Waiting+n.Unclear+n.NoFace+n.Pending != 0 {
		t.Fatalf("the examples: %+v", n)
	}
	last := g.picked.Examples[len(g.picked.Examples)-1]
	if g.confirmed[last.Picture] != both || g.numbers[last.Picture][last.Face] != 1 {
		t.Errorf("the face taken from the picture of two: %+v", last)
	}
}

func TestSwitchingATagOffTakesItsRuleAndItsEvidence(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

// A rule fitted by another version of the fitting, or for another
// calibration of the recogniser's, is fitted again: no old rule is scored
// by the new formula.
func TestRulesOfAnotherFittingAreFittedAgain(t *testing.T) {
	t.Parallel()
	r := newFaceMatchRig(t)
	r.confirm(t, r.photos[:5]...)
	r.pass(t)
	old, ok := r.faceRule(t)
	if !ok || old.Version != classify.FaceVersion || old.CalibA != faceScale.Logit {
		t.Fatalf("the rule: %+v, %v", old, ok)
	}
	old.Version, old.CalibA, old.CalibB = classify.Version, 30, -20 // as Platt scaling left one
	must(t, r.lib.PutClassifierRule(r.ctx, old))
	must(t, writeSetting(r.ctx, r.lib, settingFacesFitted, faceRecogniser+"|"+faceDetector+"|2"))
	r.pass(t)
	if got, _ := r.faceRule(t); got.Version != classify.FaceVersion || got.CalibA != faceScale.Logit || got.CalibB != faceScale.Bias {
		t.Errorf("the rule of the earlier fitting stands: %+v", got)
	}
	next := classify.Scale{Logit: 10, Bias: -6}
	r.k.Faces.Models = func() (FaceModels, bool) {
		return FaceModels{Detector: faceDetector, Recogniser: faceRecogniser, Scale: next}, true
	}
	r.pass(t)
	if got, _ := r.faceRule(t); got.CalibA != next.Logit || got.CalibB != next.Bias {
		t.Errorf("the rule of the earlier calibration stands: %+v", got)
	}
}

// A look-alike the owner rejects on five pictures changes nothing in the
// rule (ADR 0065 §7): it stays the centroid, the same one, the person's
// own pictures stay matched, and so do the look-alike's other pictures,
// until the owner answers them. A rejected picture is out by its answer:
// the merge and the People page name no tag rejected on a picture.
func TestRejectedLookAlikesLeaveTheRuleAndThePersonsOwnPictures(t *testing.T) {
	t.Parallel()
	r := newFaceMatchRig(t)
	twin := r.gen.At(r.centre, 0.75)
	alike := r.photos[annaIn+10 : annaIn+18]
	for _, f := range alike {
		r.putFaces(t, f, c.FileFaces{Width: 640, Height: 480, Faces: []c.Face{firstBox}}, [][]float32{r.gen.At(twin, 0.9)})
	}
	r.confirm(t, r.photos[:5]...)
	r.pass(t)
	centroid, _ := r.faceRule(t)
	before := r.matched(t)
	for _, f := range alike {
		if _, ok := before[f]; !ok {
			t.Fatalf("the look-alike in file %d is no match for the centroid", f)
		}
	}
	must(t, r.lib.SettleTags(r.ctx, 0, alike[:5], []c.TagDecision{{Tag: r.anna, State: c.TagRejected}}))
	r.pass(t)
	rule, _ := r.faceRule(t)
	if rule.Kind != c.RuleCentroid || rule.Negatives != 5 || !slices.Equal(rule.Weights, centroid.Weights) {
		t.Fatalf("the rule after five rejections: %s, %d negatives, moved %v", rule.Kind, rule.Negatives, !slices.Equal(rule.Weights, centroid.Weights))
	}
	after := r.matched(t)
	for _, f := range slices.Concat(r.photos[5:annaIn], alike[5:]) {
		if m, ok := after[f]; !ok || m.P != before[f].P {
			t.Errorf("file %d, matched at %.2f before the rejections, is at %.2f now (%v)", f, before[f].P, m.P, ok)
		}
	}
}

// A face the owner said is not the person gives the tag no score (ADR
// 0065 §7): its picture's evidence goes while the rule stays as it was,
// the picture's other face is matched in its place when it is hers, and
// the answer taken back brings the match back. It is no example either.
func TestAFaceSaidNotToBeThePersonIsMatchedNoMore(t *testing.T) {
	t.Parallel()
	r := newFaceMatchRig(t)
	twin := r.gen.At(r.centre, 0.75)
	alone, beside := r.photos[annaIn+10], r.photos[annaIn+11]
	r.putFaces(t, alone, c.FileFaces{Width: 640, Height: 480, Faces: []c.Face{firstBox}}, [][]float32{r.gen.At(twin, 0.9)})
	r.putFaces(t, beside, c.FileFaces{Width: 640, Height: 480, Faces: []c.Face{firstBox, secondBox}},
		[][]float32{r.gen.At(twin, 0.95), r.gen.At(r.centre, 0.7)})
	r.confirm(t, r.photos[:5]...)
	r.pass(t)
	centroid, _ := r.faceRule(t)
	before := r.matched(t)
	if a, b := before[alone], before[beside]; !a.Box.SameFace(firstBox.Box()) || !b.Box.SameFace(firstBox.Box()) {
		t.Fatalf("the look-alike's faces are no matches: %+v, %+v", a, b)
	}
	say := func(file c.FileID) {
		t.Helper()
		must(t, r.lib.SetTagFace(r.ctx, 0, c.TagFace{File: file, Tag: r.anna, Box: firstBox.Box(), Answer: c.FaceNo}))
		must(t, r.lib.MarkClassifierDue(r.ctx, []c.TagID{r.anna}))
		r.pass(t)
	}
	say(alone)
	say(beside)
	rule, _ := r.faceRule(t)
	if rule.Kind != c.RuleCentroid || rule.Positives != 5 || rule.Negatives != 2 || !slices.Equal(rule.Weights, centroid.Weights) {
		t.Fatalf("the rule after the answers: %s of %d and %d", rule.Kind, rule.Positives, rule.Negatives)
	}
	after := r.matched(t)
	if m, ok := after[alone]; ok {
		t.Errorf("the face said not to be her is still matched, at %.2f", m.P)
	}
	if m, ok := after[beside]; !ok || !m.Box.SameFace(secondBox.Box()) {
		t.Errorf("the other face of the picture is not matched in its place: %+v, %v", m, ok)
	}
	for _, f := range r.photos[5:annaIn] {
		if _, ok := after[f]; !ok {
			t.Errorf("file %d, which shows her, is matched no more", f)
		}
	}
	// Read again, as when the detector looked at the picture again: the answer holds.
	r.k.Faces.Enqueue([]c.FileID{alone})
	r.pass(t)
	if _, ok := r.matched(t)[alone]; ok {
		t.Error("the face said not to be her is matched again when its picture is scored as new")
	}
	must(t, r.lib.ClearTagFace(r.ctx, 0, alone, r.anna, firstBox.Box()))
	must(t, r.lib.MarkClassifierDue(r.ctx, []c.TagID{r.anna}))
	r.pass(t)
	if m, ok := r.matched(t)[alone]; !ok || m.P != before[alone].P {
		t.Errorf("the answer taken back did not bring the match back: %+v, %v", m, ok)
	}
}

// The rules of the fitting before, linear ones among them, are fitted
// again as centroids once: the evidence under the linear kind goes, and a
// match the old rule had that the new one does not reach is dropped.
func TestALinearRuleOfTheFittingBeforeIsFittedAgainAsACentroid(t *testing.T) {
	t.Parallel()
	r := newFaceMatchRig(t)
	r.confirm(t, r.photos[:5]...)
	r.pass(t)
	old, _ := r.faceRule(t)
	own, stranger := r.photos[5], r.photos[annaIn+12]
	strangers, err := r.vecs.GetVectors(r.ctx, faceRecogniser, []c.FileID{stranger})
	must(t, err)
	// As the fitting before left it: a linear rule, which also matched a stranger.
	old.Kind, old.Version, old.Negatives = c.RuleLinear, 4, 5
	old.Weights = slices.Clone(old.Weights)
	for i, x := range strangers[stranger][0].Vec {
		old.Weights[i] += x
	}
	must(t, r.lib.PutClassifierRule(r.ctx, old))
	box := func(int) (c.FaceBox, bool) { return firstBox.Box(), true }
	for _, f := range []c.FileID{own, stranger} {
		hit := []classify.FaceHit{{Hit: classify.Hit{Tag: r.anna, Kind: c.RuleLinear, P: 0.9}, Face: 1}}
		rw := classify.UpdateFaces(nil, f, hit, classify.FaceUpdate{Recogniser: faceRecogniser, Box: box, Exact: true})
		drop := []c.EvidenceDrop{{File: f, Producer: c.ProducerFaceMatch, Model: classify.EvidenceModel(c.RuleCentroid, faceRecogniser)}}
		must(t, r.lib.RewriteEvidence(r.ctx, rw.Put, drop))
	}
	must(t, writeSetting(r.ctx, r.lib, settingFacesFitted, faceRecogniser+"|"+faceDetector+"|4|8|-4|"))
	r.pass(t)
	rule, ok := r.faceRule(t)
	if !ok || rule.Kind != c.RuleCentroid || rule.Version != classify.FaceVersion {
		t.Fatalf("the rule after the start: %+v, %v", rule, ok)
	}
	got := r.matched(t)
	if m, ok := got[own]; !ok || m.Kind != c.RuleCentroid {
		t.Errorf("her own picture's match: %+v, %v", m, ok)
	}
	if m, ok := got[stranger]; ok {
		t.Errorf("the stranger the old rule matched is still matched: %+v", m)
	}
	have, err := r.lib.EvidenceOf(r.ctx, c.ProducerFaceMatch, r.files)
	must(t, err)
	for f, rows := range have {
		for _, e := range rows {
			if e.Model == classify.EvidenceModel(c.RuleLinear, faceRecogniser) {
				t.Errorf("file %d keeps evidence of the linear rule", f)
			}
		}
	}
}

func TestAFaceSaidNotToBeThePersonIsANegative(t *testing.T) {
	t.Parallel()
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

// A rejected picture's face is a negative: when its faces are read after
// the rejection, the tag is fitted again (ADR 0065 §7).
func TestARejectedPictureReadLaterMarksItsTagDue(t *testing.T) {
	t.Parallel()
	r := newFaceMatchRig(t)
	r.confirm(t, r.photos[:5]...)
	rejected, plain := r.files[10], r.files[11]
	must(t, r.lib.SettleTags(r.ctx, 0, []c.FileID{rejected}, []c.TagDecision{{Tag: r.anna, State: c.TagRejected}}))
	r.pass(t)
	due := func() bool {
		t.Helper()
		tickets, err := r.lib.ClassifierDue(r.ctx, 100)
		must(t, err)
		return slices.ContainsFunc(tickets, func(tk c.ClassifierTicket) bool { return tk.Tag == r.anna })
	}
	if rule, ok := r.faceRule(t); !ok || rule.Negatives != 0 || due() {
		t.Fatalf("before the rejected picture is read: %+v, %v, due %v", rule, ok, due())
	}
	for _, f := range []c.FileID{plain, rejected} {
		r.putFaces(t, f, c.FileFaces{Width: 640, Height: 480, Faces: []c.Face{firstBox}}, [][]float32{r.gen.Image()})
	}
	must(t, r.k.Faces.FacesRead(r.ctx, []c.FileID{plain}))
	if due() {
		t.Error("a picture the tag has no answer on marked it due")
	}
	must(t, r.k.Faces.FacesRead(r.ctx, []c.FileID{rejected}))
	if !due() {
		t.Fatal("the faces of a rejected picture were read and its tag is not due")
	}
	r.pass(t)
	if rule, _ := r.faceRule(t); rule.Negatives != 1 {
		t.Errorf("the rule after the pass: %+v, want the rejected picture's face as its negative", rule)
	}
}

// A recogniser that left its role loses its rules and its evidence, in
// steps, and the files are merged again (ADR 0065 §5).
func TestARecogniserThatLeftLosesItsRulesAndItsEvidence(t *testing.T) {
	t.Parallel()
	r := newFaceMatchRig(t)
	must(t, r.lib.PutModel(r.ctx, c.InstalledModel{ID: faceRecogniser, Role: c.RoleRecogniserFace, Manifest: []byte(`{}`), State: c.ModelReady}))
	must(t, r.lib.SetActive(r.ctx, c.RoleRecogniserFace, faceRecogniser))
	r.confirm(t, r.photos[:5]...)
	r.pass(t)
	had := r.matched(t)
	if _, ok := r.faceRule(t); !ok || len(had) == 0 {
		t.Fatalf("no rule or no match before the switch: %d matched", len(had))
	}
	r.pass(t) // the recogniser holds its role: nothing is retired
	if _, ok := r.faceRule(t); !ok || len(r.matched(t)) != len(had) {
		t.Fatal("the rule or the evidence of the recogniser in its role went")
	}
	tickets, err := r.lib.MergeDue(r.ctx, 1000)
	must(t, err)
	for _, tk := range tickets {
		_, err := r.lib.SaveMerges(r.ctx, []c.MergeOutput{{File: tk.File, Mark: tk.Mark}})
		must(t, err)
	}

	const next = "aura-fake"
	must(t, r.lib.PutModel(r.ctx, c.InstalledModel{ID: next, Role: c.RoleRecogniserFace, Manifest: []byte(`{}`), State: c.ModelReady}))
	must(t, r.lib.SetActive(r.ctx, c.RoleRecogniserFace, next))
	r.k.Faces.Models = func() (FaceModels, bool) {
		return FaceModels{Detector: faceDetector, Recogniser: next, Scale: faceScale}, true
	}
	r.pass(t)
	if _, ok := r.faceRule(t); ok {
		t.Error("the rule of the recogniser that left is kept")
	}
	if got := r.matched(t); len(got) != 0 {
		t.Errorf("face_match evidence of the recogniser that left is kept on %d files", len(got))
	}
	for f := range had {
		if due, err := r.lib.IsMergeDue(r.ctx, f); err != nil || !due {
			t.Fatalf("file %d lost evidence and is not due for the merge (%v)", f, err)
		}
	}
	if left, _ := readSetting[[]string](r.ctx, r.lib, settingFacesRetired); len(left) != 0 {
		t.Errorf("still retired after the pass: %v", left)
	}
}

func TestCentresChangeTheFitAlone(t *testing.T) {
	t.Parallel()
	one := FaceModels{Detector: faceDetector, Recogniser: faceRecogniser, Scale: faceScale, Steps: "s"}
	split := one
	split.Centres = classify.Centres{From: 8, Most: 3, Least: 3, Apart: 0.4}
	if one.fitted() == split.fitted() {
		t.Fatal("other centres keep the fit")
	}
	if !strings.HasPrefix(split.fitted(), one.fitted()+"|") {
		t.Fatalf("one centre's key changed: %q, %q", one.fitted(), split.fitted())
	}
}
