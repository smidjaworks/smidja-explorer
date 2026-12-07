package event

import (
	"sync"

	"reflib/internal/api"
)

// Sequence numbers the events of one name. Each event is made and sent
// under one lock, with the next revision: an event read from older state
// never carries a later revision than one read after it, and the events
// leave in the order of their revisions. The UI keeps the event with the
// highest revision (ADR 0019), so it is never left showing an older state.
// The zero value is ready.
type Sequence struct {
	mu  sync.Mutex
	rev int64
}

// Send makes the event with the next revision and sends it through emit.
// build reports false to Send nothing, and the revision is then not used.
// A nil emit sends nothing. build must not call Last.
func (s *Sequence) Send(emit Emit, name string, build func(rev api.Rev) (any, bool)) {
	if emit == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	event, ok := build(api.Rev{Rev: s.rev + 1})
	if !ok {
		return
	}
	s.rev++
	emit(name, event)
}

// Last is the revision of the Last event sent: what a call that reads the
// same state returns with it.
func (s *Sequence) Last() api.Rev {
	s.mu.Lock()
	defer s.mu.Unlock()
	return api.Rev{Rev: s.rev}
}
