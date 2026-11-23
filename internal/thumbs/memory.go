// Package thumbs holds the ThumbStore implementations. Memory is the one for
// tests; sqlitethumbs is thumbs.db; thumbtest is the tests both must pass.
package thumbs

import (
	"context"
	"sync"

	"reflib/internal/contracts"
)

type key struct {
	id   contracts.FileID
	size contracts.ThumbSize
}

type entry struct {
	version string
	webp    []byte
}

// Memory is a ThumbStore that keeps everything in a map.
type Memory struct {
	mu sync.RWMutex
	m  map[key]entry
}

var _ contracts.ThumbStore = (*Memory)(nil)

func NewMemory() *Memory { return &Memory{m: map[key]entry{}} }

func (s *Memory) Put(_ context.Context, id contracts.FileID, size contracts.ThumbSize, version string, webp []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key{id, size}] = entry{version, append([]byte(nil), webp...)}
	return nil
}

func (s *Memory) Get(_ context.Context, id contracts.FileID, size contracts.ThumbSize, version string) ([]byte, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.m[key{id, size}]
	if !ok || e.version != version {
		return nil, false, nil
	}
	return e.webp, true, nil
}

func (s *Memory) Delete(_ context.Context, ids []contracts.FileID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		delete(s.m, key{id, contracts.ThumbNormal})
		delete(s.m, key{id, contracts.ThumbLarge})
	}
	return nil
}
