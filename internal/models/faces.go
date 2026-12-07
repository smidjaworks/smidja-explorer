package models

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	c "reflib/internal/contracts"
	"reflib/internal/faces"
	"reflib/internal/vectors"
)

// The face models the worker runs (ADR 0065 §2): a detector, whose
// outputs Go reads into faces, and a recogniser, which embeds a face the
// worker warps by a matrix Go gives it. One type each for every such
// model; what is particular to one is its entry's FaceSpec.

// FaceSpec is the part of a catalogue entry a face model has. A detector
// has the layout its outputs are read by; a recogniser the template its
// faces are set straight to.
type FaceSpec struct {
	// A detector: one grid of outputs per stride, each named by its
	// prefix and the stride (cls_8); Least the score below which a cell
	// is no face, Overlap the shared area from which two boxes are one.
	Strides []int   `json:"strides,omitempty"`
	Cls     string  `json:"cls,omitempty"`
	Obj     string  `json:"obj,omitempty"`
	Box     string  `json:"box,omitempty"`
	Points  string  `json:"points,omitempty"`
	Least   float64 `json:"least,omitempty"`
	Overlap float64 `json:"overlap,omitempty"`
	// A recogniser: where it wants the five points, in the pixels of its
	// input, and how alike a face and a person's example faces are for
	// the match (ADR 0065 §7), and for the groups of unnamed faces (ADR
	// 0070).
	Template [][2]float64 `json:"template,omitempty"`
	Match    *FaceMatch   `json:"match,omitempty"`
	Group    *FaceGroup   `json:"group,omitempty"`
}

// FaceGroup is a recogniser's own number for the groups of unnamed faces:
// the cosine two faces need to be taken for one person with no one named.
// It lies over what the faces of two people reached on the photos of ADR
// 0070 §7, since a group of two people is worse than a person in two
// groups.
type FaceGroup struct {
	Cut float64 `json:"cut"`
}

// whole says whether the groups can be made by it.
func (g *FaceGroup) whole() bool { return g != nil && g.Cut > 0 && g.Cut < 1 }

// GroupCut is the cosine the groups of unnamed faces are made at with
// this entry's recogniser; ok is false for an entry without one, whose
// faces are not grouped.
func (e CatalogueEntry) GroupCut() (float32, bool) {
	if e.Faces == nil || !e.Faces.Group.whole() {
		return 0, false
	}
	return float32(e.Faces.Group.Cut), true
}

// FaceMatch is a recogniser's own calibration of the match by face: the
// cosine of a face to the centre of a person's example faces at which it
// is as likely the person as not, and how fast that rises with the
// cosine. The match's probability is sigmoid(Slope × (cosine − Half)),
// the same in every library, however many other faces it holds.
type FaceMatch struct {
	Half  float64 `json:"half"`
	Slope float64 `json:"slope"`
}

// whole says whether the calibration can be scored by.
func (m *FaceMatch) whole() bool {
	return m != nil && m.Half > 0 && m.Half < 1 && m.Slope > 0
}

// mostFaces is how many faces of one picture a detector's answer keeps.
const mostFaces = 64

// detects says whether the spec is a detector's, whole.
func (s FaceSpec) detects() bool {
	return len(s.Strides) > 0 && s.Cls != "" && s.Obj != "" && s.Box != "" && s.Points != "" &&
		s.Least > 0 && s.Least < 1 && s.Overlap > 0 && s.Overlap < 1
}

// recognises says whether the spec is a recogniser's, whole.
func (s FaceSpec) recognises() bool { return len(s.Template) == c.FacePoints && s.Match.whole() }

// outputs are the names of the outputs a detector's layout reads, for
// load_model: nothing else is sent back.
func (s FaceSpec) outputs() []string {
	var names []string
	for _, prefix := range []string{s.Cls, s.Obj, s.Box, s.Points} {
		for _, stride := range s.Strides {
			names = append(names, prefix+strconv.Itoa(stride))
		}
	}
	return names
}

