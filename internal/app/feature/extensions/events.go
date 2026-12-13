package extensions

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/app/base"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The events (docs/design/extensions/hooks.md §7, step 3.3): what changed
// in the library, sent to each extension on that asked for the event and
// was granted it, batched per extension (eventhub.go). Nothing is kept
// across a quit, and nothing is told after it: a write then reads no
// extension and starts no tool.

// Who made a change, as an event's by names it.
const (
	byOwner     = "owner"
	byCLI       = "cli"
	byMCP       = "mcp"
	byScan      = "scan"
	byJob       = "job"
	byExtension = "extension"
)

// The kinds of a vocabulary.changed change.
const (
	VocabularyMade    = "made"
	VocabularyRenamed = "renamed"
	VocabularyMerged  = "merged"
	VocabularyRemoved = "removed"
)

// Change is one change of the library an event tells. Path is the file's
// full path on disk (for a move where it is now), which decides the scope,
// also on a tags.changed change, where no path is sent. What is sent is
// the library path (payload).
type Change struct {
	Event   string
	Ref     c.FileID
	Path    string
	From    string // files.moved: where it was
	Trashed bool   // files.removed: to the recycle bin, not gone by itself
	// Added and Removed are a tags.changed change's tag names.
	Added, Removed []string
	// Kind, Tag and To are a vocabulary.changed change's.
	Kind, Tag, To string
	// Reset is a change too wide to name: the event says "read again".
	Reset bool
}

// eventEvery is how often an extension gets a batch at most.
const eventEvery = 2 * time.Second

// events are the extensions that listen, each with its hub; built again
// from the store when the extensions changed (stale).
type events struct {
	mu    sync.Mutex
	built bool
	all   map[string]*listener
	wants map[string]bool // the events any of them listens to
	// every is how often a batch is sent at most; 0 is eventEvery (tests).
	every time.Duration
	// held says whether the events are held now (the pause); nil never.
	held atomic.Pointer[func() bool]
	// closed is the quit: no listener is built again, nothing told.
	closed bool
	// closing are the hubs of those that stopped listening, being closed;
	// the quit waits for them.
	closing sync.WaitGroup
}

// closeWithin is how long the quit waits for the hubs to close.
const closeWithin = 5 * time.Second

// listener is an extension that listens: its events, its scope's folders
// (none is every library folder), and its hub.
type listener struct {
	id     string
	events map[string]bool
	scope  []string
	hub    *hub
}

// stale has the listeners built again at the next change.
func (ev *events) stale() {
	ev.mu.Lock()
	ev.built = false
	ev.mu.Unlock()
}

// UseEventHold has the events held while held says so (the pause).
func (x *Extensions) UseEventHold(held func() bool) { x.ev.held.Store(&held) }

// Listening says whether an extension listens to any of the events, so a
// change nobody listens to costs no read.
func (x *Extensions) Listening(ctx context.Context, names ...string) bool {
	x.ev.mu.Lock()
	defer x.ev.mu.Unlock()
	x.buildListeners(ctx)
	for _, n := range names {
		if x.ev.wants[n] {
			return true
		}
	}
	return false
}

// Tell gathers changes for the extensions that listen, made by whoever
// ctx names; the extension ctx writes for does not get its own (the loop
// guard).
func (x *Extensions) Tell(ctx context.Context, changes []Change) {
	if len(changes) == 0 {
		return
	}
	by, from := byOf(ctx)
	x.ev.mu.Lock()
	defer x.ev.mu.Unlock()
	x.buildListeners(ctx)
	shown := x.shownPaths(ctx)
	for _, l := range x.ev.all {
		if l.id == from {
			continue
		}
		for _, ch := range changes {
			l.tell(ch, by, from, shown)
		}
	}
}

