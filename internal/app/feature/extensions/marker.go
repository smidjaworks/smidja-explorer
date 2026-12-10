package extensions

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/datafiles"
	"reflib/internal/smallfile"
)

// The crash marker (step 2.2): while a hook call runs, the data folder's
// extensions-calling.json names its extension. A start that finds a name
// there follows an app that ended during a call: the list carries the
// notice crashed, naming it, and the owner may switch extensions off.

// calls are the hook calls under way, by extension, and the marker that
// names them. Safe for concurrent use: the names are taken under mu, each
// with the next generation, and written outside it in order, a write
// older than the last written dropped.
type calls struct {
	dataDir string // "" keeps no marker

	mu  sync.Mutex
	n   map[string]int
	gen uint64 // the generation of the names last taken

	wmu   sync.Mutex
	wrote uint64 // the generation last written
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

// add changes the calls of id under way by d, and writes the marker when
// the extensions named in it change.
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
	var names []string
	var gen uint64
	if changed {
		names, gen = cs.taken()
	}
	cs.mu.Unlock()
	if changed {
		cs.write(gen, names)
	}
}

// taken are the names of the extensions with calls under way, sorted, and
// their generation. Call it under mu.
func (cs *calls) taken() ([]string, uint64) {
	names := make([]string, 0, len(cs.n))
	for id := range cs.n {
		names = append(names, id)
	}
	slices.Sort(names)
	cs.gen++
	return names, cs.gen
}

// under says whether a call of id is under way.
func (cs *calls) under(id string) bool {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	return cs.n[id] > 0
}

// write writes the marker naming the extensions of generation gen; one
// older than the last written is dropped. Never call it under mu.
func (cs *calls) write(gen uint64, names []string) {
	if cs.dataDir == "" {
		return
	}
	cs.wmu.Lock()
	defer cs.wmu.Unlock()
	if gen <= cs.wrote {
		return
	}
	cs.wrote = gen
	data, _ := json.Marshal(marker{Calling: names}) // a list of strings
	if err := smallfile.Write(cs.dataDir, cs.path(), data); err != nil {
		logger.Debug("write the extensions' crash marker", "err", err)
	}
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
	x.calls.mu.Lock()
	names, gen := x.calls.taken()
	x.calls.mu.Unlock()
	x.calls.write(gen, names)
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
