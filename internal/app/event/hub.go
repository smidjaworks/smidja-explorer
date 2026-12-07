package event

import (
	"sync"
	"time"

	"reflib/internal/api"
)

// HubEvery is how often an event of the hub is sent at most (ADR 0019):
// a backlog that stores 300 thumbnails a second sends ten events.
const HubEvery = 100 * time.Millisecond

// hubCap is how many IDs one event names at most; past it the event says
// reset, and the UI reads again everything it shows of that kind.
const hubCap = 2000

// IDHub gathers the IDs of one event and sends them together, at most once
// every HubEvery, each event with the next revision. The zero value is not
// usable; a nil one sends nothing.
type IDHub struct {
	name  string
	emit  Emit
	every time.Duration

	revs    Sequence // taken before mu
	mu      sync.Mutex
	ids     []int64
	seen    map[int64]bool
	reset   bool
	timer   *time.Timer
	pending sync.WaitGroup // a flush that is due or running
	closed  bool
}

// NewIDHub sends the event name through emit; nil emit gives nil, which
// sends nothing.
func NewIDHub(name string, emit Emit) *IDHub {
	if emit == nil {
		return nil
	}
	return &IDHub{name: name, emit: emit, every: HubEvery, seen: map[int64]bool{}}
}

// Add names IDs for the next event, which is sent within HubEvery.
func (h *IDHub) Add(ids ...int64) {
	if h == nil || len(ids) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	if !h.reset {
		h.gather(ids)
	}
	h.schedule()
}

// Reset makes the next event a reset: the UI reads again everything it
// shows of that kind. It is sent within HubEvery.
func (h *IDHub) Reset() {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.reset, h.ids, h.seen = true, nil, map[int64]bool{}
	h.schedule()
}

// schedule starts the timer of the next event if none runs. The lock is held.
func (h *IDHub) schedule() {
	if h.timer == nil {
		h.pending.Add(1)
		h.timer = time.AfterFunc(h.every, h.flush)
	}
}

// Close drops what was gathered and not sent, and waits for an event being
// sent. Add does nothing after it.
func (h *IDHub) Close() {
	if h == nil {
		return
	}
	h.mu.Lock()
	h.closed = true
	if h.timer != nil && h.timer.Stop() {
		h.timer = nil
		h.pending.Done()
	}
	h.mu.Unlock()
	h.pending.Wait()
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

// flush sends what was gathered as one event, taken and sent under the
// sequence's lock: events leave in the order of their revisions.
func (h *IDHub) flush() {
	defer h.pending.Done()
	h.revs.Send(h.emit, h.name, func(rev api.Rev) (any, bool) {
		h.mu.Lock()
		defer h.mu.Unlock()
		event := api.IDsChanged{Rev: rev, IDs: h.ids, Reset: h.reset}
		if event.IDs == nil {
			event.IDs = []int64{}
		}
		h.ids, h.seen, h.reset, h.timer = nil, map[int64]bool{}, false, nil
		return event, true
	})
}
