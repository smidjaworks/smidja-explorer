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

// The states of the model runtime in State.Runtime.
const (
	RuntimeOff    = "off"    // not loaded: none was asked for, or the card was freed
	RuntimeLoaded = "loaded" // loaded into each worker started, with the models
	// RuntimeFailed: the worker kept stopping while the runtime was loaded,
	// so it runs without it; thumbnails go on, model work is held for a
	// rest that doubles at each giving up, or until RetryRuntime ("Start
	// again").
	RuntimeFailed = "failed"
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
	// OrtVersion is the ONNX Runtime the last worker was built against,
	// from its hello; a runtime pack of another version is not loaded.
	OrtVersion string
	// Runtime is one of the Runtime states; Models the models loaded, in
	// the order they were; Disabled those that stopped the worker three
	// times, until RetryModel.
	Runtime  string
	Models   []string
	Disabled []string
	// RuntimeUntil is when the runtime's rest ends, while Runtime is
	// RuntimeFailed; zero otherwise. RuntimeNext is how long the rest after
	// the next giving up would be (board 184).
	RuntimeUntil time.Time
	RuntimeNext  time.Duration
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
	case errors.Is(why, ErrExited), errors.Is(why, ErrStopped):
		return StopExited
	case errors.Is(why, ErrProtocol):
		return StopProtocol
	default:
		return StopStartFailed
	}
}

// Restart policy: a worker that went away is started again after
// restartDelay. An exit while a model was being loaded or had requests with
// the worker counts against that model; one while the runtime was loaded
// counts against the runtime; only giveUpAfter other exits within
// quickWindow stop the supervisor, which then reports StateFailed, since a
// worker that cannot stay up without the runtime would only take the
// queue's jobs down with it (ADR 0047 §13).
const (
	restartDelay = time.Second
	giveUpAfter  = 3
	quickWindow  = time.Minute
)

// ErrProtocol is the reason for a worker that speaks another protocol.
var ErrProtocol = errors.New("worker: the worker speaks another protocol version")

// Supervisor keeps one worker running: it starts it, says hello, replays
// the runtime and the models into it, and starts it again when it goes
// away, until Stop or until it went away too often. Requests made while a
// worker is starting wait for it: thumbnails until its hello, model work
// until its replay.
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
	// with no request and no model kept (ModelsIdleAfter); the next request
	// starts it again. 0 keeps it running.
	IdleAfter time.Duration
	// ModelsIdleAfter, when set before Run, lets the models and the runtime
	// go after that long without model work, which frees the card; the next
	// LoadModel loads them again. 0 keeps them.
	ModelsIdleAfter time.Duration
	newTimer        func(time.Duration) *time.Timer // time.NewTimer; a test counts them

	ctrl chan struct{} // held by one control call at a time (models.go)

	mu       sync.Mutex
	state    State
	client   *Client
	up       gate        // thumbnails: lifted once a worker said hello
	ready    gate        // model work: lifted once the replay is done
	exits    []time.Time // when recent workers without the runtime went away
	stopped  bool
	finished bool // gave up or stopped: no worker will come
	quit     chan struct{}
	busy     int           // requests the running worker is answering
	lastUse  time.Time     // when the last request ended, or the worker became ready
	resting  bool          // closed for having had nothing to do
	wake     chan struct{} // a request came while resting
	models   modelState
}

// gate is where requests wait for a worker: shut while none can take them,
// lifted when one can.
type gate struct {
	ch     chan struct{}
	isShut bool
}

func (g *gate) shut() {
	if !g.isShut {
		g.ch, g.isShut = make(chan struct{}), true
	}
}

func (g *gate) lift() {
	if g.isShut {
		close(g.ch)
		g.isShut = false
	}
}

// NewSupervisor makes a supervisor for the worker at exe. It reports each
// change of state to onState, which may be nil. Run starts it.
func NewSupervisor(exe string, logs io.Writer, onState func(State)) *Supervisor {
	s := &Supervisor{
		exe: exe, logs: logs, onState: onState, delay: restartDelay, ctrl: make(chan struct{}, 1),
		state: State{State: StateStarting}, quit: make(chan struct{}), wake: make(chan struct{}, 1),
		models: newModelState(), newTimer: time.NewTimer,
	}
	s.shutGates()
	return s
}

// Failed is a supervisor that has no worker to run, for a worker that could
// not be found. It reports StateFailed with why.
func Failed(why error, onState func(State)) *Supervisor {
	s := NewSupervisor("", nil, onState)
	s.mu.Lock()
	s.finished = true
	s.state.Stop = StopNotFound
	s.liftGates()
	s.mu.Unlock()
	s.report(StateFailed, why.Error())
	return s
}

// State returns the last reported state, with the models as they are now.
func (s *Supervisor) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshot()
}

// Run starts the worker and starts it again each time it goes away, or
// when a request comes after it rested. It returns after Stop, or when it
// gave up.
func (s *Supervisor) Run() {
	s.report(StateStarting, "")
	for {
		cl, err := s.begin()
		if err == nil {
			if err = s.serve(cl); err == nil {
				if !s.rest() {
					return
				}
				continue
			}
		}
		if !s.lost(cl, err) {
			return
		}
	}
}

// begin starts a worker, hands it out for thumbnails once it said hello,
// and replays the runtime and the models into it before it hands it out
// for model work. It returns the worker it started, if any, and what went
// wrong.
func (s *Supervisor) begin() (*Client, error) {
	cl, hello, err := s.launch()
	if err != nil {
		return nil, err
	}
	if !s.use(cl, hello) {
		return nil, ErrStopped
	}
	if err := s.replay(cl); err != nil {
		return cl, err
	}
	s.mu.Lock()
	if s.client == cl {
		s.ready.lift()
	}
	s.mu.Unlock()
	return cl, nil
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

// use makes cl the worker that answers thumbnails, unless Stop came first.
func (s *Supervisor) use(cl *Client, hello c.HelloResult) bool {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		_ = cl.Close()
		return false
	}
	s.client, s.lastUse = cl, time.Now()
	s.state.Version, s.state.Formats, s.state.OrtVersion = hello.Version, hello.Formats, hello.OrtVersion
	s.up.lift()
	s.mu.Unlock()
	s.report(StateReady, hello.Version)
	return true
}

