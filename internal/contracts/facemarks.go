package contracts

import (
	"cmp"
	"time"
)

// The owner's marks on a picture's faces (ADR 0065 §8, board 156): a face
// the detector found that is not a face, and a face the owner drew where
// the detector found none.

// FaceMarkKind is what a mark says of a face.
type FaceMarkKind string

const (
	// FaceNotFace is a face the detector found that is not one: never
	// shown, read, matched, grouped or taken as an example.
	FaceNotFace FaceMarkKind = "not_face"
	// FaceDrawn is a face the owner drew: kept among the picture's faces
	// and read as a found face is.
	FaceDrawn FaceMarkKind = "drawn"
)

// Valid says whether the kind is one of the two.
func (k FaceMarkKind) Valid() bool { return k == FaceNotFace || k == FaceDrawn }

// FaceMark is the owner's mark on one face of a picture, by its box, so it
// outlives a change of the detector: a found face that is the same face
// (FaceBox.SameFace) is the face marked. A face drawn has the five points
// the detector found inside its box, or nil when it found none: then the
// face is read by its box alone (faces.Centred). At is when the owner made
// it (board 212, Marked by you), the zero time for a mark made before the
// store kept it.
type FaceMark struct {
	File   FileID
	Kind   FaceMarkKind
	Box    FaceBox
	Points *[FacePoints]FacePoint
	At     time.Time
}

// Valid says whether the mark can be stored: a kind, a box in the picture,
// finite points, and points only on a face drawn.
func (m FaceMark) Valid() bool {
	if !m.Kind.Valid() || !m.Box.Valid() {
		return false
	}
	if m.Points == nil {
		return true
	}
	for _, p := range m.Points {
		if !finite(p.X, p.Y) {
			return false
		}
	}
	return m.Kind == FaceDrawn
}

// Rounded is the mark as the store keeps it, the box rounded.
func (m FaceMark) Rounded() FaceMark {
	m.Box = m.Box.Rounded()
	if m.Points != nil {
		p := *m.Points
		m.Points = &p
	}
	return m
}

// Compare orders the marks of pictures by picture, then by box (y, then
// x), then by kind.
func (m FaceMark) Compare(o FaceMark) int {
	return cmp.Or(FaceSpot{m.File, m.Box}.Compare(FaceSpot{o.File, o.Box}), cmp.Compare(m.Kind, o.Kind))
}

// Marks says whether the mark is of the kind and on the face of the box.
func (m FaceMark) Marks(kind FaceMarkKind, box FaceBox) bool {
	return m.Kind == kind && m.Box.SameFace(box)
}
