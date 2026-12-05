package contracts

import (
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
