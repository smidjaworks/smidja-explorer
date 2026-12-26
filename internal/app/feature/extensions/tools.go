package extensions

import (
	"context"
	"errors"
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
// off, as three failed calls do. A stop returns at once and the tool ends
// in the background; at the quit the app waits for them all together, at
// most quitWithin. A stop while the tool is starting ends what started.

// The limits of a tool the app starts.
const (
	readyWithin        = 15 * time.Second // the handshake answers within this after the start
	readyEvery         = 200 * time.Millisecond
	defaultIdleMinutes = 10      // stopped after this many minutes without a call
	toolMemory         = 1 << 30 // its processes' memory together
	toolProcesses      = 16      // its processes at once
	stopWithin         = 15 * time.Second
	quitWithin         = 20 * time.Second // the quit waits this long for every tool to end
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

	mu sync.Mutex
	// closed is the quit (StopAll): no tool is started after it.
	closed   bool
	running  map[string]*tool
	starting map[string]*starting
	ending   map[*tool]chan struct{} // the tools being ended, closed when each has
	// holds are the extensions whose tool may not start for now (hold),
	// each closed when it may again.
	holds map[string]chan struct{}
	// containers are the names of docker's containers, kept for the next run.
	containers containers
}

// starting is a start under way.
type starting struct {
	done   chan struct{} // closed when the start ended, what it started kept or ended
	cancel context.CancelFunc
	// stopped is a Stop during the start: what it started is ended, not
	// kept. Under Tools.mu.
	stopped bool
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
		x: x, Minute: time.Minute,
		running: map[string]*tool{}, starting: map[string]*starting{}, ending: map[*tool]chan struct{}{},
		holds: map[string]chan struct{}{}, containers: containers{dataDir: x.b.DataDir},
	}
	x.tools = t
	return t
}

// Launch is the address of the tool of e: the one running, else one
// started now. Two calls at once start it once; a start stopped is the
// extension off for both, as is any after the quit. While its version is
// swapped (hold) a call waits.
func (t *Tools) Launch(ctx context.Context, e c.Extension) (string, error) {
	for {
		t.mu.Lock()
		if t.closed {
			t.mu.Unlock()
			return "", errOff(e.ID)
		}
		if r, ok := t.running[e.ID]; ok {
			t.mu.Unlock()
			return r.address, nil
		}
		if held, ok := t.holds[e.ID]; ok {
			t.mu.Unlock()
			select {
			case <-held:
				continue
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		wait, busy := t.starting[e.ID]
		if !busy {
			return t.startOnce(ctx, e)
		}
		t.mu.Unlock()
		select {
		case <-wait.done:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		if t.wasStopped(wait) {
			return "", errOff(e.ID)
		}
	}
}

// hold keeps the tool of id from starting until release. One caller at a
// time (Extensions.installing).
func (t *Tools) hold(id string) (release func()) {
	held := make(chan struct{})
	t.mu.Lock()
	t.holds[id] = held
	t.mu.Unlock()
	return func() {
		t.mu.Lock()
		delete(t.holds, id)
		t.mu.Unlock()
		close(held)
	}
}

// asStored is the row of e read again once its start is noted: the caller's
// may be from before its version was swapped, it was switched off or
// removed, or all were switched off. A hold or a stop from here on ends the
// start.
func (t *Tools) asStored(ctx context.Context, e c.Extension) (c.Extension, error) {
	all, err := t.x.AllOn(ctx)
	if err != nil {
		return e, storeError(err)
	}
	if !all {
		return e, errAllOff()
	}
	cur, err := t.x.store.Extension(ctx, e.ID)
	if err != nil {
		return e, storeError(err)
	}
	if e.On && !cur.On {
		return e, errOff(e.ID)
	}
	return cur, nil
}

// startOnce starts the tool of e, noted as starting meanwhile; called
// under t.mu, which it unlocks.
func (t *Tools) startOnce(ctx context.Context, e c.Extension) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	s := &starting{done: make(chan struct{}), cancel: cancel}
	t.starting[e.ID] = s
	t.mu.Unlock()
	address, err := t.start(ctx, e, s)
	cancel()
	t.mu.Lock()
	delete(t.starting, e.ID)
	close(s.done)
	t.mu.Unlock()
	return address, err
}

// wasStopped says whether a Stop came during the start s.
func (t *Tools) wasStopped(s *starting) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return s.stopped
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
		r.last = t.x.now()
	}
}

