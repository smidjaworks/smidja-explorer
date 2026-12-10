package extensions

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/datafiles"
	"reflib/internal/smallfile"
)

// The crash marker (step 2.2): while a hook call runs, the data folder's
// extensions-calling.json names its extension. A start that finds a name
// there follows an app that ended during a call: the list carries the
// notice crashed, naming it, and the owner may switch extensions off.
// One writer in the background writes it, the changes since its last
// write in one, never flushed to the disk (a marker a power cut leaves
// broken reads as none): a call never waits for the disk. A write that
// fails is tried again, so a marker left naming a call that ended (a
// false crash) is rare; the quit writes it empty.

// The writer's tries of one write, and the wait between them.
const (
	markerTries = 5
	markerRetry = 100 * time.Millisecond
)

// calls are the hook calls under way, by extension, and the marker that
// names them. Safe for concurrent use: the names change under mu, each
// change a generation; the writer writes the newest not written yet.
type calls struct {
	dataDir string // "" keeps no marker
	// retry is when a failed write is tried again; nil is markerRetry
	// later (a test holds it).
	retry func() <-chan time.Time

	mu      sync.Mutex
	n       map[string]int
	gen     uint64 // the generation of the names now
	running bool   // the writer was started
	stopped bool   // the quit: no writer, the marker written empty
	wake    chan struct{}
	quit    chan struct{}
	done    chan struct{}

	wmu   sync.Mutex // one write at a time, of the newest names
	wrote uint64     // the generation last written
}

// marker is the marker file's content.
type marker struct {
	Calling []string `json:"calling"`
}

// path is the marker's path in the data folder.
func (cs *calls) path() string { return filepath.Join(cs.dataDir, datafiles.ExtensionCalling) }

// begin notes a call of id under way; end, when it ended.
func (cs *calls) begin(id string) { cs.add(id, 1) }
func (cs *calls) end(id string)   { cs.add(id, -1) }

// add changes the calls of id under way by d, and wakes the writer when
// the extensions named in the marker change.
func (cs *calls) add(id string, d int) {
	cs.mu.Lock()
	if cs.n == nil {
		cs.n = map[string]int{}
	}
	before := cs.n[id]
	cs.n[id] += d
	if cs.n[id] <= 0 {
		delete(cs.n, id)
	}
	changed := (before == 0) != (cs.n[id] == 0)
	if changed {
		cs.gen++
	}
	cs.mu.Unlock()
	if changed {
		cs.kick()
	}
}

// kick wakes the writer, started at the first change; none after the
// quit or without a data folder.
func (cs *calls) kick() {
	if cs.dataDir == "" {
		return
	}
	cs.mu.Lock()
	if cs.stopped {
		cs.mu.Unlock()
		return
	}
	if !cs.running {
		cs.running = true
		cs.wake, cs.quit, cs.done = make(chan struct{}, 1), make(chan struct{}), make(chan struct{})
		go cs.run()
	}
	wake := cs.wake
	cs.mu.Unlock()
	select {
	case wake <- struct{}{}:
	default: // a wake waits already: its write takes this change too
	}
}

// run is the writer: each wake writes the newest names, until the quit.
func (cs *calls) run() {
	defer close(cs.done)
	for {
		select {
		case <-cs.quit:
			return
		case <-cs.wake:
			cs.writeTried(cs.quit)
		}
	}
}

// writeTried writes the newest names, a failure tried again after
// markerRetry up to markerTries times, or until quit is closed.
func (cs *calls) writeTried(quit <-chan struct{}) {
	for try := 1; ; try++ {
		err := cs.write()
		if err == nil {
			return
		}
		logger.Warn("write the extensions' crash marker", "try", try, "err", err)
		if try == markerTries {
			return
		}
		select {
		case <-quit:
			return
		case <-cs.retried():
		}
	}
}

// retried is when a failed write is tried again.
func (cs *calls) retried() <-chan time.Time {
	if cs.retry != nil {
		return cs.retry()
	}
	return time.After(markerRetry)
}

// write writes the names now when they are newer than the last written.
// Never call it under mu.
func (cs *calls) write() error {
	cs.wmu.Lock()
	defer cs.wmu.Unlock()
	cs.mu.Lock()
	names, gen := cs.taken()
	cs.mu.Unlock()
	if gen == cs.wrote {
		return nil
	}
	data, _ := json.Marshal(marker{Calling: names}) // a list of strings
	if err := smallfile.WriteUnsynced(cs.dataDir, cs.path(), data); err != nil {
		return err
	}
	cs.wrote = gen
	return nil
}

// taken are the names of the extensions with calls under way, sorted, and
// their generation. Call it under mu.
func (cs *calls) taken() ([]string, uint64) {
	names := make([]string, 0, len(cs.n))
	for id := range cs.n {
		names = append(names, id)
	}
	slices.Sort(names)
	return names, cs.gen
}

// rewrite writes the names now at once, as a new generation, with the
// writer's tries.
func (cs *calls) rewrite() {
	if cs.dataDir == "" {
		return
	}
	cs.mu.Lock()
	cs.gen++
	cs.mu.Unlock()
	cs.writeTried(nil)
}

// stop is the quit: the writer ended, and the marker written empty, as
// no call outlives the app.
func (cs *calls) stop() {
	cs.mu.Lock()
	was, running := cs.stopped, cs.running
	cs.stopped = true
	clear(cs.n)
	cs.mu.Unlock()
	if was {
		return
	}
	if running {
		close(cs.quit)
		<-cs.done
	}
	cs.rewrite()
}

// under says whether a call of id is under way.
func (cs *calls) under(id string) bool {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	return cs.n[id] > 0
}

// ReadCrashMarker reads the marker the last run left: an extension named
// in it is held as the notice crashed until the owner answers it. The
// marker is then written empty. Call it once, at the start.
func (x *Extensions) ReadCrashMarker() {
	if x.calls.dataDir == "" {
		return
	}
	data, err := smallfile.Read(x.calls.dataDir, x.calls.path())
	if err != nil {
		return // none: the last run ended with no call under way
	}
	var m marker
	if json.Unmarshal(data, &m) == nil && len(m.Calling) > 0 {
		logger.Warn("the app ended while an extension was called", "extension", m.Calling[0], "all", m.Calling)
		x.mu.Lock()
		x.notice = &api.ExtensionNotice{Code: api.ExtensionNoticeCrashed, Extension: m.Calling[0]}
		x.mu.Unlock()
	}
	x.calls.rewrite()
}

// Notice is the notice of a crash during a call, nil when there is none.
func (x *Extensions) Notice() *api.ExtensionNotice {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.notice
}

// DismissNotice drops the notice of a crash: the owner keeps the
// extensions on, or answered it by switching them off.
func (x *Extensions) DismissNotice() {
	x.mu.Lock()
	had := x.notice != nil
	x.notice = nil
	x.mu.Unlock()
	if had {
		x.changed(nil)
	}
}

// answerNotice drops the notice when a switch answers it: the switch for
// all off, or its extension switched off.
func (x *Extensions) answerNotice(id string, on bool) {
	if on {
		return
	}
	x.mu.Lock()
	answered := x.notice != nil && (id == "" || x.notice.Extension == id)
	if answered {
		x.notice = nil
	}
	x.mu.Unlock()
}
