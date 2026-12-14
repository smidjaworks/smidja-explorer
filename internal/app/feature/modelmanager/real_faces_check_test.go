package modelmanager

import (
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/testkit"
	"reflib/internal/worker"
)

// The face models' known-answer check against the real worker and the
// real models, with REFLIB_TEST_FACES and REFLIB_TEST_RUNTIME set as for
// the gate (internal/models' real_faces_test.go, where the conformance
// tests of the face runners are). With REFLIB_WRITE_FACE_REFS=1 too, the
// references in internal/models/testdata/known-answer/faces/expected.json
// are written again from what the models give. The helpers at the end are
// copies of internal/models' real_faces_test.go's.

func TestTheRealFaceModelsGiveTheKnownAnswers(t *testing.T) {
	t.Parallel()
	dir := facesFolder(t)
	s, device := gateSupervisor(t)
	for _, id := range faceModels {
		e, run, ok := gateEntry(t, dir, id, device)
		if !ok {
			t.Logf("%s: not there, left out", id)
			continue
		}
		detail, err := runCheck(testkit.CtxWithin(t, 30*time.Second), s, e, run, run.Load.Dir, t.TempDir())
		if err != nil || detail != "" {
			t.Errorf("%s: %q %v", id, detail, err)
		}
	}
}

// round6 keeps six decimals: more than a check by overlap or cosine reads.
func round6(v float64) float64 { return math.Round(v*1e6) / 1e6 }

func knownOf(f c.Face) models.KnownFace {
	k := models.KnownFace{X: round6(f.X), Y: round6(f.Y), W: round6(f.W), H: round6(f.H), Score: round6(f.Score)}
	for _, p := range f.Points {
		k.Points = append(k.Points, [2]float64{round6(p.X), round6(p.Y)})
	}
	return k
}

func TestWriteTheFaceReferences(t *testing.T) {
	t.Parallel()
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
	res, err := models.NewWorkerFaceDetector(run, s).Detect(testkit.CtxWithin(t, 30*time.Second), imageInputs([]knownImage{fc.portrait, fc.empty}))
	if err != nil || res[0].Err != nil || len(res[0].Faces) != 1 || len(res[1].Faces) != 0 {
		t.Fatalf("the detector: %v, %+v", err, res)
	}
	out := map[string]any{}
	file := filepath.Join("..", "..", "..", "models", "testdata", "known-answer", "faces", "expected.json")
	old, _ := os.ReadFile(file)
	_ = json.Unmarshal(old, &out)
	face := knownOf(res[0].Faces[0])
	pic := fc.known.Picture
	pic.Width, pic.Height = res[0].Width, res[0].Height
	out["picture"], out["face"] = pic, face
	out["detectors"] = map[string][]models.KnownFace{e.Check.Ref: {face}}
	vecs := map[string]any{}
	for _, id := range faceModels[1:] {
		e, run, ok := gateEntry(t, dir, id, device)
		if !ok {
			t.Fatalf("%s is not there", id)
		}
		got, err := models.NewWorkerFaceRecogniser(run, s).Embed(testkit.CtxWithin(t, 30*time.Second), []c.FaceInput{{
			ImagePath: fc.portrait.path, Width: pic.Width, Height: pic.Height, Face: face.Face(),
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

// The face models' folders under REFLIB_TEST_FACES, by the catalogue's ID.
var gateFolders = map[string]string{"yunet-2023mar": "yunet", "sface-2021dec": "sface", "auraface-v1": "auraface"}

// gateEntry is a face model as the built-in catalogue has it, its files
// in its folder under dir, loaded on device; ok is false when the files
// are not there.
func gateEntry(t *testing.T, dir, id, device string) (models.CatalogueEntry, models.Entry, bool) {
	t.Helper()
	cat, err := models.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	e, ok := cat.Entry(id)
	if !ok || !e.Supported() {
		t.Fatalf("the catalogue does not offer %s", id)
	}
	run := e.Runner(filepath.Join(dir, gateFolders[id]), nil)
	run.Load.Device = device
	_, err = os.Stat(filepath.Join(run.Load.Dir, run.Load.ImageFile))
	return e, run, err == nil
}

// gateSupervisor runs the built worker with REFLIB_TEST_RUNTIME loaded,
// and says the device its models load on: the card, or the processor
// when the runtime has no CUDA.
func gateSupervisor(t *testing.T) (*worker.Supervisor, string) {
	t.Helper()
	exe, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "bin", worker.ExeName))
	if err != nil {
		t.Fatal(err)
	}
	runtime := os.Getenv("REFLIB_TEST_RUNTIME")
	if _, err := os.Stat(exe); err != nil || runtime == "" {
		t.Skip("the worker is not built, or REFLIB_TEST_RUNTIME is not set")
	}
	s := worker.NewSupervisor(exe, io.Discard, nil)
	go s.Run()
	t.Cleanup(s.Stop)
	got, err := s.LoadRuntime(testkit.CtxWithin(t, 30*time.Second), c.LoadRuntimeParams{Dir: runtime})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("runtime %s, %v", got.OrtVersion, got.Providers)
	if len(got.Providers) > 0 && got.Providers[0] == "cuda" {
		return s, "cuda"
	}
	return s, "cpu"
}

var faceModels = []string{"yunet-2023mar", "sface-2021dec", "auraface-v1"}

func facesFolder(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("REFLIB_TEST_FACES")
	if dir == "" {
		t.Skip("REFLIB_TEST_FACES is not set")
	}
	return dir
}
