// Package event holds the ways an event is sent to the UI: Emit, the
// function the shell gives; Gate, which holds the events back until the
// UI has booted; Sequence, which numbers the events of one name (ADR
// 0019); Throttle, IDHub, Change and Published, which gather, announce
// and publish under one; and Hooks and Guarded, which tell and hold a
// thing inside the app. It imports nothing of internal/app (ADR 0069 §3).
package event

// Emit sends an event to the UI. The shell passes the Wails emitter.
type Emit func(name string, data any)
