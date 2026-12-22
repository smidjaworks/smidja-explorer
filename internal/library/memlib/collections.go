package memlib

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// Favourites, collections and saved views (ADR 0046 §1, §2), as sqlitelib
// keeps them. Positions of collections and views are 0 to n-1; a
// collection's files keep an order that may have gaps.

type memCollection struct {
	ID       c.CollectionID
	Name     string
	NameKey  string
	Builtin  string
	Position int
	Created  time.Time
}

// member is a file in a collection, and memberRow its place.
type member struct {
	coll c.CollectionID
	file c.FileID
}

type memberRow struct {
	Added    time.Time
	Position int
}

type memView struct {
	c.SavedView
	NameKey string
}

// favourites is the collection the app makes, which New puts first.
var favourites = memCollection{ID: 1, NameKey: "\x01favourites", Builtin: c.BuiltinFavourites}

func (l *Library) Collections(_ context.Context, nsfw c.NsfwChoice) ([]c.Collection, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.Collection, 0, len(l.collections))
	for _, m := range l.collections {
		out = append(out, c.Collection{ID: m.ID, Name: m.Name, Builtin: m.Builtin, Position: m.Position, Created: m.Created})
	}
	for k := range l.inColl {
		f := l.files[k.file]
		if f == nil || !f.DeletedAt.IsZero() || !l.takes(nsfw, f) {
			continue
		}
		at := slices.IndexFunc(out, func(x c.Collection) bool { return x.ID == k.coll })
		out[at].Files++
		if f.Missing {
			out[at].Missing++
		}
	}
	slices.SortFunc(out, func(a, b c.Collection) int { return cmpPosition(a.Position, b.Position, int64(a.ID), int64(b.ID)) })
	return out, nil
}

func cmpPosition(pa, pb int, ida, idb int64) int {
	if pa != pb {
		return pa - pb
	}
	return int(ida - idb)
}

func (l *Library) CreateCollection(_ context.Context, step c.StepID, name string) (c.Collection, error) {
	return stepped(l, step, func() (c.Collection, error) {
		l.mu.Lock()
		defer l.mu.Unlock()
		k := tagkey.Fold(name)
		if k == "" {
			return c.Collection{}, c.ErrNoRow
		}
		if l.collectionNamed(k, 0) {
			return c.Collection{}, c.ErrNameTaken
		}
		l.nextColl++
		m := memCollection{ID: l.nextColl, Name: name, NameKey: k, Position: len(l.collections), Created: l.Clock()}
		l.collections[m.ID] = m
		return c.Collection{ID: m.ID, Name: name, Position: m.Position, Created: m.Created}, nil
	})
}

func (l *Library) collectionNamed(nameKey string, but c.CollectionID) bool {
	for _, m := range l.collections {
		if m.NameKey == nameKey && m.ID != but {
			return true
		}
	}
	return false
}

// ownCollection is a collection the owner may rename or delete.
func (l *Library) ownCollection(id c.CollectionID) (memCollection, error) {
	m, ok := l.collections[id]
	switch {
	case !ok:
		return m, c.ErrNoRow
	case m.Builtin != "":
		return m, c.ErrBuiltin
	}
	return m, nil
}

func (l *Library) RenameCollection(_ context.Context, step c.StepID, id c.CollectionID, name string) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		m, err := l.ownCollection(id)
		k := tagkey.Fold(name)
		switch {
		case err != nil:
			return err
		case k == "":
			return c.ErrNoRow
		case l.collectionNamed(k, id):
			return c.ErrNameTaken
		}
		m.Name, m.NameKey = name, k
		l.collections[id] = m
		return nil
	})
}

func (l *Library) MoveCollection(_ context.Context, step c.StepID, id c.CollectionID, to int) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		if _, err := l.ownCollection(id); err != nil {
			return err
		}
		l.placeCollections(id, max(to, 1))
		return nil
	})
}

func (l *Library) DeleteCollection(_ context.Context, step c.StepID, id c.CollectionID) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		if _, err := l.ownCollection(id); err != nil {
			return err
		}
		delete(l.collections, id)
		maps.DeleteFunc(l.inColl, func(k member, _ memberRow) bool { return k.coll == id })
		l.placeCollections(0, 0)
		return nil
	})
}

