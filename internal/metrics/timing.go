// Package metrics is what the app measured, kept on this computer only
// (ADR 0075): counters and timings in memory, the runtime's own figures
// from runtime/metrics, and a snapshot every five minutes. Standard library
// only; it imports nothing of this module. No client of a metrics service,
// no port: the figures leave the computer only when the owner copies them.
//
// The names follow Prometheus': <subsystem>_<name>_<unit>, counters end in
// _total and timings in _seconds, and a label is one value of a small fixed
// set (a worker method, a store, a job's kind), never a path or a tag.
//
// timing.go holds Timing (a count, the slowest, the last and fixed buckets
// from 0.1 ms to 60 s, the median and the 95th read from them) and Counter;
// registry.go the Registry and Default, which hand out one of each by name
// and label; names.go the names the app measures under; snapshot.go Take
// (a snapshot every five minutes, the last 288 kept for the lines on
// screen) and View (the figures since the start and those lines);
// runtime.go the runtime's figures; line.go a snapshot as one JSON line of
// logs/metrics.jsonl.
//
// Measuring is a handful of atomic adds: no lock on the path a call takes.
package metrics

import (
	"math"
	"sync/atomic"
	"time"
)

// The buckets of a Timing: the first holds everything under floor, each
// next one is a quarter of a doubling wider, the last everything from
// about 60 s on. A figure read from them is off by at most a tenth.
const (
	floor = 100 * time.Microsecond
	// perDoubling is how many buckets each doubling of the time spans.
	perDoubling = 4
	// Buckets is how many a Timing has: 0.1 ms times 2^(77/4) is past 60 s.
	Buckets = 79
)

// Timing counts how long something took: how often, the slowest, the last,
// and how many fell into each bucket. The zero value is ready; safe for
// concurrent use without a lock.
type Timing struct {
	count   atomic.Int64
	maxNs   atomic.Int64
	lastNs  atomic.Int64
	buckets [Buckets]atomic.Int64
}

// Observe counts one thing that took d.
func (t *Timing) Observe(d time.Duration) {
	if d < 0 {
		d = 0
	}
	t.count.Add(1)
	t.lastNs.Store(int64(d))
	t.buckets[bucketOf(d)].Add(1)
	for {
		top := t.maxNs.Load()
		if int64(d) <= top || t.maxNs.CompareAndSwap(top, int64(d)) {
			return
		}
	}
}

// Since counts one thing that began at start and ends now.
func (t *Timing) Since(start time.Time) { t.Observe(time.Since(start)) }

// bucketOf is the bucket a time falls into.
func bucketOf(d time.Duration) int {
	if d < floor {
		return 0
	}
	i := 1 + int(perDoubling*math.Log2(float64(d)/float64(floor)))
	return min(i, Buckets-1)
}

// bucketMid is the time a bucket stands for: the middle of its span on a
// doubling's scale, half the floor for the first.
func bucketMid(i int) time.Duration {
	if i == 0 {
		return floor / 2
	}
	return time.Duration(float64(floor) * math.Exp2((float64(i-1)+0.5)/perDoubling))
}

// spread is a Timing's buckets read at one moment, or the difference of
// two such reads: what fell in between.
type spread struct {
	counts [Buckets]int64
	n      int64
}

// read is the buckets as they are now. A count added while they are read
// may be in one and not the other; the figures are off by that one.
func (t *Timing) read() spread {
	var s spread
	for i := range t.buckets {
		s.counts[i] = t.buckets[i].Load()
		s.n += s.counts[i]
	}
	return s
}

// minus is what fell into s and not into before.
func (s spread) minus(before spread) spread {
	var out spread
	for i := range s.counts {
		out.counts[i] = max(s.counts[i]-before.counts[i], 0)
		out.n += out.counts[i]
	}
	return out
}

// quantile is the time q of the things took at most (0.5 the median, 0.95
// the 95th of a hundred), 0 when nothing was counted.
func (s spread) quantile(q float64) time.Duration {
	if s.n == 0 {
		return 0
	}
	rank := max(int64(math.Ceil(q*float64(s.n))), 1)
	var seen int64
	for i, n := range s.counts {
		seen += n
		if seen >= rank {
			return bucketMid(i)
		}
	}
	return bucketMid(Buckets - 1)
}

// Counter counts up. The zero value is ready; safe for concurrent use.
type Counter struct{ n atomic.Int64 }

// Add counts n more.
func (c *Counter) Add(n int64) { c.n.Add(n) }

// Value is the count so far.
func (c *Counter) Value() int64 { return c.n.Load() }