// layout is the spec as internal/faces reads by it, for an input of size.
func (s FaceSpec) layout(size int) faces.Layout {
	return faces.Layout{Size: size, Strides: s.Strides, Cls: s.Cls, Obj: s.Obj, Box: s.Box, Points: s.Points}
}

// template is the spec's five points.
func (s FaceSpec) template() faces.Template {
	var t faces.Template
	copy(t[:], s.Template)
	return t
}

// WorkerFaceDetector is a face detector the worker runs: YuNet, and any
// other whose outputs are grids per stride.
type WorkerFaceDetector struct {
	entry Entry
	w     Worker
}

var _ c.FaceDetector = (*WorkerFaceDetector)(nil)

// NewWorkerFaceDetector is the detector of an entry, answered by w.
func NewWorkerFaceDetector(e Entry, w Worker) *WorkerFaceDetector {
	return &WorkerFaceDetector{entry: e, w: w}
}

func (d *WorkerFaceDetector) Info() c.ModelInfo { return d.entry.Info }

// found is one picture's answer before it is a result.
type found struct {
	width, height int
	faces         []c.Face
}

// Detect answers a batch with one detect request per input, all at once.
func (d *WorkerFaceDetector) Detect(ctx context.Context, in []c.Input) ([]c.FacesResult, error) {
	got, errs, err := runBatch(ctx, d.w, d.entry.Load, in, d.one)
	if err != nil {
		return nil, err
	}
	return results(in, got, errs, func(in c.Input, f found, err error) c.FacesResult {
		return c.FacesResult{File: in.File, Ref: in.View.Ref, Width: f.width, Height: f.height, Faces: f.faces, Err: err}
	}), nil
}

func (d *WorkerFaceDetector) one(ctx context.Context, in c.Input) (found, error) {
	if in.View.Ref.Kind != c.ViewImage || !d.entry.Info.Reads(c.ViewImage) {
		return found{}, inputError(in, "%s reads images only", d.entry.Info.ID)
	}
	r, err := d.w.Detect(ctx, c.DetectParams{
		Model: d.entry.Load.Model, Input: c.InputParams{Kind: c.InputImage, Path: in.View.ImagePath}, Encoding: c.EncodingF16,
	})
	if err != nil {
		return found{}, err
	}
	list, err := d.read(r)
	if err != nil {
		return found{}, answerError("detect: %v", err)
	}
	return found{width: r.Width, height: r.Height, faces: list}, nil
}

// DetectIn runs the detector on the square round a box drawn (ADR 0065
// §8), warped into its input, at half its entry's least score, and puts
// the faces it finds back in the picture, best first.
func (d *WorkerFaceDetector) DetectIn(ctx context.Context, in c.FaceArea) ([]c.Face, error) {
	if !in.Box.Valid() || in.Width <= 0 || in.Height <= 0 {
		return nil, &c.WorkerError{Code: c.ErrUnsupported, Message: fmt.Sprintf("a box drawn outside a picture of %d by %d", in.Width, in.Height)}
	}
	got, errs, err := runBatch(ctx, d.w, d.entry.Load, []c.FaceArea{in}, d.within)
	if err != nil {
		return nil, err
	}
	return got[0], errs[0]
}

// within is DetectIn's one request.
func (d *WorkerFaceDetector) within(ctx context.Context, in c.FaceArea) ([]c.Face, error) {
	spec, size := d.entry.Faces, d.entry.Load.Preprocess[c.InputImage].Size
	m := faces.Region(in.Box, in.Width, in.Height, size)
	r, err := d.w.Detect(ctx, c.DetectParams{
		Model: d.entry.Load.Model, Input: c.InputParams{Kind: c.InputWarp, Path: in.ImagePath, Matrix: m[:]}, Encoding: c.EncodingF16,
	})
	if err != nil {
		return nil, err
	}
	boxes, err := d.boxes(r, spec.Least/2)
	if err != nil {
		return nil, answerError("detect: %v", err)
	}
	var list []c.Face
	for _, b := range faces.Keep(boxes, spec.Overlap, mostFaces) {
		if f, ok := faces.PlaceIn(b, m, in.Width, in.Height); ok {
			list = append(list, f)
		}
	}
	return list, nil
}

