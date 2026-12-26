package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"

	c "reflib/internal/contracts"
)

// An ask of a folder is of the folder wherever the app takes it: its row
// says where it is now, so a rename or a move of it or of one above it
// needs no more than its path read again. A folder moved file by file, to
// another drive or into one that was there, has another row there, which
// the ask takes over. A folder renamed outside the app is another folder,
// as for the never-send rules.

// dirWent has the asks of folders follow one the app renamed or moved.
func (d *Describe) dirWent(ctx context.Context, w browse.Went) error {
	switch {
	case w.To == "" || (w.Below && w.Keep): // told before, or its rows have yet to move
		return nil
	case !w.Below:
		if err := d.dirCarried(ctx, w.From, w.To); err != nil {
			return err
		}
	}
	return d.followDirs(ctx)
}

// followDirs is placeAsks, what changed kept and told.
func (d *Describe) followDirs(ctx context.Context) error {
	changed, err := d.placeAsks(ctx)
	if changed {
		d.saveAsks(ctx)
		d.Jobs.Changed()
	}
	return err
}

// dirCarried gives the asks of the folder at from the row of the one at to,
// where its files go one by one.
func (d *Describe) dirCarried(ctx context.Context, from, to string) error {
	if !d.asksDir(from) {
		return nil
	}
	at, err := d.lib.EnsureDir(ctx, to)
	if err != nil {
		return err
	}
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	for _, a := range d.asks.all {
		if a.isDir(from) {
			a.Scope.Dir = int64(at.ID)
		}
	}
	return nil
}

// asksDir says whether an ask is of the folder at path.
func (d *Describe) asksDir(path string) bool {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	for _, a := range d.asks.all {
		if a.isDir(path) {
			return true
		}
	}
	return false
}

// isDir says the ask is of the folder at path.
func (a *ask) isDir(path string) bool {
	return a.Scope.Kind == api.ScopeDir && c.PathKey(a.Name) == c.PathKey(path)
}

// placeAsks names each ask of a folder by where the folder is now, and says
// whether any changed. One whose folder has no row keeps its name.
func (d *Describe) placeAsks(ctx context.Context) (changed bool, err error) {
	paths := dirPaths{lib: d.lib, seen: map[c.DirID]string{}}
	for _, id := range d.askedDirs() {
		if _, err := paths.of(ctx, id); err != nil {
			return false, err
		}
	}
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	for _, a := range d.asks.all {
		if a.Scope.Kind != api.ScopeDir {
			continue
		}
		if now := paths.seen[c.DirID(a.Scope.Dir)]; now != "" && now != a.Name {
			a.Name, changed = now, true
		}
	}
	return changed, nil
}

// askedDirs are the folders of the asks.
func (d *Describe) askedDirs() []c.DirID {
	d.asks.mu.Lock()
	defer d.asks.mu.Unlock()
	var out []c.DirID
	for _, a := range d.asks.all {
		if a.Scope.Kind == api.ScopeDir {
			out = append(out, c.DirID(a.Scope.Dir))
		}
	}
	return out
}
