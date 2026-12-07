package modeltest

import (
	"context"
	"fmt"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// The fakes and the conformance tests of the face models (ADR 0065 §2).

// FakeFaceDetector is a face detector made from a ModelInfo: for each
// picture none to three faces from a hash of its path, the same every
// run, best first, in a picture of 640 by 480.
type FakeFaceDetector struct{ fake }

var _ c.FaceDetector = (*FakeFaceDetector)(nil)

// NewFakeFaceDetector is a fake face detector of info.
func NewFakeFaceDetector(info c.ModelInfo) *FakeFaceDetector {
	return &FakeFaceDetector{fake{info: info, Fail: map[string]error{}}}
}

// The size of every picture the fake detector reads.
const (
	FakeWidth  = 640
	FakeHeight = 480
)

func (f *FakeFaceDetector) Detect(ctx context.Context, in []c.Input) ([]c.FacesResult, error) {
	found, errs, err := answer(ctx, &f.fake, in, func(_ c.Input, key string) []c.Face { return Faces(key) })
	if err != nil {
		return nil, err
	}
	out := make([]c.FacesResult, len(in))
	for i, input := range in {
		out[i] = c.FacesResult{File: input.File, Ref: input.View.Ref, Faces: found[i], Err: errs[i]}
		if errs[i] == nil {
			out[i].Width, out[i].Height = FakeWidth, FakeHeight
		}
	}
	return out, nil
}

// DetectIn finds one face inside the box asked about, of nine tenths its
// shorter side, centred, with a score of 0.5; none for an image path whose
// Fail error is set, or a box outside the picture. It reads no file.
func (f *FakeFaceDetector) DetectIn(ctx context.Context, in c.FaceArea) ([]c.Face, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if _, failing := f.Fail[in.ImagePath]; failing || !in.Box.Valid() {
		return []c.Face{}, nil
	}
	side := 0.9 * min(in.Box.W, in.Box.H)
	face := FaceAt(in.Box.X+(in.Box.W-side)/2, in.Box.Y+(in.Box.H-side)/2, side, 0.5)
	return []c.Face{face}, nil
}

// Faces are the fake detector's faces of key: none to three, best first.
func Faces(key string) []c.Face {
	list := []c.Face{}
	for i := range int(hashOf(key) % 4) {
		unit := func(part string) float64 { return float64(hashOf(key, part, i)%1000) / 1000 }
		list = append(list, FaceAt(unit("x")*0.7, unit("y")*0.7, 0.1+unit("w")*0.2, 0.5+unit("s")*0.5))
	}
	slices.SortStableFunc(list, func(a, b c.Face) int { return cmpDesc(float32(a.Score), float32(b.Score)) })
	return list
}

// FaceAt is a face in a box of side by side at x, y, as fractions of the
// picture, its five points where a face looking at the camera has them.
func FaceAt(x, y, side, score float64) c.Face {
	f := c.Face{X: x, Y: y, W: side, H: side, Score: score}
	for i, p := range [c.FacePoints][2]float64{{0.3, 0.35}, {0.7, 0.35}, {0.5, 0.55}, {0.35, 0.75}, {0.65, 0.75}} {
		f.Points[i] = c.FacePoint{X: x + p[0]*side, Y: y + p[1]*side}
	}
	return f
}

// FakeFaceRecogniser is a face recogniser made from a ModelInfo: a vector
// of Info.Dim numbers from a hash of the picture's path and the face's
// box, L2-normalised. A face whose points fall on one place fails alone,
// as one that cannot be set straight does.
type FakeFaceRecogniser struct{ fake }

var _ c.FaceRecogniser = (*FakeFaceRecogniser)(nil)

// NewFakeFaceRecogniser is a fake face recogniser of info.
func NewFakeFaceRecogniser(info c.ModelInfo) *FakeFaceRecogniser {
	return &FakeFaceRecogniser{fake{info: info, Fail: map[string]error{}}}
}

func (f *FakeFaceRecogniser) Embed(ctx context.Context, in []c.FaceInput) ([]c.EmbedResult, error) {
	pictures := make([]c.Input, len(in))
	for i, face := range in {
		pictures[i] = c.Input{File: face.File, View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: face.ImagePath}}
	}
	keys, errs, err := answer(ctx, &f.fake, pictures, func(_ c.Input, key string) string { return key })
	if err != nil {
		return nil, err
	}
	out := make([]c.EmbedResult, len(in))
	for i, face := range in {
		out[i] = c.EmbedResult{File: face.File, Ref: face.Ref, Err: errs[i]}
		switch {
		case errs[i] != nil:
		case onePlace(face.Face):
			out[i].Err = &c.WorkerError{Code: c.ErrUnsupported, Message: "a face whose points cannot be set straight"}
		default:
			out[i].Vector = Vector(fmt.Sprint(keys[i], "#", face.Face.X, face.Face.Y), f.info.Dim)
		}
	}
	return out, nil
}

// onePlace says whether a face's five points are one.
func onePlace(f c.Face) bool {
	for _, p := range f.Points[1:] {
		if p != f.Points[0] {
			return false
		}
	}
	return true
}

