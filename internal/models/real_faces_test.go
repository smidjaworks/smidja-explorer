package models

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/faces"
	"reflib/internal/models/modeltest"
	"reflib/internal/testkit"
	"reflib/internal/worker"
)

// The gate of ADR 0065 §9 against the real worker and the real face
// models, only with REFLIB_TEST_FACES set to a folder holding
//
//	yunet\face_detection_yunet_2023mar.onnx
//	sface\face_recognition_sface_2021dec.onnx
//	auraface\glintr100.onnx            (optional)
//	photos\<person>\*.jpg              (several people, several photos each)
//
// and REFLIB_TEST_RUNTIME to a folder with onnxruntime.dll (the GPU pack,
// or the CPU build in worker\deps). It reports how far apart the faces of
// one person and of two people are; it fails only when a model does not
// run. Public photos only, never the owner's. The models are the built-in
// catalogue's entries, so the gate measures what the app would run.

const (
	gatePeople = 30 // people read, those with the most photos first by name
	gateEach   = 8  // photos of each
	gateKnown  = 5  // of them the examples; the rest are looked for
)

// The face models' folders under REFLIB_TEST_FACES, by the catalogue's ID.
var gateFolders = map[string]string{"yunet-2023mar": "yunet", "sface-2021dec": "sface", "auraface-v1": "auraface"}

// gateEntry is a face model as the built-in catalogue has it, its files
// in its folder under dir, loaded on device; ok is false when the files
// are not there.
func gateEntry(t *testing.T, dir, id, device string) (CatalogueEntry, Entry, bool) {
	t.Helper()
	cat, err := BuiltIn()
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
	exe, err := filepath.Abs(filepath.Join("..", "..", "bin", worker.ExeName))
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

// gatePhotos are the photos of the people with at least gateEach, by name.
func gatePhotos(t *testing.T, dir string) [][]string {
	t.Helper()
	people, err := os.ReadDir(filepath.Join(dir, "photos"))
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, p := range people {
		files, _ := filepath.Glob(filepath.Join(dir, "photos", p.Name(), "*.jpg"))
		sort.Strings(files)
		if len(files) >= gateEach && len(out) < gatePeople {
			out = append(out, files[:gateEach])
		}
	}
	if len(out) < 2 {
		t.Skip("fewer than two people with enough photos")
	}
	return out
}

// gateFace is the face of a photo nearest its middle, as a recogniser's
// input; ok is false when none counts.
func gateFace(r c.FacesResult, path string) (c.FaceInput, bool) {
	list := faces.Counting(r.Faces, r.Width, r.Height, faces.Limits{Score: 0.6, Side: 40, Largest: 20})
	best, at := 2.0, -1
	for i, f := range list {
		dx, dy := f.X+f.W/2-0.5, f.Y+f.H/2-0.5
		if d := dx*dx + dy*dy; d < best {
			best, at = d, i
		}
	}
	if at < 0 {
		return c.FaceInput{}, false
	}
	return c.FaceInput{ImagePath: path, Width: r.Width, Height: r.Height, Face: list[at]}, true
}

func TestTheGateOfTheFaceModels(t *testing.T) {
	t.Parallel()
	dir := os.Getenv("REFLIB_TEST_FACES")
	if dir == "" {
		t.Skip("REFLIB_TEST_FACES is not set")
	}
	s, device := gateSupervisor(t)
	people := gatePhotos(t, dir)
	_, yunet, ok := gateEntry(t, dir, "yunet-2023mar", device)
	if !ok {
		t.Fatal("the detector's file is not there")
	}
	found, missed := gateDetect(t, NewWorkerFaceDetector(yunet, s), people)
	t.Logf("%d people, %d photos each; no face that counts in %d photos", len(people), gateEach, missed)
	for _, id := range []string{"sface-2021dec", "auraface-v1"} {
		entry, e, ok := gateEntry(t, dir, id, device)
		if !ok {
			t.Logf("%s: not there, left out", id)
			continue
		}
		gateReport(t, id, entry.Faces.Match.Half, gateEmbed(t, NewWorkerFaceRecogniser(e, s), found))
	}
}

// gateDetect finds each photo's face; a photo without one is an empty
// input, and counted.
func gateDetect(t *testing.T, d c.FaceDetector, people [][]string) (found [][]c.FaceInput, missed int) {
	t.Helper()
	for _, photos := range people {
		in := make([]c.Input, len(photos))
		for i, p := range photos {
			in[i] = c.Input{View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: p}}
		}
		res, err := d.Detect(testkit.CtxWithin(t, 30*time.Second), in)
		if err != nil {
			t.Fatal(err)
		}
		var row []c.FaceInput
		for i, r := range res {
			if r.Err != nil {
				t.Fatalf("%s: %v", photos[i], r.Err)
			}
			if f, ok := gateFace(r, photos[i]); ok {
				row = append(row, f)
			} else {
				missed++
			}
		}
		found = append(found, row)
	}
	return found, missed
}

