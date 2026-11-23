package vectors

import (
	"context"
	"sync"

	c "reflib/internal/contracts"
)

// key is what identifies a vector: the model, the file and the view. Where a
// video frame is in time is not part of it.
type key struct {
	model string
	file  c.FileID
	kind  c.ViewKind
	index int
}

type entry struct {
	timeMs int64
	vec    []float32 // already rounded to half precision
}

// Memory is a VectorStore that keeps everything in a map. It rounds vectors
// to half precision as the SQLite store does, so a test against it sees the
// numbers the real store would return.
type Memory struct {
	mu sync.RWMutex
	m  map[key]entry
}

var _ c.VectorStore = (*Memory)(nil)

func NewMemory() *Memory { return &Memory{m: map[key]entry{}} }

func (s *Memory) PutVector(_ context.Context, model string, file c.FileID, view c.ViewRef, vec []float32) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key{model, file, view.Kind, view.Index}] = entry{view.TimeMs, Rounded(vec)}
	return nil
}

// EachVector calls fn outside the store's lock, so fn may use the store.
func (s *Memory) EachVector(_ context.Context, model string, fn func(c.FileID, c.ViewRef, []float32) error) error {
	for k, e := range s.ofModel(model) {
		view := c.ViewRef{Kind: k.kind, Index: k.index, TimeMs: e.timeMs}
		if err := fn(k.file, view, append([]float32(nil), e.vec...)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Memory) ofModel(model string) map[key]entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[key]entry{}
	for k, e := range s.m {
		if k.model == model {
			out[k] = e
		}
	}
	return out
}

func (s *Memory) DeleteVectors(_ context.Context, model string) error {
	s.deleteWhere(func(k key) bool { return k.model == model })
	return nil
}

func (s *Memory) CountVectors(_ context.Context, model string) (int, error) {
	return len(s.ofModel(model)), nil
}

func (s *Memory) HasVectors(_ context.Context, model string, files []c.FileID) (map[c.FileID]bool, error) {
	asked := map[c.FileID]bool{}
	for _, f := range files {
		asked[f] = true
	}
	out := map[c.FileID]bool{}
	for k := range s.ofModel(model) {
		if asked[k.file] {
			out[k.file] = true
		}
	}
	return out, nil
}

func (s *Memory) DeleteFileVectors(_ context.Context, files []c.FileID) error {
	gone := map[c.FileID]bool{}
	for _, f := range files {
		gone[f] = true
	}
	s.deleteWhere(func(k key) bool { return gone[k.file] })
	return nil
}

func (s *Memory) deleteWhere(match func(key) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.m {
		if match(k) {
			delete(s.m, k)
		}
	}
}
