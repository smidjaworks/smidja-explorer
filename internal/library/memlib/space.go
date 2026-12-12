package memlib

import (
	"cmp"
	"context"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// ExtSpace sums the files below a library folder by extension: those in
// the library, on disk and not deleted, hidden ones too;
// nsfw says whether those that count as NSFW.
func (l *Library) ExtSpace(ctx context.Context, dir c.DirID, nsfw c.NsfwChoice) ([]c.ExtSpace, error) {
	ids, err := l.QueryIDs(ctx, c.Query{Dirs: []c.DirID{dir}, Recursive: true, InLibrary: true, ShowHidden: true, Nsfw: nsfw})
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	sums := map[string]*c.ExtSpace{}
	for _, id := range ids {
		f := l.files[id]
		if f == nil {
			continue
		}
		ext := c.FileExt(f.Name)
		if sums[ext] == nil {
			sums[ext] = &c.ExtSpace{Ext: ext}
		}
		sums[ext].Files++
		sums[ext].Bytes += f.Size
	}
	out := make([]c.ExtSpace, 0, len(sums))
	for _, s := range sums {
		out = append(out, *s)
	}
	slices.SortFunc(out, func(a, b c.ExtSpace) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), strings.Compare(a.Ext, b.Ext))
	})
	return out, nil
}

// TableSpace lists no tables: the library in memory has no file.
func (l *Library) TableSpace(context.Context) ([]c.TableSpace, error) {
	return []c.TableSpace{}, nil
}
