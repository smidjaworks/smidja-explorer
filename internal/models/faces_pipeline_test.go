package models

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/faces"
	"reflib/internal/testkit"
)

// The pipeline's steps in the runners (ADR 0074): what an entry names is
// what the worker is asked, and what the model's info says it ran.

// countingWorker counts the looks of each kind and the embeds.
type countingWorker struct {
	Worker
	mu     sync.Mutex
	looks  map[c.InputKind]int
	embeds int
}

func (w *countingWorker) Detect(ctx context.Context, p c.DetectParams) (c.DetectReply, error) {
	w.mu.Lock()
	w.looks[p.Input.Kind]++
	w.mu.Unlock()
	return w.Worker.Detect(ctx, p)
}

func (w *countingWorker) Embed(ctx context.Context, p c.EmbedParams) (c.EmbedReply, error) {
	w.mu.Lock()
	w.embeds++
	w.mu.Unlock()
	return w.Worker.Embed(ctx, p)
}

func stepSpecs(t *testing.T, js string) []faces.StepSpec {
	t.Helper()
	var out []faces.StepSpec
	if err := json.Unmarshal([]byte(js), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestADetectorWithTilesLooksThroughThemAndKeepsItsFacesInThePicture(t *testing.T) {
	t.Parallel()
	e := detectorEntry()
	e.Faces.Views = stepSpecs(t, `["whole", "tiles"]`)
	e.Faces.Filters = stepSpecs(t, `["score", "shape"]`)
	w := &countingWorker{Worker: supervised(t, false), looks: map[c.InputKind]int{}}
	d := NewWorkerFaceDetector(e, w)
	var in []c.Input
	for i, name := range []string{"a.png", "b.png", "c.png"} {
		in = append(in, scriptedInput(t, c.FileID(i+1), name))
	}
	res, err := d.Detect(testkit.CtxWithin(t, 30*time.Second), in)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if r.Err != nil || len(r.Faces) > mostFaces {
			t.Fatalf("%d faces, %v", len(r.Faces), r.Err)
		}
		if err := (c.FileFaces{Width: r.Width, Height: r.Height, Faces: r.Faces}).Check(); err != nil {
			t.Fatalf("faces the store refuses: %v", err)
		}
		for _, f := range r.Faces {
			if !(faces.Shape{}).Keep(f, r.Width, r.Height) {
				t.Fatalf("a face the shape filter drops was kept: %+v", f)
			}
		}
	}
	if w.looks[c.InputImage] != len(in) || w.looks[c.InputWarp] < len(in) {
		t.Fatalf("looks %v for %d pictures", w.looks, len(in))
	}
}

func TestAMirroredRecogniserEmbedsEachFaceTwiceIntoOneVector(t *testing.T) {
	t.Parallel()
	e := recogniserEntry()
	e.Faces.Embed = stepSpecs(t, `["aligned", "mirrored"]`)
	w := &countingWorker{Worker: supervised(t, false), looks: map[c.InputKind]int{}}
	r := NewWorkerFaceRecogniser(e, w)
	face := c.Face{X: 0.3, Y: 0.3, W: 0.3, H: 0.3, Score: 0.9}
	for i, p := range [c.FacePoints][2]float64{{0.38, 0.4}, {0.52, 0.4}, {0.45, 0.47}, {0.4, 0.53}, {0.5, 0.53}} {
		face.Points[i] = c.FacePoint{X: p[0], Y: p[1]}
	}
	in := []c.FaceInput{{File: 1, ImagePath: scriptedInput(t, 1, "a.png").View.ImagePath, Width: 400, Height: 300, Face: face}}
	res, err := r.Embed(testkit.CtxWithin(t, 30*time.Second), in)
	if err != nil || res[0].Err != nil {
		t.Fatalf("%v, %v", err, res[0].Err)
	}
	if w.embeds != 2 || len(res[0].Vector) != e.Info.Dim {
		t.Fatalf("%d embeds, a vector of %d", w.embeds, len(res[0].Vector))
	}
	var n float64
	for _, x := range res[0].Vector {
		n += float64(x) * float64(x)
	}
	if n < 0.999 || n > 1.001 {
		t.Fatalf("a vector of squared length %v", n)
	}
}

func TestAFaceModelsStepsNameItsPipeline(t *testing.T) {
	t.Parallel()
	det := detectorEntry().Faces
	if got := det.Steps(); got != "whole/1|score/1(0.6)" {
		t.Fatalf("today's detector: %q", got)
	}
	det.Views = stepSpecs(t, `["whole", "tiles", "turns"]`)
	if got := det.Steps(); !strings.HasPrefix(got, "whole/1+tiles/1(") || !strings.Contains(got, "+turns/1|") {
		t.Fatalf("with tiles: %q", got)
	}
	det.Views = stepSpecs(t, `["tiles"]`)
	if det.Detects() {
		t.Fatal("a detector whose first view is not whole detects")
	}
	rec := recogniserEntry().Faces
	rec.Match = &FaceMatch{Half: 0.5, Slope: 8}
	if got := rec.Steps(); got != "aligned/1|" {
		t.Fatalf("the default recogniser: %q", got)
	}
	rec.Centres = &FaceCentres{From: 8, Most: 3, Least: 3, Apart: 0.4}
	if got := rec.Steps(); got != "aligned/1|" {
		t.Fatalf("centres are not a step, the faces are not read again: %q", got)
	}
	rec.Centres = &FaceCentres{From: 2, Most: 3, Least: 3, Apart: 0.4}
	if rec.Recognises() {
		t.Fatal("centres that cannot be split recognise")
	}
}

func TestTheBuiltInEntriesStepsAreRead(t *testing.T) {
	t.Parallel()
	cat, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"yunet-2023mar", "sface-2021dec", "auraface-v1"} {
		e, ok := cat.Entry(id)
		if !ok || !e.Supported() || e.Faces.Steps() == "" {
			t.Errorf("%s: its steps are not read", id)
		}
	}
}
