package metrics

import (
	"cmp"
	"slices"
	"time"
)

// Every is how often the app takes a snapshot; Keep how many it keeps in
// memory for the lines on screen: 24 hours of them.
const (
	Every = 5 * time.Minute
	Keep  = 288
)

// reading is every timing, counter and runtime figure at one moment.
type reading struct {
	at       time.Time
	timings  map[key]spread
	counters map[key]int64
	runtime  runtimeRead
}

// point is one step between two snapshots: what each timing and counter
// counted in it, and the runtime's figures at its end.
type point struct {
	at       time.Time
	timings  map[key]step
	counters map[key]int64
	runtime  map[string]float64
}

// step is what a timing counted in a step: how many, and the median.
type step struct {
	n   int64
	p50 time.Duration
}

// readAll reads every timing, counter and runtime figure. The caller holds mu.
func (r *Registry) readAll(at time.Time) reading {
	out := reading{at: at, timings: map[key]spread{}, counters: map[key]int64{}, runtime: readRuntime()}
	r.eachTiming(func(k key, t *Timing) { out.timings[k] = t.read() })
	r.eachCounter(func(k key, c *Counter) { out.counters[k] = c.Value() })
	return out
}

// between is the step from before to now.
func between(before, now reading) point {
	p := point{at: now.at, timings: map[key]step{}, counters: map[key]int64{}}
	for k, s := range now.timings {
		d := s.minus(before.timings[k])
		p.timings[k] = step{n: d.n, p50: d.quantile(0.5)}
	}
	for k, n := range now.counters {
		p.counters[k] = n - before.counters[k]
	}
	p.runtime = runtimeFigures(before.runtime, now.runtime, now.at.Sub(before.at))
	return p
}

// Take takes a snapshot at now: the step since the last one joins the
// lines (the oldest past Keep dropping off), and the snapshot comes back
// as the line logs/metrics.jsonl keeps.
func (r *Registry) Take(now time.Time) Line {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur := r.readAll(now)
	p := between(r.last, cur)
	r.points = append(r.points, p)
	if len(r.points) > Keep {
		r.points = slices.Delete(r.points, 0, len(r.points)-Keep)
	}
	r.last = cur
	return r.line(cur, p)
}

// View is what was measured, read at now: the figures since the start,
// and for each the steps of the snapshots kept, oldest first.
type View struct {
	Since, At time.Time
	// Steps is how many snapshots the lines hold.
	Steps    int
	Timings  []TimingView  // by name, then label
	Counters []CounterView // by name, then label
	Runtime  []Figure      // in the order of RuntimeFigures
}

// TimingView is one timing since the start, and its steps.
type TimingView struct {
	Name, Label   string
	Count         int64
	P50, P95, Max time.Duration
	Last          time.Duration // the last thing counted
	// Counts and Medians are each step's, oldest first; a step that
	// counted nothing has a median of 0.
	Counts  []int64
	Medians []time.Duration
}

// CounterView is one counter since the start, and what each step added.
type CounterView struct {
	Name, Label string
	Total       int64
	Steps       []int64
}

// Figure is one of the runtime's figures: now, the most of the steps
// kept and now, and its value at each step.
type Figure struct {
	Name      string
	Now, Most float64
	Steps     []float64
}

// View reads what was measured. It takes no snapshot.
func (r *Registry) View(now time.Time) View {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur := r.readAll(now)
	v := View{Since: r.since, At: now, Steps: len(r.points)}
	r.eachTiming(func(k key, t *Timing) { v.Timings = append(v.Timings, r.timingView(k, t, cur.timings[k])) })
	r.eachCounter(func(k key, c *Counter) { v.Counters = append(v.Counters, r.counterView(k, cur.counters[k])) })
	slices.SortFunc(v.Timings, func(a, b TimingView) int { return byKey(key{a.Name, a.Label}, key{b.Name, b.Label}) })
	slices.SortFunc(v.Counters, func(a, b CounterView) int { return byKey(key{a.Name, a.Label}, key{b.Name, b.Label}) })
	v.Runtime = r.figures(r.liveRuntime(cur))
	return v
}

// byKey orders keys by name, then label.
func byKey(a, b key) int {
	return cmp.Or(cmp.Compare(a.name, b.name), cmp.Compare(a.label, b.label))
}

// timingView is a timing since the start and its steps. The caller holds mu.
func (r *Registry) timingView(k key, t *Timing, s spread) TimingView {
	top := time.Duration(t.maxNs.Load())
	v := TimingView{
		Name: k.name, Label: k.label, Count: s.n, Max: top, Last: time.Duration(t.lastNs.Load()),
		P50: min(s.quantile(0.5), top), P95: min(s.quantile(0.95), top),
		Counts: make([]int64, len(r.points)), Medians: make([]time.Duration, len(r.points)),
	}
	for i, p := range r.points {
		v.Counts[i], v.Medians[i] = p.timings[k].n, p.timings[k].p50
	}
	return v
}

// counterView is a counter since the start and its steps. The caller holds mu.
func (r *Registry) counterView(k key, total int64) CounterView {
	v := CounterView{Name: k.name, Label: k.label, Total: total, Steps: make([]int64, len(r.points))}
	for i, p := range r.points {
		v.Steps[i] = p.counters[k]
	}
	return v
}

// liveRuntime is the runtime's figures now. Within a minute of the last
// snapshot the clean-ups a minute and the longest pause are that
// snapshot's: a step of seconds says little of either.
func (r *Registry) liveRuntime(cur reading) map[string]float64 {
	figs := runtimeFigures(r.last.runtime, cur.runtime, cur.at.Sub(r.last.at))
	if n := len(r.points); n > 0 && cur.at.Sub(r.last.at) < time.Minute {
		figs[GoGCRate], figs[GoGCPause] = r.points[n-1].runtime[GoGCRate], r.points[n-1].runtime[GoGCPause]
	}
	return figs
}

// figures are the runtime's figures with their steps. The caller holds mu.
func (r *Registry) figures(now map[string]float64) []Figure {
	out := make([]Figure, 0, len(RuntimeFigures))
	for _, name := range RuntimeFigures {
		f := Figure{Name: name, Now: now[name], Most: now[name], Steps: make([]float64, len(r.points))}
		for i, p := range r.points {
			f.Steps[i] = p.runtime[name]
			f.Most = max(f.Most, f.Steps[i])
		}
		out = append(out, f)
	}
	return out
}
