package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions/call"
)

// One extension's events (docs/design/extensions/hooks.md §7.3), on
// event.IDHub's pattern: changes gathered and sent at most every 2 s, one
// batch at a time and in order across events, each with the next seq;
// more than 2,000 waiting fold into a reset per event, and a batch
// dropped after its retries makes the next of its event a reset, as does
// one that names what may no longer be told. A call
// refused before it is sent (the extension off, its runtime missing, its
// tool not started) drops what waits. Failures in a row space the flushes
// out, doubling up to eventBackoffMax. Held while the pause holds the
// light work.

// eventCap is the most changes a batch names, and the most that wait.
const eventCap = 2000

// eventBackoffMax is the longest wait between flushes after failures.
const eventBackoffMax = time.Minute

// eventRequest is an event's request.
type eventRequest struct {
	Event     string `json:"event"`
	Seq       int64  `json:"seq"`
	Changes   []any  `json:"changes,omitempty"`
	Reset     bool   `json:"reset"`
	By        string `json:"by"`
	Extension string `json:"extension,omitempty"`
}

// batch is a batch waiting: one event's changes by one writer, as they are
// sent, and as they were seen, which they are judged by again before they
// are sent (stillTold).
type batch struct {
	event, by, from string
	changes         []any
	seen            []Change
	reset           bool
}

// fold makes b a reset: it names nothing any more.
func (b *batch) fold() { b.changes, b.seen, b.reset = nil, nil, true }

// hub is the batches of one extension waiting to be sent.
type hub struct {
	x      *Extensions
	id     string
	every  time.Duration
	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	queue   []*batch
	waiting int   // changes in the queue
	seq     int64 // the last seq given
	timer   *time.Timer
	sending bool
	closed  bool
	failed  int            // flushes failed in a row
	pending sync.WaitGroup // a flush that is due or running
}

// newHub is the hub of the extension id, sending at most every every.
func newHub(x *Extensions, id string, every time.Duration) *hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &hub{x: x, id: id, every: every, ctx: ctx, cancel: cancel}
}

// add gathers a change seen, sent as change, by the writer by (from the
// extension from, if one), for the next batch of its event.
func (h *hub) add(seen Change, by, from string, change any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	if n := len(h.queue); n == 0 || !h.queue[n-1].fits(seen.Event, by, from) {
		h.queue = append(h.queue, &batch{event: seen.Event, by: by, from: from})
	}
	last := h.queue[len(h.queue)-1]
	last.changes, last.seen = append(last.changes, change), append(last.seen, seen)
	h.waiting++
	if h.waiting > eventCap {
		h.queue, h.waiting = folded(h.queue), 0
	}
	h.schedule()
}

// fits says whether a change of event by by and from joins b.
func (b *batch) fits(event, by, from string) bool {
	return !b.reset && b.event == event && b.by == by && b.from == from && len(b.changes) < eventCap
}

// reset makes the next batch of event a reset.
func (h *hub) reset(event, by, from string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.queue = withReset(h.queue, &batch{event: event, by: by, from: from, reset: true})
	h.waiting = count(h.queue)
	h.schedule()
}

// withReset is queue with r in place of the batches of r's event: one
// reset per event.
func withReset(queue []*batch, r *batch) []*batch {
	out := make([]*batch, 0, len(queue)+1)
	for _, b := range queue {
		if b.event != r.event {
			out = append(out, b)
		}
	}
	return append(out, r)
}

// folded is the queue as one reset per event, in the order the events
// first came.
func folded(queue []*batch) []*batch {
	var out []*batch
	for _, b := range queue {
		out = withResetKept(out, b)
	}
	return out
}

// withResetKept adds a reset of b's event to out unless one is there.
func withResetKept(out []*batch, b *batch) []*batch {
	for _, r := range out {
		if r.event == b.event {
			return out
		}
	}
	return append(out, &batch{event: b.event, by: b.by, from: b.from, reset: true})
}

// count is the changes named in queue.
func count(queue []*batch) int {
	n := 0
	for _, b := range queue {
		n += len(b.changes)
	}
	return n
}

