package metrics

import (
	"encoding/json"
	"math"
	"sync"
	"testing"
	"time"
)

// near says got is within a tenth of want, the buckets' error.
func near(got, want time.Duration) bool {
	return math.Abs(float64(got-want)) <= float64(want)/10
}

func TestBucketsCoverTheRange(t *testing.T) {
	if bucketOf(0) != 0 || bucketOf(50*time.Microsecond) != 0 {
		t.Fatal("times under the floor go into the first bucket")
	}
	if bucketOf(time.Hour) != Buckets-1 || bucketOf(60*time.Second) < Buckets-2 {
		t.Fatalf("a minute and more go into the last buckets: %d, %d", bucketOf(time.Hour), bucketOf(60*time.Second))
	}
	for _, d := range []time.Duration{150 * time.Microsecond, 3 * time.Millisecond, 250 * time.Millisecond, 7 * time.Second} {
		if mid := bucketMid(bucketOf(d)); !near(mid, d) {
			t.Errorf("%v is read back as %v", d, mid)
		}
	}
}

func TestTimingMedianAndNinetyFifth(t *testing.T) {
	r := New(time.Now())
	tm := r.Timing(WorkerCall, "thumbnail")
	for i := range 100 {
		d := 10 * time.Millisecond
		if i >= 90 {
			d = 300 * time.Millisecond
		}
		tm.Observe(d)
	}
	v := r.View(time.Now())
	if len(v.Timings) != 1 {
		t.Fatalf("timings: %+v", v.Timings)
	}
	got := v.Timings[0]
	if got.Count != 100 || !near(got.P50, 10*time.Millisecond) || !near(got.P95, 300*time.Millisecond) {
		t.Errorf("count %d, median %v, 95th %v", got.Count, got.P50, got.P95)
	}
	if got.Max != 300*time.Millisecond || got.Last != 300*time.Millisecond {
		t.Errorf("max %v, last %v", got.Max, got.Last)
	}
}

func TestTheSameTimingAndCounterEachTime(t *testing.T) {
	r := New(time.Now())
	x := r.Timing("a_seconds", "x")
	if again := r.Timing("a_seconds", "x"); again != x || r.Timing("a_seconds", "y") == x {
		t.Error("one timing for a name and a label")
	}
	c := r.Counter("a_total", "")
	if again := r.Counter("a_total", ""); again != c {
		t.Error("one counter for a name and a label")
	}
}

func TestObserveFromManyGoroutines(t *testing.T) {
	r := New(time.Now())
	tm := r.Timing(StoreQuery, "library")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 1000 {
				tm.Observe(time.Millisecond)
			}
		})
	}
	wg.Wait()
	if v := r.View(time.Now()); v.Timings[0].Count != 8000 {
		t.Errorf("count %d", v.Timings[0].Count)
	}
}

func TestStepsBetweenSnapshots(t *testing.T) {
	start := time.Now()
	r := New(start)
	tm, c := r.Timing(StoreQuery, "thumbs"), r.Counter(StoreSlow, "thumbs")
	tm.Observe(time.Millisecond)
	c.Add(2)
	r.Take(start.Add(Every))
	for range 3 {
		tm.Observe(20 * time.Millisecond)
	}
	r.Take(start.Add(2 * Every))
	v := r.View(start.Add(2*Every + time.Second))
	got := v.Timings[0]
	if v.Steps != 2 || len(got.Counts) != 2 || got.Counts[0] != 1 || got.Counts[1] != 3 {
		t.Fatalf("steps %d, counts %v", v.Steps, got.Counts)
	}
	if !near(got.Medians[0], time.Millisecond) || !near(got.Medians[1], 20*time.Millisecond) {
		t.Errorf("medians %v", got.Medians)
	}
	if cv := v.Counters[0]; cv.Total != 2 || cv.Steps[0] != 2 || cv.Steps[1] != 0 {
		t.Errorf("counter %+v", cv)
	}
}

func TestKeepsADayOfSteps(t *testing.T) {
	start := time.Now()
	r := New(start)
	for i := range Keep + 10 {
		r.Take(start.Add(time.Duration(i+1) * Every))
	}
	if v := r.View(start.Add(Keep * Every)); v.Steps != Keep || len(v.Runtime[0].Steps) != Keep {
		t.Errorf("steps %d", v.Steps)
	}
}

func TestRuntimeFigures(t *testing.T) {
	r := New(time.Now())
	v := r.View(time.Now())
	if len(v.Runtime) != len(RuntimeFigures) {
		t.Fatalf("figures: %+v", v.Runtime)
	}
	for _, f := range v.Runtime {
		if f.Most < f.Now {
			t.Errorf("%s: most %v under now %v", f.Name, f.Most, f.Now)
		}
	}
	if v.Runtime[0].Now <= 0 || v.Runtime[4].Now < 1 {
		t.Errorf("heap %v, goroutines %v", v.Runtime[0].Now, v.Runtime[4].Now)
	}
}

func TestLongestPause(t *testing.T) {
	bounds := []float64{0, 0.001, 0.01, math.Inf(1)}
	before := runtimeRead{pauses: []uint64{5, 2, 0}, bounds: bounds}
	if got := longestPause(before, runtimeRead{pauses: []uint64{6, 3, 0}, bounds: bounds}); got != 0.01 {
		t.Errorf("the top of the highest bucket that grew: %v", got)
	}
	if got := longestPause(before, runtimeRead{pauses: []uint64{5, 2, 1}, bounds: bounds}); got != 0.01 {
		t.Errorf("the open bucket's floor: %v", got)
	}
	if got := longestPause(before, before); got != 0 {
		t.Errorf("no pause: %v", got)
	}
}

func TestTheLineOfASnapshot(t *testing.T) {
	start := time.Date(2026, 12, 11, 9, 10, 0, 0, time.UTC)
	r := New(start)
	r.Timing(WorkerCall, "thumbnail").Observe(14 * time.Millisecond)
	r.Timing(ThumbServe, "").Observe(3 * time.Millisecond)
	r.Counter(StoreSlow, "library").Add(3)
	raw, err := json.Marshal(r.Take(start.Add(Every)))
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back["at"] != "2026-12-11T09:15:00Z" || back["since"] != "2026-12-11T09:10:00Z" {
		t.Errorf("times: %s", raw)
	}
	worker, ok := back[WorkerCall].(map[string]any)
	if thumb, _ := worker["thumbnail"].(map[string]any); !ok || thumb["count"] != 1.0 {
		t.Errorf("the worker's calls by method: %s", raw)
	}
	if serve, _ := back[ThumbServe].(map[string]any); serve["count"] != 1.0 {
		t.Errorf("a timing without a label: %s", raw)
	}
	if slow, _ := back[StoreSlow].(map[string]any); slow["library"] != 3.0 {
		t.Errorf("a counter by label: %s", raw)
	}
	if _, ok := back[GoHeap]; !ok || !Line(back).Whole() {
		t.Errorf("the runtime's figures: %s", raw)
	}
}
