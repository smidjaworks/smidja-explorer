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
	// The pipeline's steps (ADR 0074): a detector's views and filters, a
	// recogniser's embed views and the centres of its match. None is
	// the whole picture, the score at Least, the face as it is set
	// straight, and one centre.
	Views   []faces.StepSpec `json:"views,omitempty"`
	Filters []faces.StepSpec `json:"filters,omitempty"`
	Embed   []faces.StepSpec `json:"embed,omitempty"`
	Centres *FaceCentres     `json:"centres,omitempty"`
}

// FaceCentres is when a person's example faces are split into several
// centres for the match (ADR 0074 §2): from From examples, at most Most
// centres, each of at least Least faces, and only where the examples of
// two centres are less alike than Apart, as a cosine.
type FaceCentres struct {
	From  int     `json:"from"`
	Most  int     `json:"most"`
	Least int     `json:"least"`
	Apart float64 `json:"apart"`
}

// detection is the detector's part of the pipeline, its steps read from
// the spec.
func (s FaceSpec) detection() (faces.Detection, error) {
	views, err := faces.Planners(s.Views)
	if err != nil {
		return faces.Detection{}, err
	}
	filters, err := faces.Filters(s.Filters, s.Least)
	if err != nil {
		return faces.Detection{}, err
	}
	return faces.Detection{Views: views, Filters: filters, Overlap: s.Overlap, Most: mostFaces}, nil
}

// embedViews are the recogniser's views of a face.
func (s FaceSpec) embedViews() ([]faces.EmbedView, error) { return faces.EmbedViews(s.Embed) }

// Steps names a face model's steps (ADR 0074 §4): a detector's views and
// filters, a recogniser's embed views; "" for neither. Work made with
// other steps is made again. The centres are not a step: they change the
// fit only (FaceModels.fitted).
func (s FaceSpec) Steps() string {
	if s.Detects() {
		d, _ := s.detection()
		return d.Signature()
	}
	if s.Recognises() {
		views, _ := s.embedViews()
		return faces.Signature(views) + "|" // the "|" keeps steps already stored the same
	}
	return ""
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
//
// Examples is how many example faces the two were measured with: every
// face's cosine to the mean of more examples is higher, so a person's
// rule of more is brought to the scale of this many (classify.FitFace,
// ADR 0065 §7). Zero, for an entry without it, leaves the mean as it is.
type FaceMatch struct {
	Half     float64 `json:"half"`
	Slope    float64 `json:"slope"`
	Examples int     `json:"examples,omitempty"`
}

// whole says whether the calibration can be scored by.
func (m *FaceMatch) whole() bool {
	return m != nil && m.Half > 0 && m.Half < 1 && m.Slope > 0 && m.Examples >= 0
}

// mostFaces is how many faces of one picture a detector's answer keeps.
const mostFaces = 64

// Detects says whether the spec is a detector's, whole, its steps known.
func (s FaceSpec) Detects() bool {
	if len(s.Strides) == 0 || s.Cls == "" || s.Obj == "" || s.Box == "" || s.Points == "" ||
		!(s.Least > 0 && s.Least < 1) || !(s.Overlap > 0 && s.Overlap < 1) {
		return false
	}
	_, err := s.detection()
	return err == nil
}

// Recognises says whether the spec is a recogniser's, whole, its steps
// known.
func (s FaceSpec) Recognises() bool {
	if len(s.Template) != c.FacePoints || !s.Match.whole() || !s.Centres.valid() {
		return false
	}
	_, err := s.embedViews()
	return err == nil
}

// valid says whether the centres can be split by: room for two clumps
// among From examples; none is valid.
func (fc *FaceCentres) valid() bool {
	return fc == nil || (fc.Most >= 2 && fc.Least >= 1 && fc.From >= 2*fc.Least && fc.Apart > 0 && fc.Apart < 1)
}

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
	det   faces.Detection
}

var _ c.FaceDetector = (*WorkerFaceDetector)(nil)

// NewWorkerFaceDetector is the detector of an entry, answered by w.
// An entry's steps were checked when it was read (Detects); steps it does
// not know are the whole picture alone.
func NewWorkerFaceDetector(e Entry, w Worker) *WorkerFaceDetector {
	det, err := e.Faces.detection()
	if err != nil {
		det, _ = FaceSpec{Least: e.Faces.Least, Overlap: e.Faces.Overlap}.detection()
	}
	return &WorkerFaceDetector{entry: e, w: w, det: det}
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
	return Results(in, got, errs, func(in c.Input, f found, err error) c.FacesResult {
		return c.FacesResult{File: in.File, Ref: in.View.Ref, Width: f.width, Height: f.height, Faces: f.faces, Err: err}
	}), nil
}

func (d *WorkerFaceDetector) one(ctx context.Context, in c.Input) (found, error) {
	if in.View.Ref.Kind != c.ViewImage || !d.entry.Info.Reads(c.ViewImage) {
		return found{}, InputError(in, "%s reads images only", d.entry.Info.ID)
	}
	size := d.entry.Load.Preprocess[c.InputImage].Size
	list, width, height, err := d.det.Detect(ctx, size, d.look(in.View.ImagePath))
	if err != nil {
		return found{}, err
	}
	return found{width: width, height: height, faces: list}, nil
}

