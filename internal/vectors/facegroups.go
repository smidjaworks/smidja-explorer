package vectors

import (
	"cmp"
	"context"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// The groups of the faces no one is named for (ADR 0070 §5): how a face's
// neighbour list is stored, and the lists and groups in memory.

// faceNeighbourBytes is one entry of a stored face's list: the picture as
// an int64, the face's number as a uint16 and the similarity as a half,
// little endian.
const faceNeighbourBytes = 8 + 2 + BytesPerDim

// EncodeFaceNeighbours is a face's list as stored.
func EncodeFaceNeighbours(list []c.FaceNeighbour) []byte {
	out := make([]byte, len(list)*faceNeighbourBytes)
	for i, n := range list {
		at := out[i*faceNeighbourBytes:]
		binary.LittleEndian.PutUint64(at, uint64(n.Face.File))
		binary.LittleEndian.PutUint16(at[8:], uint16(n.Face.Face))
		binary.LittleEndian.PutUint16(at[10:], ToHalf(n.Similarity))
	}
	return out
}

// DecodeFaceNeighbours reads what EncodeFaceNeighbours wrote.
func DecodeFaceNeighbours(stored []byte) ([]c.FaceNeighbour, error) {
	if len(stored)%faceNeighbourBytes != 0 {
		return nil, fmt.Errorf("a stored face list of %d bytes is not a whole number of entries", len(stored))
	}
	out := make([]c.FaceNeighbour, len(stored)/faceNeighbourBytes)
	for i := range out {
		at := stored[i*faceNeighbourBytes:]
		out[i] = c.FaceNeighbour{
			Face: c.FaceRef{
				File: c.FileID(binary.LittleEndian.Uint64(at)),
				Face: int(binary.LittleEndian.Uint16(at[8:])),
			},
			Similarity: FromHalf(binary.LittleEndian.Uint16(at[10:])),
		}
	}
	return out, nil
}

// RoundedFaceNeighbours is a list as it comes back from a store: each
// similarity at half precision, in a slice of its own.
func RoundedFaceNeighbours(n c.FaceNeighbours) c.FaceNeighbours {
	list := make([]c.FaceNeighbour, len(n.List))
	for i, x := range n.List {
		list[i] = c.FaceNeighbour{Face: x.Face, Similarity: FromHalf(ToHalf(x.Similarity))}
	}
	return c.FaceNeighbours{Face: n.Face, List: list}
}

// SortFaceGroups puts groups in the stores' order: largest first, then by
// representative.
func SortFaceGroups(groups []c.FaceGroup) {
	slices.SortFunc(groups, func(a, b c.FaceGroup) int { return cmp.Or(cmp.Compare(b.Size, a.Size), a.Face.Compare(b.Face)) })
}

func (s *Memory) PutFaceNeighbours(_ context.Context, model string, lists []c.FaceNeighbours, gone []c.FaceRef) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.faceLists[model] == nil {
		s.faceLists[model] = map[c.FaceRef]c.FaceNeighbours{}
	}
	for _, f := range gone {
		delete(s.faceLists[model], f)
	}
	for _, n := range lists {
		s.faceLists[model][n.Face] = RoundedFaceNeighbours(n)
	}
	return nil
}

// EachFaceNeighbours calls fn outside the store's lock.
func (s *Memory) EachFaceNeighbours(_ context.Context, model string, fn func(c.FaceNeighbours) error) error {
	s.mu.RLock()
	lists := slices.SortedFunc(maps.Values(s.faceLists[model]), func(a, b c.FaceNeighbours) int { return a.Face.Compare(b.Face) })
	s.mu.RUnlock()
	for _, n := range lists {
		if err := fn(RoundedFaceNeighbours(n)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Memory) ReplaceFaceGroups(_ context.Context, model string, groups []c.FaceGroup) error {
	kept := make([]c.FaceGroup, len(groups))
	for i, g := range groups {
		members := slices.SortedFunc(slices.Values(g.Members), c.FaceRef.Compare)
		kept[i] = c.FaceGroup{Face: g.Face, Size: len(members), Members: members, Alike: FromHalf(ToHalf(g.Alike))}
	}
	SortFaceGroups(kept)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.faceGroups[model] = kept
	return nil
}

func (s *Memory) FaceGroups(_ context.Context, model string) ([]c.FaceGroup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]c.FaceGroup, len(s.faceGroups[model]))
	for i, g := range s.faceGroups[model] {
		g.Members = slices.Clone(g.Members)
		out[i] = g
	}
	return out, nil
}

// dropFaceGroupsOf takes the files' faces out of every list and group
// kept: a list of a face of theirs goes, and a group loses its members
// there; a group whose representative goes goes whole. The lock is held.
func (s *Memory) dropFaceGroupsOf(gone func(c.FileID) bool) {
	for _, lists := range s.faceLists {
		maps.DeleteFunc(lists, func(f c.FaceRef, _ c.FaceNeighbours) bool { return gone(f.File) })
	}
	for model, groups := range s.faceGroups {
		kept := []c.FaceGroup{}
		for _, g := range groups {
			if gone(g.Face.File) {
				continue
			}
			g.Members = slices.DeleteFunc(slices.Clone(g.Members), func(f c.FaceRef) bool { return gone(f.File) })
			g.Size = len(g.Members)
			kept = append(kept, g)
		}
		SortFaceGroups(kept)
		s.faceGroups[model] = kept
	}
}
