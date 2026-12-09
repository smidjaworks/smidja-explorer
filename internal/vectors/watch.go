package vectors

import (
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// The vectors held follow the writes (ADR 0047 §5): a vector written after
// the load is added to them, one replaced or deleted stops being found, so
// a file embedded after the first find similar is found by the next one.
//
// A Loaded is never changed once handed out: a write after Get gave it out
// makes a new one that shares the arrays. New vectors are appended past the
// end of the old one, which its readers never look at; a vector replaced or
// deleted is marked dead in a copy of the marks, not overwritten. Only the
// newest is appended to, under the loader's lock, so two never write the
// same place. A Loaded no Get has given out yet is the Loader's alone, and
// the writes change it in place: while vectors are embedded and nobody
// reads, a write copies no marks.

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

// DeleteModelData lets the held vectors of the model go, and those of a
// recogniser when the model is a detector: its faces' vectors may go too.
func (w *watched) DeleteModelData(ctx context.Context, model string) error {
	looks, _ := w.CountFaces(ctx, model)
	err := w.VectorStore.DeleteModelData(ctx, model)
	w.held.dropModel(model) // what is left of it is read again on next use
	if looks.Files > 0 {
		w.held.dropHeldFaces()
	}
	return err
}

// PutFaces takes the picture's face vectors out of the store, every
// model's; the held ones go with them.
func (w *watched) PutFaces(ctx context.Context, model string, file c.FileID, found c.FileFaces) error {
	if err := w.VectorStore.PutFaces(ctx, model, file, found); err != nil {
		return err
	}
	w.held.dropFaces(file)
	return nil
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

// dropFaces stops the held face vectors of the file from being found.
func (l *Loader) dropFaces(file c.FileID) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held == nil {
		return
	}
	held := l.held
	isFace := func(i int) bool { return held.Files[i] == file && held.Views[i].Kind == c.ViewFace }
	for i := range held.Files {
		if held.Alive(i) && isFace(i) {
			l.held = held.next(isFace)
			return
		}
	}
}

// dropHeldFaces lets the held vectors go when they are faces' vectors.
func (l *Loader) dropHeldFaces() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held != nil && slices.ContainsFunc(l.held.Views, func(v c.ViewRef) bool { return v.Kind == c.ViewFace }) {
		l.held = nil
	}
}

// dropModel lets the model's vectors go when they are held.
func (l *Loader) dropModel(model string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held != nil && l.held.Model == model {
		l.held = nil
	}
}

// next is the Loaded with the vectors kill names marked dead: a new one
// over the same arrays once it was handed out, so appending to it does not
// touch what the old one shows; itself, changed, before.
func (l *Loaded) next(kill func(i int) bool) *Loaded {
	dead := l.marks()
	for i := range dead {
		if !dead[i] && kill(i) {
			dead[i] = true
		}
	}
	return l.over(dead)
}

// without is the Loaded with vector i marked dead, or none when i is -1,
// as next makes it: no pass over the vectors.
func (l *Loaded) without(i int) *Loaded {
	dead := l.marks()
	if i >= 0 {
		dead[i] = true
	}
	return l.over(dead)
}

// marks are the dead marks of every vector held, to change: a copy once
// the Loaded was handed out, its own grown to its length before. Only the
// Loader's writes call it, under its lock.
func (l *Loaded) marks() []bool {
	if !l.handed {
		if n := l.Len() - len(l.dead); n > 0 {
			l.dead = append(l.dead, make([]bool, n)...)
		}
		return l.dead
	}
	dead := make([]bool, l.Len())
	copy(dead, l.dead)
	return dead
}

// over is the Loaded with the marks dead: itself before it was handed
// out, else a new one over the same arrays, not handed out yet.
func (l *Loaded) over(dead []bool) *Loaded {
	if !l.handed {
		l.dead, l.at = dead, nil // as for a new one: put hands its positions on
		return l
	}
	return &Loaded{
		Model: l.Model, Dim: l.Dim, dead: dead,
		Files: l.Files, Views: l.Views, Halves: l.Halves,
	}
}
