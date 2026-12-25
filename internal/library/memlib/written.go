package memlib

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// The metadata files the app wrote (ADR 0061 §5.4), by what they describe;
// found by path too, for an undo.

// writtenKey is a record's identity.
type writtenKey struct {
	kind     c.WrittenKind
	file     c.FileID
	sequence string
}

func keyOfWritten(f c.WrittenFile) writtenKey {
	if f.Kind == c.WrittenSequence {
		return writtenKey{kind: f.Kind, sequence: f.Sequence}
	}
	return writtenKey{kind: f.Kind, file: f.File}
}

func (l *Library) RecordWritten(_ context.Context, files []c.WrittenFile) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.written == nil {
		l.written = map[writtenKey]c.WrittenFile{}
	}
	for _, f := range files {
		if f.Kind == c.WrittenSequence {
			f.File = 0
		} else {
			f.Sequence = ""
		}
		l.written[keyOfWritten(f)] = f
	}
	return nil
}

func (l *Library) KeepHeld(_ context.Context, step c.StepID, held map[string]c.HeldFile) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(held) == 0 {
		return nil
	}
	s := l.step(step)
	if s == nil {
		return c.ErrNoRow
	}
	if s.held == nil {
		s.held = map[string]c.HeldFile{}
	}
	for path, h := range held {
		h.Data = slices.Clone(h.Data)
		s.held[path] = h
	}
	return nil
}

func (l *Library) HeldBefore(_ context.Context, step c.StepID) (map[string]c.HeldFile, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string]c.HeldFile{}
	if s := l.step(step); s != nil {
		for path, h := range s.held {
			h.Data = slices.Clone(h.Data)
			out[path] = h
		}
	}
	return out, nil
}

func (l *Library) WrittenFiles(_ context.Context, paths []string) (map[string]c.WrittenFile, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	want := map[string]bool{}
	for _, p := range paths {
		want[c.PathKey(p)] = true
	}
	out := map[string]c.WrittenFile{}
	for _, f := range l.written {
		key := c.PathKey(f.Path)
		if had, ok := out[key]; want[key] && (!ok || had.WrittenAt.Before(f.WrittenAt)) {
			out[key] = f
		}
	}
	return out, nil
}

func (l *Library) WrittenOf(_ context.Context, kind c.WrittenKind, files []c.FileID) (map[c.FileID]c.WrittenFile, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.FileID]c.WrittenFile{}
	for _, id := range files {
		if f, ok := l.written[writtenKey{kind: kind, file: id}]; ok {
			out[id] = f
		}
	}
	return out, nil
}

func (l *Library) WrittenSequencesOf(_ context.Context, uids []string) (map[string]c.WrittenFile, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string]c.WrittenFile{}
	for _, uid := range uids {
		if f, ok := l.written[writtenKey{kind: c.WrittenSequence, sequence: uid}]; ok {
			out[uid] = f
		}
	}
	return out, nil
}

func (l *Library) RepathWritten(_ context.Context, from, to string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	fromKey := c.PathKey(from)
	below := fromKey + string(filepath.Separator)
	for k, f := range l.written {
		key := c.PathKey(f.Path)
		switch {
		case key == fromKey:
			f.Path = to
		case strings.HasPrefix(key, below):
			f.Path = to + f.Path[min(len(from), len(f.Path)):]
		default:
			continue
		}
		l.written[k] = f
	}
	return nil
}

func (l *Library) ForgetWritten(_ context.Context, paths []string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	gone := map[string]bool{}
	for _, p := range paths {
		gone[c.PathKey(p)] = true
	}
	for k, f := range l.written {
		if gone[c.PathKey(f.Path)] {
			delete(l.written, k)
		}
	}
	return nil
}
