package metrics

import "time"

// Line is a snapshot as one JSON line of logs/metrics.jsonl: when, since
// when, then each name. A timing is {count, p50, p95, max, last} in
// seconds since the start, by label (the object itself for one without);
// a counter its total, by label alike; a runtime figure its value.
type Line map[string]any

// Whole says a line read back from the file is a snapshot.
func (l Line) Whole() bool {
	_, ok := l["at"]
	return ok
}

// timingLine is a timing in a Line.
type timingLine struct {
	Count int64   `json:"count"`
	P50   float64 `json:"p50"`
	P95   float64 `json:"p95"`
	Max   float64 `json:"max"`
	Last  float64 `json:"last"`
}

// line is the Line of a snapshot read as cur, whose step is p. The caller
// holds mu.
func (r *Registry) line(cur reading, p point) Line {
	out := Line{"at": cur.at.Format(time.RFC3339), "since": r.since.Format(time.RFC3339)}
	r.eachTiming(func(k key, t *Timing) {
		s := cur.timings[k]
		top := time.Duration(t.maxNs.Load())
		put(out, k, timingLine{
			Count: s.n, P50: min(s.quantile(0.5), top).Seconds(), P95: min(s.quantile(0.95), top).Seconds(),
			Max: top.Seconds(), Last: time.Duration(t.lastNs.Load()).Seconds(),
		})
	})
	for k, n := range cur.counters {
		put(out, k, n)
	}
	for name, v := range p.runtime {
		out[name] = v
	}
	out[goGCCycles] = cur.runtime.cycles
	return out
}

// put sets the value of a name and a label in a line: under the name for
// no label, else in the name's object by label.
func put(l Line, k key, v any) {
	if k.label == "" {
		l[k.name] = v
		return
	}
	byLabel, ok := l[k.name].(map[string]any)
	if !ok {
		byLabel = map[string]any{}
		l[k.name] = byLabel
	}
	byLabel[k.label] = v
}
