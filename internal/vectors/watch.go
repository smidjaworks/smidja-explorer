package vectors

import (
	"context"

	c "reflib/internal/contracts"
)

// The vectors held follow the writes (ADR 0047 §5): a vector written after
// the load is added to them, one replaced or deleted stops being found, so
// a file embedded after the first find similar is found by the next one.
//
// A Loaded is never changed once handed out: each write makes a new one
// that shares the arrays. New vectors are appended past the end of the old
// one, which its readers never look at; a vector replaced or deleted is
// marked dead in a copy of the marks, not overwritten. Only the newest is
// appended to, under the loader's lock, so two never write the same place.

// Watch returns store with its writes passed on to the loader: PutVector
// adds the vector to the held ones, DeleteFileVectors and DeleteModelData
// drop theirs. The app hands this to everything that writes vectors.db.
func (l *Loader) Watch(store c.VectorStore) c.VectorStore {
	return &watched{VectorStore: store, held: l}
}

type watched struct {
	c.VectorStore
	held *Loader
}

func (w *watched) PutVector(ctx context.Context, model string, file c.FileID, view c.ViewRef, vec []float32) error {
	if err := w.VectorStore.PutVector(ctx, model, file, view, vec); err != nil {
		return err
	}
	w.held.put(model, file, view, vec)
	return nil
}

func (w *watched) DeleteFileVectors(ctx context.Context, files []c.FileID) error {
	if err := w.VectorStore.DeleteFileVectors(ctx, files); err != nil {
		return err
	}
	w.held.drop(files)
	return nil
}

func (w *watched) DeleteModelData(ctx context.Context, model string) error {
	err := w.VectorStore.DeleteModelData(ctx, model)
	w.held.dropModel(model) // what is left of it is read again on next use
	return err
}

// put adds a vector written to the store to the held ones of its model,
// in place of the file's vector of that view.
func (l *Loader) put(model string, file c.FileID, view c.ViewRef, vec []float32) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held == nil || l.held.Model != model {
		return
	}
	at := l.held.positions()
	key := heldKey{file, view}
	old, had := at[key]
	if !had {
		old = -1
	}
	next := l.held.without(old)
	if err := next.Add(file, view, vec); err != nil {
		l.held = nil // a vector of another length: read them all again
		return
	}
	at[key] = next.Len() - 1
	next.at = at // handed on: only the newest is written to, under the lock
	l.held = next
}

// heldKey names one held vector: a file's view.
type heldKey struct {
	file c.FileID
	view c.ViewRef
}

// positions is where each current vector is, so a vector written finds the
// one it replaces without comparing every vector held. It is made on the
// first write after a load or a delete, and kept up by put.
func (l *Loaded) positions() map[heldKey]int {
	if l.at != nil {
		return l.at
	}
	at := make(map[heldKey]int, l.Len())
	for i, f := range l.Files {
		if l.Alive(i) {
			at[heldKey{f, l.Views[i]}] = i
		}
	}
	l.at = at
	return at
}

// drop stops the held vectors of the files from being found.
func (l *Loader) drop(files []c.FileID) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held == nil {
		return
	}
	gone := make(map[c.FileID]bool, len(files))
	for _, f := range files {
		gone[f] = true
	}
	l.held = l.held.next(func(i int) bool { return gone[l.held.Files[i]] })
}

// dropModel lets the model's vectors go when they are held.
func (l *Loader) dropModel(model string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held != nil && l.held.Model == model {
		l.held = nil
	}
}

// next is a new Loaded over the same arrays, with the vectors kill names
// marked dead. Appending to it does not touch what the old one shows.
func (l *Loaded) next(kill func(i int) bool) *Loaded {
	dead := make([]bool, l.Len())
	copy(dead, l.dead)
	for i := range dead {
		if !dead[i] && kill(i) {
			dead[i] = true
		}
	}
	return l.over(dead)
}

// without is a new Loaded over the same arrays with vector i marked dead,
// or none when i is -1: a copy of the marks, no pass over the vectors.
func (l *Loaded) without(i int) *Loaded {
	dead := make([]bool, l.Len())
	copy(dead, l.dead)
	if i >= 0 {
		dead[i] = true
	}
	return l.over(dead)
}

// over is a new Loaded over the same arrays with the marks dead.
func (l *Loaded) over(dead []bool) *Loaded {
	return &Loaded{
		Model: l.Model, Dim: l.Dim, dead: dead,
		Files: l.Files, Views: l.Views, Halves: l.Halves,
	}
}