// placeCollections puts id at position to and numbers them all again.
func (l *Library) placeCollections(id c.CollectionID, to int) {
	place(l.collections, id, to, func(m *memCollection) *int { return &m.Position })
}

// place puts id at position to among the rows of a map kept in an order
// (collections, saved views) and numbers them all again; at is a row's
// position.
func place[K ~int64, V any](rows map[K]V, id K, to int, at func(*V) *int) {
	ids := make([]K, 0, len(rows))
	for k := range rows {
		ids = append(ids, k)
	}
	slices.SortFunc(ids, func(a, b K) int {
		ra, rb := rows[a], rows[b]
		return cmpPosition(*at(&ra), *at(&rb), int64(a), int64(b))
	})
	for n, k := range c.Reordered(ids, id, to) {
		r := rows[k]
		*at(&r) = n
		rows[k] = r
	}
}

func (l *Library) AddToCollection(_ context.Context, step c.StepID, id c.CollectionID, files []c.FileID) (int, error) {
	return stepped(l, step, func() (int, error) {
		l.mu.Lock()
		defer l.mu.Unlock()
		if _, ok := l.collections[id]; !ok {
			return 0, c.ErrNoRow
		}
		next := -1
		for k, r := range l.inColl {
			if k.coll == id {
				next = max(next, r.Position)
			}
		}
		added := 0
		for _, f := range files {
			k := member{id, f}
			if _, in := l.inColl[k]; in || l.files[f] == nil {
				continue
			}
			next++
			l.inColl[k] = memberRow{Added: l.Clock(), Position: next}
			added++
		}
		return added, nil
	})
}

func (l *Library) RemoveFromCollection(_ context.Context, step c.StepID, id c.CollectionID, files []c.FileID) (int, error) {
	return stepped(l, step, func() (int, error) {
		l.mu.Lock()
		defer l.mu.Unlock()
		if _, ok := l.collections[id]; !ok {
			return 0, c.ErrNoRow
		}
		n := 0
		for _, f := range files {
			if _, in := l.inColl[member{id, f}]; in {
				delete(l.inColl, member{id, f})
				n++
			}
		}
		return n, nil
	})
}

func (l *Library) ReorderCollection(_ context.Context, step c.StepID, id c.CollectionID, files []c.FileID, to int) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		if _, ok := l.collections[id]; !ok {
			return c.ErrNoRow
		}
		for at, f := range c.ReorderedBlock(l.inOrder(id, false), files, to) {
			r := l.inColl[member{id, f}]
			r.Position = at
			l.inColl[member{id, f}] = r
		}
		return nil
	})
}

// inOrder is a collection's files in the owner's order; without deleted,
// the files deleted in the app too. The caller holds mu.
func (l *Library) inOrder(id c.CollectionID, onlyShown bool) []c.FileID {
	out := []c.FileID{}
	for k := range l.inColl {
		if f := l.files[k.file]; k.coll == id && f != nil && (!onlyShown || f.DeletedAt.IsZero()) {
			out = append(out, k.file)
		}
	}
	slices.SortFunc(out, func(a, b c.FileID) int {
		return cmpPosition(l.inColl[member{id, a}].Position, l.inColl[member{id, b}].Position, int64(a), int64(b))
	})
	return out
}

func (l *Library) CollectionFiles(_ context.Context, id c.CollectionID) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.inOrder(id, true), nil
}

func (l *Library) CollectionsOf(_ context.Context, file c.FileID) ([]c.CollectionID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.CollectionID{}
	for k := range l.inColl {
		if k.file == file {
			out = append(out, k.coll)
		}
	}
	slices.SortFunc(out, func(a, b c.CollectionID) int {
		return cmpPosition(l.collections[a].Position, l.collections[b].Position, int64(a), int64(b))
	})
	return out, nil
}

// inCollection are the folders holding a file of a collection, for
// PruneVisited. The caller holds mu.
func (l *Library) inCollection() []c.DirID {
	out := []c.DirID{}
	for k := range l.inColl {
		if f := l.files[k.file]; f != nil {
			out = append(out, f.Dir)
		}
	}
	return out
}

