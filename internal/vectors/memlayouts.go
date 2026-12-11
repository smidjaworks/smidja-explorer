package vectors

import (
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// The pictures' layouts in memory (ADR 0077), as the SQLite store keeps
// them: one per file, of one version.

// storedLayout is a file's layout and its version.
type storedLayout struct {
	version int
	cells   []byte
}

func (s *Memory) PutLayout(_ context.Context, file c.FileID, version int, cells []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.layouts[file] = storedLayout{version: version, cells: slices.Clone(cells)}
	return nil
}

func (s *Memory) Layouts(_ context.Context, version int, files []c.FileID) (map[c.FileID][]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[c.FileID][]byte{}
	for _, f := range files {
		if l, ok := s.layouts[f]; ok && l.version == version {
			out[f] = slices.Clone(l.cells)
		}
	}
	return out, nil
}

func (s *Memory) EachLayout(ctx context.Context, version int, fn func(file c.FileID, cells []byte) error) error {
	s.mu.RLock()
	files := make([]c.FileID, 0, len(s.layouts))
	for f, l := range s.layouts {
		if l.version == version {
			files = append(files, f)
		}
	}
	s.mu.RUnlock()
	slices.Sort(files)
	got, err := s.Layouts(ctx, version, files)
	if err != nil {
		return err
	}
	for _, f := range files {
		if cells, ok := got[f]; ok {
			if err := fn(f, cells); err != nil {
				return err
			}
		}
	}
	return nil
}
