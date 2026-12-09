package vectors

import (
	"context"
	"fmt"
	"sync"

	c "reflib/internal/contracts"
)

// The vectors in memory (ADR 0027, 0047 §5). 150,000 vectors of 1,152
// halves are 346 MB, too much to hold from start, so they are read from the
// store on first use (find similar, a classifier score, a group build) and
// let go when the window has been hidden a while: the app calls Release then.

// Loaded is every vector of one model, held as halves in one array: vector
// i is the Dim halves from i×Dim, of file Files[i] and view Views[i].
type Loaded struct {
	Model  string
	Dim    int
	Files  []c.FileID
	Views  []c.ViewRef
	Halves []uint16
	// dead marks the vectors replaced or deleted since the load: they are
	// still in the arrays, which are shared, but nothing finds them. A
	// vector past its end is current.
	dead []bool

	once sync.Once // makes idx on first use, after the vectors are added
	idx  fileIndex

	// at is where each current vector is, for the Loader's writes only
	// (watch.go): nil until the first write after a load or a delete.
	at map[heldKey]int
	// handed is set, under the Loader's lock, when Get gives this Loaded
	// out. Until then nobody but the Loader has seen it, so its writes
	// change it in place; after, they make a new one (watch.go).
	handed bool
}

// Alive reports whether vector i is still current: not replaced or
// deleted since the load.
func (l *Loaded) Alive(i int) bool { return i >= len(l.dead) || !l.dead[i] }

// Len is how many vectors are held, those no longer current among them.
func (l *Loaded) Len() int { return len(l.Files) }

// Vector returns vector i as float32 numbers, in a new slice.
func (l *Loaded) Vector(i int) []float32 {
	out := make([]float32, l.Dim)
	for j, h := range l.Halves[i*l.Dim : (i+1)*l.Dim] {
		out[j] = FromHalf(h)
	}
	return out
}

// Add appends one vector; every vector of a model has the same length. The
// Loader fills a Loaded this way; a test may fill one of its own.
func (l *Loaded) Add(file c.FileID, view c.ViewRef, vec []float32) error {
	if l.Len() == 0 {
		l.Dim = len(vec)
	}
	if len(vec) != l.Dim {
		return fmt.Errorf("a vector of %d numbers among vectors of %d (model %s, file %d)", len(vec), l.Dim, l.Model, file)
	}
	l.Files = append(l.Files, file)
	l.Views = append(l.Views, view)
	for _, f := range vec {
		l.Halves = append(l.Halves, ToHalf(f))
	}
	return nil
}

// Loader holds the vectors of one model at a time, read on first use.
// Calls from several goroutines read the store once.
type Loader struct {
	store c.VectorStore
	mu    sync.Mutex
	held  *Loaded
}

// NewLoader reads from store.
func NewLoader(store c.VectorStore) *Loader { return &Loader{store: store} }

// Get returns the vectors of model, reading them when they are not held.
// Holding another model's lets those go first. Nobody changes what it
// returns: a caller only reads it.
func (l *Loader) Get(ctx context.Context, model string) (*Loaded, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held != nil && l.held.Model == model {
		l.held.handed = true
		return l.held, nil
	}
	l.held = nil
	loaded, err := l.read(ctx, model)
	if err != nil {
		return nil, err
	}
	loaded.handed = true
	l.held = loaded
	return loaded, nil
}

// read reads every vector of model, its arrays made as long as the count
// says first: grown by appending, the halves of 150,000 vectors were copied
// about twice over, and held twice for a moment. A little room past the
// count (spare) takes the vectors embedded next without the first of them
// copying every half. The count is only a hint; a vector stored meanwhile
// still goes in.
func (l *Loader) read(ctx context.Context, model string) (*Loaded, error) {
	n, err := l.store.CountVectors(ctx, model)
	if err != nil {
		return nil, err
	}
	n += spare(n)
	loaded := &Loaded{Model: model, Files: make([]c.FileID, 0, n), Views: make([]c.ViewRef, 0, n)}
	err = l.store.EachVector(ctx, model, func(file c.FileID, view c.ViewRef, vec []float32) error {
		if loaded.Halves == nil {
			loaded.Halves = make([]uint16, 0, n*len(vec))
		}
		return loaded.Add(file, view, vec)
	})
	return loaded, err
}

// spare is the room left past n vectors: about one in fifty, 7 MB for
// 150,000 vectors of 1,152 halves.
func spare(n int) int { return n / 50 }

// Holds reports whether the vectors of model are in memory.
func (l *Loader) Holds(model string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.held != nil && l.held.Model == model
}

// Release lets the vectors go; the next Get reads them again. A caller
// still holding what Get returned keeps it until it is done.
func (l *Loader) Release() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.held = nil
}
