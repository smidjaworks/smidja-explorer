package app

import (
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/metrics"
)

// The card's figures (board 218): rows by what they measure, the
// most counted first, a row only once it counted, the runtime's
// figures named and the pause in milliseconds.
func TestMetricsAreGroupedForTheCard(t *testing.T) {
	t.Parallel()
	start := time.UnixMilli(1_700_000_000_000)
	r := metrics.New(start)
	r.Timing(metrics.WorkerCall, "tag").Observe(20 * time.Millisecond)
	for range 3 {
		r.Timing(metrics.WorkerCall, "thumbnail").Observe(10 * time.Millisecond)
	}
	r.Timing(metrics.WorkerCall, "embed") // made, never counted
	r.Timing(metrics.StoreQuery, "library").Observe(400 * time.Millisecond)
	r.Counter(metrics.StoreSlow, "library").Add(1)
	r.Timing(metrics.JobPass, "palettes").Observe(31 * time.Second)
	r.Counter(metrics.JobFiles, "palettes").Add(9600)
	r.Timing(metrics.ThumbServe, "").Observe(3 * time.Millisecond)
	r.Take(start.Add(metrics.Every))
	got := metricsOf(r.View(start.Add(metrics.Every + time.Second)))

	if got.SinceMs != 1_700_000_000_000 || got.Steps != 1 || got.EveryMs != metrics.Every.Milliseconds() || got.SlowMs <= 0 {
		t.Errorf("head: %+v", got)
	}
	if len(got.Worker) != 2 || got.Worker[0].Name != "thumbnail" || got.Worker[0].Count != 3 || got.Worker[1].Name != "tag" {
		t.Fatalf("worker: %+v", got.Worker)
	}
	if w := got.Worker[0]; len(w.Series) != 1 || w.P50Ms < 9 || w.P50Ms > 11 {
		t.Errorf("thumbnail: %+v", w)
	}
	if s := got.Stores; len(s) != 1 || s[0].Slow != 1 || len(s[0].Series) != 1 || s[0].Series[0] != 1 {
		t.Errorf("stores: %+v", s)
	}
	if j := got.Jobs; len(j) != 1 || j[0].Files != 9600 || j[0].LastMs != 31000 {
		t.Errorf("jobs: %+v", j)
	}
	if got.Thumbs.Count != 1 {
		t.Errorf("thumbs: %+v", got.Thumbs)
	}
	names := []string{api.FigureHeap, api.FigureTotal, api.FigureGCRate, api.FigureGCPause, api.FigureGoroutines}
	for i, f := range got.Runtime {
		if f.Name != names[i] || len(f.Series) != 1 {
			t.Errorf("figure %d: %+v", i, f)
		}
	}
}

// The service reads the app's own registry, and Diagnostics carries it.
func TestDiagnosticsCarryTheMetrics(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	svc := NewAppService("1.2.3", nil, core)
	m, err := svc.Metrics()
	if err != nil || m.SinceMs == 0 || len(m.Runtime) != len(metrics.RuntimeFigures) || m.Worker == nil {
		t.Fatalf("metrics: %+v, %v", m, err)
	}
	d, err := svc.Diagnostics()
	if err != nil || len(d.Metrics.Runtime) != len(metrics.RuntimeFigures) {
		t.Errorf("diagnostics' metrics: %+v, %v", d.Metrics, err)
	}
}
