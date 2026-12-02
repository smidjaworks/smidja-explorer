package memlib

import c "reflib/internal/contracts"

// Helpers for the methods that change or drop one row by its key. Each takes
// the lock; the maps they are given are made once, in New.

// edit runs fn on the row under id; c.ErrNoRow when there is none. The
// rows of m are kept by pointer.
func edit[K comparable, V any](l *Library, m map[K]*V, id K, fn func(*V)) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	v := m[id]
	if v == nil {
		return c.ErrNoRow
	}
	fn(v)
	return nil
}

// editValue is edit for a map that keeps its rows by value.
func editValue[K comparable, V any](l *Library, m map[K]V, id K, fn func(*V)) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	v, ok := m[id]
	if !ok {
		return c.ErrNoRow
	}
	fn(&v)
	m[id] = v
	return nil
}

// remove deletes the row under id; c.ErrNoRow when there is none.
func remove[K comparable, V any](l *Library, m map[K]V, id K) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := m[id]; !ok {
		return c.ErrNoRow
	}
	delete(m, id)
	return nil
}

// filter keeps the elements keep says yes to. It never returns nil.
func filter[T any](xs []T, keep func(T) bool) []T {
	out := []T{}
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}
