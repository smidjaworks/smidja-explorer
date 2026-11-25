package app

import (
	"context"
	"io"
	"log"
	"os/exec"
	"sync"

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
	// it starts: the platform's HideConsole.
	Prepare func(*exec.Cmd)
	// Problems is told each time a worker goes away. nil tells no one. Set
	// it before Start.
	Problems *Problems

	mu      sync.Mutex
	rev     int64
	super   *worker.Supervisor
	before  int  // restarts counted by the supervisors before this one
	lowered bool // a worker runs below normal priority
	restart sync.Mutex // one Restart at a time
}

func NewWorkerHost(emit Emit, logs io.Writer) *WorkerHost {
	return &WorkerHost{emit: emit, logs: logs}
}

// Start finds the worker and keeps it running until Stop. It returns at
// once; the states come as worker.state events.
func (h *WorkerHost) Start() {
	var super *worker.Supervisor
	exe, err := worker.Locate()
	if err != nil {
		super = worker.Failed(err, h.report)
	} else {
		super = worker.NewSupervisor(exe, h.logs, h.report)
		super.OnStart = h.started
		super.Prepare = h.Prepare
		go super.Run()
	}
	h.mu.Lock()
	h.super = super
	h.mu.Unlock()
}

func (h *WorkerHost) started(pid int) {
	if h.Lower == nil {
		return
	}
	err := h.Lower(pid)
	if err != nil {
		log.Printf("worker %d: lowering its priority: %v", pid, err)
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

// State returns the last reported state.
func (h *WorkerHost) State() api.WorkerState {
	h.mu.Lock()
	super, rev := h.super, h.rev
	h.mu.Unlock()
	if super == nil {
		return api.WorkerState{Rev: api.Rev{Rev: rev}, State: worker.StateStarting}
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

// Restart starts the worker again after its supervisor gave up, with a
// clean count of exits; the owner asked for it (board 28). It does nothing
// while a worker runs or starts.
func (h *WorkerHost) Restart() {
	h.restart.Lock()
	defer h.restart.Unlock()
	if h.State().State != worker.StateFailed {
		return
	}
	log.Printf("worker: restarted by the owner")
	h.mu.Lock()
	h.before += h.super.State().Restarts + 1 // the owner's restart counts too
	h.mu.Unlock()
	h.Stop()
	h.Start()
}

// Stop closes the worker at shutdown.
func (h *WorkerHost) Stop() {
	h.mu.Lock()
	super := h.super
	h.mu.Unlock()
	if super != nil {
		super.Stop()
	}
}

func (h *WorkerHost) report(st worker.State) {
	h.mu.Lock()
	h.rev++
	rev := h.rev
	h.mu.Unlock()
	if st.State == worker.StateRestarting || st.State == worker.StateFailed {
		h.Problems.Add(api.ProblemWorker, st.Stop, "")
	}
	event := h.toState(st, rev)
	if h.emit != nil {
		h.emit(api.EvWorkerState, event)
	}
}

// toState is what the UI is told of a state: the restarts since the app
// started, and the priority the worker runs at.
func (h *WorkerHost) toState(st worker.State, rev int64) api.WorkerState {
	h.mu.Lock()
	before, lowered := h.before, h.lowered
	h.mu.Unlock()
	return api.WorkerState{
		Rev: api.Rev{Rev: rev}, State: st.State, Restarts: before + st.Restarts,
		Stop: st.Stop, Message: st.Message, Lowered: lowered,
	}
}
