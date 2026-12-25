package worker

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// ErrModelDisabled is returned for a model that stopped the worker three
// times: it is not loaded or replayed, and its requests are refused, until
// RetryModel (ADR 0047 §13, "Try again").
var ErrModelDisabled = errors.New("worker: the model stopped the worker three times and is disabled")

// ErrRuntimeFailed is returned for model work while the worker runs without
// the runtime because it kept stopping with it: for a rest that doubles at
// each giving up (runtimeRest), or until RetryRuntime.
var ErrRuntimeFailed = errors.New("worker: the model runtime keeps stopping the worker")

// ErrPackBroken is returned when the runtime pack's files are wrong or
// missing: load_runtime is not sent (ADR 0047 §16).
var ErrPackBroken = errors.New("worker: the runtime pack's files are wrong or missing")

// modelFailures is how many exits a model may cause before it is disabled.
const modelFailures = 3

// runtimeRest is how long the worker runs without the runtime after it kept
// stopping with it, before model work may load it again; each giving up
// doubles it, to runtimeRestMax, and the owner's RetryRuntime sets it back.
const (
	runtimeRest    = 15 * time.Minute
	runtimeRestMax = 4 * time.Hour
)

// modelState is what the supervisor keeps of the runtime and the models
// to replay them into each worker it starts, and how often each stopped
// one. It is guarded by the supervisor's mu.
type modelState struct {
	pack      *c.LoadRuntimeParams // the runtime last loaded; kept when the card is freed
	runtimeOn bool                 // load pack into each worker started
	failed    bool                 // RuntimeFailed
	retryAt   time.Time            // when failed ends of itself
	rest      time.Duration        // the rest after the next giving up
	exits     []time.Time          // recent exits while the runtime was loaded
	loaded    []c.LoadModelParams  // replayed in this order
	crashes   map[string]int
	disabled  map[string]bool
	busy      int           // model requests with the worker
	lastUse   time.Time     // when the last model request ended, or a loaded model was asked for
	drained   chan struct{} // closed when busy returns to 0; nil unless waited for
	retired   *Client       // a worker the app asked to restart: its exit is not counted
	// check verifies the pack's files before each load_runtime; nil
	// trusts them.
	check func(context.Context, c.LoadRuntimeParams) error
	// source names the pack installed now, for the first load of a model
	// when no runtime was loaded yet; nil names none.
	source func() (c.LoadRuntimeParams, bool)
}

func newModelState() modelState {
	return modelState{crashes: map[string]int{}, disabled: map[string]bool{}, rest: runtimeRest}
}

// refuse is why model work cannot go to the worker at all, or nil. The
// runtime's rest ends here, at the first model work after it.
func (m *modelState) refuse(model string, now time.Time) error {
	if m.failed && !now.Before(m.retryAt) {
		m.retry()
	}
	switch {
	case m.failed:
		return ErrRuntimeFailed
	case model != "" && m.disabled[model]:
		return ErrModelDisabled
	}
	return nil
}

// crashed counts an exit against a model, and disables it at the third.
func (m *modelState) crashed(model string) {
	m.crashes[model]++
	if m.crashes[model] >= modelFailures {
		m.disabled[model] = true
		m.forget(model)
	}
}

// runtimeExited counts an exit while the runtime was loaded; at the third
// within quickWindow the worker runs without it.
func (m *modelState) runtimeExited(now time.Time) {
	m.exits = append(recent(m.exits, now), now)
	if len(m.exits) >= giveUpAfter {
		m.drop()
		m.failed, m.exits = true, nil
		m.retryAt, m.rest = now.Add(m.rest), min(2*m.rest, runtimeRestMax)
	}
}

// retry lets the runtime load again; the next LoadModel loads it.
func (m *modelState) retry() {
	m.failed, m.exits = false, nil
}

// drop stops loading the runtime and the models into new workers; the pack
// is kept, so the next LoadModel loads it again.
func (m *modelState) drop() {
	m.runtimeOn, m.loaded = false, nil
}