// RunFaceDetector runs the conformance tests of a face detector:
// runModel's, with each picture's size set, its faces inside it, scored
// from 0 to 1 and best first, and the same picture getting the same faces.
func RunFaceDetector(t *testing.T, newDetector func() c.FaceDetector) {
	runModel(t, c.ProducerFaceDetector, func() model[c.FacesResult] {
		d := newDetector()
		return model[c.FacesResult]{info: d.Info(), run: d.Detect}
	}, func(r c.FacesResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err },
		func(t *testing.T, i int, r c.FacesResult, _ c.ModelInfo) { checkFaces(t, i, r) })
	t.Run("TheSamePictureTheSameFaces", func(t *testing.T) {
		d := newDetector()
		in := Inputs(t, d.Info(), false)
		first, err1 := d.Detect(context.Background(), in)
		again, err2 := d.Detect(context.Background(), in)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		for i := range in {
			if len(first[i].Faces) != len(again[i].Faces) || first[i].Width != again[i].Width || first[i].Height != again[i].Height {
				t.Errorf("input %d: %d faces in %d by %d, then %d in %d by %d", i, len(first[i].Faces), first[i].Width, first[i].Height,
					len(again[i].Faces), again[i].Width, again[i].Height)
			}
		}
	})
	runDetectIn(t, newDetector)
}

// runDetectIn checks DetectIn on a box drawn in a picture of Inputs: no
// error, and its faces inside the picture, scored and best first.
func runDetectIn(t *testing.T, newDetector func() c.FaceDetector) {
	t.Run("LooksInsideABoxDrawn", func(t *testing.T) {
		d := newDetector()
		in := Inputs(t, d.Info(), false)[0]
		whole, err := d.Detect(context.Background(), []c.Input{in})
		if err != nil || whole[0].Err != nil {
			t.Fatal(err, whole)
		}
		area := c.FaceArea{
			File: in.File, ImagePath: in.View.ImagePath, Width: whole[0].Width, Height: whole[0].Height,
			Box: c.FaceBox{X: 0.3, Y: 0.25, W: 0.4, H: 0.5},
		}
		found, err := d.DetectIn(context.Background(), area)
		if err != nil {
			t.Fatal(err)
		}
		checkFaces(t, 0, c.FacesResult{Width: area.Width, Height: area.Height, Faces: found})
	})
}

// checkFaces checks one picture's answer: its size, and each face's box
// and score.
func checkFaces(t *testing.T, i int, r c.FacesResult) {
	t.Helper()
	if r.Width <= 0 || r.Height <= 0 {
		t.Errorf("input %d: a picture of %d by %d", i, r.Width, r.Height)
	}
	const slack = 1e-9
	for j, f := range r.Faces {
		inside := f.X >= 0 && f.Y >= 0 && f.W > 0 && f.H > 0 && f.X+f.W <= 1+slack && f.Y+f.H <= 1+slack
		if !inside || !(f.Score >= 0 && f.Score <= 1) {
			t.Errorf("input %d, face %d: %+v", i, j, f)
		}
		if j > 0 && f.Score > r.Faces[j-1].Score {
			t.Errorf("input %d: faces not best first: %v then %v", i, r.Faces[j-1].Score, f.Score)
		}
	}
}

// FaceInputs are Inputs' pictures as a recogniser takes them: in each, 64
// by 64, the face FaceAt puts on the coloured square.
func FaceInputs(in []c.Input) []c.FaceInput {
	out := make([]c.FaceInput, len(in))
	for i, input := range in {
		out[i] = c.FaceInput{
			File: input.File, ImagePath: input.View.ImagePath, Ref: input.View.Ref,
			Width: 64, Height: 64, Face: FaceAt(0.25, 0.25, 0.5, 0.9),
		}
	}
	return out
}

// RunFaceRecogniser runs the conformance tests of a face recogniser:
// runModel's over faces, with vectors of Info.Dim numbers, L2-normalised,
// the same face giving the same vector, and a face whose points fall on
// one place failing alone.
func RunFaceRecogniser(t *testing.T, newRecogniser func() c.FaceRecogniser) {
	runModel(t, c.ProducerFaceRecogniser, func() model[c.EmbedResult] {
		r := newRecogniser()
		return model[c.EmbedResult]{info: r.Info(), run: func(ctx context.Context, in []c.Input) ([]c.EmbedResult, error) {
			return r.Embed(ctx, FaceInputs(in))
		}}
	}, func(r c.EmbedResult) (c.FileID, c.ViewRef, error) { return r.File, r.Ref, r.Err },
		func(t *testing.T, i int, r c.EmbedResult, info c.ModelInfo) { checkVector(t, i, r.Vector, info.Dim) })
	t.Run("DimIsSet", func(t *testing.T) {
		if dim := newRecogniser().Info().Dim; dim < 1 {
			t.Errorf("Dim %d", dim)
		}
	})
	t.Run("TheSameFaceTheSameVector", func(t *testing.T) {
		r := newRecogniser()
		in := FaceInputs(Inputs(t, r.Info(), false))
		first, err1 := r.Embed(context.Background(), in)
		again, err2 := r.Embed(context.Background(), in)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		for i := range in {
			if cos := vectors.Cosine(first[i].Vector, again[i].Vector); cos < 0.999 {
				t.Errorf("input %d: cosine %.4f between two runs", i, cos)
			}
		}
	})
	t.Run("AFaceOnOnePlaceFailsAlone", func(t *testing.T) {
		r := newRecogniser()
		in := FaceInputs(Inputs(t, r.Info(), false))
		for n := range in[BadIndex].Face.Points {
			in[BadIndex].Face.Points[n] = c.FacePoint{X: 0.5, Y: 0.5}
		}
		res, err := r.Embed(context.Background(), in)
		if err != nil || len(res) != len(in) {
			t.Fatal(len(res), err)
		}
		for i, got := range res {
			if (got.Err != nil) != (i == BadIndex) {
				t.Errorf("input %d: %v", i, got.Err)
			}
		}
	})
}