// shownPaths names a full path as an event sends it: the library path
// (c.LibraryPath), as a given file's path and smidja --json's. The library
// folders are read once, at the first path asked.
func (x *Extensions) shownPaths(ctx context.Context) func(path string) string {
	roots := sync.OnceValue(func() []c.Dir {
		dirs, err := x.store.LibraryDirs(ctx)
		if err != nil {
			return nil // no folder known: a file is named by its name alone
		}
		return dirs
	})
	return func(path string) string {
		if path == "" {
			return ""
		}
		return c.LibraryPath(roots(), path)
	}
}

// tell gathers one change if l listens to it and may see it.
func (l *listener) tell(ch Change, by, from string, shown func(string) string) {
	if ch.Reset {
		if l.events[ch.Event] {
			l.hub.reset(ch.Event, by, from)
		}
		return
	}
	for _, ch := range l.scoped(ch) {
		if l.events[ch.Event] {
			l.hub.add(ch.Event, by, from, payload(ch, shown))
		}
	}
}

// scoped is ch as l may see it: none for a file outside its scope, a move
// out of it as a removal and one into it as an addition.
func (l *listener) scoped(ch Change) []Change {
	if ch.Event == extensions.EventVocabularyChanged || len(l.scope) == 0 {
		return []Change{ch}
	}
	if ch.Event != extensions.EventFilesMoved {
		if l.sees(ch.Path) {
			return []Change{ch}
		}
		return nil
	}
	was, is := l.sees(ch.From), l.sees(ch.Path)
	switch {
	case was && is:
		return []Change{ch}
	case is:
		return []Change{{Event: extensions.EventFilesAdded, Ref: ch.Ref, Path: ch.Path}}
	case was:
		return []Change{{Event: extensions.EventFilesRemoved, Ref: ch.Ref, Path: ch.From}}
	}
	return nil
}

