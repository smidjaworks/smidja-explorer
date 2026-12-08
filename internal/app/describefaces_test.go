package app

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// The face models in the scheduler (ADR 0065 §3, §5), on the in-memory
// library and vectors with the fake detector and recogniser.

const (
	yunetID = "yunet-2023mar"
	sfaceID = "sface-2021dec"
	auraID  = "auraface-v1"
)

func detectorInfo(id string) c.ModelInfo {
	return c.ModelInfo{
		ID: id, Name: id, Producer: c.ProducerFaceDetector, FileKinds: []c.MediaKind{c.KindImage},
		Inputs: []c.ViewKind{c.ViewImage}, Trust: 1, Licence: c.Licence{SPDX: "MIT"},
	}
}

func recogniserInfo(id string) c.ModelInfo {
	return c.ModelInfo{
		ID: id, Name: id, Producer: c.ProducerFaceRecogniser, FileKinds: []c.MediaKind{c.KindImage},
		Inputs: []c.ViewKind{c.ViewImage}, Dim: 8, Trust: 0.85, Licence: c.Licence{SPDX: "Apache-2.0"},
	}
}

func (r *modelRig) detect(e models.Entry) c.FaceDetector {
	if _, ok := r.realFaces[e.Info.ID]; ok {
		return models.NewWorkerFaceDetector(e, r.realWorker)
	}
	r.detector = modeltest.NewFakeFaceDetector(e.Info)
	return failingDetector{r.detector, func() error { return r.detectErr }}
}

// failingDetector fails each batch with what fail gives, when it gives
// an error.
type failingDetector struct {
	*modeltest.FakeFaceDetector
	fail func() error
}

func (d failingDetector) Detect(ctx context.Context, in []c.Input) ([]c.FacesResult, error) {
	if err := d.fail(); err != nil {
		return nil, err
	}
	return d.FakeFaceDetector.Detect(ctx, in)
}

func (r *modelRig) recognise(e models.Entry) c.FaceRecogniser {
	if _, ok := r.realFaces[e.Info.ID]; ok {
		return models.NewWorkerFaceRecogniser(e, r.realWorker)
	}
	if r.recognisers == nil {
		r.recognisers = map[string]*modeltest.FakeFaceRecogniser{}
	}
	if r.recognisers[e.Info.ID] == nil {
		r.recognisers[e.Info.ID] = modeltest.NewFakeFaceRecogniser(e.Info)
	}
	return r.recognisers[e.Info.ID]
}

// faceRig is a rig of n pictures with the image model, the detector (on
// photos) and a recogniser in their roles; the first photos of them are
// photos by the medium's score. No tag is recognised by face yet.
func faceRig(t *testing.T, n, photos int) *modelRig {
	t.Helper()
	r := newModelRig(t, n)
	photo, err := r.lib.PutTag(tctx, 0, c.Tag{Type: c.TagMedium, Name: "photo"})
	must(t, err)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.whens[yunetID] = &models.When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}
	r.install(t, detectorInfo(yunetID), c.RoleDetectorFace)
	r.install(t, recogniserInfo(sfaceID), c.RoleRecogniserFace)
	scores := map[c.FileID]float32{}
	for i, f := range r.files {
		scores[f] = 0.1
		if i < photos {
			scores[f] = 0.9
		}
	}
	must(t, r.lib.PutConditionScores(tctx, photo, siglipID, scores))
	return r
}

// person makes a person tag with Recognise by face on, confirmed on the
// files.
func (r *modelRig) person(t *testing.T, name string, files ...c.FileID) c.TagID {
	t.Helper()
	tag, err := r.lib.PutTag(tctx, 0, c.Tag{Type: c.TagPerson, Name: name})
	must(t, err)
	must(t, r.lib.SetTagByFace(tctx, 0, tag, true))
	if len(files) > 0 {
		must(t, r.lib.SettleTags(tctx, 0, files, []c.TagDecision{{Tag: tag, State: c.TagConfirmed}}))
	}
	r.describe.Kick()
	return tag
}

