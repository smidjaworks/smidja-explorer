package app

import (
	"context"
	"io"
	"os/exec"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/contracts"
	"reflib/internal/worker"
)

// WorkerHost owns the worker and reports its state to the UI. The worker's
// supervisor starts it, starts it again after a crash or a hang, and gives
// up after repeated quick exits. It is not a service: none of its methods
// are callable from the UI.
type WorkerHost struct {
	emit Emit
	logs io.Writer
	// Lower, when set before Start, is called for each worker started: the
	// platform's LowerPriority, so the worker gives way to what the owner is
	// doing (ADR 0021).
	Lower func(pid int) error
	// Prepare, when set before Start, is given each worker's command before
	// it starts: the platform's WindowlessChild.
	Prepare func(*exec.Cmd)
	// Locate, when set before Start, finds the worker in place of
	// worker.Locate: a test's fake worker.
	Locate func() (string, error)
	// Bind, when set before Start, is told each worker's process ID once
	// it started: the platform's BindLifetime, so it dies with the app.
	Bind func(pid int) error
	// Problems is told each time a worker goes away. nil tells no one. Set
	// it before Start.
	Problems *Problems
	// IdleAfter, when set before Start, lets the worker exit after that
	// long with nothing to do; the next request starts it again (ADR 0040).
	IdleAfter time.Duration
	// ModelsIdleAfter, when set before Start, lets the models go after that
	// long without model work, which frees the card (ADR 0047 §13).
	ModelsIdleAfter time.Duration
	// CheckPack, when set before Start, verifies the runtime pack's files
	// before each load_runtime of every worker started (ADR 0047 §16).
	CheckPack func(context.Context, contracts.LoadRuntimeParams) error
	// Pack, when set before Start, names the runtime pack installed now:
	// the first model loaded loads it (ADR 0047 §16).
	Pack func() (contracts.LoadRuntimeParams, bool)
	// Changed, when set before Start, is told each change of the worker's
	// state, after the UI: the thumbnail backlog waits on it for a worker
	// that takes requests again. nil tells no one.
	Changed func()

	revs    sequence // of worker.state
	mu      sync.Mutex
	super   *worker.Supervisor
	before  int        // restarts counted by the supervisors before this one
	lowered bool       // a worker runs below normal priority
	closed  bool       // Stop was called: no worker starts after it
	restart sync.Mutex // one Restart at a time
}

func NewWorkerHost(emit Emit, logs io.Writer) *WorkerHost {
	return &WorkerHost{emit: emit, logs: logs}
}

// Start finds the worker and keeps it running until Stop. It returns at
// once; the states come as worker.state events. It starts nothing after
// Stop.
func (h *WorkerHost) Start() {
	if h.isClosed() {
		return
	}
	super := h.supervise()
	h.mu.Lock()
	closed := h.closed
	if !closed {
		h.super = super
	}
	h.mu.Unlock()
	if closed { // Stop came while it started
		super.Stop()
	}
}

// supervise makes the supervisor of a new worker and starts it.
func (h *WorkerHost) supervise() *worker.Supervisor {
	locate := h.Locate
	if locate == nil {
		locate = worker.Locate
	}
	exe, err := locate()
	if err != nil {
		return worker.Failed(err, h.report)
	}
	super := worker.NewSupervisor(exe, h.logs, h.report)
	super.OnStart = h.started
	super.Prepare = h.Prepare
	super.IdleAfter, super.ModelsIdleAfter = h.IdleAfter, h.ModelsIdleAfter
	super.SetPackCheck(h.CheckPack)
	super.SetPackSource(h.Pack)
	go super.Run()
	return super
}

func (h *WorkerHost) isClosed() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.closed
}

func (h *WorkerHost) started(pid int) {
	if h.Bind != nil {
		if err := h.Bind(pid); err != nil {
			workerLog.Error("binding the worker to the app", "pid", pid, "err", err)
		}
	}
	if h.Lower == nil {
		return
	}
	err := h.Lower(pid)
	if err != nil {
		workerLog.Warn("lowering the worker's priority", "pid", pid, "err", err)
	}
	h.mu.Lock()
	h.lowered = err == nil
	h.mu.Unlock()
}

// PID is the running worker's process ID, or 0 when none runs.
func (h *WorkerHost) PID() int {
	h.mu.Lock()
	super := h.super
	h.mu.Unlock()
	if super == nil {
		return 0
	}
	return super.PID()
}

// Supervisor is the supervisor of the running worker, for the model
// manager and the model work; nil before Start.
func (h *WorkerHost) Supervisor() *worker.Supervisor {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.super
}

// State returns the last reported state.
func (h *WorkerHost) State() api.WorkerState {
	rev := h.revs.Last()
	h.mu.Lock()
	super := h.super
	h.mu.Unlock()
	if super == nil {
		return api.WorkerState{Rev: rev, State: worker.StateStarting, Runtime: worker.RuntimeOff, Models: []string{}, Disabled: []string{}}
	}
	return h.toState(super.State(), rev)
}

