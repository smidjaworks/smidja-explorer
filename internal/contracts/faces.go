package contracts

import "context"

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
