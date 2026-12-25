// Package facegroups groups the faces no one has named (ADR 0070): faces
// of a recogniser's that are no tag's example and carry no answer of the
// owner's that names them, put together where they look like one person.
// It names no one: a group says "these look alike", and the owner says
// who. Pure and deterministic: the same faces, vectors and answers give
// the same groups, whatever order the faces arrived in.
//
// The method: for each face its K nearest among the others, exactly; two
// faces are a pair when each is among the other's nearest and their
// cosine is at least the recogniser's cut; the pairs are taken most alike
// first, and a pair joins the sets its faces are in unless the owner said
// two of their faces are not the same person, or the faces of one set are
// on the whole less like the faces of the other than the cut; a set of
// MinSize faces or more is a group, named by the face nearest its middle.
//
// Points are a recogniser's face vectors by contracts.FaceRef. State keeps
// each face's 10 nearest as faces are put and removed (Build, Restore, Put,
// Remove; Changed and Gone are what is written back); State.Groups makes the
// groups, the cut being models.CatalogueEntry.GroupCut and the owner's apart
// pairs Options.Apart. Fuzzed. Its check on real faces is
// internal/models/real_facegroups_test.go. The census, the job and the Faces
// view's calls are internal/app/facecensus.go, facegroupsjob.go,
// facesview.go and facesanswers.go; the tab is frontend/src/faceview.ts and
// views/Faces*.tsx.
package facegroups

import (
	"slices"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// Points are the faces looked at, one vector each, of unit length, at
// half precision as the store keeps them.
type Points struct {
	refs []c.FaceRef
	vecs [][]uint16
	at   map[c.FaceRef]int
}

// Put adds a face's vector, or replaces it. False, and nothing kept, for
// a vector without a length or of another size than the faces before it.
func (p *Points) Put(face c.FaceRef, vec []float32) bool {
	half, ok := kept(vec)
	if !ok || (len(p.vecs) > 0 && len(half) != len(p.vecs[0])) {
		return false
	}
	if k, has := p.at[face]; has {
		p.vecs[k] = half
		return true
	}
	if p.at == nil {
		p.at = map[c.FaceRef]int{}
	}
	p.at[face] = len(p.refs)
	p.refs = append(p.refs, face)
	p.vecs = append(p.vecs, half)
	return true
}

// kept is a vector as the points keep it: a unit one, at half precision.
func kept(vec []float32) ([]uint16, bool) {
	unit, ok := vectors.Normalised(vec)
	if !ok {
		return nil, false
	}
	half := make([]uint16, len(unit))
	for j, f := range unit {
		half[j] = vectors.ToHalf(f)
	}
	return half, true
}

// Same reports whether the face is among them with this vector.
func (p *Points) Same(face c.FaceRef, vec []float32) bool {
	k, has := p.at[face]
	if !has {
		return false
	}
	half, ok := kept(vec)
	return ok && slices.Equal(half, p.vecs[k])
}

// drop takes a face away; the last face takes its place.
func (p *Points) drop(face c.FaceRef) {
	k, ok := p.at[face]
	if !ok {
		return
	}
	last := len(p.refs) - 1
	p.refs[k], p.vecs[k] = p.refs[last], p.vecs[last]
	p.at[p.refs[k]] = k
	p.refs, p.vecs = p.refs[:last], p.vecs[:last]
	delete(p.at, face)
}

// Len is how many faces there are.
func (p *Points) Len() int { return len(p.refs) }

// Has reports whether the face is among them.
func (p *Points) Has(face c.FaceRef) bool { _, ok := p.at[face]; return ok }

// Faces are the faces, by picture and number.
func (p *Points) Faces() []c.FaceRef {
	out := slices.Clone(p.refs)
	slices.SortFunc(out, c.FaceRef.Compare)
	return out
}

// Similarity is the cosine of two faces; ok is false when one of them is
// not among the points.
func (p *Points) Similarity(a, b c.FaceRef) (float32, bool) {
	ka, okA := p.at[a]
	kb, okB := p.at[b]
	if !okA || !okB {
		return 0, false
	}
	return vectors.Dot(p.vecs[kb], p.wide(ka)), true
}

// wide is point k's vector as float32 numbers, in a new slice.
func (p *Points) wide(k int) []float32 { return vectors.WidenAll(p.vecs[k]) }
