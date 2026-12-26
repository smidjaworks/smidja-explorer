package models

import (
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/draw"

	"reflib/internal/classify"
	c "reflib/internal/contracts"
	"reflib/internal/faces"
	"reflib/internal/faces/facebench"
	"reflib/internal/testkit"
	"reflib/internal/worker"
)

// The benchmark of the face pipeline (ADR 0074 §5) against the real
// worker and models, only with REFLIB_TEST_FACES set as for the gate
// (real_faces_test.go) and, beside it,
//
//	wider\WIDER_val\images\...                       WIDER FACE's validation photos
//	wider\wider_face_split\wider_face_val_bbx_gt.txt their boxes
//
// Each variant of the pipeline is a change to the built-in entries. The
// photos are read as they are and, as a large photo, made four times wider
// and taller once into wider-x4 beside them, the boxes with them: a face
// of 10 pixels there is one of 40, what a large photo makes of a far face.
// It logs; it fails only when a model does not run. Public photos only,
// never the owner's.

const (
	benchPictures = 300 // WIDER FACE photos read, spread over the set
	benchLarge    = 100 // of them, made large
	benchUpscale  = 4
	benchPeople   = 40 // people of LFW with benchEach photos or more
	benchEach     = 20
	benchQueries  = 5 // each person's last photos, looked for
	benchSmall    = 0.4
)

// benchVariant is one way of running the pipeline: a change to the
// detector's and the recogniser's entries, and the match's centres.
type benchVariant struct {
	name       string
	detector   func(*FaceSpec)
	recogniser func(*FaceSpec)
	centres    classify.Centres
	noDetect   bool // the detector as the variant before: only the match is read
}

// steps are step specs read from JSON, for the variants.
func steps(t *testing.T, js string) []faces.StepSpec {
	t.Helper()
	var out []faces.StepSpec
	if err := json.Unmarshal([]byte(js), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// benchVariants are the pipelines compared, today's first.
func benchVariants(t *testing.T) []benchVariant {
	t.Helper()
	tiles := steps(t, `["whole", "tiles"]`)
	turns := steps(t, `["whole", "tiles", "turns"]`)
	return []benchVariant{
		{name: "today"},
		{name: "tiles", detector: func(s *FaceSpec) { s.Views = tiles }},
		{name: "tiles+turns", detector: func(s *FaceSpec) { s.Views = turns }},
		{name: "shape", detector: func(s *FaceSpec) { s.Filters = steps(t, `["score", "shape"]`) }},
		{name: "score.7", detector: func(s *FaceSpec) { s.Filters = steps(t, `[{"score": {"least": 0.7}}]`) }},
		{name: "score.8", detector: func(s *FaceSpec) { s.Filters = steps(t, `[{"score": {"least": 0.8}}]`) }},
		{name: "tiles+shape+.7", detector: func(s *FaceSpec) {
			s.Views, s.Filters = tiles, steps(t, `[{"score": {"least": 0.7}}, "shape"]`)
		}},
		{name: "tiles+.7", detector: func(s *FaceSpec) {
			s.Views, s.Filters = tiles, steps(t, `[{"score": {"least": 0.7}}]`)
		}},
		{name: "mirrored", noDetect: true, recogniser: func(s *FaceSpec) { s.Embed = steps(t, `["aligned", "mirrored"]`) }},
		{name: "centres", noDetect: true, centres: classify.Centres{From: 8, Most: 3, Least: 3, Apart: 0.4}},
		{
			name: "mirrored+centres", noDetect: true, recogniser: func(s *FaceSpec) { s.Embed = steps(t, `["aligned", "mirrored"]`) },
			centres: classify.Centres{From: 8, Most: 3, Least: 3, Apart: 0.4},
		},
	}
}

func TestTheFacePipelinesBenchmark(t *testing.T) {
	dir := facesFolder(t)
	if os.Getenv("REFLIB_TEST_FACEBENCH") == "" {
		t.Skip("REFLIB_TEST_FACEBENCH is not set: the benchmark runs only when asked")
	}
	s, device := gateSupervisor(t)
	pictures := benchWider(t, dir)
	large := benchMakeLarge(t, dir, pictures[:min(benchLarge, len(pictures))])
	people := benchPeopleOf(t, dir)
	small := benchMakeSmall(t, dir, people)
	only := os.Getenv("REFLIB_TEST_FACEBENCH")
	for _, v := range benchVariants(t) {
		if only != "all" && !strings.Contains(","+only+",", ","+v.name+",") {
			continue
		}
		det := benchDetector(t, dir, device, s, v)
		if !v.noDetect {
			benchDetect(t, v.name+" photos", det, filepath.Join(dir, "wider", "WIDER_val", "images"), pictures)
			benchDetect(t, v.name+" large ", det, filepath.Join(dir, "wider-x4"), large)
		}
		benchMatch(t, v, dir, device, s, det, people, small)
	}
}

// benchDetector is the detector of a variant.
func benchDetector(t *testing.T, dir, device string, s *worker.Supervisor, v benchVariant) c.FaceDetector {
	t.Helper()
	entry, _, ok := gateEntry(t, dir, "yunet-2023mar", device)
	if !ok {
		t.Fatal("the detector's file is not there")
	}
	if v.detector != nil {
		spec := *entry.Faces
		v.detector(&spec)
		entry.Faces = &spec
	}
	run := entry.Runner(filepath.Join(dir, gateFolders[entry.ID]), nil)
	run.Load.Device = device
	return NewWorkerFaceDetector(run, s)
}

// benchRecogniser is SFace as a variant has it, and its calibration:
// the scale, and how many examples it was measured with.
func benchRecogniser(t *testing.T, dir, device string, s *worker.Supervisor, v benchVariant) (c.FaceRecogniser, classify.Scale, int) {
	t.Helper()
	entry, _, ok := gateEntry(t, dir, "sface-2021dec", device)
	if !ok {
		t.Fatal("the recogniser's file is not there")
	}
	if v.recogniser != nil {
		spec := *entry.Faces
		v.recogniser(&spec)
		entry.Faces = &spec
	}
	run := entry.Runner(filepath.Join(dir, gateFolders[entry.ID]), nil)
	run.Load.Device = device
	m := entry.Faces.Match
	return NewWorkerFaceRecogniser(run, s), classify.Scale{Logit: m.Slope, Bias: -m.Slope * m.Half}, m.Examples
}

// benchWider are benchPictures of WIDER FACE's validation photos, spread
// over its events.
func benchWider(t *testing.T, dir string) []facebench.Picture {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "wider", "wider_face_split", "wider_face_val_bbx_gt.txt"))
	if err != nil {
		t.Skip("WIDER FACE is not there: ", err)
	}
	defer f.Close()
	all, err := facebench.ReadWider(f)
	if err != nil {
		t.Fatal(err)
	}
	step := max(1, len(all)/benchPictures)
	var out []facebench.Picture
	for i := 0; i < len(all) && len(out) < benchPictures; i += step {
		out = append(out, all[i])
	}
	return out
}

