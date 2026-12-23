package extensions

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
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
	once   sync.Once
}

// quick are the waits of a background call's retries in a test: a call
// that stalls on this machine's loopback is tried again at once.
var quick = []time.Duration{time.Millisecond}

// eventTime is an event's time in a test: short, so a stalled call is
// tried again soon, and still longer than a call that answers takes.
const eventTime = 5 * time.Second

// callTime is a call's time in a test, for the handshake and the hook
// points a test does not slow on purpose: short, so a stall fails fast,
// and longer than the 10 to 20 s this machine's loopback filter was seen
// to hold a new test binary's first flows, which a call then waits out.
const callTime = 30 * time.Second

func newRig(t *testing.T) *rig {
	t.Helper()
	lib := memlib.New()
	plat := platformtest.NewFake()
	events := &apptest.Events{}
	b := apptest.NewBase(lib, plat, plat)
	b.DataDir, b.Version, b.Emit = t.TempDir(), "0.1.0", events.Add
	x := NewExtensions(b, lib)
	log := &memLog{}
	x.Log = log
	// Short times for the handshake and the hook points a test does not
	// slow on purpose (one that does sets its own): a call that stalls
	// fails fast instead of waiting out the hook point's time.
	x.Timeouts = map[string]time.Duration{
		extensions.Handshake: callTime, extensions.HookAction: callTime, extensions.HookView: callTime,
		extensions.HookSourceFind: callTime, extensions.HookFilesCommand: callTime, extensions.HookCanvasCall: callTime,
	}
	for _, ev := range extensions.Events() {
		x.Timeouts[ev] = eventTime
	}
	x.Backoff = quick
	x.RefsIn = func(ctx context.Context, scope []c.DirID, refs []c.FileID) (shown, inScope map[c.FileID]bool, err error) {
		return refsIn(ctx, lib, scope, refs)
	}
	x.MayGive = func(ctx context.Context, scope []c.DirID, files []c.FileID) (map[c.FileID]bool, error) {
		return mayGive(ctx, x, lib, scope, files)
	}
	x.HeldBack = func(context.Context, []c.FileID) (map[c.FileID]bool, map[c.TagID]bool, error) { return nil, nil, nil }
	r := &rig{x: x, lib: lib, events: events, log: log}
	t.Cleanup(r.stop)
	return r
}

// refsIn answers as the assembly's RefsIn does: a file of lib is shown,
// and in scope when the scope is every folder or holds its folder.
func refsIn(ctx context.Context, lib *memlib.Library, scope []c.DirID, refs []c.FileID) (shown, inScope map[c.FileID]bool, err error) {
	files, err := lib.Files(ctx, refs)
	shown, inScope = map[c.FileID]bool{}, map[c.FileID]bool{}
	for _, f := range files {
		shown[f.ID] = true
		inScope[f.ID] = len(scope) == 0 || slices.Contains(scope, f.Dir)
	}
	return shown, inScope, err
}

// mayGive answers as the assembly's MayGive does: by the scope, less what
// the rig's Give holds back when there is one.
func mayGive(ctx context.Context, x *Extensions, lib *memlib.Library, scope []c.DirID, files []c.FileID) (map[c.FileID]bool, error) {
	_, in, err := refsIn(ctx, lib, scope, files)
	if x.Give == nil || err != nil {
		return in, err
	}
	given, err := x.Give(ctx, scope, nil, files)
	out := map[c.FileID]bool{}
	for _, f := range given {
		out[c.FileID(f.Ref)] = in[c.FileID(f.Ref)] && !f.Held
	}
	return out, err
}

// stop stops the rig's job, once: before the fakes it calls are closed
// (rig.served), so no call is left waiting on a server that is closing.
func (r *rig) stop() { r.once.Do(r.x.Job().Stop) }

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

// served is a fake serving m, and its address; the rig is stopped before
// the fake closes.
func (r *rig) served(t *testing.T, m extensions.Manifest) (*exttest.Fake, string) {
	t.Helper()
	f := exttest.New()
	f.SetManifest(m)
	f.SetKey("") // the app makes its own key
	address := f.Serve(t)
	t.Cleanup(r.stop)
	return f, address
}

// added is the fake added by its address, and the fake.
func (r *rig) added(t *testing.T) (*exttest.Fake, string) {
	t.Helper()
	f, address := r.served(t, manifest())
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

// agree reviews the extension id as it is now and agrees to it.
func agree(t *testing.T, x *Extensions, id string, ticked []string) {
	t.Helper()
	now, err := x.ReviewNow(tctx, id)
	must(t, err)
	must(t, x.Agree(tctx, id, ticked, now.Agreeing))
}