// sees says whether path lies in one of l's folders.
func (l *listener) sees(path string) bool {
	if path == "" {
		return false
	}
	p := strings.ToLower(filepath.Clean(path))
	for _, dir := range l.scope {
		d := strings.ToLower(filepath.Clean(dir))
		if p == d || strings.HasPrefix(p, strings.TrimSuffix(d, string(filepath.Separator))+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// payload is ch as the event's changes name it, a file by what shown
// makes of its full path: the library path, never the one on disk, which
// only file.path gives.
func payload(ch Change, shown func(string) string) any {
	switch ch.Event {
	case extensions.EventFilesMoved:
		return movedChange{Ref: ch.Ref, From: shown(ch.From), To: shown(ch.Path)}
	case extensions.EventFilesRemoved:
		return removedChange{Ref: ch.Ref, Path: shown(ch.Path), Trashed: ch.Trashed}
	case extensions.EventTagsChanged:
		return tagsChange{Ref: ch.Ref, Added: strs(ch.Added), Removed: strs(ch.Removed)}
	case extensions.EventVocabularyChanged:
		return vocabularyChange{Kind: ch.Kind, Tag: ch.Tag, To: ch.To}
	}
	return fileChange{Ref: ch.Ref, Path: shown(ch.Path)}
}

type fileChange struct {
	Ref  c.FileID `json:"ref"`
	Path string   `json:"path"`
}

type movedChange struct {
	Ref  c.FileID `json:"ref"`
	From string   `json:"from"`
	To   string   `json:"to"`
}

type removedChange struct {
	Ref     c.FileID `json:"ref"`
	Path    string   `json:"path"`
	Trashed bool     `json:"trashed"`
}

type tagsChange struct {
	Ref     c.FileID `json:"ref"`
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
}

type vocabularyChange struct {
	Kind string `json:"kind"`
	Tag  string `json:"tag"`
	To   string `json:"to,omitempty"`
}

// cliKey marks a command of smidja.
type cliKey struct{}

// FromCLI is ctx making the writes of a command of smidja, which events name
// by cli.
func FromCLI(ctx context.Context) context.Context { return context.WithValue(ctx, cliKey{}, true) }

// byOf is who ctx writes for, as an event names it, and the extension
// when it is one.
func byOf(ctx context.Context) (by, extension string) {
	if id, _ := base.ExtensionOf(ctx); id != "" {
		return byExtension, id
	}
	if c.MCPClientOf(ctx) != "" {
		return byMCP, ""
	}
	if cli, _ := ctx.Value(cliKey{}).(bool); cli {
		return byCLI, ""
	}
	a, _ := c.ActorOf(ctx)
	switch {
	case a.By == c.ByScan || a.By == c.ByWatch || a.By == c.ByHash:
		return byScan, ""
	case strings.HasPrefix(a.By, "job."):
		return byJob, ""
	}
	return byOwner, ""
}

// buildListeners builds the listeners again from the store when the
// extensions changed: the hubs of those that stopped listening are
// closed, the others kept with their seq. After the quit it builds none.
// Call it under ev.mu.
func (x *Extensions) buildListeners(ctx context.Context) {
	if x.ev.built || x.ev.closed {
		return
	}
	ctx = context.WithoutCancel(ctx)
	next := map[string]*listener{}
	wants := map[string]bool{}
	for _, e := range x.listening(ctx) {
		l := x.listenerOf(ctx, e)
		if len(l.events) == 0 {
			continue
		}
		if old, ok := x.ev.all[e.ID]; ok {
			l.hub = old.hub
		} else {
			l.hub = newHub(x, e.ID, x.ev.everyOr())
		}
		next[e.ID] = l
		for ev := range l.events {
			wants[ev] = true
		}
	}
	for id, old := range x.ev.all {
		if _, ok := next[id]; !ok {
			x.ev.closing.Add(1)
			go func() { // it may wait for a call that takes the lock
				defer x.ev.closing.Done()
				old.hub.close()
			}()
		}
	}
	x.ev.all, x.ev.wants, x.ev.built = next, wants, true
}

// listening is the extensions on while the switch for all is; none when
// the store cannot tell.
func (x *Extensions) listening(ctx context.Context) []c.Extension {
	all, err := x.AllOn(ctx)
	if err != nil || !all {
		return nil
	}
	list, err := x.store.Extensions(ctx)
	if err != nil {
		logger.Error("events: read the extensions", "err", err)
		return nil
	}
	var on []c.Extension
	for _, e := range list {
		if e.On {
			on = append(on, e)
		}
	}
	return on
}

// listenerOf is e as a listener: the events its manifest asks for and its
// grant allows, and the paths of its scope's folders.
func (x *Extensions) listenerOf(ctx context.Context, e c.Extension) *listener {
	m := x.manifestOf(e)
	grant := grantOf(e.Granted)
	l := &listener{id: e.ID, events: map[string]bool{}}
	for _, ev := range m.Events {
		if p, ok := extensions.EventPermission(ev); ok && extensions.Allowed(grant, p) {
			l.events[ev] = true
		}
	}
	for _, id := range ScopeOf(e.Scope).Folders {
		if d, err := x.store.Dir(ctx, id); err == nil {
			l.scope = append(l.scope, d.Path)
		}
	}
	return l
}

// everyOr is how often a batch is sent at most. Call it under mu.
func (ev *events) everyOr() time.Duration {
	if ev.every > 0 {
		return ev.every
	}
	return eventEvery
}

// closeEvents closes every hub, those being closed waited for at most
// closeWithin: what was not sent is dropped (nothing is kept across a
// quit), and no change is told after it.
func (x *Extensions) closeEvents() {
	x.ev.mu.Lock()
	all := x.ev.all
	x.ev.all, x.ev.wants, x.ev.built, x.ev.closed = nil, nil, false, true
	x.ev.mu.Unlock()
	for _, l := range all {
		l.hub.close()
	}
	done := make(chan struct{})
	go func() {
		x.ev.closing.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(closeWithin):
		logger.Warn("events: a hub did not close in time", "within", closeWithin)
	}
}