// benchMakeLarge writes each picture benchUpscale times larger into
// wider-x4 once, and gives the pictures with their boxes scaled.
func benchMakeLarge(t *testing.T, dir string, pictures []facebench.Picture) []facebench.Picture {
	t.Helper()
	out := make([]facebench.Picture, len(pictures))
	for i, p := range pictures {
		to := filepath.Join(dir, "wider-x4", filepath.FromSlash(p.Path))
		if _, err := os.Stat(to); err != nil {
			benchScaleFile(t, filepath.Join(dir, "wider", "WIDER_val", "images", filepath.FromSlash(p.Path)), to, benchUpscale)
		}
		large := facebench.Picture{Path: p.Path}
		for _, f := range p.Faces {
			large.Faces = append(large.Faces, facebench.Truth{Box: f.Scaled(benchUpscale), Invalid: f.Invalid})
		}
		out[i] = large
	}
	return out
}

// benchScaleFile writes the photo from, k times as wide and tall, to to.
func benchScaleFile(t *testing.T, from, to string, k float64) {
	t.Helper()
	f, err := os.Open(from)
	if err != nil {
		t.Fatal(err)
	}
	src, err := jpeg.Decode(f)
	_ = f.Close()
	if err != nil {
		t.Fatal(err)
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, int(float64(b.Dx())*k), int(float64(b.Dy())*k)))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(out, dst, &jpeg.Options{Quality: 92}); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

// benchDetect runs the detector over the pictures under root and logs
// the faces found by size and the false ones.
func benchDetect(t *testing.T, name string, d c.FaceDetector, root string, pictures []facebench.Picture) {
	t.Helper()
	tally := facebench.NewTally(40)
	start := time.Now()
	const batch = 16
	for i := 0; i < len(pictures); i += batch {
		part := pictures[i:min(i+batch, len(pictures))]
		in := make([]c.Input, len(part))
		for j, p := range part {
			in[j] = c.Input{View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: filepath.Join(root, filepath.FromSlash(p.Path))}}
		}
		res, err := d.Detect(testkit.CtxWithin(t, 30*time.Second), in)
		if err != nil {
			t.Fatal(err)
		}
		for j, r := range res {
			if r.Err != nil {
				t.Fatalf("%s: %v", part[j].Path, r.Err)
			}
			tally.Add(part[j].Faces, benchFound(r))
		}
	}
	each := time.Since(start) / time.Duration(max(1, len(pictures)))
	t.Logf("%s: %s | %v a picture", name, tally, each.Round(time.Millisecond))
}

