package vectors

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"slices"

	c "reflib/internal/contracts"
)

// The faces of the pictures (ADR 0065 §5): how a face's points are stored,
// what a face takes, and the faces in memory.

// pointsBytes is the stored length of a face's points: an x and a y for
// each, as float64, little endian.
const pointsBytes = c.FacePoints * 2 * 8

// FaceBytes is what one face takes as stored: its box and score as five
// float64 and its points. ModelBytes counts a detector's faces by it.
const FaceBytes = 5*8 + pointsBytes

// EncodePoints is a face's points as stored.
func EncodePoints(points [c.FacePoints]c.FacePoint) []byte {
	out := make([]byte, 0, pointsBytes)
	for _, p := range points {
		out = binary.LittleEndian.AppendUint64(out, math.Float64bits(p.X))
		out = binary.LittleEndian.AppendUint64(out, math.Float64bits(p.Y))
	}
	return out
}

// DecodePoints reads what EncodePoints wrote; a value of another length is
// an error.
func DecodePoints(b []byte) (points [c.FacePoints]c.FacePoint, err error) {
	if len(b) != pointsBytes {
		return points, fmt.Errorf("a face's points of %d bytes, want %d", len(b), pointsBytes)
	}
	for i := range points {
		points[i].X = math.Float64frombits(binary.LittleEndian.Uint64(b[i*16:]))
		points[i].Y = math.Float64frombits(binary.LittleEndian.Uint64(b[i*16+8:]))
	}
	return points, nil
}

func (s *Memory) PutFaces(_ context.Context, model string, file c.FileID, found c.FileFaces) error {
	if err := found.Check(); err != nil {
		return err
	}
	s.deleteWhere(func(k key) bool { return k.file == file && k.kind == c.ViewFace })
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.faces[model] == nil {
		s.faces[model] = map[c.FileID]c.FileFaces{}
	}
	found.Faces = slices.Clone(found.Faces)
	for i := range found.Faces {
		found.Faces[i].Declined = false // the app's, never kept
	}
	s.faces[model][file] = found
	s.dropFaceGroupsOf(func(f c.FileID) bool { return f == file })
	return nil
}

func (s *Memory) AddFace(_ context.Context, model string, file c.FileID, face c.Face) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, seen := s.faces[model][file]
	if !seen {
		return 0, c.ErrNoRow
	}
	face.Declined = false // the app's, never kept
	probe := c.FileFaces{Width: found.Width, Height: found.Height, Faces: []c.Face{face}}
	if len(found.Faces) >= c.MaxFacesPerFile || probe.Check() != nil {
		return 0, c.ErrBadFaces
	}
	found.Faces = append(slices.Clone(found.Faces), face)
	s.faces[model][file] = found
	return len(found.Faces), nil
}

func (s *Memory) Faces(_ context.Context, model string, files []c.FileID) (map[c.FileID]c.FileFaces, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[c.FileID]c.FileFaces{}
	for _, f := range files {
		if found, seen := s.faces[model][f]; seen {
			found.Faces = slices.Clone(found.Faces)
			out[f] = found
		}
	}
	return out, nil
}

func (s *Memory) FacesSeen(_ context.Context, model string, files []c.FileID) (map[c.FileID]int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[c.FileID]int{}
	for _, f := range files {
		if found, seen := s.faces[model][f]; seen {
			out[f] = len(found.Faces)
		}
	}
	return out, nil
}

func (s *Memory) CountFaces(_ context.Context, model string) (c.FaceCounts, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var n c.FaceCounts
	for _, found := range s.faces[model] {
		n.Files++
		n.Faces += len(found.Faces)
		if len(found.Faces) > 0 {
			n.WithFaces++
		}
	}
	return n, nil
}

// dropDetector removes a detector's faces and looks, and the face vectors
// of the pictures no other detector has looked at.
func (s *Memory) dropDetector(model string) {
	s.mu.Lock()
	seen := s.faces[model]
	delete(s.faces, model)
	for file := range seen {
		if s.lookedAt(file) {
			delete(seen, file)
		}
	}
	s.mu.Unlock()
	s.deleteWhere(func(k key) bool { _, gone := seen[k.file]; return gone && k.kind == c.ViewFace })
}

// lookedAt reports whether any detector has looked at the file; the
// caller holds the lock.
func (s *Memory) lookedAt(file c.FileID) bool {
	for _, files := range s.faces {
		if _, seen := files[file]; seen {
			return true
		}
	}
	return false
}

// faceBytes is what the model's faces take as stored; the caller holds
// the lock.
func (s *Memory) faceBytes(model string) int64 {
	var n int64
	for _, found := range s.faces[model] {
		n += int64(len(found.Faces)) * FaceBytes
	}
	return n
}