// gateEmbed reads every face found, by person.
func gateEmbed(t *testing.T, r c.FaceRecogniser, found [][]c.FaceInput) [][][]float32 {
	t.Helper()
	var out [][][]float32
	for _, row := range found {
		res, err := r.Embed(testkit.CtxWithin(t, 30*time.Second), row)
		if err != nil {
			t.Fatal(err)
		}
		var vecs [][]float32
		for _, e := range res {
			if e.Err != nil {
				t.Fatalf("%s: %v", r.Info().ID, e.Err)
			}
			vecs = append(vecs, e.Vector)
		}
		out = append(out, vecs)
	}
	return out
}

func dot(a, b []float32) float64 {
	var s float64
	for i := range a {
		s += float64(a[i]) * float64(b[i])
	}
	return s
}

// gateReport logs how the cosines of one person's faces and of two
// people's lie, pair by pair, and for the use the app makes of them: the
// mean of gateKnown faces of a person against that person's other faces
// and everyone else's, also at half, the cosine the entry's match takes
// for as likely the person as not (ADR 0065 §7).
func gateReport(t *testing.T, id string, half float64, vecs [][][]float32) {
	t.Helper()
	var same, other, ruleSame, ruleOther []float64
	for p, mine := range vecs {
		for i := range mine {
			for j := i + 1; j < len(mine); j++ {
				same = append(same, dot(mine[i], mine[j]))
			}
			for q := p + 1; q < len(vecs); q++ {
				for _, theirs := range vecs[q] {
					other = append(other, dot(mine[i], theirs))
				}
			}
		}
		if len(mine) <= gateKnown {
			continue
		}
		centre := meanUnit(mine[:gateKnown])
		for _, v := range mine[gateKnown:] {
			ruleSame = append(ruleSame, dot(centre, v))
		}
		for q, theirs := range vecs {
			if q != p {
				for _, v := range theirs {
					ruleOther = append(ruleOther, dot(centre, v))
				}
			}
		}
	}
	t.Logf("%s pairs: same %s | different %s | %s", id, spread(same), spread(other), bestCut(same, other))
	t.Logf("%s rule of %d: same %s | different %s | %s", id, gateKnown, spread(ruleSame), spread(ruleOther), bestCut(ruleSame, ruleOther))
	t.Logf("%s rule of %d at the entry's half: %s", id, gateKnown, cutAt(ruleSame, ruleOther, half))
}

// meanUnit is the mean of vectors, of unit length.
func meanUnit(vecs [][]float32) []float32 {
	sum := make([]float32, len(vecs[0]))
	for _, v := range vecs {
		for i, x := range v {
			sum[i] += x
		}
	}
	n := float32(0)
	for _, x := range sum {
		n += x * x
	}
	if n > 0 {
		k := float32(1 / sqrt(float64(n)))
		for i := range sum {
			sum[i] *= k
		}
	}
	return sum
}

func sqrt(x float64) float64 {
	z := x
	for range 40 {
		if z == 0 {
			return 0
		}
		z = (z + x/z) / 2
	}
	return z
}

// spread is a list's count and its 5th, 50th and 95th hundredths.
func spread(v []float64) string {
	if len(v) == 0 {
		return "none"
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	at := func(q float64) float64 { return s[int(q*float64(len(s)-1))] }
	return fmt.Sprintf("n=%d p5=%.3f p50=%.3f p95=%.3f", len(s), at(0.05), at(0.5), at(0.95))
}

// bestCut is the cosine that tells same from different best, with the
// share of each it gets right there.
func bestCut(same, other []float64) string {
	if len(same) == 0 || len(other) == 0 {
		return "no cut"
	}
	best, bestAt := 0.0, 0.0
	for cut := -0.2; cut <= 0.9; cut += 0.01 {
		if got := shareOf(same, true, cut) + shareOf(other, false, cut); got > best {
			best, bestAt = got, cut
		}
	}
	return cutAt(same, other, bestAt)
}

// shareOf is the share of the values on a side of the cut.
func shareOf(v []float64, above bool, cut float64) float64 {
	n := 0
	for _, x := range v {
		if (x >= cut) == above {
			n++
		}
	}
	return float64(n) / float64(len(v))
}

// cutAt says how much of each a cut gets right.
func cutAt(same, other []float64, cut float64) string {
	return fmt.Sprintf("cut %.2f: same found %.1f%%, different refused %.2f%%", cut, 100*shareOf(same, true, cut), 100*shareOf(other, false, cut))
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

func TestTheRealFaceDetectorConforms(t *testing.T) {
	t.Parallel()
	dir := facesFolder(t)
	s, device := gateSupervisor(t)
	_, run, ok := gateEntry(t, dir, "yunet-2023mar", device)
	if !ok {
		t.Skip("the detector's file is not there")
	}
	modeltest.RunFaceDetector(t, func() c.FaceDetector { return NewWorkerFaceDetector(run, s) })
}

func TestTheRealFaceRecognisersConform(t *testing.T) {
	t.Parallel()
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