// lost answers a worker that went away, or one that did not start (cl
// nil): it waits and returns true to start another, or gives up and
// returns false. A worker the app asked to restart is started again at
// once and counted nowhere.
func (s *Supervisor) lost(cl *Client, why error) bool {
	broken := s.packBroken(cl)
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return false
	}
	s.client = nil
	s.shutGates()
	if cl != nil && cl == s.models.retired {
		s.models.retired = nil
		s.mu.Unlock()
		s.report(StateStarting, "")
		return true
	}
	s.state.Stop = stopCode(why)
	if broken {
		s.models.drop() // the next load checks the pack again, and refuses it
	} else if s.count(cl, time.Now()) {
		s.finished = true
		s.liftGates()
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

// count counts an exit against what was with the worker (ADR 0047 §13):
// the models whose load or requests were in flight, else the runtime when
// it was loaded, else the worker. It reports whether the worker has gone
// away too often to start again. Called with mu held.
func (s *Supervisor) count(cl *Client, now time.Time) bool {
	var lost Lost
	if cl != nil {
		lost = cl.Lost()
	}
	if len(lost.Models) > 0 {
		for _, m := range lost.Models {
			s.models.crashed(m)
		}
		return false
	}
	if lost.Runtime || s.models.runtimeOn {
		s.models.runtimeExited(now)
		return false
	}
	s.exits = append(recent(s.exits, now), now)
	return len(s.exits) >= giveUpAfter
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
	cl, err := s.hold(ctx, lane{})
	if err == nil {
		s.letGo(lane{})
	}
	return cl, err
}

// lane is what a request waits for: thumbnails for a worker that said
// hello, model work (forModels) for one whose replay is done, and a
// model's requests for that model not to be disabled.
type lane struct {
	forModels bool
	model     string
}

// hold returns the running worker and keeps it from resting until letGo,
// waiting while one starts, and waking one that rests.
func (s *Supervisor) hold(ctx context.Context, l lane) (*Client, error) {
	for {
		cl, wait, err := s.take(l)
		if cl != nil || err != nil {
			return cl, err
		}
		select {
		case <-wait:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// take hands out the running worker, held, or the gate to wait at.
func (s *Supervisor) take(l lane) (*Client, <-chan struct{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if l.forModels {
		if err := s.models.refuse(l.model, time.Now()); err != nil {
			return nil, nil, err
		}
	}
	g := &s.up
	if l.forModels {
		g = &s.ready
	}
	if cl := s.client; cl != nil && !cl.ended() && !g.isShut {
		s.busy++
		if l.forModels {
			s.models.busy++
		}
		return cl, nil, nil
	}
	if s.client != nil && s.client.ended() { // it went away; Run has not seen it yet
		s.client = nil
		s.shutGates()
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
	return nil, g.ch, nil
}

// letGo ends a request that hold began.
func (s *Supervisor) letGo(l lane) {
	s.mu.Lock()
	s.busy--
	s.lastUse = time.Now()
	if l.forModels {
		s.models.requestEnded(s.lastUse)
	}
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
	return onLane(ctx, s, lane{}, func(cl *Client) (c.ThumbnailResult, error) { return cl.Thumbnail(ctx, p) })
}

// Header asks the running worker for a file's header, waiting while one
// starts.
func (s *Supervisor) Header(ctx context.Context, p c.HeaderParams) (c.HeaderResult, error) {
	return onLane(ctx, s, lane{}, func(cl *Client) (c.HeaderResult, error) { return cl.Header(ctx, p) })
}

// Stop closes the worker and starts no other.
func (s *Supervisor) Stop() { s.StopWithin(CloseGrace) }

// StopWithin closes the worker, killing it if it has not exited after
// grace (0 kills it at once), and starts no other. It returns once the
// worker has gone; a second call returns at once.
func (s *Supervisor) StopWithin(grace time.Duration) {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	cl := s.client
	s.client, s.stopped, s.finished = nil, true, true
	s.liftGates()
	close(s.quit)
	s.mu.Unlock()
	if cl != nil {
		_ = cl.CloseWithin(grace)
	}
}

// shutGates and liftGates make requests of both kinds wait, or let them
// go. Both are called with mu held.
func (s *Supervisor) shutGates() {
	s.up.shut()
	s.ready.shut()
}

func (s *Supervisor) liftGates() {
	s.up.lift()
	s.ready.lift()
}

func (s *Supervisor) report(state, message string) {
	s.mu.Lock()
	s.state.State, s.state.Message = state, message
	snapshot := s.snapshot()
	s.mu.Unlock()
	if s.onState != nil {
		s.onState(snapshot)
	}
}

// reportModels tells onState the models loaded now, after a load or an
// unload: the state is the same, the list is not (the queue's "Models
// loaded", board 6).
func (s *Supervisor) reportModels() {
	s.mu.Lock()
	snapshot := s.snapshot()
	s.mu.Unlock()
	if s.onState != nil {
		s.onState(snapshot)
	}
}

// snapshot is the state with the models as they are now. Called with mu
// held.
func (s *Supervisor) snapshot() State {
	st := s.state
	st.Runtime, st.Models, st.Disabled = s.models.report()
	st.RuntimeUntil, st.RuntimeNext = s.models.resting()
	return st
}