// facesIn are the fake detector's faces of a file.
func (r *modelRig) facesIn(t *testing.T, file c.FileID) []c.Face {
	t.Helper()
	path, err := r.lib.Path(tctx, file)
	must(t, err)
	return modeltest.Faces(path)
}

// looked are the files the detector has looked at, by ID.
func (r *modelRig) looked(t *testing.T) []c.FileID {
	t.Helper()
	seen, err := r.vecs.FacesSeen(tctx, yunetID, r.files)
	must(t, err)
	var out []c.FileID
	for _, f := range r.files {
		if _, ok := seen[f]; ok {
			out = append(out, f)
		}
	}
	return out
}

func faceLine(t *testing.T, r *modelRig, role c.ModelRole) api.JobStatus {
	t.Helper()
	lines, err := r.describe.Lines(tctx)
	must(t, err)
	for _, l := range lines {
		if l.Role == string(role) {
			return l
		}
	}
	t.Fatalf("no line of %s", role)
	return api.JobStatus{}
}

func TestNoFaceIsLookedForUntilATagAsks(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 12, 6)
	r.drain(t)
	if got := r.looked(t); len(got) != 0 {
		t.Fatalf("pictures looked at with no tag switched on: %v", got)
	}
	for _, role := range []c.ModelRole{c.RoleDetectorFace, c.RoleRecogniserFace} {
		if l := faceLine(t, r, role); l.State != api.JobIdle || l.Reason != api.JobWaitFaceTag {
			t.Errorf("the line of %s with no tag: %s, %q", role, l.State, l.Reason)
		}
	}
	st, err := r.describe.Status(tctx)
	must(t, err)
	if len(st.Models) != 1 {
		t.Errorf("the models counted in the progress with no tag: %+v", st.Models)
	}
}

func TestThePhotosAndTheExamplesAreLookedAtAndTheirFacesRead(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 12, 6)
	drawing := r.files[9]
	r.person(t, "Mira Hoshi", drawing)
	r.drain(t)
	want := append(slices.Clone(r.files[:6]), drawing)
	if got := r.looked(t); !slices.Equal(got, want) {
		t.Fatalf("pictures looked at: %v, want the photos and the example %v", got, want)
	}
	found, err := r.vecs.Faces(tctx, yunetID, want)
	must(t, err)
	vecs, err := r.vecs.GetVectors(tctx, sfaceID, r.files)
	must(t, err)
	for _, f := range want {
		faces := r.facesIn(t, f)
		if len(found[f].Faces) != len(faces) || found[f].Width != modeltest.FakeWidth {
			t.Errorf("file %d: %d faces kept in a picture %d wide, the detector found %d", f, len(found[f].Faces), found[f].Width, len(faces))
		}
		if len(vecs[f]) != len(faces) {
			t.Errorf("file %d: %d face vectors for %d faces", f, len(vecs[f]), len(faces))
		}
		for _, v := range vecs[f] {
			if v.View.Kind != c.ViewFace || v.View.Index < 1 || v.View.Index > len(faces) {
				t.Errorf("file %d: a vector under %+v", f, v.View)
			}
		}
		r.checkFaceRows(t, f, len(faces))
	}
	if l := faceLine(t, r, c.RoleDetectorFace); l.State != api.JobIdle || l.Reason != "" || l.Done != len(want) {
		t.Errorf("the detector's line when done: %+v", l)
	}
}

// checkFaceRows checks a looked-at file's rows: the detector's marker with
// the count, the recogniser's marker per vector and its row that says the
// picture is read.
func (r *modelRig) checkFaceRows(t *testing.T, f c.FileID, faces int) {
	t.Helper()
	det := r.evidenceOf(t, f, yunetID)
	var mark facesMark
	if len(det) != 1 || det[0].Kind != c.EvidenceEmbedding || det[0].Producer != c.ProducerFaceDetector ||
		json.Unmarshal(det[0].Payload, &mark) != nil || mark.Faces != faces {
		t.Errorf("file %d: the detector's rows %+v, want one marker with %d faces", f, det, faces)
	}
	markers, read := 0, 0
	for _, e := range r.evidenceOf(t, f, sfaceID) {
		switch e.Kind {
		case c.EvidenceEmbedding:
			markers++
		case c.EvidenceFaces:
			read++
		}
	}
	if markers != faces || read != 1 {
		t.Errorf("file %d: %d markers and %d read rows of the recogniser for %d faces", f, markers, read, faces)
	}
}

