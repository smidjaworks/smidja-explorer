// Package thumbs holds the ThumbStore implementations. Memory is the one for
// tests; sqlitethumbs is thumbs.db; thumbtest is the tests both must pass.
package thumbs

import (
	"cmp"
	"context"
	"maps"
	"slices"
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

// preview is one cached preview; used orders them, the highest last used.
type preview struct {
	version string
	jpeg    []byte
	used    int64
}

// Memory is a ThumbStore that keeps everything in a map.
type Memory struct {
	mu       sync.RWMutex
	m        map[key]entry
	previews map[contracts.FileID]preview
	uses     int64 // the last value given to preview.used
}

var _ contracts.ThumbStore = (*Memory)(nil)

func NewMemory() *Memory {
	return &Memory{m: map[key]entry{}, previews: map[contracts.FileID]preview{}}
}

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

func (s *Memory) StoredVersion(_ context.Context, id contracts.FileID, size contracts.ThumbSize) (string, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.m[key{id, size}]
	return e.version, ok, nil
}

func (s *Memory) Delete(_ context.Context, ids []contracts.FileID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		delete(s.m, key{id, contracts.ThumbNormal})
		delete(s.m, key{id, contracts.ThumbLarge})
		delete(s.previews, id)
	}
	return nil
}

func (s *Memory) PutPreview(_ context.Context, id contracts.FileID, version string, jpeg []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.uses++
	s.previews[id] = preview{version, append([]byte(nil), jpeg...), s.uses}
	return nil
}

func (s *Memory) GetPreview(_ context.Context, id contracts.FileID, version string) ([]byte, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.previews[id]
	if !ok || p.version != version {
		return nil, false, nil
	}
	s.uses++
	p.used = s.uses
	s.previews[id] = p
	return p.jpeg, true, nil
}

func (s *Memory) TrimPreviews(_ context.Context, maxBytes int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := slices.Collect(maps.Keys(s.previews))
	slices.SortFunc(ids, func(a, b contracts.FileID) int { return cmp.Compare(s.previews[b].used, s.previews[a].used) })
	var total int64
	for i, id := range ids {
		total += int64(len(s.previews[id].jpeg))
		if i > 0 && total > maxBytes {
			delete(s.previews, id)
		}
	}
	return nil
}

func (s *Memory) FileIDs(_ context.Context, after contracts.FileID, limit int) ([]contracts.FileID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seen := map[contracts.FileID]bool{}
	for k := range s.m {
		seen[k.id] = true
	}
	for id := range s.previews {
		seen[id] = true
	}
	ids := []contracts.FileID{}
	for id := range seen {
		if id > after {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	if limit < 0 {
		return ids, nil
	}
	return ids[:min(limit, len(ids))], nil
}

// Space is the bytes held; a map has no free room.
func (s *Memory) Space(context.Context) (contracts.StoreSpace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var n int64
	for _, e := range s.m {
		n += int64(len(e.webp))
	}
	for _, p := range s.previews {
		n += int64(len(p.jpeg))
	}
	return contracts.StoreSpace{Bytes: n}, nil
}

// Bytes sums the pictures by size, and the previews.
func (s *Memory) Bytes(context.Context) (contracts.ThumbBytes, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out contracts.ThumbBytes
	for k, e := range s.m {
		if k.size == contracts.ThumbLarge {
			out.Large += int64(len(e.webp))
		} else {
			out.Normal += int64(len(e.webp))
		}
	}
	for _, p := range s.previews {
		out.Previews += int64(len(p.jpeg))
	}
	return out, nil
}

// Compact has nothing to give back.
func (s *Memory) Compact(context.Context, int64) (int64, error) { return 0, nil }