// start checks, starts and waits for the tool of e; a Stop meanwhile (s)
// ends what it started.
func (t *Tools) start(ctx context.Context, e c.Extension, s *starting) (string, error) {
	e, run, checked, err := t.checked(ctx, e)
	if t.wasStopped(s) && (err == nil || errors.Is(err, context.Canceled)) {
		err = errOff(e.ID)
	}
	if err != nil {
		return "", err
	}
	if run.Runtime == runtime.Docker {
		t.removeLeft(ctx, checked.Program)
	}
	if err := t.pulled(ctx, e, run, checked); err != nil {
		return "", err
	}
	r, err := t.begin(e, run, checked)
	if err != nil {
		return "", err
	}
	hello, err := t.ready(ctx, r, e.CallKey)
	if err == nil {
		err = t.x.compare(ctx, e, hello)
	}
	if err == nil {
		err = t.keep(r, s)
	}
	if err != nil {
		t.endNow(r)
		if t.wasStopped(s) {
			return "", errOff(e.ID)
		}
		return "", err
	}
	go t.watch(r)
	logger.Info("an extension's tool was started", "extension", e.ID, "address", r.address, "pid", r.proc.PID())
	return r.address, nil
}

// checked is e as it is now, its run and its runtime, once no source revoked
// it, its manifest file is the one agreed to and its command may start: the
// one gate of every start. A start for an event or a background line reads
// the folder as an action of its own.
func (t *Tools) checked(ctx context.Context, e c.Extension) (c.Extension, toolRun, runtime.Result, error) {
	if _, ok := c.ActorOf(ctx); !ok {
		ctx = t.x.b.Browsing(ctx)
	}
	e, err := t.asStored(ctx, e)
	if err != nil {
		return e, toolRun{}, runtime.Result{}, err
	}
	if err := t.x.notRevoked(ctx, e); err != nil {
		return e, toolRun{}, runtime.Result{}, err
	}
	run, ok := runOf(e)
	if !ok {
		return e, run, runtime.Result{}, errNoAddress(e.ID)
	}
	if err := t.x.checkFile(ctx, e); err != nil {
		return e, run, runtime.Result{}, err
	}
	res, err := t.x.consented(ctx, e, run)
	return e, run, res, err
}

