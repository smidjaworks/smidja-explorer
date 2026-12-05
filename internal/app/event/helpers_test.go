package event

import (
	"sync"
	"testing"
	"time"
)

// recorder keeps the events it is sent, by name; add is its Emit.
type recorder struct {
	mu  sync.Mutex
	got map[string][]any
}

func (r *recorder) add(name string, data any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.got == nil {
		r.got = map[string][]any{}
	}
	r.got[name] = append(r.got[name], data)
}

func (r *recorder) count(name string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.got[name])
}

func (r *recorder) last(name string) any {
	r.mu.Lock()
	defer r.mu.Unlock()
	all := r.got[name]
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}

// eventually fails unless ok says true within three seconds.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("never: %s", what)
}
