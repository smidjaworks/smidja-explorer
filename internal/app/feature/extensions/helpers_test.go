package extensions

import (
	"slices"
	"sync"
	"testing"
	"time"

	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
)

var (
	tctx   = apptest.Ctx
	must   = apptest.Must
	reason = apptest.Reason
)

// slow is the time a call may take in a test: generous, for a machine
// whose loopback traffic is inspected (a real tool has its own times).
const slow = 30 * time.Second

// rig is the extensions on the in-memory library and the fake platform,
// their events and call log kept.
type rig struct {
	x      *Extensions
	lib    *memlib.Library
	events *apptest.Events
	log    *memLog
}

func newRig(t *testing.T) *rig {
	t.Helper()
	lib := memlib.New()
	plat := platformtest.NewFake()
	events := &apptest.Events{}
	b := &base.Base{Lib: lib, Files: plat, Plat: plat, DataDir: t.TempDir(), Version: "0.1.0", Emit: events.Add}
	x := NewExtensions(b, lib)
	log := &memLog{}
	x.Log = log
	x.Timeouts = map[string]time.Duration{call.Handshake: slow, extensions.HookAction: slow, extensions.HookView: slow}
	t.Cleanup(x.Job().Stop)
	return &rig{x: x, lib: lib, events: events, log: log}
}

// manifest is the fake's manifest asking for what its hook points,
// command and place need, and file.facts.
func manifest() extensions.Manifest {
	m := exttest.Manifest()
	m.Permissions = []string{
		extensions.PermFacts, extensions.PermClaim, extensions.PermCommand, "ui.viewer",
		extensions.PermEventsFiles, extensions.PermEventsTags,
	}
	return m
}

// served is a fake serving m, and its address.
func served(t *testing.T, m extensions.Manifest) (*exttest.Fake, string) {
	t.Helper()
	f := exttest.New()
	f.SetManifest(m)
	f.SetKey("") // the app makes its own key
	return f, f.Serve(t)
}

// added is the fake added by its address, and the fake.
func (r *rig) added(t *testing.T) (*exttest.Fake, string) {
	t.Helper()
	f, address := served(t, manifest())
	e, err := r.x.AddAddress(tctx, address)
	must(t, err)
	return f, e.ID
}

// memLog is a call log in memory.
type memLog struct {
	mu    sync.Mutex
	calls []Call
}

func (l *memLog) Write(c Call) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls = append(l.calls, c)
	return nil
}

func (l *memLog) Latest() []Call {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := slices.Clone(l.calls)
	slices.Reverse(out)
	return out
}
