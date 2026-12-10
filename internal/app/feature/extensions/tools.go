package extensions

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/runtime"
	"reflib/internal/loopback"

	c "reflib/internal/contracts"
)

// Starting a tool (docs/design/extensions.md §4.3; step 2.2): a tool with
// run is started the first time a call needs it, with its runtime checked
// and its command agreed to (consent.go), on a free loopback port given as
// SMIDJA_PORT and {port}, with its key as SMIDJA_KEY, in a job of its own
// (contracts.Programs.StartInJob), its output in its log. It is ready when
// its handshake answers within 15 s, and stopped when idle, switched off,
// removed, or when the app quits; three exits within a minute switch it
// off, as three failed calls do.

// The limits of a tool the app starts.
const (
	readyWithin        = 15 * time.Second // the handshake answers within this after the start
	readyEvery         = 200 * time.Millisecond
	defaultIdleMinutes = 10      // stopped after this many minutes without a call
	toolMemory         = 1 << 30 // its processes' memory together
	toolProcesses      = 16      // its processes at once
	stopWithin         = 15 * time.Second
)

// Tools are the tools the app started, by extension. Safe for concurrent
// use.
type Tools struct {
	x *Extensions
	// Log opens the output file of a tool by its extension's id; nil, or
	// one that fails, discards the output.
	Log func(id string) (io.WriteCloser, error)
	// Minute is a minute of idleAfterMinutes; tests shorten it.
	Minute time.Duration
	// ReadyWithin is how long the handshake may take to answer after a
	// start; tests shorten it.
	ReadyWithin time.Duration
	// PullWithin is how long a docker image's pull may take; 0 is 30
	// minutes.
	PullWithin time.Duration

	mu       sync.Mutex
	running  map[string]*tool
	starting map[string]chan struct{}
}

// tool is one tool started and running.
type tool struct {
	id       string
	address  string
	launch   runtime.Launch
	proc     c.JobProcess
	out      io.WriteCloser
	idle     time.Duration
	last     time.Time // its last call's start or end, or its start; under Tools.mu
	stopping bool      // under Tools.mu
}

// UseTools has the extensions start the tools that have run (Launch), on
// the base's platform, and gives them to be set up further.
func (x *Extensions) UseTools() *Tools {
	t := &Tools{
		x: x, Minute: time.Minute, ReadyWithin: readyWithin,
		running: map[string]*tool{}, starting: map[string]chan struct{}{},
	}
	x.tools = t
	x.Launch = t.Launch
	return t
}