// benchFound are a result's faces in the picture's pixels.
func benchFound(r c.FacesResult) []facebench.Found {
	w, h := float64(r.Width), float64(r.Height)
	out := make([]facebench.Found, len(r.Faces))
	for i, f := range r.Faces {
		out[i] = facebench.Found{Box: facebench.Box{X: f.X * w, Y: f.Y * h, W: f.W * w, H: f.H * h}, Score: f.Score}
	}
	return out
}

// benchPeopleOf are the photos of the people of LFW with benchEach or
// more, by name, benchEach of each.
func benchPeopleOf(t *testing.T, dir string) [][]string {
	t.Helper()
	people, err := os.ReadDir(filepath.Join(dir, "photos"))
	if err != nil {
		t.Skip("no photos of people: ", err)
	}
	var out [][]string
	for _, p := range people {
		files, _ := filepath.Glob(filepath.Join(dir, "photos", p.Name(), "*.jpg"))
		slices.Sort(files)
		if len(files) >= benchEach && len(out) < benchPeople {
			out = append(out, files[:benchEach])
		}
	}
	return out
}

// benchMatch reads each person's faces with the variant's recogniser and
// scores, for 5, 8 and 15 examples, every person's rule against their own
// last benchQueries photos and everyone else's, as they are and made
// small.
func benchMatch(t *testing.T, v benchVariant, dir, device string, s *worker.Supervisor, d c.FaceDetector, people, small [][]string) {
	t.Helper()
	r, scale, measuredWith := benchRecogniser(t, dir, device, s, v)
	found, _ := gateDetect(t, d, people)
	vecs := gateEmbed(t, r, found)
	foundSmall, missed := gateDetect(t, d, small)
	vecsSmall := gateEmbed(t, r, foundSmall)
	queries := make([][][]float32, len(vecs))
	for p, mine := range vecs {
		queries[p] = mine[max(0, len(mine)-benchQueries):]
	}
	for _, known := range []int{5, 8, 15} {
		f := classify.Fitting{Model: "bench", Scale: scale, Centres: v.centres, MeasuredWith: measuredWith}
		t.Logf("%s match from %d: %s", v.name, known, benchRules(t, f, vecs, queries, known))
		t.Logf("%s small from %d: %s (%d small photos without a face)", v.name, known, benchRules(t, f, vecs, vecsSmall, known), missed)
	}
}

// benchRules fits each person's rule on their first known faces and
// says how their own queries and everyone else's score.
func benchRules(t *testing.T, f classify.Fitting, vecs, queries [][][]float32, known int) string {
	t.Helper()
	var own, others []float64
	for p, mine := range vecs {
		if len(mine) < known+benchQueries {
			continue
		}
		f.Tag = c.TagID(p + 1)
		rule, ok, err := classify.FitFace(testkit.CtxWithin(t, 30*time.Second), f, classify.Examples{Positives: mine[:known]})
		if err != nil || !ok {
			t.Fatalf("no rule for person %d: %v", p, err)
		}
		for q, theirs := range queries {
			for _, v := range theirs {
				if q == p {
					own = append(own, classify.FaceScore(rule, v))
				} else {
					others = append(others, classify.FaceScore(rule, v))
				}
			}
		}
	}
	return benchScores(own, others)
}

// benchMakeSmall writes each person's last benchQueries photos made
// benchSmall times as wide and tall into lfw-small once, as a face far off
// in a photo of several people, and gives them by person.
func benchMakeSmall(t *testing.T, dir string, people [][]string) [][]string {
	t.Helper()
	out := make([][]string, len(people))
	for p, photos := range people {
		for _, from := range photos[len(photos)-benchQueries:] {
			to := filepath.Join(dir, "lfw-small", filepath.Base(filepath.Dir(from)), filepath.Base(from))
			if _, err := os.Stat(to); err != nil {
				benchScaleFile(t, from, to, benchSmall)
			}
			out[p] = append(out[p], to)
		}
	}
	return out
}

// benchScores says how many own faces reach Not sure (0.5) and a
// suggestion alone (0.71), the highest score of another person's face,
// and how many of those reach Not sure.
func benchScores(own, others []float64) string {
	at := func(v []float64, from float64) int {
		n := 0
		for _, x := range v {
			if x >= from {
				n++
			}
		}
		return n
	}
	most := 0.0
	for _, x := range others {
		most = max(most, x)
	}
	share := func(n int) string {
		return strconv.FormatFloat(100*float64(n)/float64(max(1, len(own))), 'f', 1, 64) + "%"
	}
	return fmt.Sprintf("own %d: not sure+ %s, suggested %s | others %d: highest %.2f, named %d",
		len(own), share(at(own, 0.5)), share(at(own, 0.71)), len(others), most, at(others, 0.5))
}
