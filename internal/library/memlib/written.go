package memlib

import (
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// The metadata files the app wrote (ADR 0061 §5.4), by the key of their
// path.

func (l *Library) RecordWritten(_ context.Context, files []c.WrittenFile) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.written == nil {
		l.written = map[string]c.WrittenFile{}
	}
	for _, f := range files {
		f.Before = slices.Clone(f.Before)
		l.written[c.PathKey(f.Path)] = f
	}
	return nil
}

func (l *Library) WrittenFiles(_ context.Context, paths []string) (map[string]c.WrittenFile, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string]c.WrittenFile{}
	for _, p := range paths {
		if f, ok := l.written[c.PathKey(p)]; ok {
			f.Before = slices.Clone(f.Before)
			out[c.PathKey(p)] = f
		}
	}
	return out, nil
}

func (l *Library) ForgetWritten(_ context.Context, paths []string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, p := range paths {
		delete(l.written, c.PathKey(p))
	}
	return nil
}
