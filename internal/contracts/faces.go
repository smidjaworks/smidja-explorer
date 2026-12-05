package contracts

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
