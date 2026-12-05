package contracts

import "math"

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
