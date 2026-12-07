package models

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/models/modeltest"
)

// The face models' known-answer check and conformance tests against the
// real worker and the real models, with REFLIB_TEST_FACES and
// REFLIB_TEST_RUNTIME set as for the gate (real_faces_test.go). With
// REFLIB_WRITE_FACE_REFS=1 too, the references in
// testdata/known-answer/faces/expected.json are written again from what
// the models give.

var faceModels = []string{"yunet-2023mar", "sface-2021dec", "auraface-v1"}

func facesFolder(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("REFLIB_TEST_FACES")
	if dir == "" {
		t.Skip("REFLIB_TEST_FACES is not set")
	}
	return dir
}

func TestTheRealFaceModelsGiveTheKnownAnswers(t *testing.T) {
	dir := facesFolder(t)
	s, device := gateSupervisor(t)
	for _, id := range faceModels {
		e, run, ok := gateEntry(t, dir, id, device)
		if !ok {
			t.Logf("%s: not there, left out", id)
			continue
		}
		detail, err := runCheck(ctxFor(t), s, e, run, run.Load.Dir, t.TempDir())
		if err != nil || detail != "" {
			t.Errorf("%s: %q %v", id, detail, err)
		}
	}
}

func TestTheRealFaceDetectorConforms(t *testing.T) {
	dir := facesFolder(t)
	s, device := gateSupervisor(t)
	_, run, ok := gateEntry(t, dir, "yunet-2023mar", device)
	if !ok {
		t.Skip("the detector's file is not there")
	}
	modeltest.RunFaceDetector(t, func() c.FaceDetector { return NewWorkerFaceDetector(run, s) })
}

func TestTheRealFaceRecognisersConform(t *testing.T) {
	dir := facesFolder(t)
	s, device := gateSupervisor(t)
	for _, id := range faceModels[1:] {
		_, run, ok := gateEntry(t, dir, id, device)
		if !ok {
			continue
		}
		t.Run(id, func(t *testing.T) {
			modeltest.RunFaceRecogniser(t, func() c.FaceRecogniser { return NewWorkerFaceRecogniser(run, s) })
		})
	}
}

// round6 keeps six decimals: more than a check by overlap or cosine reads.
func round6(v float64) float64 { return math.Round(v*1e6) / 1e6 }

func knownOf(f c.Face) knownFace {
	k := knownFace{X: round6(f.X), Y: round6(f.Y), W: round6(f.W), H: round6(f.H), Score: round6(f.Score)}
	for _, p := range f.Points {
		k.Points = append(k.Points, [2]float64{round6(p.X), round6(p.Y)})
	}
	return k
}

func TestWriteTheFaceReferences(t *testing.T) {
	dir := facesFolder(t)
	if os.Getenv("REFLIB_WRITE_FACE_REFS") == "" {
		t.Skip("REFLIB_WRITE_FACE_REFS is not set")
	}
	s, device := gateSupervisor(t)
	fc, err := writeFaceCheck(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e, run, _ := gateEntry(t, dir, faceModels[0], device)
	res, err := NewWorkerFaceDetector(run, s).Detect(ctxFor(t), imageInputs([]knownImage{fc.portrait, fc.empty}))
	if err != nil || res[0].Err != nil || len(res[0].Faces) != 1 || len(res[1].Faces) != 0 {
		t.Fatalf("the detector: %v, %+v", err, res)
	}
	out := map[string]any{}
	file := filepath.Join("testdata", "known-answer", "faces", "expected.json")
	old, _ := os.ReadFile(file)
	_ = json.Unmarshal(old, &out)
	face := knownOf(res[0].Faces[0])
	pic := fc.known.Picture
	pic.Width, pic.Height = res[0].Width, res[0].Height
	out["picture"], out["face"] = pic, face
	out["detectors"] = map[string][]knownFace{e.Check.Ref: {face}}
	vecs := map[string]any{}
	for _, id := range faceModels[1:] {
		e, run, ok := gateEntry(t, dir, id, device)
		if !ok {
			t.Fatalf("%s is not there", id)
		}
		got, err := NewWorkerFaceRecogniser(run, s).Embed(ctxFor(t), []c.FaceInput{{
			ImagePath: fc.portrait.path, Width: pic.Width, Height: pic.Height, Face: face.face(),
		}})
		if err != nil || got[0].Err != nil {
			t.Fatal(id, err, got)
		}
		vec := make([]float64, len(got[0].Vector))
		for i, v := range got[0].Vector {
			vec[i] = round6(float64(v))
		}
		vecs[e.Check.Ref] = map[string]any{"embedding_l2": vec}
	}
	out["recognisers"] = vecs
	data, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
