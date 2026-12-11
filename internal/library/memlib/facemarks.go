package memlib

import (
	"context"
	"maps"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// The owner's marks on a picture's faces (ADR 0065 §8), each kept rounded.

// markKey is one mark's picture, kind and box as stored.
type markKey struct {
	file c.FileID
	kind c.FaceMarkKind
	box  c.FaceBox
}

// markVal is a mark's points, has false for none, and when it was made.
type markVal struct {
	points [c.FacePoints]c.FacePoint
	has    bool
	at     time.Time
}

// mark is the mark of a key and its points.
func (k markKey) mark(v markVal) c.FaceMark {
	m := c.FaceMark{File: k.file, Kind: k.kind, Box: k.box, At: v.at}
	if v.has {
		p := v.points
		m.Points = &p
	}
	return m
}

func (l *Library) SetFaceMark(_ context.Context, step c.StepID, m c.FaceMark) error {
	if !m.Valid() {
		return c.ErrBadTagFace
	}
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.files[m.File] == nil {
			return c.ErrNoRow
		}
		m = m.Rounded()
		l.dropMarks(m.File, m.Kind, m.Box)
		v := markVal{at: m.At}
		if m.Points != nil {
			v.points, v.has = *m.Points, true
		}
		l.faceMarks[markKey{m.File, m.Kind, m.Box}] = v
		return nil
	})
}

func (l *Library) ClearFaceMark(_ context.Context, step c.StepID, file c.FileID, kind c.FaceMarkKind, box c.FaceBox) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.dropMarks(file, kind, box)
		return nil
	})
}

// dropMarks deletes the marks of the kind on the face of a picture. The
// lock is held.
func (l *Library) dropMarks(file c.FileID, kind c.FaceMarkKind, box c.FaceBox) {
	maps.DeleteFunc(l.faceMarks, func(k markKey, _ markVal) bool {
		return k.file == file && k.kind == kind && k.box.SameFace(box)
	})
}

func (l *Library) FaceMarks(_ context.Context, files []c.FileID) (map[c.FileID][]c.FaceMark, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	want := map[c.FileID]bool{}
	for _, f := range files {
		want[f] = true
	}
	out := map[c.FileID][]c.FaceMark{}
	for k, v := range l.faceMarks {
		if want[k.file] {
			out[k.file] = append(out[k.file], k.mark(v))
		}
	}
	for file := range out {
		slices.SortFunc(out[file], c.FaceMark.Compare)
	}
	return out, nil
}

func (l *Library) FaceMarkFiles(_ context.Context, kind c.FaceMarkKind) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileID{}
	for k := range l.faceMarks {
		if k.kind == kind {
			out = append(out, k.file)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// foldFaceMarks gives into the marks of from. The lock is held.
func (l *Library) foldFaceMarks(from, into c.FileID) {
	for k, v := range maps.Clone(l.faceMarks) {
		if k.file != from {
			continue
		}
		delete(l.faceMarks, k)
		k.file = into
		l.faceMarks[k] = v
	}
}
