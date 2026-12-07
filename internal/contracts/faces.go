package contracts

import (
	"context"
	"errors"
	"math"
)

// Faces (ADR 0065)

// FacePoint is a place in a picture as fractions of its width and height
// after orientation: 0,0 the top left, 1,1 the bottom right. A stand-in
// and its original agree on it.
type FacePoint struct {
	X, Y float64
}

// FacePoints is how many points a detector gives for a face: the right
// eye, the left eye, the nose's tip, the right and the left corner of the
// mouth, the person's right first, in that order.
const FacePoints = 5

// Face is one face a detector found in a picture.
type Face struct {
	X, Y, W, H float64 // the box, as fractions of the oriented picture
	Score      float64 // the detector's, 0 to 1
	Points     [FacePoints]FacePoint
	// Drawn is a face the owner drew by hand (ADR 0065 §8): kept among the
	// detector's faces of the picture, its box the owner's, its score 1.
	Drawn bool
	// Declined is a face the owner marked not a face (ADR 0065 §8). The
	// vector store neither keeps nor reads it: the app sets it as it reads
	// a picture's faces, from the marks in library.db (FaceMark), and no
	// face so marked counts.
	Declined bool
}

// FacesResult is a detector's answer for one picture, in the order given:
// the faces it found, best first, and the size of the picture it read,
// after orientation, in pixels.
type FacesResult struct {
	File          FileID
	Ref           ViewRef
	Width, Height int
	Faces         []Face
	Err           error // this input only; the others stand
}

// FaceDetector finds the faces in pictures.
type FaceDetector interface {
	Info() ModelInfo
	// Detect answers a batch, one result per input in order. Its error is
	// for the whole batch; one bad input sets only its own Err.
	Detect(ctx context.Context, in []Input) ([]FacesResult, error)
	// DetectIn looks for faces in a part of one picture, for a face the
	// owner drew (ADR 0065 §8): the box widened by half, at a lower least
	// score than Detect's. The faces are placed in the whole picture, as
	// Detect's are, best first; none is no error.
	DetectIn(ctx context.Context, in FaceArea) ([]Face, error)
}

// FaceArea is a part of a picture a face is looked for in: the picture,
// its size as the detector read it, and the box the owner drew.
type FaceArea struct {
	File          FileID
	ImagePath     string
	Width, Height int
	Box           FaceBox
}

// FaceInput is one face of one picture for a recogniser: the picture, its
// size as the detector read it, the face, and the view its vector is kept
// under.
type FaceInput struct {
	File          FileID
	ImagePath     string
	Ref           ViewRef
	Width, Height int
	Face          Face
}

// FaceRecogniser gives a face's vector, L2-normalised: near for one
// person, far for two.
type FaceRecogniser interface {
	Info() ModelInfo
	// Embed answers a batch, one result per input in order, as an
	// Embedder does.
	Embed(ctx context.Context, in []FaceInput) ([]EmbedResult, error)
}

// Box is the face's box.
func (f Face) Box() FaceBox { return FaceBox{X: f.X, Y: f.Y, W: f.W, H: f.H} }

// FaceBox is a face's box as fractions of the oriented picture: the top
// left corner, the width and the height.
type FaceBox struct {
	X, Y, W, H float64
}

// SameFaceOverlap is how much two boxes of one picture overlap, as
// intersection over union, from which they are the same face: the owner's
// answer for a face is found again by it after a change of the detector,
// and a second answer for the same face replaces the first.
const SameFaceOverlap = 0.5

// faceBoxStep is what a stored box is rounded to: a millionth of the
// picture, far below a pixel, and few enough digits to be written and read
// back as the same number.
const faceBoxStep = 1e6

// Valid says whether the box lies in the picture and has an area.
func (b FaceBox) Valid() bool {
	const slack = 1e-9 // a box that ends at the picture's edge; a NaN fails every test
	return b.X >= 0 && b.Y >= 0 && b.W > 0 && b.H > 0 && b.X+b.W <= 1+slack && b.Y+b.H <= 1+slack
}