// ---- saved views ----

func (l *Library) Views(_ context.Context) ([]c.SavedView, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.SavedView, 0, len(l.views))
	for _, v := range l.views {
		out = append(out, l.liveView(v.SavedView))
	}
	slices.SortFunc(out, func(a, b c.SavedView) int { return cmpPosition(a.Position, b.Position, int64(a.ID), int64(b.ID)) })
	return out, nil
}

// liveView is a view with its folder's path now, or no folder when the
// row is gone. The caller holds mu.
func (l *Library) liveView(v c.SavedView) c.SavedView {
	if v.Dir == 0 {
		return v
	}
	if d := l.dirs[v.Dir]; d != nil {
		v.Path = d.Path
	} else {
		v.Dir = 0
	}
	return v
}

func (l *Library) SaveView(_ context.Context, step c.StepID, v c.SavedView) (c.SavedView, error) {
	return stepped(l, step, func() (c.SavedView, error) {
		l.mu.Lock()
		defer l.mu.Unlock()
		k := tagkey.Fold(v.Name)
		if k == "" {
			return c.SavedView{}, c.ErrNoRow
		}
		if l.viewNamed(k, 0) {
			return c.SavedView{}, c.ErrNameTaken
		}
		l.nextView++
		v.ID, v.Position, v.Dir = l.nextView, len(l.views), l.dirAt(v.Path)
		if v.Created.IsZero() {
			v.Created = l.Clock()
		}
		l.views[v.ID] = memView{SavedView: v, NameKey: k}
		return v, nil
	})
}

// dirAt is the row of the folder at path; 0 for none. The caller holds mu.
func (l *Library) dirAt(path string) c.DirID {
	if path == "" {
		return 0
	}
	return l.dirByPath[c.PathKey(filepath.Clean(path))]
}

func (l *Library) viewNamed(nameKey string, but c.ViewID) bool {
	for _, v := range l.views {
		if v.NameKey == nameKey && v.ID != but {
			return true
		}
	}
	return false
}

func (l *Library) UpdateView(_ context.Context, step c.StepID, v c.SavedView) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		was, ok := l.views[v.ID]
		k := tagkey.Fold(v.Name)
		switch {
		case !ok, k == "":
			return c.ErrNoRow
		case l.viewNamed(k, v.ID):
			return c.ErrNameTaken
		}
		was.Name, was.NameKey, was.Query, was.Path, was.Dir = v.Name, k, v.Query, v.Path, l.dirAt(v.Path)
		l.views[v.ID] = was
		return nil
	})
}

func (l *Library) MoveView(_ context.Context, step c.StepID, id c.ViewID, to int) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		if _, ok := l.views[id]; !ok {
			return c.ErrNoRow
		}
		l.placeViews(id, to)
		return nil
	})
}

func (l *Library) DeleteView(_ context.Context, step c.StepID, id c.ViewID) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		if _, ok := l.views[id]; !ok {
			return c.ErrNoRow
		}
		delete(l.views, id)
		l.placeViews(0, 0)
		return nil
	})
}

// placeViews puts id at position to and numbers them all again.
func (l *Library) placeViews(id c.ViewID, to int) {
	place(l.views, id, to, func(v *memView) *int { return &v.Position })
}

// syncViews keeps the path of each view's folder, after a rename or a move
// in the app. The caller holds mu.
func (l *Library) syncViews() {
	for id, v := range l.views {
		if d := l.dirs[v.Dir]; v.Dir != 0 && d != nil && d.Path != v.Path {
			v.Path = d.Path
			l.views[id] = v
		}
	}
}

// inCollectionNow says whether a file is in a collection. The caller holds mu.
func (l *Library) inCollectionNow(id c.CollectionID, file c.FileID) bool {
	_, ok := l.inColl[member{coll: id, file: file}]
	return ok
}

// positions are the positions of a collection's files, as a sort key reads
// them. The caller holds mu.
func (l *Library) positions(id c.CollectionID) map[c.FileID]float64 {
	out := map[c.FileID]float64{}
	for k, row := range l.inColl {
		if k.coll == id {
			out[k.file] = float64(row.Position)
		}
	}
	return out
}
