package contracts

import "cmp"

// Groups of unnamed faces (ADR 0070)

// FaceRef names a found face: the picture and the face's number in it,
// from 1, which is the index of its vector's view (ViewFace).
type FaceRef struct {
	File FileID
	Face int
}

// Compare orders faces by picture, then by number.
func (r FaceRef) Compare(o FaceRef) int {
	return cmp.Or(cmp.Compare(r.File, o.File), cmp.Compare(r.Face, o.Face))
}

// FaceNeighbour is a face like another, with their cosine similarity.
type FaceNeighbour struct {
	Face       FaceRef
	Similarity float32
}

// FaceNeighbours is a face's nearest among the unnamed faces, nearest
// first, then by picture and number.
type FaceNeighbours struct {
	Face FaceRef
	List []FaceNeighbour
}

// FacePair is two faces the owner said are not the same person. It means
// the same either way round.
type FacePair struct {
	A, B FaceRef
}

// FaceGroup is unnamed faces that look like one person, named by its
// representative, the face nearest their middle.
type FaceGroup struct {
	Face    FaceRef
	Size    int
	Members []FaceRef // by picture, then by number
	// Alike is the other members' mean cosine similarity to the
	// representative: how alike the group is; 1 is never reached.
	Alike float32
}

// FaceSpot is a face named by its picture and its box, as the owner's
// answers name it, so an answer outlives a change of the detector.
type FaceSpot struct {
	File FileID
	Box  FaceBox
}

// Compare orders faces by picture, then by box (y, then x).
func (s FaceSpot) Compare(o FaceSpot) int {
	return cmp.Or(cmp.Compare(s.File, o.File), cmp.Compare(s.Box.Y, o.Box.Y), cmp.Compare(s.Box.X, o.Box.X),
		cmp.Compare(s.Box.W, o.Box.W), cmp.Compare(s.Box.H, o.Box.H))
}

// Same says whether two spots are one face: one picture, the same face's
// box (FaceBox.SameFace).
func (s FaceSpot) Same(o FaceSpot) bool { return s.File == o.File && s.Box.SameFace(o.Box) }

// Rounded is the spot as the store keeps it, the box rounded.
func (s FaceSpot) Rounded() FaceSpot { return FaceSpot{File: s.File, Box: s.Box.Rounded()} }

// FaceApart is the owner's answer that two faces are not the same person
// (ADR 0070 §4): it means the same either way round, and the store keeps
// it with A before B (Ordered).
type FaceApart struct {
	A, B FaceSpot
}

// Ordered is the answer with its faces in the order the store keeps:
// A before B by picture and box.
func (a FaceApart) Ordered() FaceApart {
	if a.B.Compare(a.A) < 0 {
		return FaceApart{A: a.B, B: a.A}
	}
	return a
}

// Valid says whether both boxes lie in their pictures and the two are not
// one face.
func (a FaceApart) Valid() bool {
	return a.A.Box.Valid() && a.B.Box.Valid() && (a.A.File != a.B.File || !a.A.Box.SameFace(a.B.Box))
}

// Rounded is the answer as the store keeps it: the boxes rounded, in
// order.
func (a FaceApart) Rounded() FaceApart {
	return FaceApart{A: FaceSpot{a.A.File, a.A.Box.Rounded()}, B: FaceSpot{a.B.File, a.B.Box.Rounded()}}.Ordered()
}

// Same says whether two answers name the same two faces, either way round.
func (a FaceApart) Same(o FaceApart) bool {
	return (a.A.Same(o.A) && a.B.Same(o.B)) || (a.A.Same(o.B) && a.B.Same(o.A))
}
