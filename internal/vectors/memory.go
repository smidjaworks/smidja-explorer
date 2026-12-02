package vectors

import (
	"context"
	"slices"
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

// Memory is a VectorStore that keeps everything in maps. It rounds vectors
// and similarities to half precision as the SQLite store does, so a test
// against it sees the numbers the real store would return.
type Memory struct {
	mu         sync.RWMutex
	m          map[key]entry
	cells      map[string][][]float32
	neighbours map[string]map[c.FileID]c.Neighbours
	groups     map[string]map[c.FileID]c.FileID         // file to its group's medoid
	made       map[string]map[c.FileID]c.LookalikeGroup // a group's medoid to its Alike and Tau
}

var _ c.VectorStore = (*Memory)(nil)

func NewMemory() *Memory {
	return &Memory{
		m:          map[key]entry{},
		cells:      map[string][][]float32{},
		neighbours: map[string]map[c.FileID]c.Neighbours{},
		groups:     map[string]map[c.FileID]c.FileID{},
		made:       map[string]map[c.FileID]c.LookalikeGroup{},
	}
}

func (s *Memory) PutVector(_ context.Context, model string, file c.FileID, view c.ViewRef, vec []float32) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key{model, file, view.Kind, view.Index}] = entry{view.TimeMs, Rounded(vec)}
	return nil
}

// EachVector calls fn outside the store's lock, so fn may use the store.
func (s *Memory) EachVector(_ context.Context, model string, fn func(c.FileID, c.ViewRef, []float32) error) error {
	for k, e := range s.ofModel(model) {
		if err := fn(k.file, e.view(k), slices.Clone(e.vec)); err != nil {
			return err
		}
	}
	return nil
}

func (e entry) view(k key) c.ViewRef {
	return c.ViewRef{Kind: k.kind, Index: k.index, TimeMs: e.timeMs}
}

func (s *Memory) GetVectors(_ context.Context, model string, files []c.FileID) (map[c.FileID][]c.ViewVector, error) {
	asked := setOf(files)
	out := map[c.FileID][]c.ViewVector{}
	for k, e := range s.ofModel(model) {
		if asked[k.file] {
			out[k.file] = append(out[k.file], c.ViewVector{View: e.view(k), Vec: slices.Clone(e.vec)})
		}
	}
	return out, nil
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

func (s *Memory) CountVectors(_ context.Context, model string) (int, error) {
	return len(s.ofModel(model)), nil
}

func (s *Memory) HasVectors(_ context.Context, model string, files []c.FileID) (map[c.FileID]bool, error) {
	asked := setOf(files)
	out := map[c.FileID]bool{}
	for k := range s.ofModel(model) {
		if asked[k.file] {
			out[k.file] = true
		}
	}
	return out, nil
}

func (s *Memory) Models(context.Context) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seen := map[string]bool{}
	for k := range s.m {
		seen[k.model] = true
	}
	for model, cells := range s.cells {
		seen[model] = seen[model] || len(cells) > 0
	}
	for model, lists := range s.neighbours {
		seen[model] = seen[model] || len(lists) > 0
	}
	for model, places := range s.groups {
		seen[model] = seen[model] || len(places) > 0
	}
	return sortedKeys(seen), nil
}

func (s *Memory) FilesOf(_ context.Context, model string, after c.FileID, limit int) ([]c.FileID, error) {
	seen := map[c.FileID]bool{}
	for k := range s.ofModel(model) {
		seen[k.file] = true
	}
	return pageOf(seen, after, limit), nil
}

func (s *Memory) DeleteModelData(_ context.Context, model string) error {
	s.deleteWhere(func(k key) bool { return k.model == model })
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.cells, model)
	delete(s.neighbours, model)
	delete(s.groups, model)
	delete(s.made, model)
	return nil
}

func (s *Memory) DeleteFileVectors(_ context.Context, files []c.FileID) error {
	gone := setOf(files)
	s.deleteWhere(func(k key) bool { return gone[k.file] })
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, lists := range s.neighbours {
		for f := range gone {
			delete(lists, f)
		}
	}
	for _, places := range s.groups {
		for f := range gone {
			delete(places, f)
		}
	}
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

// FileIDs lists the files with a vector, a neighbour list or a group place.
func (s *Memory) FileIDs(_ context.Context, after c.FileID, limit int) ([]c.FileID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seen := map[c.FileID]bool{}
	for k := range s.m {
		seen[k.file] = true
	}
	for _, lists := range s.neighbours {
		for f := range lists {
			seen[f] = true
		}
	}
	for _, places := range s.groups {
		for f := range places {
			seen[f] = true
		}
	}
	return pageOf(seen, after, limit), nil
}

// Space is the bytes the vectors would take stored; a map has no free room.
func (s *Memory) Space(context.Context) (c.StoreSpace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var n int64
	for _, e := range s.m {
		n += int64(len(e.vec) * BytesPerDim)
	}
	return c.StoreSpace{Bytes: n}, nil
}

// ModelBytes sums each model's vectors at the size they are stored.
func (s *Memory) ModelBytes(context.Context) (map[string]int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[string]int64{}
	for k, e := range s.m {
		out[k.model] += int64(len(e.vec) * BytesPerDim)
	}
	return out, nil
}

// Compact has nothing to give back.
func (s *Memory) Compact(context.Context, int64) (int64, error) { return 0, nil }

// setOf is the set of the files given.
func setOf(files []c.FileID) map[c.FileID]bool {
	out := make(map[c.FileID]bool, len(files))
	for _, f := range files {
		out[f] = true
	}
	return out
}

// pageOf is the IDs of a set after the given one, in order, at most limit;
// a negative limit takes them all.
func pageOf(set map[c.FileID]bool, after c.FileID, limit int) []c.FileID {
	ids := []c.FileID{}
	for id := range set {
		if id > after {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	if limit >= 0 && len(ids) > limit {
		ids = ids[:limit]
	}
	return ids
}

// sortedKeys is the keys of a set of strings, in order.
func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k, in := range set {
		if in {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}
