package counts

import (
	"context"
	"sync"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The tests of this package cannot use the app's shared test helpers,
// which may import it (ADR 0069 §3): these few are its own.

// tctx is a context with a test's actor.
var tctx = c.WithActor(context.Background(), c.Actor{By: "test", Action: "a0-1"})

// must fails the test at once on an error.
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// events keeps the events it is sent, by name; Add is its Emit.
type events struct {
	mu  sync.Mutex
	got map[string][]any
}

func (e *events) Add(name string, data any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.got == nil {
		e.got = map[string][]any{}
	}
	e.got[name] = append(e.got[name], data)
}

func (e *events) Count(name string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.got[name])
}

func (e *events) Last(name string) any {
	e.mu.Lock()
	defer e.mu.Unlock()
	all := e.got[name]
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}

// returnsWithin fails the test when f has not returned after d.
func returnsWithin(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s did not return within %s", what, d)
	}
}
