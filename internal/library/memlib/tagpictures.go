package memlib

import (
	"bytes"
	"context"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// The pictures the owner gave tags (ADR 0078).

// TagPictures lists the pictures of tags, by tag, without their copies.
func (l *Library) TagPictures(_ context.Context) ([]c.TagPicture, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.TagPicture, 0, len(l.tagPics))
	for _, tag := range slices.Sorted(maps.Keys(l.tagPics)) {
		p := l.tagPics[tag]
		p.Cut = nil
		out = append(out, p)
	}
	return out, nil
}

func (l *Library) TagPicture(_ context.Context, tag c.TagID) (c.TagPicture, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, ok := l.tagPics[tag]
	if !ok {
		return c.TagPicture{}, c.ErrNoRow
	}
	p.Cut = bytes.Clone(p.Cut)
	return p, nil
}

func (l *Library) SetTagPicture(_ context.Context, step c.StepID, p c.TagPicture) error {
	return l.inStep(step, func() error { return l.setTagPicture(p) })
}

func (l *Library) ClearTagPicture(_ context.Context, step c.StepID, tag c.TagID) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		delete(l.tagPics, tag)
		return nil
	})
}

// setTagPicture stores a tag's picture in place of the one before it.
func (l *Library) setTagPicture(p c.TagPicture) error {
	if !p.Valid() {
		return c.ErrBadTagPicture
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[p.Tag]; !ok || (p.File != 0 && l.files[p.File] == nil) {
		return c.ErrNoRow
	}
	p.Box, p.Turn, p.SetAt, p.Cut = p.Box.Rounded(), c.TurnOf(p.Turn), l.Clock(), bytes.Clone(p.Cut)
	l.tagPics[p.Tag] = p
	return nil
}

// mergeTagPicture gives into from's picture when into has none. The lock
// is held.
func (l *Library) mergeTagPicture(from, into c.TagID) {
	p, ok := l.tagPics[from]
	if _, has := l.tagPics[into]; !ok || has {
		return
	}
	delete(l.tagPics, from)
	p.Tag = into
	l.tagPics[into] = p
}

// foldTagPictures gives the file into the pictures cut from from. The lock
// is held.
func (l *Library) foldTagPictures(from, into c.FileID) {
	for tag, p := range l.tagPics {
		if p.File == from {
			p.File = into
			l.tagPics[tag] = p
		}
	}
}
