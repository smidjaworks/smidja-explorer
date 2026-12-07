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