// About is the worker for the diagnostics page: its state, and what the
// last worker said in its hello.
func (h *WorkerHost) About() api.AboutWorker {
	st := h.State()
	about := api.AboutWorker{
		State: st.State, Protocol: contracts.ProtocolVersion, Restarts: st.Restarts,
		Stop: st.Stop, Formats: []string{},
	}
	h.mu.Lock()
	super := h.super
	h.mu.Unlock()
	if super != nil {
		hello := super.State()
		about.Version = hello.Version
		if hello.Formats != nil {
			about.Formats = hello.Formats
		}
	}
	return about
}

// Ready is whether a worker answers now.
func (h *WorkerHost) Ready() bool { return h.State().State == worker.StateReady }

// Available is whether a request would be answered without waiting for a
// worker to come back: one answers now, or it rests and the request starts
// it again (ADR 0040). Background work waits only while it is not.
func (h *WorkerHost) Available() bool {
	switch h.State().State {
	case worker.StateReady, worker.StateResting:
		return true
	default:
		return false
	}
}

// Thumbnail asks the worker for a preview. A request made while the worker
// is starting, or starting again, waits for it. It fails at once when there
// is no worker and none will come.
func (h *WorkerHost) Thumbnail(ctx context.Context, p contracts.ThumbnailParams) (contracts.ThumbnailResult, error) {
	h.mu.Lock()
	super := h.super
	h.mu.Unlock()
	if super == nil {
		return contracts.ThumbnailResult{}, worker.ErrStopped
	}
	return super.Thumbnail(ctx, p)
}

// Header asks the worker for a file's header, as Thumbnail asks for a
// preview.
func (h *WorkerHost) Header(ctx context.Context, p contracts.HeaderParams) (contracts.HeaderResult, error) {
	h.mu.Lock()
	super := h.super
	h.mu.Unlock()
	if super == nil {
		return contracts.HeaderResult{}, worker.ErrStopped
	}
	return super.Header(ctx, p)
}

// Restart starts the worker again after its supervisor gave up, with a
// clean count of exits; the owner asked for it (board 28). A worker that
// runs without the model runtime because it kept stopping with it may load
// the runtime again. It does nothing else while a worker runs or starts,
// nor after Stop.
func (h *WorkerHost) Restart() {
	h.restart.Lock()
	defer h.restart.Unlock()
	if h.isClosed() {
		return
	}
	if h.State().Runtime == worker.RuntimeFailed {
		h.retryRuntime()
	}
	if h.State().State != worker.StateFailed {
		return
	}
	workerLog.Info("restarted by the owner")
	h.mu.Lock()
	super := h.super
	h.before += super.State().Restarts + 1 // the owner's restart counts too
	h.mu.Unlock()
	super.Stop()
	h.Start()
}

// retryRuntime lets the runtime load again before its rest is over.
func (h *WorkerHost) retryRuntime() {
	h.mu.Lock()
	super := h.super
	h.mu.Unlock()
	if super != nil {
		workerLog.Info("the model runtime may load again, the owner asked")
		super.RetryRuntime()
	}
}

// Stop closes the worker at shutdown, killing it if it has not exited
// after grace (0 kills it at once): nothing it holds then is lost, as its
// jobs go back in the queue. No worker starts after it.
func (h *WorkerHost) Stop(grace time.Duration) {
	h.mu.Lock()
	h.closed = true
	super := h.super
	h.mu.Unlock()
	if super != nil {
		super.StopWithin(grace)
	}
}

func (h *WorkerHost) report(st worker.State) {
	if st.State == worker.StateRestarting || st.State == worker.StateFailed {
		h.Problems.Add(api.ProblemWorker, st.Stop, "")
		workerLog.Warn("worker state", "state", st.State, "stop", st.Stop, "message", st.Message)
	}
	h.revs.Send(h.emit, api.EvWorkerState, func(rev api.Rev) (any, bool) { return h.toState(st, rev), true })
	if h.Changed != nil {
		h.Changed()
	}
}

// toState is what the UI is told of a state: the restarts since the app
// started, the priority the worker runs at, and the models it gave up on.
func (h *WorkerHost) toState(st worker.State, rev api.Rev) api.WorkerState {
	h.mu.Lock()
	before, lowered := h.before, h.lowered
	h.mu.Unlock()
	return api.WorkerState{
		Rev: rev, State: st.State, Restarts: before + st.Restarts,
		Stop: st.Stop, Lowered: lowered,
		Runtime: st.Runtime, Models: append([]string{}, st.Models...),
		Disabled:       append([]string{}, st.Disabled...),
		RuntimeUntilMs: ms(st.RuntimeUntil),
		RuntimeNextMs:  st.RuntimeNext.Milliseconds(),
	}
}