func (m *modelState) forget(model string) {
	m.loaded = slices.DeleteFunc(m.loaded, func(p c.LoadModelParams) bool { return p.Model == model })
}

// remember records a model as loaded, in place of an older load of it.
func (m *modelState) remember(p c.LoadModelParams) {
	m.forget(p.Model)
	m.loaded = append(m.loaded, p)
}

// holds says whether a model is loaded with exactly these params, and
// whether it is loaded at all.
func (m *modelState) holds(p c.LoadModelParams) (same, loaded bool) {
	for _, have := range m.loaded {
		if have.Model == p.Model {
			return reflect.DeepEqual(have, p), true
		}
	}
	return false, false
}

// requestEnded ends one model request, at now.
func (m *modelState) requestEnded(now time.Time) {
	m.busy--
	m.lastUse = now
	if m.busy == 0 && m.drained != nil {
		close(m.drained)
		m.drained = nil
	}
}

// report is the runtime's state, the models loaded and those disabled.
func (m *modelState) report() (runtime string, models, disabled []string) {
	runtime = RuntimeOff
	switch {
	case m.failed:
		runtime = RuntimeFailed
	case m.runtimeOn:
		runtime = RuntimeLoaded
	}
	for _, p := range m.loaded {
		models = append(models, p.Model)
	}
	for id := range m.disabled {
		disabled = append(disabled, id)
	}
	slices.Sort(disabled)
	return runtime, models, disabled
}

// resting is when the runtime's rest ends and how long the next one would
// be, while the worker runs without it; zero while it does not.
func (m *modelState) resting() (until time.Time, next time.Duration) {
	if !m.failed {
		return time.Time{}, 0
	}
	return m.retryAt, m.rest
}

// replay loads the runtime and the models into a new worker, in the order
// they were loaded. A worker that goes away during it is returned as an
// error, and counted by lost against what was loading; a load the worker
// refuses (the pack gone, a model's file missing) is dropped, not retried.
func (s *Supervisor) replay(cl *Client) error {
	s.mu.Lock()
	var pack *c.LoadRuntimeParams
	if s.models.runtimeOn {
		pack = s.models.pack
	}
	models := slices.Clone(s.models.loaded)
	s.mu.Unlock()
	if pack == nil {
		return nil
	}
	ctx := context.Background() // bounded by each request's deadline
	if err := s.checkPack(ctx, *pack); err != nil {
		return s.replayFailed(err, func() { s.models.drop() })
	}
	if _, err := cl.LoadRuntime(ctx, *pack); err != nil {
		return s.replayFailed(err, func() { s.models.drop() })
	}
	for _, p := range models {
		if err := cl.LoadModel(ctx, p); err != nil {
			if err := s.replayFailed(err, func() { s.models.forget(p.Model) }); err != nil {
				return err
			}
		}
	}
	return nil
}

// replayFailed returns err when the worker went away, and otherwise drops
// what failed to load.
func (s *Supervisor) replayFailed(err error, drop func()) error {
	if errors.Is(err, ErrStopped) {
		return err
	}
	s.mu.Lock()
	drop()
	s.mu.Unlock()
	return nil
}

