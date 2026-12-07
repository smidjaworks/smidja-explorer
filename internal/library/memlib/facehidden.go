package memlib

import (
	"context"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// The faces of groups of strangers the owner hid (ADR 0070 §4), each kept
// rounded.

func (l *Library) SetFacesHidden(_ context.Context, step c.StepID, faces []c.FaceSpot) error {
	for _, f := range faces {
		if !f.Box.Valid() {
			return c.ErrBadTagFace
		}
	}
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		for _, f := range faces {
			if l.files[f.File] == nil {
				return c.ErrNoRow
			}
		}
		for _, f := range faces {
			l.setFaceHidden(f.Rounded())
		}
		return nil
	})
}

// setFaceHidden keeps a face unless it is hidden already. The lock is
// held.
func (l *Library) setFaceHidden(f c.FaceSpot) {
	for k := range l.facesHid {
		if k.Same(f) {
			return
		}
	}
	l.facesHid[f] = true
}

func (l *Library) ClearFacesHidden(_ context.Context, step c.StepID, faces []c.FaceSpot) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		maps.DeleteFunc(l.facesHid, func(k c.FaceSpot, _ bool) bool {
			return slices.ContainsFunc(faces, k.Same)
		})
		return nil
	})
}

func (l *Library) FacesHidden(_ context.Context) ([]c.FaceSpot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.SortedFunc(maps.Keys(l.facesHid), c.FaceSpot.Compare), nil
}

// foldFacesHidden gives into the hidden faces of from. The lock is held.
func (l *Library) foldFacesHidden(from, into c.FileID) {
	for k := range maps.Clone(l.facesHid) {
		if k.File != from {
			continue
		}
		delete(l.facesHid, k)
		k.File = into
		l.facesHid[k] = true
	}
}
