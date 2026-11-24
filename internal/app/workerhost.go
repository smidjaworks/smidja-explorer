package app

import (
	"context"
	"io"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/contracts"
	"reflib/internal/worker"
)

// WorkerHost owns the worker process and reports its state to the UI. It is
// not a service: none of its methods are callable from the UI.
//
// This is the base. It starts the worker once and reports an exit; the
// supervisor that restarts it and tells the job queue comes with phase 1a.
type WorkerHost struct {
	emit Emit
	logs io.Writer

	mu      sync.Mutex
	state   api.WorkerState
	client  *worker.Client
	stopped bool // Stop was called; a worker that comes up after that is closed at once

	started chan struct{} // closed when Start has finished, ready or failed
}

func NewWorkerHost(emit Emit, logs io.Writer) *WorkerHost {
	return &WorkerHost{emit: emit, logs: logs, state: api.WorkerState{State: "starting"}, started: make(chan struct{})}
}

// State returns the last reported state.
func (h *WorkerHost) State() api.WorkerState {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state
}

// Start launches the worker and says hello. It reports each step as a
// worker.state event and returns when the worker is ready or has failed.
func (h *WorkerHost) Start(ctx context.Context) {
	defer close(h.started)
	h.setState("starting", "")
	exe, err := worker.Locate()
	if err != nil {
		h.setState("failed", err.Error())
		return
	}
	cl, err := worker.Start(exe, h.logs)
	if err != nil {
		h.setState("failed", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	hello, err := cl.Hello(ctx, contracts.HelloParams{Protocol: contracts.ProtocolVersion})
	switch {
	case err != nil:
		_ = cl.Close()
		h.setState("failed", "hello: "+err.Error())
		return
	case hello.Protocol != contracts.ProtocolVersion:
		_ = cl.Close()
		h.setState("failed", "the worker speaks another protocol version")
		return
	}
	h.mu.Lock()
	if h.stopped {
		h.mu.Unlock()
		_ = cl.Close()
		return
	}
	h.client = cl
	h.mu.Unlock()
	h.setState("ready", "worker "+hello.Version)

	go func() {
		<-cl.Done()
		h.mu.Lock()
		stopping := h.client != cl
		h.mu.Unlock()
		if !stopping {
			h.setState("failed", "the worker exited")
		}
	}()
}

// Thumbnail asks the worker for a preview. A request made while the worker
// is still starting waits for it: the first folder is on screen before the
// worker has said hello. It fails at once when the worker is not running.
func (h *WorkerHost) Thumbnail(ctx context.Context, p contracts.ThumbnailParams) (contracts.ThumbnailResult, error) {
	select {
	case <-h.started:
	case <-ctx.Done():
		return contracts.ThumbnailResult{}, ctx.Err()
	}
	h.mu.Lock()
	cl := h.client
	h.mu.Unlock()
	if cl == nil {
		return contracts.ThumbnailResult{}, worker.ErrStopped
	}
	return cl.Thumbnail(ctx, p)
}

// Stop closes the worker at shutdown.
func (h *WorkerHost) Stop() {
	h.mu.Lock()
	cl := h.client
	h.client, h.stopped = nil, true
	h.mu.Unlock()
	if cl != nil {
		_ = cl.Close()
	}
}

func (h *WorkerHost) setState(state, message string) {
	h.mu.Lock()
	h.state.Rev.Rev++
	h.state.State, h.state.Message = state, message
	snapshot := h.state
	h.mu.Unlock()
	if h.emit != nil {
		h.emit(api.EvWorkerState, snapshot)
	}
}