// schedule starts the timer of the next flush if none runs, none is
// sending and the hub is open. The lock is held.
func (h *hub) schedule() {
	if h.closed || h.timer != nil || h.sending || len(h.queue) == 0 {
		return
	}
	h.pending.Add(1)
	h.timer = time.AfterFunc(h.wait(), h.flush)
}

// wait is how long the next flush waits: every, doubled for each flush
// failed in a row, at most eventBackoffMax. The lock is held.
func (h *hub) wait() time.Duration {
	d := h.every
	for range h.failed {
		if d >= eventBackoffMax/2 {
			return max(eventBackoffMax, h.every)
		}
		d *= 2
	}
	return d
}

// flush sends what waits, batch by batch; held by the pause, it waits for
// the next turn.
func (h *hub) flush() {
	defer h.pending.Done()
	h.mu.Lock()
	h.timer = nil
	if h.closed {
		h.mu.Unlock()
		return
	}
	if h.x.eventsHeld() {
		h.schedule()
		h.mu.Unlock()
		return
	}
	queue := h.queue
	h.queue, h.waiting, h.sending = nil, 0, true
	h.mu.Unlock()
	left, err := h.sendAll(queue)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sending = false
	if h.closed { // the listener is gone: what is left is dropped
		return
	}
	h.failed++
	if err == nil {
		h.failed = 0
	}
	if len(left) > 0 {
		h.queue = append(folded(left), h.queue...)
		h.waiting = count(h.queue)
	}
	h.schedule()
}

// sendAll sends the batches in order; after one dropped, it and those
// after it are given back to be sent as resets, unless the failure drops
// them all. err is the first failure.
func (h *hub) sendAll(queue []*batch) (left []*batch, err error) {
	for i, b := range queue {
		if err := h.send(b); err != nil {
			if dropsAll(err) {
				return nil, err
			}
			return queue[i:], err
		}
	}
	return nil, nil
}

// send makes one batch's call with the next seq, retried in the
// background by the client. What it names is judged again first, and
// before each retry, as it may have been held back while the batch waited:
// then a batch not sent yet is a reset, and one being retried is given up,
// to come back as one.
func (h *hub) send(b *batch) error {
	if !h.x.grantedEvent(h.ctx, h.id, b.event) {
		return nil // taken back while the batch waited
	}
	if !h.x.stillTold(h.ctx, h.id, b) {
		b.fold()
	}
	h.mu.Lock()
	h.seq++
	req := eventRequest{Event: b.event, Seq: h.seq, Reset: b.reset, By: b.by, Extension: b.from}
	h.mu.Unlock()
	if !b.reset {
		req.Changes = b.changes
	}
	in := call.Call[eventRequest]{Hook: b.event, Data: req, Background: true}
	in.Still = func(ctx context.Context) bool {
		return h.x.grantedEvent(ctx, h.id, b.event) && h.x.stillTold(ctx, h.id, b)
	}
	_, err := Do[eventRequest, json.RawMessage](h.ctx, h.x, h.id, in, len(req.Changes))
	if err != nil {
		logger.Info("events: a batch dropped", "extension", h.id, "event", b.event, "seq", req.Seq, "err", err)
	}
	return err
}

// dropsAll says whether a failure drops what waits: the app quits, or the
// call was refused before it was sent (a refusal of the UI's: the
// extension unknown or off, its runtime missing, its tool not started, no
// address); what it then missed is not kept.
func dropsAll(err error) bool {
	if errors.Is(err, context.Canceled) {
		return true
	}
	var e *api.APIError
	return errors.As(err, &e)
}

// close drops what waits, ends a call under way, and waits for it.
func (h *hub) close() {
	h.mu.Lock()
	h.closed = true
	h.queue = nil
	if h.timer != nil && h.timer.Stop() {
		h.timer = nil
		h.pending.Done()
	}
	h.mu.Unlock()
	h.cancel()
	h.pending.Wait()
}

// eventsHeld says whether the pause holds the events now. It takes no
// lock of the events: a hub asks it under its own.
func (x *Extensions) eventsHeld() bool {
	held := x.ev.held.Load()
	return held != nil && (*held)()
}
