package event

import "reflib/internal/api"

// Change is an event that only says something changed, numbered so
// the UI keeps the newest (ADR 0019).
type Change struct {
	Name string
	Emit Emit
	revs Sequence
}

// Send says it changed.
func (e *Change) Send() {
	e.revs.Send(e.Emit, e.Name, func(rev api.Rev) (any, bool) { return rev, true })
}

// Last is the revision of the last event sent.
func (e *Change) Last() api.Rev { return e.revs.Last() }