func TestSwitchingTheLastTagOffStopsTheWorkAndKeepsWhatWasMade(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 8, 4)
	tag := r.person(t, "Mira Hoshi")
	r.drain(t)
	before, err := r.vecs.CountFaces(tctx, yunetID)
	must(t, err)
	if before.Files != 4 {
		t.Fatalf("pictures looked at: %d, want the 4 photos", before.Files)
	}
	must(t, r.lib.SetTagByFace(tctx, 0, tag, false))
	photo, err := r.lib.PutTag(tctx, 0, c.Tag{Type: c.TagMedium, Name: "photo"})
	must(t, err)
	must(t, r.lib.PutConditionScores(tctx, photo, siglipID, map[c.FileID]float32{r.files[6]: 0.9}))
	r.describe.Kick()
	r.drain(t)
	after, err := r.vecs.CountFaces(tctx, yunetID)
	must(t, err)
	if after != before {
		t.Errorf("with the last tag off: %+v, was %+v", after, before)
	}
	must(t, r.lib.SetTagByFace(tctx, 0, tag, true))
	r.describe.Kick()
	r.drain(t)
	if again, _ := r.vecs.CountFaces(tctx, yunetID); again.Files != 5 {
		t.Errorf("switched on again: %d pictures looked at, want the new photo too and no other again", again.Files)
	}
	if n := len(r.detector.Batches()); n != 2 {
		t.Errorf("the detector answered %d batches, want one before and one for the new photo", n)
	}
}

func TestAPictureThatCannotBeDecodedFailsForGoodAndTheOthersStand(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 6, 6)
	r.person(t, "Mira Hoshi")
	bad := r.files[2]
	path, err := r.lib.Path(tctx, bad)
	must(t, err)
	r.describe.running() // the registry makes the fake
	r.detector.Fail[path] = &c.WorkerError{Code: c.ErrDecodeFailed, Message: "not an image"}
	r.drain(t)
	if got := r.looked(t); len(got) != 5 || slices.Contains(got, bad) {
		t.Fatalf("pictures looked at: %v, want every one but %d", got, bad)
	}
	counts, err := r.lib.CountModelJobs(tctx, c.ProducerFaceDetector, yunetID)
	must(t, err)
	if counts.Failed != 1 || counts.Pending != 0 {
		t.Errorf("the detector's jobs: %+v, want the one failed for good", counts)
	}
	asked := len(r.detector.Batches())
	r.describe.Kick()
	r.drain(t)
	if len(r.detector.Batches()) != asked {
		t.Errorf("the picture that cannot be decoded was handed to the detector again")
	}
}

func TestAWorkerThatExitsMidDetectLosesNoPicture(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 5, 5)
	r.person(t, "Mira Hoshi")
	r.detectErr = worker.ErrStopped
	running := r.describe.running()
	must(t, r.describe.fill(tctx, running))
	_, err := r.describe.turn(tctx, running)
	must(t, err)
	if got := r.looked(t); len(got) != 0 {
		t.Fatalf("pictures kept from a batch the worker did not answer: %v", got)
	}
	jobs, err := r.lib.Jobs(tctx)
	must(t, err)
	n := 0
	for _, j := range jobs {
		if j.Model != yunetID {
			continue
		}
		n++
		if j.State != c.JobPending || j.NotBefore.IsZero() {
			t.Errorf("a job of the lost batch: %+v, want it tried again later", j)
		}
		must(t, r.lib.Retry(tctx, j.ID, j.NotBefore.Add(-backlogRetry*2), "")) // its wait is over
	}
	if n != 5 {
		t.Fatalf("%d jobs of the detector, want 5", n)
	}
	r.detectErr = nil
	r.drain(t)
	if got := r.looked(t); len(got) != 5 {
		t.Errorf("pictures looked at once the worker is back: %v", got)
	}
}

