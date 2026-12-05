package faces

import (
	"math"

	c "reflib/internal/contracts"
)

// The examples of a tag recognised by face (ADR 0065 §7): which face of
// each confirmed picture is the person's.

const (
	// SameFace is the overlap from which a box the owner answered for and
	// a face a detector found are one face: the shared area over the
	// joined area.
	SameFace = 0.5
	// FirstFaces is how many faces pictures with one face must give
	// before a picture with several is guessed at.
	FirstFaces = 3
	// ClearlyNearer is how much nearer the examples the nearest face of a
	// picture must be than the next, in cosine, to be taken as the
	// person's.
	ClearlyNearer = 0.1
)

// Picture is one confirmed picture of the tag: its faces that count, each
// with its vector of unit length (nil when the recogniser has not read it
// yet), and the owner's answers for it.
type Picture struct {
	Faces   []c.Face
	Vectors [][]float32 // by the index of Faces
	Yes     []c.Face    // boxes the owner said are the person
	No      []c.Face    // boxes the owner said are not
}

// Taken is a face taken as an example or a negative: the picture's index
// and the face's.
type Taken struct {
	Picture, Face int
}

// Why a picture gave no example.
type Why int

const (
	Gave    Why = iota // it gave one
	NoFace             // no face that counts and is read, or all said not to be the person
	Waiting            // several faces, and too few examples yet to guess
	Unclear            // several faces, none clearly the person
)

// Picked is what Pick chose.
type Picked struct {
	Examples  []Taken // the person's faces, in the pictures' order
	Negatives []Taken // faces the owner said are not the person
	Why       []Why   // for each picture, by its index
}

// Pick chooses the tag's examples among its confirmed pictures. The
// owner's answer comes first: a face said to be the person is taken, one
// said not to be never is and is a negative. Without an answer a picture
// with one face left gives it; one with several gives the face nearest
// the examples of the others, once those are FirstFaces and it is
// ClearlyNearer than the next.
func Pick(pictures []Picture) Picked {
	out := Picked{Why: make([]Why, len(pictures))}
	var several []int
	for i, p := range pictures {
		left, said := p.sorted(i, &out)
		switch {
		case said:
		case len(left) == 0:
			out.Why[i] = NoFace
		case len(left) == 1:
			out.Examples = append(out.Examples, Taken{i, left[0]})
		default:
			several = append(several, i)
		}
	}
	out.guess(pictures, several)
	return out
}

// sorted takes the picture's answered faces (yes: examples; no:
// negatives) and returns the read faces left to choose among, and whether
// the owner said which face is the person: the picture is then done.
func (p Picture) sorted(i int, out *Picked) (left []int, said bool) {
	for f, face := range p.Faces {
		if f >= len(p.Vectors) || p.Vectors[f] == nil {
			continue
		}
		switch {
		case among(face, p.No):
			out.Negatives = append(out.Negatives, Taken{i, f})
		case among(face, p.Yes):
			out.Examples = append(out.Examples, Taken{i, f})
			said = true
		default:
			left = append(left, f)
		}
	}
	return left, said
}

// among says whether a face is one of the boxes answered for.
func among(face c.Face, boxes []c.Face) bool {
	for _, b := range boxes {
		if Overlap(face, b) >= SameFace {
			return true
		}
	}
	return false
}

// Overlap is the shared area of two faces' boxes over their joined area.
func Overlap(a, b c.Face) float64 {
	return iou(Box{X: a.X, Y: a.Y, W: a.W, H: a.H}, Box{X: b.X, Y: b.Y, W: b.W, H: b.H})
}

// guess answers the pictures with several faces from the examples the
// others gave; each is judged by those alone, so the order of the
// pictures does not matter.
func (out *Picked) guess(pictures []Picture, several []int) {
	if len(several) == 0 {
		return
	}
	centre, n := centre(pictures, out.Examples)
	for _, i := range several {
		if n < FirstFaces {
			out.Why[i] = Waiting
			continue
		}
		if f, ok := pictures[i].nearest(centre); ok {
			out.Examples = append(out.Examples, Taken{i, f})
		} else {
			out.Why[i] = Unclear
		}
	}
}

// centre is the mean of the examples' vectors and how many there are.
func centre(pictures []Picture, examples []Taken) ([]float64, int) {
	var sum []float64
	for _, t := range examples {
		v := pictures[t.Picture].Vectors[t.Face]
		if sum == nil {
			sum = make([]float64, len(v))
		}
		for k := range min(len(v), len(sum)) {
			sum[k] += float64(v[k])
		}
	}
	return sum, len(examples)
}

// nearest is the picture's unanswered face nearest the centre, false when
// it is not clearly nearer than the next.
func (p Picture) nearest(centre []float64) (int, bool) {
	best, at, next := math.Inf(-1), -1, math.Inf(-1)
	for f, face := range p.Faces {
		if f >= len(p.Vectors) || p.Vectors[f] == nil || among(face, p.No) {
			continue
		}
		switch cos := cosine(centre, p.Vectors[f]); {
		case cos > best:
			best, at, next = cos, f, best
		case cos > next:
			next = cos
		}
	}
	return at, at >= 0 && best-next >= ClearlyNearer
}

// cosine is the cosine of the centre and a vector, 0 when either has no
// length or they differ in size.
func cosine(centre []float64, v []float32) float64 {
	if len(centre) != len(v) {
		return 0
	}
	var dot, cc, vv float64
	for k, x := range v {
		dot += centre[k] * float64(x)
		cc += centre[k] * centre[k]
		vv += float64(x) * float64(x)
	}
	if !(cc > 0) || !(vv > 0) {
		return 0
	}
	return dot / math.Sqrt(cc*vv)
}
