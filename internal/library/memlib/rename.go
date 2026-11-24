package memlib

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	c "reflib/internal/contracts"
)

func (l *Library) RenameFile(_ context.Context, id c.FileID, name string, kind c.MediaKind) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.files[id]
	if f == nil {
		return ErrNotFound
	}
	from, to := fileKey{f.Dir, strings.ToLower(f.Name)}, fileKey{f.Dir, strings.ToLower(name)}
	if from != to {
		if other, ok := l.fileByKey[to]; ok {
			o := l.files[other]
			if !o.Missing && o.DeletedAt.IsZero() {
				return c.ErrNameTaken
			}
			delete(l.fileByKey, to) // set aside: no listing finds it here again
		}
		delete(l.fileByKey, from)
		l.fileByKey[to] = id
	}
	if c.FileExt(name) != c.FileExt(f.Name) {
		f.Probed = false
	}
	f.Name, f.Kind = name, kind
	return nil
}

func (l *Library) RenameDir(_ context.Context, id c.DirID, name string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	d := l.dirs[id]
	if d == nil {
		return ErrNotFound
	}
	if d.Parent == 0 {
		return fmt.Errorf("rename %s: a drive keeps its name", d.Path)
	}
	from := d.Path
	to := c.CleanDirPath(filepath.Join(filepath.Dir(from), name))
	if c.PathKey(to) != c.PathKey(from) {
		if err := l.setDirsAside(to); err != nil {
			return err
		}
	}
	d.Name = name
	moved := []*dir{}
	for _, sub := range l.subtree(from) {
		if l.dirByPath[c.PathKey(sub.Path)] == sub.ID {
			delete(l.dirByPath, c.PathKey(sub.Path))
			sub.Path = to + sub.Path[len(from):]
			moved = append(moved, sub)
		}
	}
	for _, sub := range moved {
		l.dirByPath[c.PathKey(sub.Path)] = sub.ID
	}
	return nil
}

// subtree is the folder at path and every folder below it, by their paths.
func (l *Library) subtree(path string) []*dir {
	k := c.PathKey(path)
	var out []*dir
	for _, d := range l.dirs {
		if dk := c.PathKey(d.Path); dk == k || strings.HasPrefix(dk, k+string(filepath.Separator)) {
			out = append(out, d)
		}
	}
	return out
}

// setDirsAside takes missing folders off the paths a folder takes; a folder
// on screen there is ErrNameTaken.
func (l *Library) setDirsAside(path string) error {
	held := []*dir{}
	for _, d := range l.subtree(path) {
		if l.dirByPath[c.PathKey(d.Path)] != d.ID {
			continue // already set aside
		}
		if !d.Missing {
			return c.ErrNameTaken
		}
		held = append(held, d)
	}
	for _, d := range held {
		delete(l.dirByPath, c.PathKey(d.Path))
	}
	return nil
}
