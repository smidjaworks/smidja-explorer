package event

import (
	"sync"
	"time"

	"reflib/internal/api"
)

// Guarded is a value read and changed under its own lock. The zero value
// holds T's zero value; it is safe for concurrent use.
type Guarded[T any] struct {
	mu sync.Mutex
	v  T
}

// Get is the value now.
func (g *Guarded[T]) Get() T {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.v
}

// Set replaces the value.
func (g *Guarded[T]) Set(v T) {
	g.mu.Lock()
	g.v = v
	g.mu.Unlock()
}

// Update changes the value under the lock and returns it as changed.
func (g *Guarded[T]) Update(change func(v *T)) T {
	g.mu.Lock()
	defer g.mu.Unlock()
	change(&g.v)
	return g.v
}

// Published is a job's state the UI follows by one event: each change is
// sent with the next revision of the event's sequence (ADR 0019), at most
// every the time Use was given unless forced, and a read of it carries the
// revision of the last event sent. Call Use before any other method; a
// nil emit sends nothing.
type Published[T any, P interface {
	*T
	SetRev(rev api.Rev)
}] struct {
	Guarded[T]
	// Shown is the state as the window may read it, in the event and in
	// Snapshot; nil is the state as it is. Set it before Use.
	Shown func(v T) T
	name  string
	emit  Emit
	revs  Sequence
	sent  Throttle
}

// Use has the state sent as the event name through emit, at most every
// every unless forced.
func (p *Published[T, P]) Use(name string, emit Emit, every time.Duration) {
	p.name, p.emit, p.sent.Every = name, emit, every
}

// Change edits the state and sends it, at most every Use's every unless
// now; it returns the state as changed.
func (p *Published[T, P]) Change(now bool, edit func(v *T)) T {
	v := p.Update(edit)
	p.Send(now)
	return v
}

// Send sends the state now, with the next revision, at most every
// Use's every unless now.
func (p *Published[T, P]) Send(now bool) {
	if p.emit == nil || !p.sent.Due(now) {
		return
	}
	p.revs.Send(p.emit, p.name, func(rev api.Rev) (any, bool) {
		v := p.shown()
		P(&v).SetRev(rev)
		return v, true
	})
}

// shown is the state as Shown leaves it.
func (p *Published[T, P]) shown() T {
	if p.Shown == nil {
		return p.Get()
	}
	return p.Shown(p.Get())
}

// Snapshot is the state with the revision of the last event sent, read
// before it: the state is then at least as new as that event's.
func (p *Published[T, P]) Snapshot() T {
	rev := p.revs.Last()
	v := p.shown()
	P(&v).SetRev(rev)
	return v
}
