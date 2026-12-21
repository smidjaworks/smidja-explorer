package memlib

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	c "reflib/internal/contracts"
)

func (l *Library) MoveFile(_ context.Context, id c.FileID, dir c.DirID, name string, kind c.MediaKind) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.files[id]
	if f == nil {
		return c.ErrNoRow
	}
	from, to := fileKey{f.Dir, c.NameKey(f.Name)}, fileKey{dir, c.NameKey(name)}
	held := l.fileByKey[from] == id // not when it was set aside: another file may have the name
	if from != to || !held {
		if other, ok := l.fileByKey[to]; ok {
			o := l.files[other]
			if !o.Missing && o.DeletedAt.IsZero() {
				return c.ErrNameTaken
			}
			delete(l.fileByKey, to) // set aside: no listing finds it here again
		}
		if held {
			delete(l.fileByKey, from)
		}
		l.fileByKey[to] = id
	}
	if c.FileExt(name) != c.FileExt(f.Name) {
		f.Probed = false
	}
	f.Dir, f.Name, f.Kind = dir, name, kind
	l.syncPins()
	return nil
}

func (l *Library) SetFileAside(_ context.Context, id c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	f := l.files[id]
	if f == nil {
		return c.ErrNoRow
	}
	k := fileKey{f.Dir, c.NameKey(f.Name)}
	if l.fileByKey[k] != id {
		return nil // set aside already
	}
	if !f.Missing && f.DeletedAt.IsZero() {
		return c.ErrNameTaken
	}
	delete(l.fileByKey, k)
	return nil
}

func (l *Library) MoveDir(_ context.Context, id, parent c.DirID, name string) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	d, up := l.dirs[id], l.dirs[parent]
	if err := movable(d, up); err != nil {
		return err
	}
	from := d.Path
	to := c.CleanDirPath(filepath.Join(up.Path, name))
	if c.PathKey(to) != c.PathKey(from) {
		if err := l.setDirsAside(to); err != nil {
			return err
		}
	}
	d.Name, d.Parent = name, up.ID
	l.repath(from, to)
	l.syncPins()
	l.syncViews()
	return nil
}

// movable refuses a move of a folder not stored, of a drive, or into the
// folder itself or below it.
func movable(d, up *dir) error {
	switch {
	case d == nil || up == nil:
		return c.ErrNoRow
	case d.Parent == 0:
		return fmt.Errorf("move %s: a drive keeps its name and place", d.Path)
	case c.Within(up.Path, d.Path):
		return fmt.Errorf("move %s into %s: %w", d.Path, up.Path, c.ErrIntoItself)
	}
	return nil
}

// repath gives the folder at from and every folder below it their paths
// under to. The lock is held.
func (l *Library) repath(from, to string) {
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
