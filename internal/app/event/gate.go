package event

import "sync/atomic"

// Gate holds the events back until the UI has called Boot (docs/wails.md).
// An event sent before then is dropped, not kept: the UI reads everything it
// shows at Boot and in the calls after it. The revisions go on counting
// while the gate is shut; the UI's first event of a name sets where it
// starts (frontend/src/revs.ts), so no gap is seen. Safe for concurrent use.
type Gate struct {
	send Emit
	open atomic.Bool
}

// NewGate makes a shut gate in front of send.
func NewGate(send Emit) *Gate { return &Gate{send: send} }

// Emit sends the event once the gate is open, and drops it before.
func (g *Gate) Emit(name string, data any) {
	if g.open.Load() {
		g.send(name, data)
	}
}

// Open lets the events through from now on. A nil gate does nothing.
func (g *Gate) Open() {
	if g != nil {
		g.open.Store(true)
	}
}

// Shut holds the events back again: the window's webview was closed, and a
// new one calls Boot. A nil gate does nothing.
func (g *Gate) Shut() {
	if g != nil {
		g.open.Store(false)
	}
}

// IsOpen says whether a UI has booted and gets the events. A nil gate has
// no UI behind it.
func (g *Gate) IsOpen() bool { return g != nil && g.open.Load() }
