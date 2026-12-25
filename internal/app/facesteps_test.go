package app

import (
	"testing"
	"time"

	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/app/setting"

	c "reflib/internal/contracts"
)

// The face models' steps (ADR 0074 §4) on the match's rig: its photos'
// faces and vectors stored, with the two models' markers.

func newFaceStepsRig(t *testing.T) (*faceMatchRig, *FaceSteps, *int) {
	t.Helper()
	r := newFaceMatchRig(t)
	at := time.Unix(1, 0)
	var rows []c.Evidence
	for _, f := range r.photos {
		rows = append(rows, thumbwork.LookMarker(f, faceDetector, 1, at),
			thumbwork.VectorMarker(f, c.ViewRef{Kind: c.ViewFace, Index: 1}, faceRecogniser, at))
	}
	must(t, r.lib.PutEvidence(r.ctx, rows))
	s := NewFaceSteps(r.lib, r.vecs)
	dropped := 0
	s.Dropped = func() { dropped++ }
	return r, s, &dropped
}

var (
	stepsDetector   = faceModel{faceDetector, c.ProducerFaceDetector, "whole/1|score/1(0.6)"}
	stepsRecogniser = faceModel{faceRecogniser, c.ProducerFaceRecogniser, "aligned/1|"}
)

// marked counts the files with a marker of the model.
func (r *faceMatchRig) marked(t *testing.T, m faceModel) int {
	t.Helper()
	files, err := r.lib.EvidenceFiles(r.ctx, m.producer, m.id, 10_000)
	must(t, err)
	return len(files)
}

func TestWorkMadeBeforeTheStepsWereNamedIsMadeAgain(t *testing.T) {
	t.Parallel()
	r, s, dropped := newFaceStepsRig(t)
	must(t, s.dropOutdated(r.ctx, []faceModel{stepsDetector}, []faceModel{stepsRecogniser}))
	if *dropped != 1 || r.marked(t, stepsDetector) != 0 || r.marked(t, stepsRecogniser) != 0 {
		t.Fatalf("dropped %d, markers %d and %d", *dropped, r.marked(t, stepsDetector), r.marked(t, stepsRecogniser))
	}
	faces, err := r.vecs.Faces(r.ctx, faceDetector, r.photos)
	must(t, err)
	if len(faces) != 0 {
		t.Fatalf("%d pictures keep their faces", len(faces))
	}
	stored, err := setting.Read[string](r.ctx, r.lib, settingFaceSteps+faceDetector)
	must(t, err)
	if stored != stepsDetector.steps {
		t.Fatalf("noted %q", stored)
	}
}

func TestTheSameStepsKeepTheWork(t *testing.T) {
	t.Parallel()
	r, s, dropped := newFaceStepsRig(t)
	must(t, setting.Write(r.ctx, r.lib, settingFaceSteps+faceDetector, stepsDetector.steps))
	must(t, setting.Write(r.ctx, r.lib, settingFaceSteps+faceRecogniser, stepsRecogniser.steps))
	must(t, s.dropOutdated(r.ctx, []faceModel{stepsDetector}, []faceModel{stepsRecogniser}))
	if *dropped != 0 || r.marked(t, stepsDetector) != photoCount || r.marked(t, stepsRecogniser) != photoCount {
		t.Fatalf("dropped %d, markers %d and %d", *dropped, r.marked(t, stepsDetector), r.marked(t, stepsRecogniser))
	}
}

func TestARecognisersNewStepsMakeOnlyItsWorkAgain(t *testing.T) {
	t.Parallel()
	r, s, dropped := newFaceStepsRig(t)
	must(t, setting.Write(r.ctx, r.lib, settingFaceSteps+faceDetector, stepsDetector.steps))
	must(t, setting.Write(r.ctx, r.lib, settingFaceSteps+faceRecogniser, stepsRecogniser.steps))
	mirrored := stepsRecogniser
	mirrored.steps = "aligned/1+mirrored/1|"
	must(t, s.dropOutdated(r.ctx, []faceModel{stepsDetector}, []faceModel{mirrored}))
	if *dropped != 1 || r.marked(t, stepsDetector) != photoCount || r.marked(t, stepsRecogniser) != 0 {
		t.Fatalf("dropped %d, markers %d and %d", *dropped, r.marked(t, stepsDetector), r.marked(t, stepsRecogniser))
	}
	vecs, err := r.vecs.GetVectors(r.ctx, faceRecogniser, r.photos)
	must(t, err)
	if len(vecs) != 0 {
		t.Fatalf("%d pictures keep their face vectors", len(vecs))
	}
}

func TestAModelWithNothingMadeOnlyNotesItsSteps(t *testing.T) {
	t.Parallel()
	r, s, dropped := newFaceStepsRig(t)
	fresh := faceModel{"yunet-new", c.ProducerFaceDetector, "whole/1|score/1(0.8)"}
	must(t, s.dropOutdated(r.ctx, []faceModel{fresh}, nil))
	stored, err := setting.Read[string](r.ctx, r.lib, settingFaceSteps+fresh.id)
	must(t, err)
	if *dropped != 0 || stored != fresh.steps {
		t.Fatalf("dropped %d, noted %q", *dropped, stored)
	}
}
