package models

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/faces"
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
// run. Public photos only, never the owner's.

const (
	gatePeople = 30 // people read, those with the most photos first by name
	gateEach   = 8  // photos of each
	gateKnown  = 5  // of them the examples; the rest are looked for
)

func yunetEntry(dir string) Entry {
	return Entry{
		Info: c.ModelInfo{
			ID: "yunet-2023mar", Name: "YuNet", Producer: c.ProducerFaceDetector,
			FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage}, Licence: c.Licence{SPDX: "MIT"},
		},
		Load: c.LoadModelParams{
			Model: "yunet-2023mar", Family: familyDetector, Dir: filepath.Join(dir, "yunet"),
			Inputs: []c.InputKind{c.InputImage}, ImageFile: "face_detection_yunet_2023mar.onnx",
			Preprocess: map[c.InputKind]c.Preprocess{c.InputImage: {
				Size: 640, Resize: "pad", PadRGB: []int{0, 0, 0}, Scale: 1, Std: [3]float32{1, 1, 1}, BGR: true,
			}},
		},
		Faces: FaceSpec{Strides: []int{8, 16, 32}, Cls: "cls_", Obj: "obj_", Box: "bbox_", Points: "kps_", Least: 0.6, Overlap: 0.3},
	}
}

// arcfaceTemplate is where the ArcFace family wants the five points, 112 px.
var arcfaceTemplate = [][2]float64{{38.2946, 51.6963}, {73.5318, 51.5014}, {56.0252, 71.7366}, {41.5493, 92.3655}, {70.7299, 92.2041}}

func recogniserEntry(dir, id, folder, file string, dim int, pre c.Preprocess) Entry {
	return Entry{
		Info: c.ModelInfo{
			ID: id, Name: id, Producer: c.ProducerFaceRecogniser, Dim: dim,
			FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage}, Licence: c.Licence{SPDX: "Apache-2.0"},
		},
		Load: c.LoadModelParams{
			Model: id, Family: familyRecogniser, Dir: filepath.Join(dir, folder), Inputs: []c.InputKind{c.InputImage},
			ImageFile: file, Dim: dim, Preprocess: map[c.InputKind]c.Preprocess{c.InputImage: pre},
		},
		Faces: FaceSpec{Template: arcfaceTemplate},
	}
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
	got, err := s.LoadRuntime(ctxFor(t), c.LoadRuntimeParams{Dir: runtime})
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
	dir := os.Getenv("REFLIB_TEST_FACES")
	if dir == "" {
		t.Skip("REFLIB_TEST_FACES is not set")
	}
	s, device := gateSupervisor(t)
	people := gatePhotos(t, dir)
	yunet := yunetEntry(dir)
	yunet.Load.Device = device
	found, missed := gateDetect(t, NewWorkerFaceDetector(yunet, s), people)
	t.Logf("%d people, %d photos each; no face that counts in %d photos", len(people), gateEach, missed)
	sface := recogniserEntry(dir, "sface-2021dec", "sface", "face_recognition_sface_2021dec.onnx", 128,
		c.Preprocess{Size: 112, Resize: "squash", Scale: 1, Std: [3]float32{1, 1, 1}})
	aura := recogniserEntry(dir, "auraface-v1", "auraface", "glintr100.onnx", 512,
		c.Preprocess{Size: 112, Resize: "squash", Mean: [3]float32{0.5, 0.5, 0.5}, Std: [3]float32{0.5, 0.5, 0.5}})
	for _, e := range []Entry{sface, aura} {
		if _, err := os.Stat(filepath.Join(e.Load.Dir, e.Load.ImageFile)); err != nil {
			t.Logf("%s: not there, left out", e.Info.ID)
			continue
		}
		e.Load.Device = device
		gateReport(t, e.Info.ID, gateEmbed(t, NewWorkerFaceRecogniser(e, s), found))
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
		res, err := d.Detect(ctxFor(t), in)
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
		res, err := r.Embed(ctxFor(t), row)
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
// and everyone else's.
func gateReport(t *testing.T, id string, vecs [][][]float32) {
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
	share := func(v []float64, above bool, cut float64) float64 {
		n := 0
		for _, x := range v {
			if (x >= cut) == above {
				n++
			}
		}
		return float64(n) / float64(len(v))
	}
	best, bestAt := 0.0, 0.0
	for cut := -0.2; cut <= 0.9; cut += 0.01 {
		if got := share(same, true, cut) + share(other, false, cut); got > best {
			best, bestAt = got, cut
		}
	}
	return fmt.Sprintf("cut %.2f: same found %.1f%%, different refused %.2f%%", bestAt, 100*share(same, true, bestAt), 100*share(other, false, bestAt))
}