// boxes reads the worker's reply into the boxes of the model's input
// scoring least or more.
func (d *WorkerFaceDetector) boxes(r c.DetectReply, least float64) ([]faces.Box, error) {
	outs := make([]faces.Output, len(r.Outputs))
	for i, o := range r.Outputs {
		data, err := vectors.Decode(o.Data)
		if err != nil {
			return nil, err
		}
		outs[i] = faces.Output{Name: o.Name, Data: data}
	}
	spec, size := d.entry.Faces, d.entry.Load.Preprocess[c.InputImage].Size
	return faces.Decode(outs, spec.layout(size), least)
}

// read turns the worker's reply into the picture's faces, best first.
func (d *WorkerFaceDetector) read(r c.DetectReply) ([]c.Face, error) {
	if r.Width <= 0 || r.Height <= 0 {
		return nil, fmt.Errorf("a picture of %d by %d", r.Width, r.Height)
	}
	spec, size := d.entry.Faces, d.entry.Load.Preprocess[c.InputImage].Size
	boxes, err := d.boxes(r, spec.Least)
	if err != nil {
		return nil, err
	}
	var list []c.Face
	for _, b := range faces.Keep(boxes, spec.Overlap, mostFaces) {
		if f, ok := faces.Place(b, size, r.Width, r.Height); ok {
			list = append(list, f)
		}
	}
	return list, nil
}

// WorkerFaceRecogniser is a face recogniser the worker runs: SFace,
// AuraFace, and any other that reads a face set straight to five points.
type WorkerFaceRecogniser struct {
	entry Entry
	w     Worker
}

var _ c.FaceRecogniser = (*WorkerFaceRecogniser)(nil)

// NewWorkerFaceRecogniser is the recogniser of an entry, answered by w.
func NewWorkerFaceRecogniser(e Entry, w Worker) *WorkerFaceRecogniser {
	return &WorkerFaceRecogniser{entry: e, w: w}
}

func (r *WorkerFaceRecogniser) Info() c.ModelInfo { return r.entry.Info }

// Embed answers a batch with one embed request per face, all at once.
func (r *WorkerFaceRecogniser) Embed(ctx context.Context, in []c.FaceInput) ([]c.EmbedResult, error) {
	vecs, errs, err := runBatch(ctx, r.w, r.entry.Load, in, r.one)
	if err != nil {
		return nil, err
	}
	return results(in, vecs, errs, func(in c.FaceInput, vec []float32, err error) c.EmbedResult {
		return c.EmbedResult{File: in.File, Ref: in.Ref, Vector: vec, Err: err}
	}), nil
}

func (r *WorkerFaceRecogniser) one(ctx context.Context, in c.FaceInput) ([]float32, error) {
	m, err := faces.Align(in.Face, in.Width, in.Height, r.entry.Faces.template())
	if errors.Is(err, faces.ErrNoMatrix) {
		return nil, &c.WorkerError{Code: c.ErrUnsupported, Message: "a face whose points cannot be set straight"}
	}
	reply, err := r.w.Embed(ctx, c.EmbedParams{
		Model: r.entry.Load.Model, Input: c.InputParams{Kind: c.InputWarp, Path: in.ImagePath, Matrix: m[:]}, Encoding: c.EncodingF16,
	})
	if err != nil {
		return nil, err
	}
	vec, err := vectors.Decode(reply.VectorF16)
	if err != nil {
		return nil, answerError("embed: %v", err)
	}
	if len(vec) != r.entry.Info.Dim {
		return nil, vectorError(len(vec), r.entry.Info.Dim)
	}
	return vec, nil
}
