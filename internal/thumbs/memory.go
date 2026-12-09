// Package thumbs holds the ThumbStore implementations. Memory is the one for
// tests; sqlitethumbs is thumbs.db; thumbtest is the tests both must pass.
//
// Memory also holds the two capped caches, the viewer's previews and the
// tiles' animations (ADR 0068).
package thumbs

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"sync"

	"reflib/internal/contracts"
	"reflib/internal/conv"
)

type key struct {
	id   contracts.FileID
	size contracts.ThumbSize
}

type entry struct {
	version string
	webp    []byte
}

// cached is one picture of a cache; used orders them, the highest last
// used.
type cached struct {
	version string
	data    []byte
	used    int64
}

// lru is a cache of one picture per file, the previews' or the animations'
// (ADR 0026, 0068). The store's lock guards it.
type lru struct {
	m    map[contracts.FileID]cached
	uses int64 // the last value given to cached.used
}

func newLRU() *lru { return &lru{m: map[contracts.FileID]cached{}} }

func (l *lru) put(id contracts.FileID, version string, data []byte) {
	l.uses++
	l.m[id] = cached{version, append([]byte(nil), data...), l.uses}
}

// get is the picture of a file at a version, marked the most recently used.
func (l *lru) get(id contracts.FileID, version string) ([]byte, bool) {
	p, ok := l.m[id]
	if !ok || p.version != version {
		return nil, false
	}
	l.uses++
	p.used = l.uses
	l.m[id] = p
	return p.data, true
}

// trim keeps the most recently used pictures whose bytes add up to at most
// maxBytes, and at least the last one used.
func (l *lru) trim(maxBytes int64) {
	ids := slices.Collect(maps.Keys(l.m))
	slices.SortFunc(ids, func(a, b contracts.FileID) int { return cmp.Compare(l.m[b].used, l.m[a].used) })
	var total int64
	for i, id := range ids {
		total += int64(len(l.m[id].data))
		if i > 0 && total > maxBytes {
			delete(l.m, id)
		}
	}
}

// bytes is what the cache's pictures take.
func (l *lru) bytes() int64 {
	var n int64
	for _, p := range l.m {
		n += int64(len(p.data))
	}
	return n
}

// Memory is a ThumbStore that keeps everything in a map.
type Memory struct {
	mu         sync.RWMutex
	m          map[key]entry
	previews   *lru
	animations *lru
}

var _ contracts.ThumbStore = (*Memory)(nil)

func NewMemory() *Memory {
	return &Memory{m: map[key]entry{}, previews: newLRU(), animations: newLRU()}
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
		delete(s.previews.m, id)
		delete(s.animations.m, id)
	}
	return nil
}

func (s *Memory) PutPreview(_ context.Context, id contracts.FileID, version string, jpeg []byte) error {
	return s.put(s.previews, id, version, jpeg)
}

func (s *Memory) GetPreview(_ context.Context, id contracts.FileID, version string) ([]byte, bool, error) {
	return s.get(s.previews, id, version)
}

func (s *Memory) TrimPreviews(_ context.Context, maxBytes int64) error {
	return s.trim(s.previews, maxBytes)
}

func (s *Memory) PutAnimation(_ context.Context, id contracts.FileID, version string, webp []byte) error {
	return s.put(s.animations, id, version, webp)
}

func (s *Memory) GetAnimation(_ context.Context, id contracts.FileID, version string) ([]byte, bool, error) {
	return s.get(s.animations, id, version)
}

func (s *Memory) TrimAnimations(_ context.Context, maxBytes int64) error {
	return s.trim(s.animations, maxBytes)
}

func (s *Memory) put(l *lru, id contracts.FileID, version string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	l.put(id, version, data)
	return nil
}

func (s *Memory) get(l *lru, id contracts.FileID, version string) ([]byte, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := l.get(id, version)
	return data, ok, nil
}

func (s *Memory) trim(l *lru, maxBytes int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	l.trim(maxBytes)
	return nil
}

func (s *Memory) FileIDs(_ context.Context, after contracts.FileID, limit int) ([]contracts.FileID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seen := map[contracts.FileID]bool{}
	for k := range s.m {
		seen[k.id] = true
	}
	for _, l := range []*lru{s.previews, s.animations} {
		for id := range l.m {
			seen[id] = true
		}
	}
	return conv.PageOf(seen, after, limit), nil
}

// Space is the bytes held; a map has no free room.
func (s *Memory) Space(context.Context) (contracts.StoreSpace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var n int64
	for _, e := range s.m {
		n += int64(len(e.webp))
	}
	return contracts.StoreSpace{Bytes: n + s.previews.bytes() + s.animations.bytes()}, nil
}

// Bytes sums the pictures by size, the previews and the animations.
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
	out.Previews, out.Animations = s.previews.bytes(), s.animations.bytes()
	return out, nil
}

// Compact has nothing to give back.
func (s *Memory) Compact(context.Context, int64) (int64, error) { return 0, nil }
