package memlib

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// The pins of the sidebar (ADR 0041), kept in the owner's order. A pin
// whose row is gone loses its link on read; IDs are never used again, so
// that is the moment the row went.

func (l *Library) Pins(context.Context) ([]c.Pin, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.Pin, 0, len(l.pins))
	for i, p := range l.pins {
		p = l.resolved(p)
		p.Position = i
		out = append(out, p)
	}
	return out, nil
}

func (l *Library) AddPin(_ context.Context, p c.Pin, at int) (c.Pin, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.nextPin++
	p.ID, p.Created = l.nextPin, l.Clock()
	l.link(&p)
	l.pins = append(l.pins, p)
	l.place(p.ID, at)
	at = slices.IndexFunc(l.pins, func(q c.Pin) bool { return q.ID == p.ID })
	p.Position = at
	return p, nil
}

func (l *Library) UpdatePin(_ context.Context, p c.Pin) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	at := l.pinAt(p.ID)
	if at < 0 {
		return ErrNotFound
	}
	was := l.resolved(l.pins[at])
	next := was
	next.Kind, next.Path, next.Label, next.Icon, next.Tint = p.Kind, p.Path, p.Label, p.Icon, p.Tint
	if (was.Dir == 0 && was.File == 0) || was.Path != p.Path || was.Kind != p.Kind {
		l.link(&next)
	}
	l.pins[at] = next
	return nil
}

func (l *Library) MovePin(_ context.Context, id c.PinID, to int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.pinAt(id) < 0 {
		return ErrNotFound
	}
	l.place(id, to)
	return nil
}

func (l *Library) RemovePin(_ context.Context, id c.PinID) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	at := l.pinAt(id)
	if at < 0 {
		return ErrNotFound
	}
	l.pins = slices.Delete(l.pins, at, at+1)
	return nil
}

// pinAt is where a pin is in the order; -1 when there is none.
func (l *Library) pinAt(id c.PinID) int {
	return slices.IndexFunc(l.pins, func(p c.Pin) bool { return p.ID == id })
}

// place puts a pin at position to, held between 0 and the end.
func (l *Library) place(id c.PinID, to int) {
	byID := map[c.PinID]c.Pin{}
	ids := make([]c.PinID, 0, len(l.pins))
	for _, p := range l.pins {
		byID[p.ID] = p
		ids = append(ids, p.ID)
	}
	ids = c.Reordered(ids, id, to)
	for i, pin := range ids {
		l.pins[i] = byID[pin]
	}
}

// resolved is a pin with the path of its row now; a pin whose row is gone
// keeps the path it had and loses its link.
func (l *Library) resolved(p c.Pin) c.Pin {
	switch {
	case p.Dir != 0:
		if d := l.dirs[p.Dir]; d != nil {
			p.Path = d.Path
		} else {
			p.Dir = 0
		}
	case p.File != 0:
		if f := l.files[p.File]; f != nil {
			p.Path = filepath.Join(l.dirs[f.Dir].Path, f.Name)
		} else {
			p.File = 0
		}
	}
	return p
}

// link sets the row a pin follows from its path: a folder by its path, a
// file by its folder and its name. Neither when the path has no row.
func (l *Library) link(p *c.Pin) {
	p.Dir, p.File = 0, 0
	if p.Kind == c.PinDir {
		p.Dir = l.dirByPath[c.PathKey(p.Path)]
		return
	}
	if dir, ok := l.dirByPath[c.PathKey(filepath.Dir(p.Path))]; ok {
		p.File = l.fileByKey[fileKey{dir, strings.ToLower(filepath.Base(p.Path))}]
	}
}

// syncPins writes the paths of the pins' rows into the pins, after a
// rename or a move: the path a pin keeps when its row goes. Call it with
// the lock held.
func (l *Library) syncPins() {
	for i, p := range l.pins {
		l.pins[i] = l.resolved(p)
	}
}

// pinned are the folders with a pin, and those holding a pinned file, for
// PruneVisited. Call it with the lock held.
func (l *Library) pinned() []c.DirID {
	out := []c.DirID{}
	for _, p := range l.pins {
		p = l.resolved(p)
		if p.Dir != 0 {
			out = append(out, p.Dir)
		}
		if p.File != 0 {
			out = append(out, l.files[p.File].Dir)
		}
	}
	return out
}
