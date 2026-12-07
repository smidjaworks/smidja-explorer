package memlib

import (
	"context"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// The owner's answers that two faces are not the same person (ADR 0070
// §4), each pair kept rounded and one way round.

func (l *Library) SetFacesApart(_ context.Context, step c.StepID, pairs []c.FaceApart) error {
	for _, p := range pairs {
		if !p.Valid() {
			return c.ErrBadTagFace
		}
	}
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		for _, p := range pairs {
			if l.files[p.A.File] == nil || l.files[p.B.File] == nil {
				return c.ErrNoRow
			}
		}
		for _, p := range pairs {
			l.setFaceApart(p.Rounded())
		}
		return nil
	})
}

// setFaceApart keeps a pair unless its two faces have one. The lock is
// held.
func (l *Library) setFaceApart(p c.FaceApart) {
	for k := range l.facesApart {
		if k.Same(p) {
			return
		}
	}
	l.facesApart[p] = true
}

func (l *Library) FacesApart(_ context.Context) ([]c.FaceApart, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := slices.Collect(maps.Keys(l.facesApart))
	slices.SortFunc(out, func(a, b c.FaceApart) int {
		if n := a.A.Compare(b.A); n != 0 {
			return n
		}
		return a.B.Compare(b.B)
	})
	return out, nil
}

// foldFacesApart gives into the answers of from, on either side. The lock
// is held.
func (l *Library) foldFacesApart(from, into c.FileID) {
	for k := range maps.Clone(l.facesApart) {
		if k.A.File != from && k.B.File != from {
			continue
		}
		delete(l.facesApart, k)
		if k.A.File == from {
			k.A.File = into
		}
		if k.B.File == from {
			k.B.File = into
		}
		l.facesApart[k] = true
	}
}