// look is one look through a view of the picture at path (ADR 0074 §2):
// the model's own fit of it, or a warp of it, the boxes placed back in the
// picture, those an inner edge of the view cuts left out.
func (d *WorkerFaceDetector) look(path string) faces.Look {
	return func(ctx context.Context, v faces.View) ([]c.Face, int, int, error) {
		in := c.InputParams{Kind: c.InputImage, Path: path}
		if !v.Fit {
			in = c.InputParams{Kind: c.InputWarp, Path: path, Matrix: v.M[:]}
		}
		r, err := d.w.Detect(ctx, c.DetectParams{Model: d.entry.Load.Model, Input: in, Encoding: c.EncodingF16})
		if err != nil {
			return nil, 0, 0, err
		}
		list, err := d.read(r, v)
		if err != nil {
			return nil, 0, 0, AnswerError("detect: %v", err)
		}
		return list, r.Width, r.Height, nil
	}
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
		return nil, AnswerError("detect: %v", err)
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

// read turns the worker's reply for a view into the picture's faces, best
// first: read from the lowest score the filters keep, the overlaps of a
// better box dropped, and placed in the picture.
func (d *WorkerFaceDetector) read(r c.DetectReply, v faces.View) ([]c.Face, error) {
	if r.Width <= 0 || r.Height <= 0 {
		return nil, fmt.Errorf("a picture of %d by %d", r.Width, r.Height)
	}
	spec, size := d.entry.Faces, d.entry.Load.Preprocess[c.InputImage].Size
	boxes, err := d.boxes(r, faces.LeastScore(d.det.Filters, spec.Least))
	if err != nil {
		return nil, err
	}
	var list []c.Face
	for _, b := range faces.Keep(boxes, spec.Overlap, mostFaces) {
		if f, ok := place(b, v, size, r.Width, r.Height); ok {
			list = append(list, f)
		}
	}
	return list, nil
}

// place puts a box of a view's input in the picture; ok is false for one
// outside it or cut by an inner edge of the view.
func place(b faces.Box, v faces.View, size, width, height int) (c.Face, bool) {
	if v.Fit {
		return faces.Place(b, size, width, height)
	}
	if v.Cut(b, size) {
		return c.Face{}, false
	}
	return faces.PlaceBy(b, v.M, width, height)
}

// WorkerFaceRecogniser is a face recogniser the worker runs: SFace,
// AuraFace, and any other that reads a face set straight to five points.
type WorkerFaceRecogniser struct {
	entry Entry
	w     Worker
	views []faces.EmbedView
}

var _ c.FaceRecogniser = (*WorkerFaceRecogniser)(nil)

// NewWorkerFaceRecogniser is the recogniser of an entry, answered by w.
// An entry's steps were checked when it was read (Recognises); views it
// does not know are the face as it is set straight.
func NewWorkerFaceRecogniser(e Entry, w Worker) *WorkerFaceRecogniser {
	views, err := e.Faces.embedViews()
	if err != nil {
		views = []faces.EmbedView{faces.Aligned{}}
	}
	return &WorkerFaceRecogniser{entry: e, w: w, views: views}
}

func (r *WorkerFaceRecogniser) Info() c.ModelInfo { return r.entry.Info }

// Embed answers a batch with one embed request per face, all at once.
func (r *WorkerFaceRecogniser) Embed(ctx context.Context, in []c.FaceInput) ([]c.EmbedResult, error) {
	vecs, errs, err := runBatch(ctx, r.w, r.entry.Load, in, r.one)
	if err != nil {
		return nil, err
	}
	return Results(in, vecs, errs, func(in c.FaceInput, vec []float32, err error) c.EmbedResult {
		return c.EmbedResult{File: in.File, Ref: in.Ref, Vector: vec, Err: err}
	}), nil
}

// one reads a face through each of the recogniser's views and joins
// their vectors: their mean, of unit length (ADR 0074 §2).
func (r *WorkerFaceRecogniser) one(ctx context.Context, in c.FaceInput) ([]float32, error) {
	m, err := faces.Align(in.Face, in.Width, in.Height, r.entry.Faces.template())
	if errors.Is(err, faces.ErrNoMatrix) {
		return nil, &c.WorkerError{Code: c.ErrUnsupported, Message: "a face whose points cannot be set straight"}
	}
	size := r.entry.Load.Preprocess[c.InputImage].Size
	vecs := make([][]float32, 0, len(r.views))
	for _, v := range r.views {
		vec, err := r.embed(ctx, in.ImagePath, v.Of(m, size))
		if err != nil {
			return nil, err
		}
		vecs = append(vecs, vec)
	}
	if len(vecs) == 1 {
		return vecs[0], nil
	}
	joined, ok := vectors.Mean(vecs)
	if !ok {
		return nil, AnswerError("embed: the views' vectors have no mean")
	}
	return joined, nil
}

// embed is the recogniser's vector of the picture at path warped by m.
func (r *WorkerFaceRecogniser) embed(ctx context.Context, path string, m faces.Matrix) ([]float32, error) {
	reply, err := r.w.Embed(ctx, c.EmbedParams{
		Model: r.entry.Load.Model, Input: c.InputParams{Kind: c.InputWarp, Path: path, Matrix: m[:]}, Encoding: c.EncodingF16,
	})
	if err != nil {
		return nil, err
	}
	vec, err := vectors.Decode(reply.VectorF16)
	if err != nil {
		return nil, AnswerError("embed: %v", err)
	}
	if len(vec) != r.entry.Info.Dim {
		return nil, VectorError(len(vec), r.entry.Info.Dim)
	}
	return vec, nil
}
