package extensions

import (
	"context"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The events (docs/design/extensions/hooks.md §7, step 3.3): what changed
// in the library, sent to each extension on that asked for the event and
// was granted it, batched per extension (eventhub.go), less what is
// outside its folders (sight) and what the never-send rules hold back
// (eventheld.go). Nothing is kept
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
	// Added and Removed are a tags.changed change's tags.
	Added, Removed []TagNamed
	// Kind, Tag and To are a vocabulary.changed change's.
	Kind    string
	Tag, To TagNamed
	// Reset is a change too wide to name: the event says "read again".
	// A folder's move carries its path before and after.
	Reset bool
	// Dir is the folder of a reset about one folder that entered or left
	// the library, at Path: told to those whose folders it touches. Named
	// has it told only to those that name the folder itself: it stays in
	// the library by the one above it.
	Dir   c.DirID
	Named bool
	// Held is a file the never-send rules hold back: it is not told.
	// WasHeld, a move's, that they did before it.
	Held, WasHeld bool
}

// TagNamed is a tag a change names.
type TagNamed struct {
	ID   c.TagID
	Name string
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

// listener is an extension that listens: its events, its scope and its
// hub.
type listener struct {
	id     string
	events map[string]bool
	scope  Scope
	hub    *hub
}

// sight is where an extension sees changes: every library folder (all), or
// below dirs alone, the library folders among those its scope names
// (folders). With folders named of which none is a library folder now it
// sees nothing.
type sight struct {
	all     bool
	folders []c.DirID
	dirs    []string
}

// sightOf is the sight of a scope over the library folders as they are.
func sightOf(s Scope, roots func() []c.Dir) sight {
	if len(s.Folders) == 0 {
		return sight{all: true}
	}
	out := sight{folders: s.Folders}
	for _, d := range roots() {
		if slices.Contains(s.Folders, d.ID) {
			out.dirs = append(out.dirs, d.Path)
		}
	}
	return out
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
	roots := x.libraryRoots(ctx)
	for _, l := range x.ev.all {
		if l.id == from {
			continue
		}
		see := sightOf(l.scope, roots)
		for _, ch := range changes {
			l.tell(ch, see, by, from, shownPaths(roots))
		}
	}
}

// libraryRoots are the library folders, named apart as every path outside
// the window names them, read once, at the first ask.
func (x *Extensions) libraryRoots(ctx context.Context) func() []c.Dir {
	return sync.OnceValue(func() []c.Dir {
		dirs, err := x.store.LibraryDirs(ctx)
		if err != nil {
			logger.Error("events: read the library folders", "err", err)
			return nil // no folder known: a file is named by its name alone, and one of a scope not told
		}
		return c.NamedApart(dirs)
	})
}

// shownPaths names a full path as an event sends it: the library path
// (c.LibraryPath), as a given file's path and smidja --json's.
func shownPaths(roots func() []c.Dir) func(path string) string {
	return func(path string) string {
		if path == "" {
			return ""
		}
		return c.LibraryPath(roots(), path)
	}
}

// tell gathers one change if l listens to it and may see it.
func (l *listener) tell(ch Change, see sight, by, from string, shown func(string) string) {
	got, ok := see.of(ch)
	switch {
	case !ok || !l.events[got.Event]:
	case got.Reset:
		l.hub.reset(got.Event, by, from)
	default:
		l.hub.add(got, by, from, payload(got, shown))
	}
}

// of is ch as it is seen; false for what is not: a file outside the
// folders or held back. A move out of sight is a removal and one into it
// an addition, a folder's as a file's.
func (s sight) of(ch Change) (Change, bool) {
	switch {
	case ch.Dir != 0:
		return ch, s.touches(ch)
	case ch.Event == extensions.EventVocabularyChanged, ch.Reset && ch.From == "":
		return ch, true
	case ch.Event != extensions.EventFilesMoved:
		return ch, !ch.Held && s.sees(ch.Path)
	}
	was, is := !ch.WasHeld && s.sees(ch.From), !ch.Held && s.sees(ch.Path)
	switch {
	case was && is:
		return ch, true
	case is:
		return Change{Event: extensions.EventFilesAdded, Ref: ch.Ref, Path: ch.Path, Reset: ch.Reset}, true
	case was:
		return Change{Event: extensions.EventFilesRemoved, Ref: ch.Ref, Path: ch.From, Reset: ch.Reset}, true
	}
	return ch, false
}

// touches says whether a folder that entered or left the library changes
// what is in sight: one the scope names, one in sight, or one above it.
func (s sight) touches(ch Change) bool {
	if ch.Named || slices.Contains(s.folders, ch.Dir) {
		return slices.Contains(s.folders, ch.Dir)
	}
	above := func(dir string) bool { return c.Within(dir, ch.Path) }
	return s.sees(ch.Path) || slices.ContainsFunc(s.dirs, above)
}

// sees says whether path is in sight.
func (s sight) sees(path string) bool {
	if s.all {
		return true
	}
	return path != "" && slices.ContainsFunc(s.dirs, func(dir string) bool { return c.Within(path, dir) })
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
		return tagsChange{Ref: ch.Ref, Added: tagNamesOf(ch.Added), Removed: tagNamesOf(ch.Removed)}
	case extensions.EventVocabularyChanged:
		return vocabularyChange{Kind: ch.Kind, Tag: ch.Tag.Name, To: ch.To.Name}
	}
	return fileChange{Ref: ch.Ref, Path: shown(ch.Path)}
}

// tagNamesOf are the tags' names; never nil.
func tagNamesOf(tags []TagNamed) []string {
	return conv.NotNil(conv.Map(tags, func(t TagNamed) string { return t.Name }))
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
	on, err := x.listening(ctx)
	if err != nil {
		logger.Error("events: read the extensions; those that listened go on", "err", err)
		return // not built: the next change tries again
	}
	for _, e := range on {
		l := x.listenerOf(e)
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

// listening is the extensions on while the switch for all is.
func (x *Extensions) listening(ctx context.Context) ([]c.Extension, error) {
	all, err := x.AllOn(ctx)
	if err != nil || !all {
		return nil, err
	}
	list, err := x.store.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(list, func(e c.Extension) bool { return !e.On }), nil
}

// listenerOf is e as a listener: the events its manifest asks for and its
// grant allows, and its scope, whose folders are read at each change
// (sightOf), as the library may lose one meanwhile.
func (x *Extensions) listenerOf(e c.Extension) *listener {
	m := x.manifestOf(e)
	grant := grantOf(e.Granted)
	l := &listener{id: e.ID, events: map[string]bool{}, scope: ScopeOf(e.Scope)}
	for _, ev := range m.Events {
		if p, ok := extensions.EventPermission(ev); ok && extensions.Allowed(grant, p) {
			l.events[ev] = true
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
