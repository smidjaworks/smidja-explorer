package app

import (
	"cmp"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/metrics"
	"reflib/internal/sqlitedb"
)

// What the app measured on this computer (board 218, ADR 0075): the card
// "Measured on this computer" of About and diagnostics. The figures come
// from internal/metrics; nothing here is sent anywhere.

// Metrics is what the app measured since it started.
func (s *AppService) Metrics() (api.Metrics, error) {
	return metricsOf(metrics.Default.View(time.Now())), nil
}

// runtimeCodes are the runtime's figures as the API names them, and how
// each is scaled: the pause from seconds to milliseconds.
var runtimeCodes = map[string]struct {
	code  string
	scale float64
}{
	metrics.GoHeap:       {api.FigureHeap, 1},
	metrics.GoTotal:      {api.FigureTotal, 1},
	metrics.GoGCRate:     {api.FigureGCRate, 1},
	metrics.GoGCPause:    {api.FigureGCPause, 1000},
	metrics.GoGoroutines: {api.FigureGoroutines, 1},
}

// metricsOf is a view of the metrics as the API gives it.
func metricsOf(v metrics.View) api.Metrics {
	out := api.Metrics{
		SinceMs: ms(v.Since), ReadMs: ms(v.At), EveryMs: metrics.Every.Milliseconds(), Steps: v.Steps,
		SlowMs: sqlitedb.SlowLimit().Milliseconds(),
		Worker: []api.MetricRow{}, Stores: []api.MetricRow{}, Jobs: []api.MetricRow{}, Runtime: []api.RuntimeFigure{},
		Thumbs: api.MetricRow{Series: []float64{}},
	}
	totals := counterTotals(v.Counters)
	for _, t := range v.Timings {
		if t.Count == 0 {
			continue
		}
		switch t.Name {
		case metrics.WorkerCall:
			out.Worker = append(out.Worker, timingRow(t, medians(t)))
		case metrics.StoreQuery:
			row := timingRow(t, stepCounts(t))
			row.Slow = totals[metrics.StoreSlow][t.Label]
			out.Stores = append(out.Stores, row)
		case metrics.JobPass:
			row := timingRow(t, []float64{})
			row.Files = totals[metrics.JobFiles][t.Label]
			out.Jobs = append(out.Jobs, row)
		case metrics.ThumbServe:
			out.Thumbs = timingRow(t, medians(t))
		}
	}
	for _, rows := range [][]api.MetricRow{out.Worker, out.Stores, out.Jobs} {
		slices.SortStableFunc(rows, func(a, b api.MetricRow) int { return cmp.Compare(b.Count, a.Count) })
	}
	for _, f := range v.Runtime {
		out.Runtime = append(out.Runtime, runtimeFigure(f))
	}
	return out
}

// counterTotals are the counters' totals by name, then label.
func counterTotals(counters []metrics.CounterView) map[string]map[string]int64 {
	out := map[string]map[string]int64{}
	for _, c := range counters {
		if out[c.Name] == nil {
			out[c.Name] = map[string]int64{}
		}
		out[c.Name][c.Label] = c.Total
	}
	return out
}

// timingRow is a timing as a row, with its series.
func timingRow(t metrics.TimingView, series []float64) api.MetricRow {
	return api.MetricRow{
		Name: t.Label, Count: t.Count, P50Ms: msOf(t.P50), P95Ms: msOf(t.P95), MaxMs: msOf(t.Max), LastMs: msOf(t.Last),
		Series: series,
	}
}

// medians are the medians of the steps that counted something, in
// milliseconds: a step without a call is left out, not drawn as 0.
func medians(t metrics.TimingView) []float64 {
	out := []float64{}
	for i, n := range t.Counts {
		if n > 0 {
			out = append(out, msOf(t.Medians[i]))
		}
	}
	return out
}

// stepCounts are how many each step counted.
func stepCounts(t metrics.TimingView) []float64 {
	out := make([]float64, len(t.Counts))
	for i, n := range t.Counts {
		out[i] = float64(n)
	}
	return out
}

// runtimeFigure is a runtime figure as the API names and scales it.
func runtimeFigure(f metrics.Figure) api.RuntimeFigure {
	c, ok := runtimeCodes[f.Name]
	if !ok {
		c.code, c.scale = f.Name, 1
	}
	out := api.RuntimeFigure{Name: c.code, Now: f.Now * c.scale, Most: f.Most * c.scale, Series: make([]float64, len(f.Steps))}
	for i, v := range f.Steps {
		out.Series[i] = v * c.scale
	}
	return out
}

// msOf is a time in milliseconds, with its fraction.
func msOf(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
