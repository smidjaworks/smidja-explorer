package platform

import (
	"sync"

	"reflib/internal/contracts"
)

// The card is read from two places (ADR 0047 §12): the driver's library,
// NVML (nvml_windows.go), for the whole card, its memory and, where it gives
// them, the samples per process; and the system's GPU counters
// (pdh_windows.go) for each process's engines and dedicated memory. Both are
// loaded at run time, without cgo, and a machine without either reads
// nothing.

// gpuReader keeps what lasts between two readings: NVML's device and the
// time of the last sample it gave, and the counters' query.
type gpuReader struct {
	mu       sync.Mutex
	nvml     nvmlCard
	counters pdhQuery
}

var gpuState gpuReader

// GPUUsage reads the card. Use per process comes from NVML where it gives
// samples, else from the counters; memory per process from the counters
// only, as NVML does not give it under WDDM.
func (native) GPUUsage(own []int) (contracts.GPUUsage, error) {
	gpuState.mu.Lock()
	defer gpuState.mu.Unlock()
	u := contracts.GPUUsage{OthersPct: -1, OthersEncPct: -1, OthersMemMB: -1, WholePct: -1, MemFreeMB: -1, MemTotalMB: -1}
	perProcess := gpuState.nvml.read(&u, own)
	c := gpuState.counters.read(own)
	if c.memOK {
		u.OthersMemMB, u.ProcMemMB = c.memMB, c.procMemMB
	}
	switch {
	case perProcess:
		u.Source = contracts.GPUFromNVML
	case c.useOK:
		u.OthersPct, u.OthersEncPct, u.Source = c.pct, c.encPct, contracts.GPUFromCounters
	case u.WholePct >= 0:
		u.Source = contracts.GPUFromWhole
	default:
		return u, contracts.ErrNoGPUReading
	}
	return u, nil
}
