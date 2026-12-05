package event

import "sync"

// Hooks are the functions told of one thing, in the order they were
// added. Adding one never drops another, so the order the jobs are set up
// in does not decide which of them are told. The zero value is ready; it is
// safe for concurrent use.
type Hooks[A any] struct {
	mu  sync.Mutex
	fns []func(A)
}

// Add has f told from the next call on.
func (h *Hooks[A]) Add(f func(A)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.fns = append(h.fns, f)
}

// Call tells every function added so far, outside the lock: one may add
// another.
func (h *Hooks[A]) Call(a A) {
	h.mu.Lock()
	fns := h.fns
	h.mu.Unlock()
	for _, f := range fns {
		f(a)
	}
}