// Rounded is the box as the library stores it.
func (b FaceBox) Rounded() FaceBox {
	r := func(v float64) float64 { return math.Round(v*faceBoxStep) / faceBoxStep }
	return FaceBox{X: r(b.X), Y: r(b.Y), W: r(b.W), H: r(b.H)}
}

// Overlap is the boxes' intersection over their union, 0 to 1.
func (b FaceBox) Overlap(o FaceBox) float64 {
	w := math.Min(b.X+b.W, o.X+o.W) - math.Max(b.X, o.X)
	h := math.Min(b.Y+b.H, o.Y+o.H) - math.Max(b.Y, o.Y)
	if w <= 0 || h <= 0 {
		return 0
	}
	inter := w * h
	return inter / (b.W*b.H + o.W*o.H - inter)
}

// SameFace says whether the two boxes of one picture are the same face.
func (b FaceBox) SameFace(o FaceBox) bool { return b.Overlap(o) >= SameFaceOverlap }

// FaceAnswer is what the owner said of a face and a person tag (board 147).
type FaceAnswer string

const (
	FaceYes FaceAnswer = "yes" // this face is the tag's person
	FaceNo  FaceAnswer = "no"  // this face is not the tag's person
)

// Valid says whether the answer is one of the two.
func (a FaceAnswer) Valid() bool { return a == FaceYes || a == FaceNo }

// TagFace is the owner's answer for one face of a picture and a tag. It
// names the face by its box, not by a detector's number, so it outlives a
// change of the detector.
type TagFace struct {
	File   FileID
	Tag    TagID
	Box    FaceBox
	Answer FaceAnswer
}

// FileFaces is what a detector found in one picture: the faces in its
// order, and the size in pixels of the oriented picture it read, which
// turns a face's fractions back into pixels.
type FileFaces struct {
	Width, Height int
	Faces         []Face
}

// MaxFacesPerFile is the most faces the store keeps of one picture.
const MaxFacesPerFile = 64

// ErrBadFaces is a picture's faces the store does not keep: a picture
// without a width or a height, more than MaxFacesPerFile, a number that is
// not finite, a box that is empty or not within the picture, or a score
// outside 0 to 1.
var ErrBadFaces = errors.New("a picture's faces are at most 64 in a picture with a size, each a box within it with finite numbers and a score of 0 to 1")

// faceSlack is how far past the picture's edge a box may reach: what the
// arithmetic of a box placed at the edge leaves.
const faceSlack = 1e-9

// Check is what VectorStore.PutFaces holds a picture's faces to; its error
// is ErrBadFaces.
func (ff FileFaces) Check() error {
	if ff.Width <= 0 || ff.Height <= 0 || len(ff.Faces) > MaxFacesPerFile {
		return ErrBadFaces
	}
	for _, f := range ff.Faces {
		if !f.valid() {
			return ErrBadFaces
		}
	}
	return nil
}

func (f Face) valid() bool {
	for _, p := range f.Points {
		if !finite(p.X, p.Y) {
			return false
		}
	}
	if !finite(f.X, f.Y, f.W, f.H, f.Score) {
		return false
	}
	return f.inside() && f.Score >= 0 && f.Score <= 1
}

// inside reports whether the box has an area and lies within the picture.
func (f Face) inside() bool {
	return f.X >= 0 && f.Y >= 0 && f.W > 0 && f.H > 0 && f.X+f.W <= 1+faceSlack && f.Y+f.H <= 1+faceSlack
}

func finite(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// FaceCounts is what a detector has looked at (ADR 0065 §3): the pictures,
// those of them with a face, and the faces.
type FaceCounts struct {
	Files     int // pictures looked at, those without a face among them
	WithFaces int // pictures with one face or more
	Faces     int
}
