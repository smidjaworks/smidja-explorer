package worker

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"sync"
	"time"

	c "reflib/internal/contracts"
)

// The states a Supervisor reports.
const (
	StateStarting   = "starting"
	StateReady      = "ready"
	StateRestarting = "restarting"
	StateFailed     = "failed"
	// StateResting: the worker was closed after IdleAfter with nothing to
	// do; the next request starts it again. Not a stop.
	StateResting = "resting"
)

// State is what a Supervisor reports after each change: its state, how many
// times the worker was started again, and what ended the last one, as a code
// for the queue screen (Stop) and as the error's text for the log (Message).
type State struct {
	State    string
	Restarts int
	Stop     string
	Message  string
	// Version and Formats are what the last worker said in its hello: its
	// version and the image formats it decodes. Empty until one has.
	Version string
	Formats []string
}

// The codes of State.Stop: why the last worker went away.
const (
	StopHung        = "hung"         // a request passed its deadline and the worker was killed
	StopExited      = "exited"       // the worker exited by itself
	StopStartFailed = "start_failed" // the worker could not be started
	StopProtocol    = "protocol"     // the worker speaks another protocol version
	StopNotFound    = "not_found"    // there is no worker to start
)

// ErrExited is the reason for a worker that exited by itself.
var ErrExited = errors.New("worker: the worker exited")

// stopCode is the code of why.
func stopCode(why error) string {
	switch {
	case errors.Is(why, ErrHung):
		return StopHung
	case errors.Is(why, ErrExited):
		return StopExited
	case errors.Is(why, ErrProtocol):
		return StopProtocol
	default:
		return StopStartFailed
	}
}

// Restart policy: a worker that went away is started again after
// restartDelay, unless giveUpAfter of them went away within quickWindow.
// Then the supervisor stops and reports StateFailed, since a worker that
// cannot stay up would only take the queue's jobs down with it.
const (
	restartDelay = time.Second
	giveUpAfter  = 3
	quickWindow  = time.Minute
)

// ErrProtocol is the reason for a worker that speaks another protocol.
var ErrProtocol = errors.New("worker: the worker speaks another protocol version")

// Supervisor keeps one worker running: it starts it, says hello, and starts
// it again when it goes away, until Stop or until it went away too often.
// Requests made while a worker is starting wait for it.
type Supervisor struct {
	exe     string
	logs    io.Writer
	onState func(State)
	delay   time.Duration // restartDelay; shorter in tests

	// OnStart, when set before Run, is told the process ID of each worker
	// started, before it is used.
	OnStart func(pid int)
	// Prepare, when set before Run, is given each worker's command before
	// it starts (see Start).
	Prepare func(*exec.Cmd)
	// IdleAfter, when set before Run, closes the worker after that long
	// with no request; the next request starts it again. 0 keeps it running.
	IdleAfter time.Duration

	mu       sync.Mutex
	state    State
	client   *Client
	up       chan struct{} // closed when a worker is ready, or when none will be
	upOpen   bool
	exits    []time.Time // when recent workers went away, for the policy
	stopped  bool
	finished bool // gave up or stopped: no worker will come
	quit     chan struct{}
	busy     int           // requests the running worker is answering
	lastUse  time.Time     // when the last request ended, or the worker became ready
	resting  bool          // closed for having nothing to do
	wake     chan struct{} // a request came while resting
}

// NewSupervisor makes a supervisor for the worker at exe. It reports each
// change of state to onState, which may be nil. Run starts it.
func NewSupervisor(exe string, logs io.Writer, onState func(State)) *Supervisor {
	s := &Supervisor{
		exe: exe, logs: logs, onState: onState, delay: restartDelay,
		state: State{State: StateStarting}, quit: make(chan struct{}), wake: make(chan struct{}, 1),
	}
	s.reopen()
	return s
}

// Failed is a supervisor that has no worker to run, for a worker that could
// not be found. It reports StateFailed with why.
func Failed(why error, onState func(State)) *Supervisor {
	s := NewSupervisor("", nil, onState)
	s.mu.Lock()
	s.finished = true
	s.state.Stop = StopNotFound
	s.release()
	s.mu.Unlock()
	s.report(StateFailed, why.Error())
	return s
}

// State returns the last reported state.
func (s *Supervisor) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// Run starts the worker and starts it again each time it goes away, or
// when a request comes after it rested. It returns after Stop, or when it
// gave up.
func (s *Supervisor) Run() {
	s.report(StateStarting, "")
	for {
		cl, hello, err := s.launch()
		if err == nil {
			if !s.use(cl, hello) {
				return
			}
			if err = s.serve(cl); err == nil {
				if !s.rest() {
					return
				}
				continue
			}
		}
		if !s.lost(err) {
			return
		}
	}
}

