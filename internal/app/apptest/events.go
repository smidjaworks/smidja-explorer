package apptest

import "sync"

// Events keeps what a test is sent, by name; Add is its emitter. The zero
// value is ready.
type Events struct {
	mu  sync.Mutex
	got map[string][]any
}

// Add keeps an event.
func (e *Events) Add(name string, data any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.got == nil {
		e.got = map[string][]any{}
	}
	e.got[name] = append(e.got[name], data)
}

// Count is how many events were sent under name.
func (e *Events) Count(name string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.got[name])
}

// Last is the newest event sent under name, nil for none.
func (e *Events) Last(name string) any {
	e.mu.Lock()
	defer e.mu.Unlock()
	all := e.got[name]
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}

// All are the events sent under name, oldest first.
func (e *Events) All(name string) []any {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]any(nil), e.got[name]...)
}

// Names are the names events were sent under, with how many of each.
func (e *Events) Names() map[string]int {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make(map[string]int, len(e.got))
	for name, all := range e.got {
		out[name] = len(all)
	}
	return out
}