// keep notes the tool started as running, unless a Stop came meanwhile.
func (t *Tools) keep(r *tool, s *starting) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if s.stopped {
		return errOff(r.id)
	}
	t.running[r.id] = r
	return nil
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
	t.containers.started(launch.Container)
	out := t.output(e.ID)
	writeLine(out, "%s started: %s", t.x.now().Format(time.RFC3339), t.x.shownOf(e.ID))
	proc, err := t.x.b.Plat.StartInJob(c.JobStart{
		Path: launch.Program, Args: launch.Args, Dir: launch.Dir, Out: out,
		Env:         append([]string{runtime.PortVariable + "=" + strconv.Itoa(port), runtime.KeyVariable + "=" + e.CallKey}, launch.Env...),
		MemoryBytes: toolMemory, Processes: toolProcesses,
	})
	if err != nil {
		t.containers.gone(launch.Container)
		closeQuietly(out)
		return nil, errStart(e.ID, whyStart, err)
	}
	return &tool{
		id: e.ID, address: "http://127.0.0.1:" + strconv.Itoa(port), launch: launch, proc: proc, out: out,
		idle: time.Duration(run.idleMinutes) * t.Minute, last: t.x.now(),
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
	deadline := t.x.now().Add(readyWithin)
	for {
		hello, err := client.Handshake(ctx)
		if err == nil {
			return t.answeredByIt(ctx, r, hello)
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
		if t.x.now().After(deadline) {
			t.x.with(r.id, func(h *held) { h.reach = api.ExtensionNotReady })
			t.x.changed(nil)
			return call.Hello{}, errStart(r.id, whyNotReady, err)
		}
	}
}

// answeredByIt is the handshake's answer when the tool still runs: one
// that answers on its port after it exited (it could not take the port)
// is another program's, not its.
func (t *Tools) answeredByIt(ctx context.Context, r *tool, hello call.Hello) (call.Hello, error) {
	select {
	case <-r.proc.Done():
		t.x.exited(ctx, r.id)
		return call.Hello{}, errStart(r.id, whyExited, r.proc.Err())
	default:
		return hello, nil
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
			if t.stopIf(r) {
				logger.Info("an extension's tool was stopped after being idle", "extension", r.id)
			}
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
	return r.last.Add(r.idle).Sub(t.x.now())
}

// lost notes a tool that exited by itself: counted towards the switch-off.
// Docker's container may outlive its client, so it is stopped too.
func (t *Tools) lost(r *tool) {
	t.mu.Lock()
	if r.stopping {
		t.mu.Unlock()
		return
	}
	delete(t.running, r.id)
	done := t.endingLocked(r)
	t.mu.Unlock()
	defer t.noteEnded(r, done)
	writeLine(r.out, "%s exited: %v", t.x.now().Format(time.RFC3339), r.proc.Err())
	closeQuietly(r.out)
	logger.Warn("an extension's tool exited", "extension", r.id, "err", r.proc.Err())
	t.x.exited(context.Background(), r.id)
	t.stopContainer(r)
}

// Stop stops the tool of id: one running ends in the background, one
// starting is ended when it has started. It returns at once.
func (t *Tools) Stop(id string) {
	t.mu.Lock()
	if s, ok := t.starting[id]; ok {
		s.stopped = true
		s.cancel()
	}
	r, ok := t.running[id]
	t.mu.Unlock()
	if ok {
		t.stopIf(r)
	}
}

// stopIf stops the tool r when it is the one of its extension running,
// not one started after it (its idle watch may wake late); false when it
// is not. It returns at once.
func (t *Tools) stopIf(r *tool) bool {
	id := r.id
	t.mu.Lock()
	if t.running[id] != r {
		t.mu.Unlock()
		return false
	}
	r.stopping = true
	delete(t.running, id)
	done := t.endingLocked(r)
	t.mu.Unlock()
	go t.killAndNote(r, done)
	t.x.with(id, func(h *held) {
		if h.reach == api.ExtensionReachable {
			h.reach = api.ExtensionNotStarted
		}
	})
	t.x.changed(nil)
	return true
}

// StopAll stops every tool and waits for them together, at most
// quitWithin: the app quits, and no tool starts after it.
func (t *Tools) StopAll() {
	t.mu.Lock()
	t.closed = true
	t.mu.Unlock()
	t.stopEvery()
	t.wait("", quitWithin)
}

// stopEvery stops every tool running or starting, without waiting: the
// switch for all is off.
func (t *Tools) stopEvery() {
	t.mu.Lock()
	ids := make([]string, 0, len(t.running)+len(t.starting))
	for id := range t.running {
		ids = append(ids, id)
	}
	for id := range t.starting {
		ids = append(ids, id)
	}
	t.mu.Unlock()
	for _, id := range ids {
		t.Stop(id)
	}
}

// endNow ends a tool, noted as ending meanwhile so wait can wait for it.
func (t *Tools) endNow(r *tool) {
	t.mu.Lock()
	done := t.endingLocked(r)
	t.mu.Unlock()
	t.killAndNote(r, done)
}

// endingLocked notes r as being ended; called under t.mu.
func (t *Tools) endingLocked(r *tool) chan struct{} {
	done := make(chan struct{})
	t.ending[r] = done
	return done
}

// killAndNote kills r, noted as ending, and closes done.
func (t *Tools) killAndNote(r *tool, done chan struct{}) {
	t.kill(r)
	t.noteEnded(r, done)
}

// noteEnded notes r as ended and closes done.
func (t *Tools) noteEnded(r *tool, done chan struct{}) {
	t.mu.Lock()
	delete(t.ending, r)
	t.mu.Unlock()
	close(done)
}

// wait waits, at most within, for the tools of id ("" for all) being ended
// or started.
func (t *Tools) wait(id string, within time.Duration) {
	deadline := time.After(within)
	for {
		pending := t.pending(id)
		if len(pending) == 0 {
			return
		}
		for _, ch := range pending {
			select {
			case <-ch:
			case <-deadline:
				logger.Warn("extensions' tools did not end in time", "extension", id, "within", within)
				return
			}
		}
	}
}

// pending are the ends and starts under way of id's tool, "" for all.
func (t *Tools) pending(id string) []chan struct{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []chan struct{}
	for r, ch := range t.ending {
		if id == "" || r.id == id {
			out = append(out, ch)
		}
	}
	for sid, s := range t.starting {
		if id == "" || sid == id {
			out = append(out, s.done)
		}
	}
	return out
}

// kill ends a tool started: docker's container by its stops, then the job,
// waiting for it a while.
func (t *Tools) kill(r *tool) {
	t.mu.Lock()
	r.stopping = true
	t.mu.Unlock()
	t.stopContainer(r)
	r.proc.Stop()
	select {
	case <-r.proc.Done():
	case <-time.After(stopWithin):
		logger.Warn("an extension's tool did not end", "extension", r.id)
	}
	writeLine(r.out, "%s stopped", t.x.now().Format(time.RFC3339))
	closeQuietly(r.out)
}

// stopContainer stops the container docker ran r in; nothing for another
// runtime. One docker did not say is gone stays named for the next run.
func (t *Tools) stopContainer(r *tool) {
	gone := false
	for _, args := range r.launch.Stops {
		ctx, cancel := context.WithTimeout(context.Background(), stopWithin)
		if _, err := t.x.b.Plat.ProgramOutput(ctx, r.launch.Program, args...); err != nil {
			logger.Debug("stop an extension's container", "extension", r.id, "args", args, "err", err)
		} else {
			gone = true
		}
		cancel()
	}
	if gone {
		t.containers.gone(r.launch.Container)
	}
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

// stopTool stops id's tool when the app started one, without waiting.
func (x *Extensions) stopTool(id string) {
	if x.tools != nil {
		x.tools.Stop(id)
	}
}

// toolOf is id's tool running now, nil when none.
func (x *Extensions) toolOf(id string) *tool {
	if x.tools == nil {
		return nil
	}
	x.tools.mu.Lock()
	defer x.tools.mu.Unlock()
	return x.tools.running[id]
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