func TestFacesFoundAgainTakeTheirVectorsAndTheRecognisersRows(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 4, 4)
	r.person(t, "Mira Hoshi")
	r.drain(t)
	f := r.files[0]
	must(t, r.lib.DeleteEvidence(tctx, f, c.ProducerFaceDetector, yunetID)) // as when the file's bytes change
	r.describe.Kick()
	running := r.describe.running()
	must(t, r.describe.fill(tctx, running))
	batch := modelBatch{role: running[len(running)-2], kind: c.JobDescribe}
	jobs, err := r.lib.Take(tctx, describeJobs, describeTake)
	must(t, err)
	batch.jobs = jobs
	if batch.role.Detector == nil || len(jobs) != 1 {
		t.Fatalf("the detector's batch: role %s, %d jobs", batch.role.Name, len(jobs))
	}
	must(t, r.describe.batch(tctx, batch))
	if rows := r.evidenceOf(t, f, sfaceID); len(rows) != 0 {
		t.Errorf("the recogniser's rows after the faces were found again: %+v", rows)
	}
	if vecs, _ := r.vecs.GetVectors(tctx, sfaceID, []c.FileID{f}); len(vecs[f]) != 0 {
		t.Errorf("the old faces' vectors stayed: %d", len(vecs[f]))
	}
	r.drain(t)
	r.checkFaceRows(t, f, len(r.facesIn(t, f)))
}

func TestANewRecogniserReadsTheFacesBeforeItTakesTheRole(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 6, 6)
	r.person(t, "Mira Hoshi")
	r.drain(t)
	r.infos[auraID] = recogniserInfo(auraID)
	must(t, r.lib.PutModel(tctx, c.InstalledModel{ID: auraID, Role: c.RoleRecogniserFace, Manifest: json.RawMessage(`{}`), State: c.ModelReady}))
	must(t, r.lib.SetPending(tctx, c.RoleRecogniserFace, auraID))
	must(t, r.roles.Rebuild(tctx))
	r.describe.endSwitches(tctx, r.describe.running())
	if active, pending := r.slot(t, c.RoleRecogniserFace); active != sfaceID || pending != auraID {
		t.Fatalf("the switch ended before the faces were read: active %q, pending %q", active, pending)
	}
	r.drain(t)
	r.describe.endSwitches(tctx, r.describe.running())
	if active, pending := r.slot(t, c.RoleRecogniserFace); active != auraID || pending != "" {
		t.Fatalf("the switch did not end: active %q, pending %q", active, pending)
	}
	old, err := r.vecs.CountVectors(tctx, sfaceID)
	must(t, err)
	now, err := r.vecs.CountVectors(tctx, auraID)
	must(t, err)
	if now != old || now == 0 {
		t.Errorf("the new recogniser has %d vectors, the old had %d", now, old)
	}
}