// Launch is the address of the tool of e: the one running, else one
// started now. Two calls at once start it once.
func (t *Tools) Launch(ctx context.Context, e c.Extension) (string, error) {
	for {
		t.mu.Lock()
		if r, ok := t.running[e.ID]; ok {
			t.mu.Unlock()
			return r.address, nil
		}
		wait, busy := t.starting[e.ID]
		if !busy {
			done := make(chan struct{})
			t.starting[e.ID] = done
			t.mu.Unlock()
			address, err := t.start(ctx, e)
			t.mu.Lock()
			delete(t.starting, e.ID)
			close(done)
			t.mu.Unlock()
			return address, err
		}
		t.mu.Unlock()
		select {
		case <-wait:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

// Running says whether the tool of id runs, and where.
func (t *Tools) Running(id string) (string, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	r, ok := t.running[id]
	if !ok {
		return "", false
	}
	return r.address, true
}

// touch notes a call of the tool of id now: the idle time starts again.
func (t *Tools) touch(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if r, ok := t.running[id]; ok {
		r.last = time.Now()
	}
}

// start checks, starts and waits for the tool of e.
func (t *Tools) start(ctx context.Context, e c.Extension) (string, error) {
	run, ok := runOf(e)
	if !ok {
		return "", errNoAddress(e.ID)
	}
	checked, err := t.x.consented(ctx, e, run)
	if err != nil {
		return "", err
	}
	if err := t.pulled(ctx, e, run, checked); err != nil {
		return "", err
	}
	r, err := t.begin(e, run, checked)
	if err != nil {
		return "", err
	}
	hello, err := t.ready(ctx, r, e.CallKey)
	if err != nil {
		t.end(r)
		return "", err
	}
	if err := t.x.compare(ctx, e, hello); err != nil {
		t.end(r)
		return "", err
	}
	t.mu.Lock()
	t.running[e.ID] = r
	t.mu.Unlock()
	go t.watch(r)
	logger.Info("an extension's tool was started", "extension", e.ID, "address", r.address, "pid", r.proc.PID())
	return r.address, nil
}

// begin starts the program of the checked run on a free port, in a job
// of its own.
func (t *Tools) begin(e c.Extension, run toolRun, checked runtime.Result) (*tool, error) {
	port, err := loopback.FreePort()
	if err != nil {
		return nil, errStart(e.ID, whyStart, err)
	}
	launch, err := runtime.Start(run.Run, checked, where(e), runtime.Tool{ID: e.ID, Port: port})
	if err != nil {
		return nil, errStart(e.ID, whyStart, err)
	}
	out := t.output(e.ID)
	writeLine(out, "%s started: %s", time.Now().Format(time.RFC3339), t.x.shownOf(e.ID))
	proc, err := t.x.b.Plat.StartInJob(c.JobStart{
		Path: launch.Program, Args: launch.Args, Dir: launch.Dir, Out: out,
		Env:         []string{"SMIDJA_PORT=" + strconv.Itoa(port), runtime.KeyVariable + "=" + e.CallKey},
		MemoryBytes: toolMemory, Processes: toolProcesses,
	})
	if err != nil {
		closeQuietly(out)
		return nil, errStart(e.ID, whyStart, err)
	}
	return &tool{
		id: e.ID, address: "http://127.0.0.1:" + strconv.Itoa(port), launch: launch, proc: proc, out: out,
		idle: time.Duration(run.idleMinutes) * t.Minute, last: time.Now(),
	}, nil
}

// output is the tool's output file, nil when there is none.
func (t *Tools) output(id string) io.WriteCloser {
	if t.Log == nil {
		return nil
	}
	out, err := t.Log(id)
	if err != nil {
		logger.Warn("open an extension's tool's log", "extension", id, "err", err)
		return nil
	}
	return out
}

// ready waits for the tool's handshake to answer: a refused or dropped
// connection is a tool not listening yet. Any answer ends the wait; one
// that is not the manifest is the error, as the handshake's.
func (t *Tools) ready(ctx context.Context, r *tool, key string) (call.Hello, error) {
	client, err := t.x.client(r.id, r.address, key)
	if err != nil {
		return call.Hello{}, err
	}
	deadline := time.Now().Add(t.ReadyWithin)
	for {
		hello, err := client.Handshake(ctx)
		if err == nil {
			return hello, nil
		}
		if f := call.AsFailure(err); f == nil || !notListening(f.Kind) {
			t.x.handshakeFailed(ctx, r.id, err)
			return call.Hello{}, errUnreachable(err)
		}
		if ctx.Err() != nil {
			return call.Hello{}, ctx.Err()
		}
		select {
		case <-r.proc.Done():
			t.x.exited(ctx, r.id)
			return call.Hello{}, errStart(r.id, whyExited, r.proc.Err())
		case <-time.After(readyEvery):
		}
		if time.Now().After(deadline) {
			t.x.with(r.id, func(h *held) { h.reach = api.ExtensionNotReady })
			t.x.changed(nil)
			return call.Hello{}, errStart(r.id, whyNotReady, err)
		}
	}
}

// notListening says whether a handshake's failure is a tool not listening
// yet: nothing at the port, or a connection taken and dropped (Docker's
// port opens before its container listens).
func notListening(k call.Kind) bool {
	return k == call.KindRefused || k == call.KindDropped || k == call.KindTimedOut
}

// watch waits for the tool to exit or to be idle long enough to stop.
func (t *Tools) watch(r *tool) {
	timer := time.NewTimer(r.idle)
	defer timer.Stop()
	for {
		select {
		case <-r.proc.Done():
			t.lost(r)
			return
		case <-timer.C:
			if left := t.idleLeft(r); left > 0 {
				timer.Reset(left)
				continue
			}
			logger.Info("an extension's tool was stopped after being idle", "extension", r.id)
			t.Stop(r.id)
			return
		}
	}
}

// idleLeft is how long the tool may still run without a call; never
// stopped while a call of it is under way.
func (t *Tools) idleLeft(r *tool) time.Duration {
	if t.x.calls.under(r.id) {
		return r.idle
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return time.Until(r.last.Add(r.idle))
}

// lost notes a tool that exited by itself: counted towards the switch-off.
func (t *Tools) lost(r *tool) {
	t.mu.Lock()
	if r.stopping {
		t.mu.Unlock()
		return
	}
	delete(t.running, r.id)
	t.mu.Unlock()
	writeLine(r.out, "%s exited: %v", time.Now().Format(time.RFC3339), r.proc.Err())
	closeQuietly(r.out)
	logger.Warn("an extension's tool exited", "extension", r.id, "err", r.proc.Err())
	t.x.exited(context.Background(), r.id)
}

// Stop stops the tool of id when it runs, and waits for it.
func (t *Tools) Stop(id string) {
	t.mu.Lock()
	r, ok := t.running[id]
	if ok {
		r.stopping = true
		delete(t.running, id)
	}
	t.mu.Unlock()
	if !ok {
		return
	}
	t.end(r)
	t.x.with(id, func(h *held) {
		if h.reach == api.ExtensionReachable {
			h.reach = api.ExtensionNotStarted
		}
	})
	t.x.changed(nil)
}

// StopAll stops every tool: the app quits, or the switch for all is off.
func (t *Tools) StopAll() {
	t.mu.Lock()
	ids := make([]string, 0, len(t.running))
	for id := range t.running {
		ids = append(ids, id)
	}
	t.mu.Unlock()
	for _, id := range ids {
		t.Stop(id)
	}
}

// end ends a tool started: docker's container by its stops, then the job,
// waiting for it a while.
func (t *Tools) end(r *tool) {
	t.mu.Lock()
	r.stopping = true
	t.mu.Unlock()
	for _, args := range r.launch.Stops {
		ctx, cancel := context.WithTimeout(context.Background(), stopWithin)
		if _, err := t.x.b.Plat.ProgramOutput(ctx, r.launch.Program, args...); err != nil {
			logger.Debug("stop an extension's container", "extension", r.id, "args", args, "err", err)
		}
		cancel()
	}
	r.proc.Stop()
	select {
	case <-r.proc.Done():
	case <-time.After(stopWithin):
		logger.Warn("an extension's tool did not end", "extension", r.id)
	}
	writeLine(r.out, "%s stopped", time.Now().Format(time.RFC3339))
	closeQuietly(r.out)
}

// exited counts an exit of id's tool towards the switch-off, as a failed
// call is counted.
func (x *Extensions) exited(ctx context.Context, id string) {
	off := false
	x.with(id, func(h *held) {
		h.reach, h.failure, h.code = api.ExtensionNotStarted, failureExited, ""
		off = h.count(x.now())
	})
	if off {
		x.switchedOff(ctx, id)
		return
	}
	x.changed(nil)
}

// failureExited is the failure of a tool that exited by itself.
const failureExited = "exited"

// stopTool stops id's tool when the app started one.
func (x *Extensions) stopTool(id string) {
	if x.tools != nil {
		x.tools.Stop(id)
	}
}

// toolRunning says whether the app started id's tool and it runs.
func (x *Extensions) toolRunning(id string) bool {
	if x.tools == nil {
		return false
	}
	_, ok := x.tools.Running(id)
	return ok
}

// writeLine writes a line of the app's own into a tool's output.
func writeLine(out io.Writer, format string, args ...any) {
	if out != nil {
		_, _ = fmt.Fprintf(out, "--- "+format+"\n", args...)
	}
}

// closeQuietly closes a tool's output.
func closeQuietly(out io.Closer) {
	if out != nil {
		_ = out.Close()
	}
}
