package counts

import (
	"context"
	"errors"
	"reflect"
	"slices"

	c "reflib/internal/contracts"
)

// One count the count service holds (ADR 0051 §3), written once for every
// count: a value per key (one key for most counts; the "show hidden" of the
// tag list, the view of "Tags in this view"), the sequence its recount
// started after, and whether it is due. The service's lock guards it; only
// recount takes the lock itself, to read the store without it.

// errCountsStopped is what a read waiting for a first value gets when the
// service stops.
var errCountsStopped = errors.New("the count service stopped")

// heldSlot is the held value of one key.
type heldSlot[V any] struct {
	value V
	has   bool   // a value was counted
	asOf  uint64 // the library's write sequence its recount started after
	due   bool   // an area it is read from was marked: counted in the next round
	stale bool   // marked while another key was read last: counted when it is read next
	now   bool   // counted at once, not after the burst settles: a read waits, or read it stale
	busy  bool   // a recount of it runs
	moved bool   // its value held changed since the last event; a first value is no change
	err   error  // the last recount's error, while there is no value
	ready chan struct{}
}

// heldCount is one count: its store call, the areas each key is read from, and
// its keys, the one read last at the end of used.
type heldCount[K comparable, V any] struct {
	k     *Counts
	name  string
	read  func(ctx context.Context, key K) (V, error)
	areas func(key K) c.Area
	keep  int // how many keys are held at most
	slots map[K]*heldSlot[V]
	used  []K
}

// newHeldCount makes a held count of the service's.
func newHeldCount[K comparable, V any](k *Counts, name string, keep int, areas func(K) c.Area,
	read func(context.Context, K) (V, error),
) *heldCount[K, V] {
	return &heldCount[K, V]{k: k, name: name, read: read, areas: areas, keep: keep, slots: map[K]*heldSlot[V]{}}
}

// slot is the key's slot, made when new; the key becomes the one read
// last, and the oldest past keep goes. The caller holds the lock.
func (h *heldCount[K, V]) slot(key K) *heldSlot[V] {
	s := h.slots[key]
	if s == nil {
		s = &heldSlot[V]{ready: make(chan struct{})}
		h.slots[key] = s
	}
	h.used = append(slices.DeleteFunc(h.used, func(u K) bool { return u == key }), key)
	for len(h.used) > h.keep {
		delete(h.slots, h.used[0])
		h.used = h.used[1:]
	}
	return s
}

// get returns the key's held value at once, with the sequence it is as of;
// with none held yet it waits for the recount, shared by every read that
// comes meanwhile. A value read stale is counted again behind the read.
func (h *heldCount[K, V]) get(ctx context.Context, key K) (V, uint64, error) {
	h.k.mu.Lock()
	s := h.slot(key)
	if s.has {
		v, at := s.value, s.asOf
		if s.stale {
			s.stale, s.now = false, true
			h.k.Kick()
		}
		h.k.mu.Unlock()
		return v, at, nil
	}
	if !s.busy {
		s.now = true
	}
	ready := s.ready
	h.k.mu.Unlock()
	h.k.run() // the first read starts the loop when Start did not
	return h.wait(ctx, s, ready)
}

// wait waits for the recount of a slot that has no value yet.
func (h *heldCount[K, V]) wait(ctx context.Context, s *heldSlot[V], ready <-chan struct{}) (V, uint64, error) {
	var zero V
	select {
	case <-ready:
	case <-ctx.Done():
		return zero, 0, ctx.Err()
	case <-h.k.stopped:
		return zero, 0, errCountsStopped
	}
	h.k.mu.Lock()
	defer h.k.mu.Unlock()
	if !s.has {
		return zero, 0, s.err
	}
	return s.value, s.asOf, nil
}

// want has the keys held counted at once: the start counts every count.
// The caller holds the lock.
func (h *heldCount[K, V]) want(keys ...K) {
	for _, key := range keys {
		h.slot(key).now = true
	}
}

// mark makes due the key read last when the areas are some it is read
// from, and the others stale; true when one became due. The caller holds
// the lock.
func (h *heldCount[K, V]) mark(areas c.Area) bool {
	due := false
	for i, key := range h.used {
		if areas&h.areas(key) == 0 {
			continue
		}
		s := h.slots[key]
		switch {
		case i == len(h.used)-1 || !s.has:
			s.due, due = true, true
		default:
			s.stale = true
		}
	}
	return due
}

// urgent says whether a key is to be counted at once. The caller holds the lock.
func (h *heldCount[K, V]) urgent() bool {
	for _, s := range h.slots {
		if s.now && !s.busy {
			return true
		}
	}
	return false
}

// recount counts the keys due again, one after another; the value of each
// is as of asOf. It takes the lock itself.
func (h *heldCount[K, V]) recount(ctx context.Context, asOf uint64) {
	for _, d := range h.takeDue() {
		v, err := h.read(ctx, d.key)
		h.took(d.slot, v, err, asOf)
	}
}

// dueKey is a key to count and its slot.
type dueKey[K comparable, V any] struct {
	key  K
	slot *heldSlot[V]
}

// takeDue lists the keys to count and marks them counting: a mark from now
// on makes them due again.
func (h *heldCount[K, V]) takeDue() []dueKey[K, V] {
	h.k.mu.Lock()
	defer h.k.mu.Unlock()
	var out []dueKey[K, V]
	for _, key := range h.used {
		if s := h.slots[key]; s.due || s.now {
			s.due, s.now, s.busy = false, false, true
			out = append(out, dueKey[K, V]{key, s})
		}
	}
	return out
}

// took keeps a recount's value and wakes the reads that waited for it; a
// slot dropped past keep meanwhile still wakes them.
func (h *heldCount[K, V]) took(s *heldSlot[V], v V, err error, asOf uint64) {
	h.k.mu.Lock()
	defer h.k.mu.Unlock()
	s.busy = false
	switch {
	case err != nil:
		s.err = err
		if !errors.Is(err, context.Canceled) {
			logger.Error("counting failed", "count", h.name, "err", err)
		}
	case !s.has || !reflect.DeepEqual(s.value, v):
		s.moved = s.has
		s.value, s.has, s.asOf, s.err = v, true, asOf, nil
	default:
		s.asOf = asOf
	}
	close(s.ready)
	s.ready = make(chan struct{})
}

// takeMoved says whether a key's value changed since it was last asked,
// and forgets it. The caller holds the lock.
func (h *heldCount[K, V]) takeMoved() bool {
	moved := false
	for _, s := range h.slots {
		moved = s.moved || moved
		s.moved = false
	}
	return moved
}

// last is the held value of the key read last, if any. The caller holds the lock.
func (h *heldCount[K, V]) last() (V, uint64, bool) {
	var zero V
	if len(h.used) == 0 {
		return zero, 0, false
	}
	s := h.slots[h.used[len(h.used)-1]]
	return s.value, s.asOf, s.has
}