func TestTheRepairComparesTheFaceModelsMarkers(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 6, 6)
	r.person(t, "Mira Hoshi")
	r.drain(t)
	lost, kept := r.files[0], r.files[1]
	for _, f := range r.files[1:] { // one with a face, so the recogniser has markers of it
		if len(r.facesIn(t, f)) > 0 {
			kept = f
		}
	}
	must(t, r.vecs.DeleteFileVectors(tctx, []c.FileID{lost})) // vectors.db lost a picture
	must(t, thumbwork.NewVectorRepair(r.lib, r.vecs, nil).Run(tctx))
	if rows := r.evidenceOf(t, lost, yunetID); len(rows) != 0 {
		t.Errorf("the marker of a picture vectors.db does not have was kept: %+v", rows)
	}
	must(t, r.lib.DeleteEvidence(tctx, kept, c.ProducerFaceDetector, yunetID)) // library.db lost a marker
	must(t, r.lib.DeleteEvidence(tctx, kept, c.ProducerFaceRecogniser, sfaceID))
	must(t, thumbwork.NewVectorRepair(r.lib, r.vecs, nil).Run(tctx))
	det := r.evidenceOf(t, kept, yunetID)
	if len(det) != 1 || det[0].Producer != c.ProducerFaceDetector || det[0].Kind != c.EvidenceEmbedding {
		t.Errorf("the marker of a picture looked at was not written again: %+v", det)
	}
	for _, e := range r.evidenceOf(t, kept, sfaceID) {
		if e.Producer != c.ProducerFaceRecogniser || e.View.Kind != c.ViewFace {
			t.Errorf("a face vector's marker written again: %+v", e)
		}
	}
	if n := len(r.evidenceOf(t, kept, sfaceID)); n != len(r.facesIn(t, kept)) {
		t.Errorf("%d markers of the recogniser written again for %d faces", n, len(r.facesIn(t, kept)))
	}
	r.describe.Kick()
	r.drain(t)
	if got := r.looked(t); !slices.Contains(got, lost) {
		t.Errorf("the picture vectors.db lost was not looked at again: %v", got)
	}
}

// lineOfModel is the Queue's line of a model.
func lineOfModel(t *testing.T, r *modelRig, model string) api.JobStatus {
	t.Helper()
	lines, err := r.describe.Lines(tctx)
	must(t, err)
	for _, l := range lines {
		if l.Model == model {
			return l
		}
	}
	t.Fatalf("no line of %s", model)
	return api.JobStatus{}
}

// While no tag asks, a recogniser chosen takes the role at once when the
// one in it made no vector; else it stays pending, its line waiting for a
// tag, until one asks and it has read the faces (ADR 0065 §5).
func TestARecogniserChosenWhileNoTagAsks(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 6, 6)
	choose := func(id string) {
		t.Helper()
		r.infos[id] = recogniserInfo(id)
		must(t, r.lib.PutModel(tctx, c.InstalledModel{ID: id, Role: c.RoleRecogniserFace, Manifest: json.RawMessage(`{}`), State: c.ModelReady}))
		must(t, r.lib.SetPending(tctx, c.RoleRecogniserFace, id))
		must(t, r.roles.Rebuild(tctx))
		r.describe.endIdleSwitch(tctx)
	}
	choose(auraID)
	if active, pending := r.slot(t, c.RoleRecogniserFace); active != auraID || pending != "" {
		t.Fatalf("nothing to make again: active %q, pending %q, want the new one in the role at once", active, pending)
	}
	tag := r.person(t, "Mira Hoshi")
	r.drain(t)
	if n, _ := r.vecs.CountVectors(tctx, auraID); n == 0 {
		t.Fatal("the recogniser in the role read no face")
	}
	must(t, r.lib.SetTagByFace(tctx, 0, tag, false))
	choose(sfaceID)
	if active, pending := r.slot(t, c.RoleRecogniserFace); active != auraID || pending != sfaceID {
		t.Fatalf("with vectors to make again and no tag asking: active %q, pending %q, want it pending", active, pending)
	}
	if l := lineOfModel(t, r, sfaceID); l.State != api.JobIdle || l.Reason != api.JobWaitFaceTag {
		t.Errorf("the pending recogniser's line: %+v, want it waiting for a tag", l)
	}
	must(t, r.lib.SetTagByFace(tctx, 0, tag, true))
	r.describe.Kick()
	r.describe.endIdleSwitch(tctx)
	if _, pending := r.slot(t, c.RoleRecogniserFace); pending != sfaceID {
		t.Fatal("the switch ended before the faces were read")
	}
	r.drain(t)
	r.describe.endSwitches(tctx, r.describe.running())
	if active, pending := r.slot(t, c.RoleRecogniserFace); active != sfaceID || pending != "" {
		t.Errorf("once a tag asked and the faces were read: active %q, pending %q", active, pending)
	}
}
