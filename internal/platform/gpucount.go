package platform

import (
	"slices"
	"strconv"
	"strings"
)

// The sums over the system's GPU counters (pdh_windows.go), kept apart
// from the reading so they are tested on any system.

// counted is what the counters gave for the other processes.
type counted struct {
	useOK, memOK bool
	pct, encPct  int
	memMB        int
	procMemMB    map[int]int // each process's dedicated memory on the card
}

// namedValue is one instance of a counter: its name and its value.
type namedValue struct {
	name  string
	value float64
}

// engineUse is one instance of the counters read by its name,
// "pid_<pid>_luid_<luid>_phys_<n>_eng_<n>_engtype_<engine>"; the memory
// counters' names stop before "_eng".
type engineUse struct {
	pid    int
	luid   string
	engine string // in lower case: "3d", "cuda", "videoencode", ...; empty for memory
	value  float64
}

// parseEngines reads the instances' names; a name not of that form is
// left out.
func parseEngines(items []namedValue) []engineUse {
	out := make([]engineUse, 0, len(items))
	for _, it := range items {
		if e, ok := parseInstance(it.name); ok {
			e.value = it.value
			out = append(out, e)
		}
	}
	return out
}

// parseInstance reads one instance's name.
func parseInstance(name string) (engineUse, bool) {
	rest, ok := strings.CutPrefix(strings.ToLower(name), "pid_")
	if !ok {
		return engineUse{}, false
	}
	pidText, rest, _ := strings.Cut(rest, "_")
	pid, err := strconv.Atoi(pidText)
	if err != nil {
		return engineUse{}, false
	}
	e := engineUse{pid: pid}
	if after, ok := strings.CutPrefix(rest, "luid_"); ok {
		e.luid, _, _ = strings.Cut(after, "_phys")
	}
	if _, engine, ok := strings.Cut(rest, "engtype_"); ok {
		e.engine = engine
	}
	return e, true
}

// busiestCard is the card whose processes hold the most dedicated memory:
// the graphics card, where a processor's built-in one holds next to none.
// Empty when nothing is known.
func busiestCard(memory []engineUse) string {
	per := map[string]float64{}
	best := ""
	for _, m := range memory {
		per[m.luid] += m.value
		if best == "" || per[m.luid] > per[best] {
			best = m.luid
		}
	}
	return best
}

// othersUse sums the use of the engines of every process not in own on
// the card luid (any card when empty): each process's engines added up, as
// the counters show one per engine, and the sum held to 100.
func othersUse(items []engineUse, own []int, luid string) (pct, encPct int) {
	var all, enc float64
	for _, it := range others(items, own, luid) {
		all += it.value
		if it.engine == "videoencode" {
			enc += it.value
		}
	}
	return percent(all), percent(enc)
}

// othersMemory sums the dedicated memory, in bytes, of every process not
// in own on the card luid, in MB.
func othersMemory(items []engineUse, own []int, luid string) int {
	var bytes float64
	for _, it := range others(items, own, luid) {
		bytes += it.value
	}
	return int(bytes / (1 << 20))
}

// memoryByProcess is each process's dedicated memory on the card luid
// (any card when empty), in MB, its instances added up.
func memoryByProcess(items []engineUse, luid string) map[int]int {
	bytes := map[int]float64{}
	for _, it := range items {
		if luid == "" || it.luid == luid {
			bytes[it.pid] += it.value
		}
	}
	out := make(map[int]int, len(bytes))
	for pid, b := range bytes {
		out[pid] = int(b / (1 << 20))
	}
	return out
}

// others are the instances of processes not in own on the card luid.
func others(items []engineUse, own []int, luid string) []engineUse {
	var out []engineUse
	for _, it := range items {
		if !slices.Contains(own, it.pid) && (luid == "" || it.luid == luid) {
			out = append(out, it)
		}
	}
	return out
}

// percent rounds a share to a whole percent between 0 and 100.
func percent(v float64) int {
	return int(min(max(v+0.5, 0), 100))
}
