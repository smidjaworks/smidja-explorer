package app

import (
	"sync"
	"time"

	"reflib/internal/api"
)

// hubEvery is how often an event of the hub is sent at most (ADR 0019):
// a backlog that stores 300 thumbnails a second sends ten events.
const hubEvery = 100 * time.Millisecond

// hubCap is how many IDs one event names at most; past it the event says
// reset, and the UI reads again everything it shows of that kind.
const hubCap = 2000

// IDHub gathers the IDs of one event and sends them together, at most once
// every hubEvery, each event with the next revision. The zero value is not
// usable; a nil one sends nothing.
type IDHub struct {
	name  string
	emit  Emit
	every time.Duration

	mu    sync.Mutex
	rev   int64
	ids   []int64
	seen  map[int64]bool
	reset bool
	timer *time.Timer
}

// NewIDHub sends the event name through emit; nil emit gives nil, which
// sends nothing.
func NewIDHub(name string, emit Emit) *IDHub {
	if emit == nil {
		return nil
	}
	return &IDHub{name: name, emit: emit, every: hubEvery, seen: map[int64]bool{}}
}

// Add names IDs for the next event, which is sent within hubEvery.
func (h *IDHub) Add(ids ...int64) {
	if h == nil || len(ids) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.reset {
		h.gather(ids)
	}
	if h.timer == nil {
		h.timer = time.AfterFunc(h.every, h.flush)
	}
}

// gather keeps the IDs not named yet, or turns the event into a reset when
// there are too many.
func (h *IDHub) gather(ids []int64) {
	for _, id := range ids {
		if h.seen[id] {
			continue
		}
		h.seen[id] = true
		h.ids = append(h.ids, id)
	}
	if len(h.ids) > hubCap {
		h.reset, h.ids, h.seen = true, nil, map[int64]bool{}
	}
}

// flush sends what was gathered as one event.
func (h *IDHub) flush() {
	h.mu.Lock()
	h.rev++
	event := api.IDsChanged{Rev: api.Rev{Rev: h.rev}, IDs: h.ids, Reset: h.reset}
	if event.IDs == nil {
		event.IDs = []int64{}
	}
	h.ids, h.seen, h.reset, h.timer = nil, map[int64]bool{}, false, nil
	h.mu.Unlock()
	h.emit(h.name, event)
}
