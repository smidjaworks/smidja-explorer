package audit

import (
	"log"
	"time"

	c "reflib/internal/contracts"
)

// countEvery is how long the reads of one actor are counted before their
// line is written (ADR 0050 §4).
const countEvery = time.Minute

// counter holds the reads counted per actor, for the level Counted.
type counter struct {
	byActor map[c.Actor]*tally
}

// tally is one actor's reads since its line was last written.
type tally struct {
	since  time.Time
	counts map[string]int
	bytes  int64
}

func newCounter() *counter { return &counter{byActor: map[c.Actor]*tally{}} }

// count adds one read of op, or bytes read from a file opened, to the tally
// of a's caller, and writes the tallies a minute old. A tally is kept per
// caller and job, not per action: a screen makes an action of each call.
func (l *Log) count(a c.Actor, op string, bytes int64) {
	a.Action = ""
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.counts.byActor[a]
	if t == nil {
		t = &tally{since: l.now(), counts: map[string]int{}}
		l.counts.byActor[a] = t
	}
	if op != "" {
		t.counts[op]++
	}
	t.bytes += bytes
	l.flushCounts(false)
}

// flushCounts writes a reads line for each tally a minute old, or for every
// tally with all; the lock is held. A tally that could not be written is
// kept for the next try.
func (l *Log) flushCounts(all bool) {
	for a, t := range l.counts.byActor {
		if !all && l.now().Sub(t.since) < countEvery {
			continue
		}
		r := &record{
			Phase: phaseRead, Op: opReads, Area: AreaOwner, By: a.By, Action: a.Action, Job: a.Job,
			Counts: t.counts, Bytes: t.bytes,
		}
		if err := l.write(r, false); err != nil {
			log.Print("file log: the counted reads: ", err)
			continue
		}
		delete(l.counts.byActor, a)
	}
}
