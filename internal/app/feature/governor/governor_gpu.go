package governor

import (
	"slices"
	"sync"
	"time"

	c "reflib/internal/contracts"
)

// Other programs' use of the card, as ADR 0047 §12 starts it: to be
// measured on the owner's machine only when the owner asks (ADR 0039).
// The first four are the defaults of limits the owner may change.
const (
	GPUWindow     = 10 * time.Second // others' use is averaged over this
	gpuHoldPct    = 15               // their mean use that holds heavy work
	gpuHoldEncPct = 10               // their mean encoder use that holds it
	gpuQuietPct   = 5                // under this for the quiet limit, it resumes
	GPUCheckEvery = 2 * time.Minute  // a card read only as a whole is read idle this often
	GPUCheckFor   = 10 * time.Second // for this long, over which its use is averaged whatever the window's limit
)

// gpuSample is one reading of others' use.
type gpuSample struct {
	at       time.Time
	pct, enc int
}

// gpuWatch follows other programs' use of the card from one reading to the
// next. The zero value is ready.
type gpuWatch struct {
	samples   []gpuSample // the last gpuWindow
	held      bool
	quiet     time.Time // since when their use is under gpuQuietPct, while held
	nextCheck time.Time // the next read of the whole card while the worker idles
	checkEnd  time.Time
}

// step takes one reading under the limits. held says others' use holds
// heavy work; checking that heavy work waits a moment for the whole card
// to be read while the worker idles. A card that cannot be read holds
// nothing.
func (w *gpuWatch) step(u c.GPUUsage, err error, busy bool, now time.Time, l limits) (held, checking bool) {
	pct, enc, ok := others(u, err)
	if !ok {
		*w = gpuWatch{}
		return false, false
	}
	if u.Source == c.GPUFromWhole {
		if checking, wait := w.whole(busy, now); wait {
			return w.held, checking
		}
		// Each check is judged by itself: a longer window would never be
		// full of the few readings of one.
		l.GPUWindowSeconds = int(GPUCheckFor / time.Second)
	}
	w.add(gpuSample{now, pct, enc}, l.window())
	w.decide(pct, enc, now, l)
	return w.held, now.Before(w.checkEnd)
}

// others are others' use and their encoder's from a reading; ok is false
// when nothing is known. Read as a whole, the card's use is theirs while
// the worker idles, and the encoder is not known.
func others(u c.GPUUsage, err error) (pct, enc int, ok bool) {
	switch {
	case err != nil:
		return 0, 0, false
	case u.Source == c.GPUFromWhole:
		return u.WholePct, 0, u.WholePct >= 0
	}
	return u.OthersPct, max(u.OthersEncPct, 0), u.OthersPct >= 0
}

// whole handles a card read only as a whole: while the worker does model
// work, the reading mixes its use with the others', so it is not taken
// (wait), the last decision stands, and every gpuCheckEvery heavy work
// waits gpuCheckFor between batches for the card to be read idle.
func (w *gpuWatch) whole(busy bool, now time.Time) (checking, wait bool) {
	if !busy {
		return false, false
	}
	if w.nextCheck.IsZero() {
		w.nextCheck = now.Add(GPUCheckEvery)
	}
	if !now.Before(w.nextCheck) {
		w.checkEnd = now.Add(GPUCheckFor)
		w.nextCheck = now.Add(GPUCheckEvery)
	}
	return now.Before(w.checkEnd), true
}

// add keeps a sample and drops those older than the window.
func (w *gpuWatch) add(s gpuSample, window time.Duration) {
	w.samples = slices.DeleteFunc(append(w.samples, s), func(o gpuSample) bool {
		return s.at.Sub(o.at) >= window
	})
}

// decide holds when the mean over a whole window reaches the thresholds,
// and releases after the quiet limit under the quiet use.
func (w *gpuWatch) decide(pct, enc int, now time.Time, l limits) {
	if !w.held {
		meanPct, meanEnc, full := w.mean(now, l.window())
		w.held = full && (meanPct >= float64(l.GPUHoldPct) || meanEnc >= float64(l.GPUHoldEncPct))
		w.quiet = time.Time{}
		return
	}
	if pct >= l.GPUQuietPct || enc >= l.GPUQuietPct {
		w.quiet = time.Time{}
		return
	}
	if w.quiet.IsZero() {
		w.quiet = now
	}
	if now.Sub(w.quiet) >= l.quiet() {
		w.held, w.quiet = false, time.Time{}
	}
}

// mean is the mean use over the samples; full says they span the window,
// so one busy moment at the start does not hold the work.
func (w *gpuWatch) mean(now time.Time, window time.Duration) (pct, enc float64, full bool) {
	if len(w.samples) == 0 {
		return 0, 0, false
	}
	for _, s := range w.samples {
		pct += float64(s.pct)
		enc += float64(s.enc)
	}
	n := float64(len(w.samples))
	return pct / n, enc / n, now.Sub(w.samples[0].at) >= window-Every
}

// OwnEvery is how often the app's own processes are looked up again: the
// web view starts and ends its processes as it likes.
const OwnEvery = time.Minute

// OwnProcesses are the app's processes, left out of what the governor
// measures: the app, the worker, and every process they started, the
// web view's among them, so the window's own drawing does not hold the
// work while the owner scrolls (ADR 0047 §12). The zero value is not
// usable; call NewOwnProcesses.
type OwnProcesses struct {
	plat   c.Processes
	self   int
	worker func() int       // the worker's process, 0 while none runs
	Clock  func() time.Time // the time, time.Now; a test sets its own

	mu       sync.Mutex
	children []int
	at       time.Time // when children were looked up
}

func NewOwnProcesses(plat c.Processes, self int, worker func() int) *OwnProcesses {
	return &OwnProcesses{plat: plat, self: self, worker: worker, Clock: time.Now}
}

// PIDs lists the processes, the children as last looked up.
func (o *OwnProcesses) PIDs() []int {
	pids := []int{o.self}
	if pid := o.worker(); pid != 0 {
		pids = append(pids, pid)
	}
	for _, pid := range o.descendants() {
		if !slices.Contains(pids, pid) {
			pids = append(pids, pid)
		}
	}
	return pids
}

// descendants are the processes below the app, looked up at most once
// every ownEvery; a failed look keeps the last list.
func (o *OwnProcesses) descendants() []int {
	o.mu.Lock()
	defer o.mu.Unlock()
	if now := o.Clock(); o.at.IsZero() || now.Sub(o.at) >= OwnEvery {
		o.at = now
		if kids, err := o.plat.ChildProcesses(o.self); err == nil {
			o.children = kids
		}
	}
	return o.children
}