// launch starts a worker and says hello to it.
func (s *Supervisor) launch() (*Client, c.HelloResult, error) {
	cl, err := Start(s.exe, s.logs, s.Prepare)
	if err != nil {
		return nil, c.HelloResult{}, err
	}
	if s.OnStart != nil {
		s.OnStart(cl.PID())
	}
	ctx, cancel := context.WithTimeout(context.Background(), deadlines[c.MethodHello])
	defer cancel()
	hello, err := cl.Hello(ctx, c.HelloParams{Protocol: c.ProtocolVersion})
	if err == nil && hello.Protocol != c.ProtocolVersion {
		err = ErrProtocol
	}
	if err != nil {
		_ = cl.Close()
		return nil, c.HelloResult{}, err
	}
	return cl, hello, nil
}

// use makes cl the worker that answers requests, unless Stop came first.
func (s *Supervisor) use(cl *Client, hello c.HelloResult) bool {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		_ = cl.Close()
		return false
	}
	s.client, s.lastUse = cl, time.Now()
	s.state.Version, s.state.Formats = hello.Version, hello.Formats
	s.release()
	s.mu.Unlock()
	s.report(StateReady, hello.Version)
	return true
}

// lost answers a worker that went away, or one that did not start: it waits
// and returns true to start another, or gives up and returns false.
func (s *Supervisor) lost(why error) bool {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return false
	}
	s.client = nil
	s.state.Stop = stopCode(why)
	s.reopen()
	now := time.Now()
	s.exits = append(recent(s.exits, now), now)
	if len(s.exits) >= giveUpAfter {
		s.finished = true
		s.release()
		s.mu.Unlock()
		s.report(StateFailed, why.Error())
		return false
	}
	s.state.Restarts++
	s.mu.Unlock()
	s.report(StateRestarting, why.Error())
	select {
	case <-s.quit:
		return false
	case <-time.After(s.delay):
		return true
	}
}

// recent keeps the times within quickWindow of now.
func recent(times []time.Time, now time.Time) []time.Time {
	kept := times[:0]
	for _, t := range times {
		if now.Sub(t) < quickWindow {
			kept = append(kept, t)
		}
	}
	return kept
}

// Client returns the running worker, waiting while one starts. It fails
// with ErrStopped when there is none and none will come. It does not keep
// the worker from resting; Thumbnail does.
func (s *Supervisor) Client(ctx context.Context) (*Client, error) {
	cl, err := s.hold(ctx)
	if err == nil {
		s.letGo()
	}
	return cl, err
}

// hold returns the running worker and keeps it from resting until letGo,
// waiting while one starts, and waking one that rests.
func (s *Supervisor) hold(ctx context.Context) (*Client, error) {
	for {
		cl, up, err := s.take()
		if cl != nil || err != nil {
			return cl, err
		}
		select {
		case <-up:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// take hands out the running worker, held, or the gate to wait at.
func (s *Supervisor) take() (*Client, <-chan struct{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cl := s.client; cl != nil && !cl.ended() {
		s.busy++
		return cl, nil, nil
	}
	if s.client != nil { // it went away; Run has not seen it yet
		s.client = nil
		s.reopen()
	}
	if s.finished {
		return nil, nil, ErrStopped
	}
	if s.resting {
		select {
		case s.wake <- struct{}{}:
		default: // already woken
		}
	}
	return nil, s.up, nil
}

// letGo ends a request that hold began.
func (s *Supervisor) letGo() {
	s.mu.Lock()
	s.busy--
	s.lastUse = time.Now()
	s.mu.Unlock()
}

// PID is the running worker's process ID, or 0 when none runs.
func (s *Supervisor) PID() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.client == nil {
		return 0
	}
	return s.client.PID()
}

// Thumbnail asks the running worker for a preview, waiting while one starts.
func (s *Supervisor) Thumbnail(ctx context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error) {
	cl, err := s.hold(ctx)
	if err != nil {
		return c.ThumbnailResult{}, err
	}
	defer s.letGo()
	return cl.Thumbnail(ctx, p)
}

// Stop closes the worker and starts no other.
func (s *Supervisor) Stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	cl := s.client
	s.client, s.stopped, s.finished = nil, true, true
	s.release()
	close(s.quit)
	s.mu.Unlock()
	if cl != nil {
		_ = cl.Close()
	}
}

// reopen and release open and close the gate requests wait at. Both are
// called with mu held.
func (s *Supervisor) reopen() {
	if !s.upOpen {
		s.up, s.upOpen = make(chan struct{}), true
	}
}

func (s *Supervisor) release() {
	if s.upOpen {
		close(s.up)
		s.upOpen = false
	}
}

func (s *Supervisor) report(state, message string) {
	s.mu.Lock()
	s.state.State, s.state.Message = state, message
	snapshot := s.state
	s.mu.Unlock()
	if s.onState != nil {
		s.onState(snapshot)
	}
}