// lockCtrl takes the turn of control calls: one at a time, so a load and
// a restart that frees the card never cross.
func (s *Supervisor) lockCtrl(ctx context.Context) (func(), error) {
	select {
	case s.ctrl <- struct{}{}:
		return func() { <-s.ctrl }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// tryCtrl takes the turn of control calls when no other has it.
func (s *Supervisor) tryCtrl() (func(), bool) {
	select {
	case s.ctrl <- struct{}{}:
		return func() { <-s.ctrl }, true
	default:
		return nil, false
	}
}

// inTurn runs a load in the turn of control calls. A caller whose ctx ends
// is let go at once, but the worker goes on with a load sent to it, so the
// call goes on too: it keeps the turn until the answer came and what is
// loaded was recorded. An unload that follows then waits for the load, and
// finds the model.
func inTurn[R any](ctx context.Context, s *Supervisor, call func() (R, error)) (R, error) {
	type answer struct {
		r   R
		err error
	}
	var none R
	unlock, err := s.lockCtrl(ctx)
	if err != nil {
		return none, err
	}
	done := make(chan answer, 1)
	go func() {
		r, err := call()
		unlock()
		done <- answer{r, err}
	}()
	select {
	case a := <-done:
		return a.r, a.err
	case <-ctx.Done():
		return none, ctx.Err()
	}
}

// LoadRuntime loads the model runtime into the worker and keeps it, to
// load into every worker started after this one.
func (s *Supervisor) LoadRuntime(ctx context.Context, p c.LoadRuntimeParams) (c.LoadRuntimeResult, error) {
	return inTurn(ctx, s, func() (c.LoadRuntimeResult, error) { return s.loadRuntime(ctx, p) })
}

func (s *Supervisor) loadRuntime(ctx context.Context, p c.LoadRuntimeParams) (c.LoadRuntimeResult, error) {
	if err := s.checkPack(ctx, p); err != nil {
		return c.LoadRuntimeResult{}, err
	}
	return onModels(ctx, s, "", func(cl *Client) (c.LoadRuntimeResult, error) {
		r, err := cl.LoadRuntime(context.WithoutCancel(ctx), p) // bounded by its deadline (inTurn)
		if err == nil {
			s.mu.Lock()
			s.models.pack, s.models.runtimeOn = &p, true
			s.mu.Unlock()
		}
		return r, err
	})
}

// LoadModel loads a model unless it is loaded with the same params, and
// keeps it to replay after a restart. The runtime is loaded first when the
// card was freed since. A disabled model is refused with ErrModelDisabled.
func (s *Supervisor) LoadModel(ctx context.Context, p c.LoadModelParams) error {
	_, err := inTurn(ctx, s, func() (struct{}, error) { return s.loadModel(ctx, p) })
	return err
}

func (s *Supervisor) loadModel(ctx context.Context, p c.LoadModelParams) (none struct{}, err error) {
	now := time.Now()
	s.mu.Lock()
	same, loaded := s.models.holds(p)
	err = s.models.refuse(p.Model, now)
	if same {
		s.models.lastUse = now // its work follows: it is not let go as idle in between
	}
	s.mu.Unlock()
	if err != nil || same {
		return none, err
	}
	return onModels(ctx, s, p.Model, func(cl *Client) (struct{}, error) {
		return none, s.load(ctx, cl, p, loaded)
	})
}

// load sends the runtime when it is not loaded, then the model, unloading
// an older load of it first. What was sent is waited for whatever becomes
// of ctx, so what the worker holds is recorded (inTurn).
func (s *Supervisor) load(ctx context.Context, cl *Client, p c.LoadModelParams, loaded bool) error {
	if err := s.ensureRuntime(ctx, cl); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		s.reportModels() // the runtime may be loaded now
		return err       // given up before the model was sent
	}
	sent := context.WithoutCancel(ctx) // each call is bounded by its deadline
	if loaded {
		if err := cl.UnloadModel(sent, p.Model); err != nil {
			return err
		}
		s.mu.Lock()
		s.models.forget(p.Model)
		s.mu.Unlock()
	}
	if err := cl.LoadModel(sent, p); err != nil {
		return err
	}
	s.mu.Lock()
	s.models.remember(p)
	s.mu.Unlock()
	s.reportModels()
	return nil
}

// ensureRuntime loads the kept runtime into cl when it is not loaded.
func (s *Supervisor) ensureRuntime(ctx context.Context, cl *Client) error {
	s.mu.Lock()
	on, pack := s.models.runtimeOn, s.models.pack
	s.mu.Unlock()
	if on {
		return nil
	}
	if pack == nil {
		pack = s.installedPack()
	}
	if pack == nil {
		return &c.WorkerError{Code: c.ErrNoRuntime, Message: "no model runtime has been loaded"}
	}
	if err := s.checkPack(ctx, *pack); err != nil {
		return err
	}
	if _, err := cl.LoadRuntime(context.WithoutCancel(ctx), *pack); err != nil {
		return err
	}
	s.mu.Lock()
	s.models.pack, s.models.runtimeOn = pack, true
	s.mu.Unlock()
	return nil
}

// installedPack is the pack the source names, nil for none. Called
// without mu: the source may read the library.
func (s *Supervisor) installedPack() *c.LoadRuntimeParams {
	s.mu.Lock()
	source := s.models.source
	s.mu.Unlock()
	if source == nil {
		return nil
	}
	if p, ok := source(); ok {
		return &p
	}
	return nil
}

// UnloadModel unloads a model and stops replaying it. A model that is not
// loaded, or a worker that is not running, needs nothing more.
func (s *Supervisor) UnloadModel(ctx context.Context, model string) error {
	unlock, err := s.lockCtrl(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	s.mu.Lock()
	_, loaded := s.models.holds(c.LoadModelParams{Model: model})
	s.models.forget(model)
	cl := s.client
	if s.ready.isShut {
		cl = nil
	}
	s.mu.Unlock()
	if loaded {
		defer s.reportModels()
	}
	if !loaded || cl == nil {
		return nil
	}
	err = cl.UnloadModel(ctx, model)
	if errors.Is(err, ErrStopped) {
		return nil // the next worker does not load it
	}
	return err
}

// Embed asks the worker for one input's embedding, once the replay of a
// new worker is done.
func (s *Supervisor) Embed(ctx context.Context, p c.EmbedParams) (c.EmbedReply, error) {
	return onModels(ctx, s, p.Model, func(cl *Client) (c.EmbedReply, error) { return cl.Embed(ctx, p) })
}

// Tag asks the worker for one input's tags, once the replay of a new
// worker is done.
func (s *Supervisor) Tag(ctx context.Context, p c.TagParams) (c.TagReply, error) {
	return onModels(ctx, s, p.Model, func(cl *Client) (c.TagReply, error) { return cl.Tag(ctx, p) })
}

// Detect asks the worker for a detector's outputs for one picture, once
// the replay of a new worker is done.
func (s *Supervisor) Detect(ctx context.Context, p c.DetectParams) (c.DetectReply, error) {
	return onModels(ctx, s, p.Model, func(cl *Client) (c.DetectReply, error) { return cl.Detect(ctx, p) })
}

// onModels is onLane for model work on model.
func onModels[R any](ctx context.Context, s *Supervisor, model string, call func(*Client) (R, error)) (R, error) {
	return onLane(ctx, s, lane{forModels: true, model: model}, call)
}

// onLane runs call on the worker once it takes work of the lane, holding
// it from resting meanwhile.
func onLane[R any](ctx context.Context, s *Supervisor, l lane, call func(*Client) (R, error)) (R, error) {
	cl, err := s.hold(ctx, l)
	if err != nil {
		var zero R
		return zero, err
	}
	defer s.letGo(l)
	return call(cl)
}

// RestartWithoutRuntime frees the graphics card at once (ADR 0047 §12):
// once the model requests with the worker have ended, it forgets the
// models, closes the worker and starts another without the runtime, which
// ends the CUDA context too. Thumbnails wait for about a second. The exit
// is not counted, and the next LoadModel loads the runtime again. A new
// pack and a move of the models folder restart the same way.
func (s *Supervisor) RestartWithoutRuntime(ctx context.Context) error {
	unlock, err := s.lockCtrl(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	s.mu.Lock()
	s.ready.shut() // no new model work while the batch in flight ends
	wait := s.waitDrained()
	s.mu.Unlock()
	select {
	case <-wait:
	case <-ctx.Done():
		s.mu.Lock()
		if s.client != nil && !s.client.ended() {
			s.ready.lift()
		}
		s.mu.Unlock()
		return ctx.Err()
	}
	s.retire()
	return nil
}

// waitDrained is closed once no model request is with the worker. Called
// with mu held.
func (s *Supervisor) waitDrained() <-chan struct{} {
	if s.models.busy == 0 {
		done := make(chan struct{})
		close(done)
		return done
	}
	if s.models.drained == nil {
		s.models.drained = make(chan struct{})
	}
	return s.models.drained
}

// retire forgets the runtime and the models and closes the running worker
// as one the app asked to restart.
func (s *Supervisor) retire() {
	s.mu.Lock()
	cl := s.dropWorker()
	s.mu.Unlock()
	if cl != nil {
		_ = cl.Close()
	}
}

// dropWorker forgets the runtime and the models and stops handing out the
// running worker, nil for none, which the caller closes: its exit is one
// the app asked for. Called with mu held.
func (s *Supervisor) dropWorker() *Client {
	s.models.drop()
	cl := s.client
	if cl != nil {
		s.client, s.models.retired = nil, cl
		s.shutGates()
	}
	return cl
}

// RetryModel lets a disabled model load again, with its count of exits
// back at none ("Try again").
func (s *Supervisor) RetryModel(model string) {
	s.mu.Lock()
	delete(s.models.disabled, model)
	delete(s.models.crashes, model)
	s.mu.Unlock()
}

// RetryRuntime lets the runtime load again after it kept stopping the
// worker, before its rest is over, and sets the rest back to the first
// one; the next LoadModel loads it. The owner's "Start again" calls it.
func (s *Supervisor) RetryRuntime() {
	s.mu.Lock()
	s.models.retry()
	s.models.rest = runtimeRest
	s.mu.Unlock()
	s.reportModels() // the runtime is off now, no longer failed
}

// SetPackCheck sets what verifies the runtime pack's files before each
// load_runtime, the first load, the load after the card was freed and the
// replay alike, and after a worker went away during a load_runtime or a
// load_model: a pack found broken then counts the exit against nothing
// (ADR 0047 §16). nil trusts the files.
func (s *Supervisor) SetPackCheck(check func(context.Context, c.LoadRuntimeParams) error) {
	s.mu.Lock()
	s.models.check = check
	s.mu.Unlock()
}

// SetPackSource sets what names the runtime pack installed now: the first
// LoadModel loads it when no LoadRuntime came before, as at the app's
// start, where the models in their roles load without the model manager
// (ADR 0047 §16). nil names none, and a model then needs LoadRuntime first.
func (s *Supervisor) SetPackSource(source func() (c.LoadRuntimeParams, bool)) {
	s.mu.Lock()
	s.models.source = source
	s.mu.Unlock()
}

// SetPack points the kept runtime at another folder, without loading it:
// the pack moved with the models folder while the worker ran without it.
// The next load_runtime, of a load or a replay, uses it.
func (s *Supervisor) SetPack(p c.LoadRuntimeParams) {
	s.mu.Lock()
	if s.models.pack != nil {
		s.models.pack = &p
	}
	s.mu.Unlock()
}

// checkPack verifies the pack's files, as ErrPackBroken when they are
// wrong. Called without mu: a check may hash a file.
func (s *Supervisor) checkPack(ctx context.Context, p c.LoadRuntimeParams) error {
	s.mu.Lock()
	check := s.models.check
	s.mu.Unlock()
	if check == nil {
		return nil
	}
	if err := check(ctx, p); err != nil {
		return fmt.Errorf("%w: %w", ErrPackBroken, err)
	}
	return nil
}

// packBroken says whether a worker went away while loading the runtime or
// a model with a pack that the check now finds broken: then the exit is
// the pack's, not a model's. Called without mu.
func (s *Supervisor) packBroken(cl *Client) bool {
	if cl == nil {
		return false
	}
	lost := cl.Lost()
	if !lost.Runtime && !lost.Loading {
		return false
	}
	s.mu.Lock()
	pack := s.models.pack
	s.mu.Unlock()
	return pack != nil && s.checkPack(context.Background(), *pack) != nil
}
