package job

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The tests of this package cannot use the app's shared test helpers,
// which import it (ADR 0069 §3): these few are its own.

func TestMain(m *testing.M) {
	LineSettle = SettleTimes{} // the settling's own tests set it on their board
	os.Exit(m.Run())
}

// tctx is a context with a test's actor.
var tctx = c.WithActor(context.Background(), c.Actor{By: "test", Action: "a0-1"})

// events keeps the events it is sent, by name; add is its Emit.
type events struct {
	mu  sync.Mutex
	got map[string][]any
}

func (e *events) add(name string, data any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.got == nil {
		e.got = map[string][]any{}
	}
	e.got[name] = append(e.got[name], data)
}

func (e *events) count(name string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.got[name])
}

func (e *events) last(name string) any {
	e.mu.Lock()
	defer e.mu.Unlock()
	all := e.got[name]
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}

// all are the events sent under name, oldest first.
func (e *events) all(name string) []any {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]any(nil), e.got[name]...)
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
