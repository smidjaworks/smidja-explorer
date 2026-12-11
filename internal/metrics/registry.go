package metrics

import (
	"sync"
	"time"
)

// key names one Timing or Counter: its name and its label's value, ""
// for one without a label.
type key struct{ name, label string }

// Registry holds the timings and the counters by name and label, and the
// snapshots taken of them. Safe for concurrent use: handing one out takes
// no lock once it exists.
type Registry struct {
	timings  sync.Map // key -> *Timing
	counters sync.Map // key -> *Counter
	since    time.Time

	mu     sync.Mutex
	points []point // oldest first, at most Keep
	last   reading // what the last snapshot read, or the start
}

// Default is the app's registry: what the worker's client, the databases,
// the jobs and the thumbnail route count into, from the app's start.
var Default = New(time.Now())

// New is an empty registry that counts from since.
func New(since time.Time) *Registry {
	r := &Registry{since: since}
	r.last = reading{at: since, timings: map[key]spread{}, counters: map[key]int64{}, runtime: readRuntime()}
	return r
}

// Timing is the timing of a name and a label, made on first use; the same
// one after that. An owner that measures often keeps it.
func (r *Registry) Timing(name, label string) *Timing {
	k := key{name, label}
	if t, ok := r.timings.Load(k); ok {
		return t.(*Timing)
	}
	t, _ := r.timings.LoadOrStore(k, new(Timing))
	return t.(*Timing)
}

// Counter is the counter of a name and a label, made on first use.
func (r *Registry) Counter(name, label string) *Counter {
	k := key{name, label}
	if c, ok := r.counters.Load(k); ok {
		return c.(*Counter)
	}
	c, _ := r.counters.LoadOrStore(k, new(Counter))
	return c.(*Counter)
}

// Since is when the registry started counting.
func (r *Registry) Since() time.Time { return r.since }

// eachTiming calls fn with every timing, in no order.
func (r *Registry) eachTiming(fn func(k key, t *Timing)) {
	r.timings.Range(func(k, v any) bool {
		fn(k.(key), v.(*Timing))
		return true
	})
}

// eachCounter calls fn with every counter, in no order.
func (r *Registry) eachCounter(fn func(k key, c *Counter)) {
	r.counters.Range(func(k, v any) bool {
		fn(k.(key), v.(*Counter))
		return true
	})
}
