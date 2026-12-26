package metrics

import (
	"math"
	"runtime/metrics"
	"slices"
	"time"
)

// The runtime's figures, as runtime/metrics names them.
const (
	rtHeap       = "/memory/classes/heap/objects:bytes"
	rtTotal      = "/memory/classes/total:bytes"
	rtCycles     = "/gc/cycles/total:gc-cycles"
	rtPauses     = "/sched/pauses/total/gc:seconds"
	rtGoroutines = "/sched/goroutines:goroutines"
)

// runtimeRead is the runtime's figures at one moment. The pauses are a
// histogram of every pause so far: counts, and the bounds between them.
type runtimeRead struct {
	heap, total, cycles, goroutines uint64
	pauses                          []uint64
	bounds                          []float64
}

// readRuntime reads the runtime's figures. It stops nothing.
func readRuntime() runtimeRead {
	s := []metrics.Sample{{Name: rtHeap}, {Name: rtTotal}, {Name: rtCycles}, {Name: rtPauses}, {Name: rtGoroutines}}
	metrics.Read(s)
	var r runtimeRead
	r.heap, r.total, r.cycles = uintOf(s[0]), uintOf(s[1]), uintOf(s[2])
	r.goroutines = uintOf(s[4])
	if s[3].Value.Kind() == metrics.KindFloat64Histogram {
		h := s[3].Value.Float64Histogram()
		r.pauses, r.bounds = append([]uint64(nil), h.Counts...), h.Buckets
	}
	return r
}

// uintOf is a sample's value, 0 when this runtime does not have it.
func uintOf(s metrics.Sample) uint64 {
	if s.Value.Kind() == metrics.KindUint64 {
		return s.Value.Uint64()
	}
	return 0
}

// runtimeFigures are the runtime's figures of a step from before to now,
// by name: the memory and the goroutines as they are now, the clean-ups a
// minute and the longest pause in the step.
func runtimeFigures(before, now runtimeRead, took time.Duration) map[string]float64 {
	perMinute := 0.0
	if took > 0 && now.cycles >= before.cycles {
		perMinute = float64(now.cycles-before.cycles) / took.Minutes()
	}
	return map[string]float64{
		GoHeap:       float64(now.heap),
		GoTotal:      float64(now.total),
		GoGCRate:     perMinute,
		GoGCPause:    longestPause(before, now),
		GoGoroutines: float64(now.goroutines),
	}
}

// longestPause is the top of the highest bucket of pauses that grew from
// before to now, in seconds; 0 when none did.
func longestPause(before, now runtimeRead) float64 {
	for i, count := range slices.Backward(now.pauses) {
		var was uint64
		if i < len(before.pauses) {
			was = before.pauses[i]
		}
		if count <= was {
			continue
		}
		top := now.bounds[i+1]
		if math.IsInf(top, 1) {
			top = now.bounds[i]
		}
		return top
	}
	return 0
}
