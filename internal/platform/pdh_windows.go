package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// The system's performance counters, through pdh.dll, which
// golang.org/x/sys/windows does not wrap.
var (
	pdhDLL          = windows.NewLazySystemDLL("pdh.dll")
	pdhOpenQuery    = pdhDLL.NewProc("PdhOpenQueryW")
	pdhAddCounter   = pdhDLL.NewProc("PdhAddEnglishCounterW")
	pdhCollect      = pdhDLL.NewProc("PdhCollectQueryData")
	pdhCounterArray = pdhDLL.NewProc("PdhGetFormattedCounterArrayW")
)

// The counters read: each engine's use per process, and each process's
// dedicated memory on each card.
const (
	pdhEngines = `\GPU Engine(*)\Utilization Percentage`
	pdhMemory  = `\GPU Process Memory(*)\Dedicated Usage`
)

const (
	pdhMoreData       = 0x800007D2
	pdhFormatDouble   = 0x00000200
	pdhFormatNoCap100 = 0x00008000
	pdhStatusValid    = 0 // PDH_CSTATUS_VALID_DATA
	pdhStatusNew      = 1 // PDH_CSTATUS_NEW_DATA
)

// pdhItem is PDH_FMT_COUNTERVALUE_ITEM_W with a double. The name is kept
// as a number: it points into the same buffer, which is read as bytes.
type pdhItem struct {
	name   uintptr
	status uint32
	value  float64
}

// pdhQuery is the one query of both counters, opened on the first read.
// A use is a rate, so it is known from the second read on.
type pdhQuery struct {
	tried           bool
	query           uintptr
	engines, memory uintptr
}

// open makes the query the first time only; false when the system has no
// such counters.
func (q *pdhQuery) open() bool {
	if !q.tried {
		q.tried = true
		if pdhDLL.Load() != nil || pdhOpenQuery.Find() != nil {
			return false
		}
		if r, _, _ := pdhOpenQuery.Call(0, 0, uintptr(unsafe.Pointer(&q.query))); r != 0 {
			q.query = 0
			return false
		}
		q.engines = q.add(pdhEngines)
		q.memory = q.add(pdhMemory)
	}
	return q.query != 0
}

// add adds one counter to the query; 0 when the system refuses it.
func (q *pdhQuery) add(path string) uintptr {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0
	}
	var counter uintptr
	if r, _, _ := pdhAddCounter.Call(q.query, uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&counter))); r != 0 {
		return 0
	}
	return counter
}

// read collects both counters once and sums the other processes' use and
// memory on the card that holds the most dedicated memory: the graphics
// card, not a processor's built-in one.
func (q *pdhQuery) read(own []int) counted {
	var c counted
	if !q.open() {
		return c
	}
	if r, _, _ := pdhCollect.Call(q.query); r != 0 {
		return c
	}
	mem := parseEngines(q.items(q.memory))
	card := busiestCard(mem)
	if len(mem) > 0 {
		c.memOK = true
		c.memMB = othersMemory(mem, own, card)
		c.procMemMB = memoryByProcess(mem, card)
	}
	if use := parseEngines(q.items(q.engines)); len(use) > 0 {
		c.useOK = true
		c.pct, c.encPct = othersUse(use, own, card)
	}
	return c
}

// items reads a counter's instances, skipping a sample made invalid by a
// process that ended between listing and reading.
func (q *pdhQuery) items(counter uintptr) []namedValue {
	if counter == 0 {
		return nil
	}
	const format = pdhFormatDouble | pdhFormatNoCap100
	var size, count uint32
	r, _, _ := pdhCounterArray.Call(counter, format, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if r != pdhMoreData || size == 0 {
		return nil
	}
	buf := make([]byte, size)
	r, _, _ = pdhCounterArray.Call(counter, format, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 || count == 0 {
		return nil
	}
	return decodeItems(buf, int(count))
}

// decodeItems reads the items at the start of buf and their names after
// them.
func decodeItems(buf []byte, count int) []namedValue {
	base := uintptr(unsafe.Pointer(&buf[0]))
	size := int(unsafe.Sizeof(pdhItem{}))
	out := make([]namedValue, 0, count)
	for i := 0; i < count && (i+1)*size <= len(buf); i++ {
		it := (*pdhItem)(unsafe.Pointer(&buf[i*size]))
		if it.status != pdhStatusValid && it.status != pdhStatusNew {
			continue
		}
		if name, ok := utf16At(buf, int(it.name-base)); ok {
			out = append(out, namedValue{name: name, value: it.value})
		}
	}
	return out
}

// utf16At reads a string ending in a zero from buf at offset.
func utf16At(buf []byte, offset int) (string, bool) {
	if offset < 0 || offset >= len(buf) {
		return "", false
	}
	var chars []uint16
	for i := offset; i+1 < len(buf); i += 2 {
		ch := uint16(buf[i]) | uint16(buf[i+1])<<8
		if ch == 0 {
			return windows.UTF16ToString(chars), true
		}
		chars = append(chars, ch)
	}
	return "", false
}
