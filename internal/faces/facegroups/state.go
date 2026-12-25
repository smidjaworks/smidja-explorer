package facegroups

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// K is how many nearest faces a face's list holds.
const K = 10

// State is the faces and each one's K nearest among the others, kept
// exact as faces come and go: after any run of Put and Remove the lists
// are those Build makes of the same faces, so the groups are too.
type State struct {
	p       *Points
	lists   map[c.FaceRef][]c.FaceNeighbour
	changed map[c.FaceRef]bool
	gone    map[c.FaceRef]bool
}

// New is a state without faces.
func New() *State { return Restore(&Points{}, nil) }

// Build makes every face's list from nothing: a scan of the others for
// each face, the heavy job for a recogniser's first run.
func Build(ctx context.Context, p *Points) (*State, error) {
	lists := make([][]c.FaceNeighbour, p.Len())
	if err := vectors.Each(ctx, p.Len(), func(k int) { lists[k] = p.nearest(k) }); err != nil {
		return nil, err
	}
	s := empty(p)
	for k, list := range lists {
		s.lists[p.refs[k]] = list
		s.changed[p.refs[k]] = true
	}
	return s, nil
}

// Restore is the state of the faces and the lists stored for them. The
// lists are trusted where they name faces still there with the vectors
// they had: a face read again since has none, its list having gone with its
// old vector. A face gone or without a list leaves the others' lists, and a
// face without a list gets one, as Remove and Put do it.
func Restore(p *Points, lists []c.FaceNeighbours) *State {
	s := empty(p)
	for _, n := range lists {
		if p.Has(n.Face) {
			s.lists[n.Face] = slices.Clone(n.List)
		} else {
			s.gone[n.Face] = true
		}
	}
	s.refill(func(f c.FaceRef) bool { _, listed := s.lists[f]; return !listed })
	for _, f := range p.Faces() {
		if _, ok := s.lists[f]; !ok {
			s.add(f)
		}
	}
	return s
}

func empty(p *Points) *State {
	return &State{p: p, lists: make(map[c.FaceRef][]c.FaceNeighbour, p.Len()), changed: map[c.FaceRef]bool{}, gone: map[c.FaceRef]bool{}}
}

// Has reports whether the face is among the state's.
func (s *State) Has(face c.FaceRef) bool { return s.p.Has(face) }

// Same reports whether the face is among the state's with this vector: one
// read again since has another, and is Put again.
func (s *State) Same(face c.FaceRef, vec []float32) bool { return s.p.Same(face, vec) }

// Len is how many faces the state holds.
func (s *State) Len() int { return s.p.Len() }

// Put adds a face with its vector, or places it again with another: its
// own list by a scan of the others, and its place in the list of every
// face it is nearer to than that face's last. False for a vector Points
// does not take.
func (s *State) Put(face c.FaceRef, vec []float32) bool {
	if s.p.Has(face) {
		s.Remove(face)
	}
	if !s.p.Put(face, vec) {
		return false
	}
	delete(s.gone, face)
	s.add(face)
	return true
}

// add gives a face among the points its list and offers it to the others.
func (s *State) add(face c.FaceRef) {
	k := s.p.at[face]
	q := s.p.wide(k)
	top := conv.NewTopN(K, nearer)
	for o, ref := range s.p.refs {
		if o == k {
			continue
		}
		sim := vectors.Dot(s.p.vecs[o], q)
		top.Push(c.FaceNeighbour{Face: ref, Similarity: sim})
		s.offer(ref, c.FaceNeighbour{Face: face, Similarity: sim})
	}
	s.lists[face] = top.Sorted()
	s.changed[face] = true
}

// offer gives a face a new neighbour, kept when its list is short or the
// new one is nearer than its last; a list that has it already stays.
func (s *State) offer(face c.FaceRef, n c.FaceNeighbour) {
	own, ok := s.lists[face]
	if !ok || (len(own) >= K && nearer(n, own[len(own)-1]) >= 0) {
		return
	}
	at, has := slices.BinarySearchFunc(own, n, nearer)
	if has {
		return
	}
	own = slices.Insert(slices.Clone(own), at, n)
	s.lists[face] = own[:min(K, len(own))]
	s.changed[face] = true
}

// Remove takes faces away: a face named, or gone with its picture. Each
// list that named one of them is made again by a scan.
func (s *State) Remove(faces ...c.FaceRef) {
	out := map[c.FaceRef]bool{}
	for _, f := range faces {
		if s.p.Has(f) {
			out[f] = true
			s.p.drop(f)
			delete(s.lists, f)
			delete(s.changed, f)
			s.gone[f] = true
		}
	}
	if len(out) > 0 {
		s.refill(func(f c.FaceRef) bool { return out[f] })
	}
}

// refill makes again each list that names a face gone.
func (s *State) refill(gone func(c.FaceRef) bool) {
	for face, list := range s.lists {
		if slices.ContainsFunc(list, func(n c.FaceNeighbour) bool { return gone(n.Face) }) {
			s.lists[face] = s.p.nearest(s.p.at[face])
			s.changed[face] = true
		}
	}
}

// Lists are every face's list, by picture and number.
func (s *State) Lists() []c.FaceNeighbours {
	out := make([]c.FaceNeighbours, 0, len(s.lists))
	for f, list := range s.lists {
		out = append(out, c.FaceNeighbours{Face: f, List: slices.Clone(list)})
	}
	slices.SortFunc(out, func(a, b c.FaceNeighbours) int { return a.Face.Compare(b.Face) })
	return out
}

// Changed are the lists made or changed, and Gone the faces taken away,
// since the state was made or Saved was called: what is written back.
func (s *State) Changed() []c.FaceNeighbours {
	out := make([]c.FaceNeighbours, 0, len(s.changed))
	for f := range s.changed {
		out = append(out, c.FaceNeighbours{Face: f, List: slices.Clone(s.lists[f])})
	}
	slices.SortFunc(out, func(a, b c.FaceNeighbours) int { return a.Face.Compare(b.Face) })
	return out
}

// Gone are the faces taken away and not put again, by picture and number.
func (s *State) Gone() []c.FaceRef {
	out := make([]c.FaceRef, 0, len(s.gone))
	for f := range s.gone {
		out = append(out, f)
	}
	slices.SortFunc(out, c.FaceRef.Compare)
	return out
}

// Saved forgets what Changed and Gone list: they were written.
func (s *State) Saved() {
	clear(s.changed)
	clear(s.gone)
}

// nearest are the K faces most like point k, nearest first, then by
// picture and number.
func (p *Points) nearest(k int) []c.FaceNeighbour {
	q := p.wide(k)
	top := conv.NewTopN(K, nearer)
	for o, ref := range p.refs {
		if o != k {
			top.Push(c.FaceNeighbour{Face: ref, Similarity: vectors.Dot(p.vecs[o], q)})
		}
	}
	return top.Sorted()
}

// nearer orders neighbours nearest first, then by picture and number.
func nearer(a, b c.FaceNeighbour) int {
	return cmp.Or(cmp.Compare(b.Similarity, a.Similarity), a.Face.Compare(b.Face))
}

// Faces are the state's faces, by picture and number.
func (s *State) Faces() []c.FaceRef { return s.p.Faces() }
