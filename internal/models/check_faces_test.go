package models

import (
	"context"
	"encoding/json"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// The face models' known-answer check with a fake worker that gives the
// reference's answers: YuNet's grids with the reference face in one cell,
// and the reference vector of the face; or answers that are off.

// faceAnswering is a Runtime giving faces/expected.json's answers.
type faceAnswering struct {
	*answering
	known  knownFaces
	entry  CatalogueEntry
	noFace bool // finds no face in the portrait
	moved  bool // finds the face somewhere else
	ghost  bool // finds a face in the picture without one
}

func newFaceAnswering(t *testing.T, e CatalogueEntry) *faceAnswering {
	t.Helper()
	known, err := readKnownFaces()
	if err != nil {
		t.Fatal(err)
	}
	return &faceAnswering{answering: newAnswering(t), known: known, entry: e}
}

// gridOf is the detector's outputs for one face at the model's input, in
// its pixels, all other cells empty; none for a nil face.
func gridOf(spec FaceSpec, size int, face *[4]float64, points [][2]float64) []c.DetectOutput {
	var out []c.DetectOutput
	for _, stride := range spec.Strides {
		side := size / stride
		cls, box, pts := make([]float32, side*side), make([]float32, side*side*4), make([]float32, side*side*10)
		if face != nil && stride == spec.Strides[len(spec.Strides)-1] {
			s := float64(stride)
			col, row := math.Floor((face[0]+face[2]/2)/s), math.Floor((face[1]+face[3]/2)/s)
			i := int(row)*side + int(col)
			cls[i] = 1
			copy(box[i*4:], []float32{
				float32((face[0]+face[2]/2)/s - col), float32((face[1]+face[3]/2)/s - row),
				float32(math.Log(face[2] / s)), float32(math.Log(face[3] / s)),
			})
			for n, p := range points {
				pts[i*10+2*n], pts[i*10+2*n+1] = float32(p[0]/s-col), float32(p[1]/s-row)
			}
		}
		for prefix, data := range map[string][]float32{spec.Cls: cls, spec.Obj: cls, spec.Box: box, spec.Points: pts} {
			out = append(out, c.DetectOutput{Name: prefix + strconv.Itoa(stride), Data: vectors.Encode(data)})
		}
	}
	return out
}

// Detect answers the portrait with the reference face, put into the
// model's padded input as the worker would have read it, and any other
// picture with no face.
func (a *faceAnswering) Detect(_ context.Context, p c.DetectParams) (c.DetectReply, error) {
	pic, size := a.known.Picture, a.entry.Preprocess[c.InputImage].Size
	reply := c.DetectReply{Model: p.Model, Width: pic.Width, Height: pic.Height}
	portrait := filepath.Base(p.Input.Path) == pic.File
	if shown := portrait && !a.noFace || !portrait && a.ghost; !shown {
		reply.Outputs = gridOf(*a.entry.Faces, size, nil, nil)
		return reply, nil
	}
	side := float64(max(pic.Width, pic.Height))
	k, left, top := float64(size)/side, (side-float64(pic.Width))/2, (side-float64(pic.Height))/2
	f := a.known.Face
	if a.moved {
		f.X, f.Y = 0.02, 0.6
	}
	at := func(x, y float64) (float64, float64) {
		return (x*float64(pic.Width) + left) * k, (y*float64(pic.Height) + top) * k
	}
	x0, y0 := at(f.X, f.Y)
	x1, y1 := at(f.X+f.W, f.Y+f.H)
	points := make([][2]float64, len(f.Points))
	for i, pt := range f.Points {
		points[i][0], points[i][1] = at(pt[0], pt[1])
	}
	reply.Outputs = gridOf(*a.entry.Faces, size, &[4]float64{x0, y0, x1 - x0, y1 - y0}, points)
	return reply, nil
}

// Embed answers a warped face with the reference vector of the model.
func (a *faceAnswering) Embed(_ context.Context, p c.EmbedParams) (c.EmbedReply, error) {
	var ref struct {
		Embedding []float32 `json:"embedding_l2"`
	}
	if p.Input.Kind == c.InputWarp && len(p.Input.Matrix) == 6 {
		_ = json.Unmarshal(a.known.Recognisers[a.entry.Check.Ref], &ref)
	}
	if a.turn {
		slices.Reverse(ref.Embedding)
	}
	return c.EmbedReply{Model: p.Model, VectorF16: vectors.Encode(ref.Embedding)}, nil
}

// faceCheckOf runs the check of a face model with the fake set up by off,
// and returns the model's row after.
func faceCheckOf(t *testing.T, id string, off func(*faceAnswering)) c.InstalledModel {
	t.Helper()
	cat, _ := BuiltIn()
	e, ok := cat.Entry(id)
	if !ok {
		t.Fatalf("no %s in the catalogue", id)
	}
	a := newFaceAnswering(t, e)
	if off != nil {
		off(a)
	}
	d, _ := checkTest(t, id, a.answering)
	d.m.Runtime = func() Runtime { return a }
	_ = d.m.check(context.Background(), id)
	if !slices.Contains(a.unloaded, id) {
		t.Errorf("%s was not unloaded after its check", id)
	}
	return rowOf(t, d.lib, id)
}

func TestAFaceModelGivingTheKnownAnswersIsReady(t *testing.T) {
	for _, id := range []string{"yunet-2023mar", "sface-2021dec", "auraface-v1"} {
		if row := faceCheckOf(t, id, nil); row.State != c.ModelReady || row.StateDetail != "" {
			t.Errorf("%s: %s %q", id, row.State, row.StateDetail)
		}
	}
}

func TestAFaceModelGivingOtherAnswersFailsItsCheck(t *testing.T) {
	for _, tc := range []struct {
		id, detail string
		off        func(*faceAnswering)
	}{
		{"yunet-2023mar", "faces:0:portrait.jpg", func(a *faceAnswering) { a.noFace = true }},
		{"yunet-2023mar", "face:0:portrait.jpg", func(a *faceAnswering) { a.moved = true }},
		{"yunet-2023mar", "faces:1:landscape.png", func(a *faceAnswering) { a.ghost = true }},
		{"sface-2021dec", "cosine:", func(a *faceAnswering) { a.turn = true }},
		{"auraface-v1", "cosine:", func(a *faceAnswering) { a.turn = true }},
	} {
		row := faceCheckOf(t, tc.id, tc.off)
		if row.State != c.ModelFailedCheck || !strings.HasPrefix(row.StateDetail, tc.detail) {
			t.Errorf("%s: %s %q, want failed_check %q", tc.id, row.State, row.StateDetail, tc.detail)
		}
	}
}

// A face model of a catalogue without known answers is run all the same,
// and ready as unreferenced.
func TestAFaceModelWithASanityCheckIsReadyUnreferenced(t *testing.T) {
	cat, _ := BuiltIn()
	for _, id := range []string{"yunet-2023mar", "sface-2021dec"} {
		e, _ := cat.Entry(id)
		a := newFaceAnswering(t, e)
		e.Check = CheckSpec{Kind: CheckSanity}
		dir := t.TempDir()
		detail, err := runCheck(context.Background(), a, e, e.Runner(dir, nil), dir, filepath.Join(dir, "check"))
		if err != nil || detail != DetailUnreferenced {
			t.Errorf("%s: %q %v", id, detail, err)
		}
	}
}

// The picture with a face is one of a face model's own files, so it goes
// with the model and the uninstaller knows it; no other model has it.
func TestTheFacePictureIsAFaceModelsOwnFile(t *testing.T) {
	cat, _ := BuiltIn()
	for id, want := range map[string]bool{"yunet-2023mar": true, "auraface-v1": true, "joytag-v1": false} {
		e, _ := cat.Entry(id)
		has := slices.ContainsFunc(ownFiles(e, `C:\m`), func(f ownFile) bool {
			return filepath.Base(f.path) == "portrait.jpg" && f.sha256 != ""
		})
		if has != want {
			t.Errorf("%s: the picture among its files %v, want %v", id, has, want)
		}
	}
}
