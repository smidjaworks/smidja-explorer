package faces

import (
	"slices"

	c "reflib/internal/contracts"
)

// The owner's marks on a picture's faces (ADR 0065 §8, board 156): a face
// found that is not a face, and a face drawn by hand, read for by the
// detector inside its box.

// Marked is a picture's faces with the owner's marks read into them: a
// face the detector found that a mark not a face names is Declined, and so
// is a face drawn that no mark drawn names any more (its mark was undone),
// until the picture's faces are put again (WithDrawn). The numbers stay.
func Marked(ff c.FileFaces, marks []c.FaceMark) c.FileFaces {
	if len(marks) == 0 && !slices.ContainsFunc(ff.Faces, func(f c.Face) bool { return f.Drawn }) {
		return ff
	}
	ff.Faces = slices.Clone(ff.Faces)
	for i, f := range ff.Faces {
		kind := c.FaceNotFace
		if f.Drawn {
			kind = c.FaceDrawn
		}
		named := slices.ContainsFunc(marks, func(m c.FaceMark) bool { return m.Marks(kind, f.Box()) })
		ff.Faces[i].Declined = named != f.Drawn
	}
	return ff
}

// WithDrawn is what a picture's faces are to be: those given, without the
// faces drawn that no mark names, and after them each face a mark drawn
// names that is not among them, in the order of the marks. changed says
// whether that differs from the faces given.
func WithDrawn(have []c.Face, marks []c.FaceMark) (faces []c.Face, changed bool) {
	for _, f := range have {
		if f.Drawn && !slices.ContainsFunc(marks, func(m c.FaceMark) bool { return m.Marks(c.FaceDrawn, f.Box()) }) {
			changed = true
			continue
		}
		faces = append(faces, f)
	}
	for _, m := range marks {
		if m.Kind != c.FaceDrawn || slices.ContainsFunc(faces, func(f c.Face) bool { return f.Box().SameFace(m.Box) }) {
			continue
		}
		faces, changed = append(faces, DrawnFace(m)), true
	}
	return faces, changed
}

// DrawnFace is the face of a mark drawn: its box, a score of 1, and the
// points the detector found inside it, or none found, Centred's.
func DrawnFace(m c.FaceMark) c.Face {
	f := c.Face{X: m.Box.X, Y: m.Box.Y, W: m.Box.W, H: m.Box.H, Score: 1, Drawn: true, Points: Centred(m.Box)}
	if m.Points != nil {
		f.Points = *m.Points
	}
	return f
}

// centred are where a face's five points lie in a box drawn round it, as
// fractions of the box, the person's right first: the eyes, the nose's
// tip, the corners of the mouth.
var centred = [c.FacePoints][2]float64{{0.32, 0.4}, {0.68, 0.4}, {0.5, 0.58}, {0.36, 0.76}, {0.64, 0.76}}

// Centred are the five points a face drawn is read by when the detector
// found no face inside its box: where a face turned to the camera has them
// in a box drawn round it. The match may be weaker for it.
func Centred(box c.FaceBox) [c.FacePoints]c.FacePoint {
	var out [c.FacePoints]c.FacePoint
	for i, p := range centred {
		out[i] = c.FacePoint{X: box.X + p[0]*box.W, Y: box.Y + p[1]*box.H}
	}
	return out
}

// Widen is how much a box drawn is widened for the detector: the side of
// the square looked in is this many times the box's longer side, so the
// whole face and some of what is round it are in view.
const Widen = 1.5

// Region is the matrix that warps the square round a box drawn, Widen
// times its longer side, into a detector's square input of size pixels,
// from a picture of width by height pixels. As Align's, it counts from the
// centre of the top left pixel on both sides.
func Region(box c.FaceBox, width, height, size int) Matrix {
	w, h := float64(width), float64(height)
	side := Widen * max(box.W*w, box.H*h)
	x0, y0 := (box.X+box.W/2)*w-side/2, (box.Y+box.H/2)*h-side/2
	k := float64(size) / side
	return Matrix{k, 0, 0, k, k*(0.5-x0) - 0.5, k*(0.5-y0) - 0.5}
}

// PlaceIn puts a box of a detector's input, made by Region's matrix m,
// back in the picture of width by height pixels, as fractions of it, cut
// to the picture as Place cuts; ok is false when nothing of it is inside,
// or the matrix is not Region's (no scale, or a turn).
func PlaceIn(b Box, m Matrix, width, height int) (c.Face, bool) {
	k := m[0]
	if !(k > 0) || m[1] != 0 || m[2] != 0 || m[3] != k || width <= 0 || height <= 0 || !m.finite() {
		return c.Face{}, false
	}
	// An edge of the input at u is at (u - tx - 0.5)/k + 0.5 of the picture.
	x := func(u float64) float64 { return (u-m[4]-0.5)/k + 0.5 }
	y := func(v float64) float64 { return (v-m[5]-0.5)/k + 0.5 }
	w, h := float64(width), float64(height)
	x0, y0 := max(x(b.X), 0), max(y(b.Y), 0)
	x1, y1 := min(x(b.X+b.W), w), min(y(b.Y+b.H), h)
	if !(x1 > x0) || !(y1 > y0) {
		return c.Face{}, false
	}
	face := c.Face{X: x0 / w, Y: y0 / h, W: (x1 - x0) / w, H: (y1 - y0) / h, Score: b.Score}
	for i, p := range b.Points {
		face.Points[i] = c.FacePoint{X: x(p[0]) / w, Y: y(p[1]) / h}
	}
	return face, true
}

// Inside is the face among those found round a box drawn that the box is
// drawn round: its middle inside the box, the one overlapping the box
// most; ok is false for none.
func Inside(found []c.Face, box c.FaceBox) (c.Face, bool) {
	best, at := 0.0, -1
	for i, f := range found {
		mx, my := f.X+f.W/2, f.Y+f.H/2
		in := mx >= box.X && mx <= box.X+box.W && my >= box.Y && my <= box.Y+box.H
		if o := f.Box().Overlap(box); in && o > best {
			best, at = o, i
		}
	}
	if at < 0 {
		return c.Face{}, false
	}
	return found[at], true
}
