package platform

import (
	"slices"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// NVML, the driver's library, installed with it in System32. Read only;
// it is initialised once and never shut down.
var (
	nvmlDLL         = windows.NewLazySystemDLL("nvml.dll")
	nvmlInit        = nvmlDLL.NewProc("nvmlInit_v2")
	nvmlDeviceAt    = nvmlDLL.NewProc("nvmlDeviceGetHandleByIndex_v2")
	nvmlUtilization = nvmlDLL.NewProc("nvmlDeviceGetUtilizationRates")
	nvmlMemory      = nvmlDLL.NewProc("nvmlDeviceGetMemoryInfo")
	nvmlProcessUse  = nvmlDLL.NewProc("nvmlDeviceGetProcessUtilization")
)

// NVML's return codes that the reading tells apart.
const (
	nvmlSuccess          = 0
	nvmlNotFound         = 6 // no process used the card since the time given
	nvmlInsufficientSize = 7
)

// nvmlUtilizationRates is nvmlUtilization_t.
type nvmlUtilizationRates struct {
	gpu, memory uint32
}

// nvmlMemoryInfo is nvmlMemory_t, in bytes.
type nvmlMemoryInfo struct {
	total, free, used uint64
}

// nvmlSample is nvmlProcessUtilizationSample_t.
type nvmlSample struct {
	pid                               uint32
	timeStamp                         uint64 // microseconds
	smUtil, memUtil, encUtil, decUtil uint32
}

// nvmlCard is the first card NVML lists, once it has been asked for.
type nvmlCard struct {
	tried    bool
	device   uintptr // 0 when NVML or the card is not there
	lastSeen uint64  // the newest sample read, so the next read takes only newer ones
}

// open initialises NVML and finds the card, the first time only.
func (c *nvmlCard) open() bool {
	if !c.tried {
		c.tried = true
		if nvmlDLL.Load() != nil || nvmlInit.Find() != nil {
			return false
		}
		if r, _, _ := nvmlInit.Call(); r != nvmlSuccess {
			return false
		}
		var dev uintptr
		if r, _, _ := nvmlDeviceAt.Call(0, uintptr(unsafe.Pointer(&dev))); r == nvmlSuccess {
			c.device = dev
		}
	}
	return c.device != 0
}

// read fills in the whole card and its memory, and the others' use when
// NVML gives samples per process; it reports whether it did.
func (c *nvmlCard) read(u *contracts.GPUUsage, own []int) bool {
	if !c.open() {
		return false
	}
	var rates nvmlUtilizationRates
	if r, _, _ := nvmlUtilization.Call(c.device, uintptr(unsafe.Pointer(&rates))); r == nvmlSuccess {
		u.WholePct = int(rates.gpu)
	}
	var mem nvmlMemoryInfo
	if r, _, _ := nvmlMemory.Call(c.device, uintptr(unsafe.Pointer(&mem))); r == nvmlSuccess {
		u.MemFreeMB, u.MemTotalMB = int(mem.free>>20), int(mem.total>>20)
	}
	samples, ok := c.samples()
	if ok {
		u.OthersPct, u.OthersEncPct = othersSampled(samples, own)
	}
	return ok
}

// samples are NVML's samples per process since the last read; ok is false
// where the card gives none at all.
func (c *nvmlCard) samples() ([]nvmlSample, bool) {
	var n uint32
	r, _, _ := nvmlProcessUse.Call(c.device, 0, uintptr(unsafe.Pointer(&n)), uintptr(c.lastSeen))
	switch {
	case r == nvmlNotFound || (r == nvmlSuccess && n == 0):
		return nil, true
	case r != nvmlInsufficientSize || n == 0:
		return nil, false
	}
	buf := make([]nvmlSample, n+16) // room for processes that start between the two calls
	n = uint32(len(buf))
	r, _, _ = nvmlProcessUse.Call(c.device, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), uintptr(c.lastSeen))
	if r == nvmlNotFound {
		return nil, true
	}
	if r != nvmlSuccess {
		return nil, false
	}
	buf = buf[:min(int(n), len(buf))]
	for _, s := range buf {
		c.lastSeen = max(c.lastSeen, s.timeStamp)
	}
	return buf, true
}

// othersSampled sums the use of every process not in own, each process
// counted by the mean of its samples, the sum held to 100.
func othersSampled(samples []nvmlSample, own []int) (pct, encPct int) {
	type sums struct{ sm, enc, n float64 }
	per := map[uint32]*sums{}
	for _, s := range samples {
		if slices.Contains(own, int(s.pid)) {
			continue
		}
		p := per[s.pid]
		if p == nil {
			p = &sums{}
			per[s.pid] = p
		}
		p.sm += float64(s.smUtil)
		p.enc += float64(s.encUtil)
		p.n++
	}
	var all, enc float64
	for _, p := range per {
		all += p.sm / p.n
		enc += p.enc / p.n
	}
	return percent(all), percent(enc)
}
