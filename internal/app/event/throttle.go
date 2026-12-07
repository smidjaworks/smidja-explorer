package event

import (
	"sync"
	"time"
)

// Throttle says when something reported often is due again: at most once
// every Every, unless forced. The zero value is due at once; set Last to
// wait a whole Every first. It is safe for concurrent use.
type Throttle struct {
	Every time.Duration
	mu    sync.Mutex
	Last  time.Time
}

// Due reports whether it is time, and if so starts the next wait.
func (t *Throttle) Due(force bool) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if !force && now.Sub(t.Last) < t.Every {
		return false
	}
	t.Last = now
	return true
}
