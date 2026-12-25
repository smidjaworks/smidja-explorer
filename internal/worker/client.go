// Package worker is the app's side of the worker protocol (ADR 0005, 0006):
// it starts smidja-worker.exe, writes one JSON request per line to its stdin and
// matches the replies on its stdout by ID.
//
// Every request has a deadline of its own, kept even when its caller stops
// waiting: one that passes it means a hung decoder, and the worker is
// killed. One that waits behind the opening of its model's text half has its
// time from the end of the open. At most MaxInFlight thumbnails and
// MaxModelInFlight model requests are with the worker at once; control
// methods are not counted.
// Supervisor restarts a worker that went away, and replays the runtime and
// the models into the new one.
//
// Each call that got a reply is counted in internal/metrics under its
// method, from the request sent to the reply (ADR 0075). The supervisor
// also counts exits per model. process.go starts llama-server
// beside the worker (ADR 0059).
package worker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/metrics"
	"reflib/internal/platform/program"
)

// ExeName is the worker's file name on this system (smidja-worker.exe on
// Windows).
var ExeName = program.File("smidja-worker")

// ErrStopped is returned for a request that was waiting when the worker
// exited, and for every request after that.
var ErrStopped = errors.New("worker: the worker process has stopped")

// ErrHung is returned for a request that passed its deadline. The worker
// was killed for it, so it is also ErrStopped.
var ErrHung = fmt.Errorf("%w: a request passed its deadline", ErrStopped)

// MaxInFlight is how many thumbnails the worker holds at once. A request
// over it waits for one to end. The worker decodes on as many threads as
// the cores; eight keep it busy without a long queue in it.
const MaxInFlight = 8

// MaxModelInFlight is how many embed, tag and detect requests the worker holds at
// once, beside the thumbnails: two batches of 16, so the backlog can fill a
// batch while the other runs, and model work never takes a thumbnail's
// place (ADR 0047 §13).
const MaxModelInFlight = 32

// deadlines is how long each method may take. A file the decoder takes
// longer over is treated as one that crashed it.
var deadlines = map[string]time.Duration{
	c.MethodHello:       10 * time.Second,
	c.MethodThumbnail:   60 * time.Second,
	c.MethodHeader:      60 * time.Second,
	c.MethodLoadRuntime: 2 * time.Minute,
	c.MethodLoadModel:   5 * time.Minute,
	c.MethodUnloadModel: 30 * time.Second,
	c.MethodEmbed:       60 * time.Second,
	c.MethodTag:         60 * time.Second,
	c.MethodDetect:      60 * time.Second,
}

// Locate finds the worker: the REFLIB_WORKER variable if set, else the file
// beside the running program, else bin/ under the current folder (which is
// where `wails3 dev` leaves it).
func Locate() (string, error) {
	if p := os.Getenv("REFLIB_WORKER"); p != "" {
		return p, nil
	}
	var tried []string
	if self, err := os.Executable(); err == nil {
		tried = append(tried, filepath.Join(filepath.Dir(self), ExeName))
	}
	tried = append(tried, filepath.Join("bin", ExeName))
	for _, p := range tried {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("worker: %s not found (looked in %v)", ExeName, tried)
}

// Client is one running worker process.
type Client struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stderr *stderrLog

	writeMu sync.Mutex // one request line at a time

	deadlines  map[string]time.Duration // a copy, for tests to shorten
	slots      chan struct{}            // one per thumbnail with the worker
	modelSlots chan struct{}            // one per embed or tag with the worker

	mu      sync.Mutex
	nextID  int64
	pending map[int64]flight
	stopped bool
	hung    int64 // the request the worker was killed for
	lost    Lost  // what was with the worker when it went away

	done chan struct{} // closed when the process has exited
}

// flight is a request with the worker: where its reply goes, the timer
// that kills the worker if the reply does not come, the slot it holds (nil
// for a control method), and what it was.
type flight struct {
	reply  chan c.Response // buffered: a reply nobody waits for is dropped
	timer  *time.Timer
	slots  chan struct{}
	method string
	model  string        // the model it is about, "" for none
	limit  time.Duration // how long the worker may take over it
	opens  bool          // it may open the model's text half first (embedDeadline)
	sent   time.Time
	// freed is when the last request that may have kept it waiting behind
	// an open was answered; zero for none (due).
	freed time.Time
}

// Lost is what was with a worker when it went away: whether a load_runtime
// was, whether a load_model was, and the models whose load_model, embed or
// tag were, each once. The supervisor counts the exit against them (ADR
// 0047 §13).
type Lost struct {
	Runtime bool
	Loading bool
	Models  []string
}

// Start launches the worker. Its stderr, which carries only log lines, is
// copied to logs a line at a time, with the time and the process ID.
// prepare, when not nil, is given the command before it starts: the
// platform's WindowlessChild. Extra arguments are passed to the worker as they
// are.
func Start(exe string, logs io.Writer, prepare func(*exec.Cmd), args ...string) (*Client, error) {
	var stdin io.WriteCloser
	var stdout io.ReadCloser
	cmd, stderr, err := startLogged(workerName, exe, args, logs, prepare, func(cmd *exec.Cmd, out *stderrLog) error {
		var err error
		if stdin, err = cmd.StdinPipe(); err != nil {
			return err
		}
		if stdout, err = cmd.StdoutPipe(); err != nil {
			return err
		}
		cmd.Stderr = out
		return nil
	})
	if err != nil {
		return nil, err
	}
	cl := &Client{
		cmd: cmd, stdin: stdin, stderr: stderr, deadlines: maps.Clone(deadlines),
		slots: make(chan struct{}, MaxInFlight), modelSlots: make(chan struct{}, MaxModelInFlight),
		pending: map[int64]flight{}, done: make(chan struct{}),
	}
	go cl.read(stdout)
	return cl, nil
}

// PID returns the worker's process ID.
func (cl *Client) PID() int { return cl.cmd.Process.Pid }

// Done is closed when the worker process has exited, for any reason.
func (cl *Client) Done() <-chan struct{} { return cl.done }

func (cl *Client) read(stdout io.Reader) {
	r := bufio.NewReaderSize(stdout, 64<<10)
	for {
		line, err := r.ReadBytes('\n')
		var resp c.Response
		if len(line) > 1 {
			if bad := json.Unmarshal(line, &resp); bad != nil {
				logger.Warn("a reply of the worker cannot be read; its request ends at its time limit", "bytes", len(line), "err", bad)
			} else if f, ok := cl.land(resp.ID); ok {
				f.reply <- resp
			}
		}
		if err != nil {
			break
		}
	}
	cl.mu.Lock()
	cl.stopped = true
	cl.lost = lostOf(cl.pending)
	for id, f := range cl.pending {
		f.timer.Stop()
		close(f.reply)
		delete(cl.pending, id)
		f.free()
	}
	cl.mu.Unlock()
	_ = cl.cmd.Wait()
	cl.stderr.flush()
	close(cl.done)
}

// lostOf is what the requests still waiting were about.
func lostOf(pending map[int64]flight) Lost {
	var l Lost
	seen := map[string]bool{}
	for _, f := range pending {
		switch f.method {
		case c.MethodLoadRuntime:
			l.Runtime = true
		case c.MethodLoadModel:
			l.Loading = true
		}
		if f.model != "" && f.method != c.MethodUnloadModel && !seen[f.model] {
			seen[f.model] = true
			l.Models = append(l.Models, f.model)
		}
	}
	slices.Sort(l.Models)
	return l
}

// Lost says what was with the worker when it went away. It is set once Done
// is closed.
func (cl *Client) Lost() Lost {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	return cl.lost
}

// free gives back the slot a request held.
func (f flight) free() {
	if f.slots != nil {
		<-f.slots
	}
}

// ended is whether the worker has gone away, or is going.
func (cl *Client) ended() bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	return cl.stopped
}

// land ends the flight of a request whose reply came, and frees its slot.
func (cl *Client) land(id int64) (flight, bool) {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	f, ok := cl.pending[id]
	if ok {
		f.timer.Stop()
		delete(cl.pending, id)
		f.free()
		cl.openEnded(f)
	}
	return f, ok
}

// call sends one request and waits for its reply. A cancelled context stops
// the waiting; the request stays with the worker, keeps its slot and its
// deadline, and its reply is dropped. model names the model the request is
// about, "" for none.
func (cl *Client) call(ctx context.Context, method, model string, params, result any) error {
	return cl.fly(ctx, flight{method: method, model: model, limit: cl.deadline(method)}, params, result)
}

// fly is call for a request described by f: its method, its model, the time
// the worker may take over it, and whether it may open the model.
func (cl *Client) fly(ctx context.Context, f flight, params, result any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	f.slots = cl.slotsOf(f.method)
	if err := cl.acquire(ctx, f.slots); err != nil {
		return err
	}
	sent := time.Now()
	id, reply, err := cl.send(f, raw)
	if err != nil {
		return err
	}
	select {
	case resp, ok := <-reply:
		if !ok {
			return cl.lostErr(id)
		}
		metrics.Default.Timing(metrics.WorkerCall, f.method).Since(sent)
		if resp.Error != nil {
			return resp.Error
		}
		if result == nil {
			return nil
		}
		return json.Unmarshal(resp.Result, result)
	case <-ctx.Done():
		return ctx.Err()
	}
}

// slotsOf are the slots a method's requests take turns for: thumbnails and
// model work apart, control methods none.
func (cl *Client) slotsOf(method string) chan struct{} {
	switch method {
	case c.MethodThumbnail, c.MethodHeader:
		return cl.slots
	case c.MethodEmbed, c.MethodTag, c.MethodDetect:
		return cl.modelSlots
	default:
		return nil
	}
}

// acquire waits for a slot of the lane, when it has one.
func (cl *Client) acquire(ctx context.Context, slots chan struct{}) error {
	if slots == nil {
		return nil
	}
	select {
	case slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-cl.done:
		return ErrStopped
	}
}

// send puts a request in flight, with its slot already taken, and writes it.
func (cl *Client) send(f flight, params json.RawMessage) (int64, chan c.Response, error) {
	cl.mu.Lock()
	if cl.stopped {
		cl.mu.Unlock()
		f.free()
		return 0, nil, ErrStopped
	}
	cl.nextID++
	id := cl.nextID
	f.reply, f.sent = make(chan c.Response, 1), time.Now()
	f.timer = time.AfterFunc(f.limit, func() { cl.overdue(id) })
	cl.pending[id] = f
	cl.mu.Unlock()

	line, err := json.Marshal(c.Request{ID: id, Method: f.method, Params: params})
	if err != nil { // the request's fault, not the worker's
		cl.land(id)
		return 0, nil, err
	}
	cl.writeMu.Lock()
	_, err = cl.stdin.Write(append(line, '\n'))
	cl.writeMu.Unlock()
	if err != nil {
		cl.land(id)
		logger.Warn("a request did not reach the worker", "method", f.method, "err", err)
		return 0, nil, ErrStopped
	}
	return id, f.reply, nil
}

// embedDeadline is how long an embed may take. Text may first open the
// model's text half, which the worker opens on its first use and again
// after it has rested (ADR 0059): an open is a load, and under a busy card
// takes far longer than an embed, so text has load_model's time. A slow
// open is never taken for a hang, neither by the text nor by what waits
// behind it (due).
func (cl *Client) embedDeadline(in c.InputParams) time.Duration {
	if in.Kind == c.InputTokens {
		return max(cl.deadline(c.MethodEmbed), cl.deadline(c.MethodLoadModel))
	}
	return cl.deadline(c.MethodEmbed)
}

func (cl *Client) deadline(method string) time.Duration {
	if d, ok := cl.deadlines[method]; ok {
		return d
	}
	return time.Minute
}

// waitsBehind says whether f may wait for the open g does. The text half is
// opened on the model's one inference thread, where its other embeds queue,
// and unload_model waits for that thread to end. A request that may open it
// itself has the time for it already, and is never given more, so a worker
// that hangs in an open is noticed at that request's deadline.
func waitsBehind(f, g flight) bool {
	return g.opens && !f.opens && f.model != "" && f.model == g.model
}

// due is when a request counts as hung: its limit after it was sent, or
// after the last open it waited behind. While one is with the worker, that
// one's own deadline comes first. No more than one load's time is added in
// all, so a steady run of text cannot hide a hang for good. The lock is held.
func (cl *Client) due(f flight) time.Time {
	from := f.sent
	if f.freed.After(from) {
		from = f.freed
	}
	for _, g := range cl.pending {
		if end := g.sent.Add(g.limit); waitsBehind(f, g) && end.After(from) {
			from = end
		}
	}
	if most := f.sent.Add(cl.deadline(c.MethodLoadModel)); from.After(most) {
		from = most
	}
	return from.Add(f.limit)
}

// openEnded gives the requests that waited behind g, which was answered,
// their time from now. The lock is held.
func (cl *Client) openEnded(g flight) {
	for id, f := range cl.pending {
		if waitsBehind(f, g) {
			f.freed = time.Now()
			cl.pending[id] = f
			f.timer.Reset(time.Until(cl.due(f)))
		}
	}
}

// overdue kills the worker for a request that passed its deadline, or waits
// on when the request was held behind an open.
func (cl *Client) overdue(id int64) {
	cl.mu.Lock()
	f, waiting := cl.pending[id]
	if waiting {
		if left := time.Until(cl.due(f)); left > 0 {
			f.timer.Reset(left)
			cl.mu.Unlock()
			return
		}
	}
	if waiting && cl.hung == 0 {
		cl.hung = id
	}
	cl.mu.Unlock()
	if waiting {
		_ = cl.cmd.Process.Kill()
	}
}

// Hung says whether the worker was killed for a request that passed its
// deadline.
func (cl *Client) Hung() bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	return cl.hung != 0
}

// lostErr is the error for a request whose worker went away: ErrHung for
// the one it was killed for.
func (cl *Client) lostErr(id int64) error {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	if cl.hung == id {
		return ErrHung
	}
	return ErrStopped
}

func (cl *Client) Hello(ctx context.Context, p c.HelloParams) (r c.HelloResult, err error) {
	err = cl.call(ctx, c.MethodHello, "", p, &r)
	return
}

func (cl *Client) Thumbnail(ctx context.Context, p c.ThumbnailParams) (r c.ThumbnailResult, err error) {
	err = cl.call(ctx, c.MethodThumbnail, "", p, &r)
	return
}

// Header reads a file's header alone: it takes a thumbnail's place.
func (cl *Client) Header(ctx context.Context, p c.HeaderParams) (r c.HeaderResult, err error) {
	err = cl.call(ctx, c.MethodHeader, "", p, &r)
	return
}

func (cl *Client) LoadRuntime(ctx context.Context, p c.LoadRuntimeParams) (r c.LoadRuntimeResult, err error) {
	err = cl.call(ctx, c.MethodLoadRuntime, "", p, &r)
	return
}

func (cl *Client) LoadModel(ctx context.Context, p c.LoadModelParams) error {
	return cl.call(ctx, c.MethodLoadModel, p.Model, p, nil)
}

func (cl *Client) UnloadModel(ctx context.Context, model string) error {
	return cl.call(ctx, c.MethodUnloadModel, model, c.UnloadModelParams{Model: model}, nil)
}

func (cl *Client) Embed(ctx context.Context, p c.EmbedParams) (r c.EmbedReply, err error) {
	f := flight{method: c.MethodEmbed, model: p.Model, limit: cl.embedDeadline(p.Input), opens: p.Input.Kind == c.InputTokens}
	err = cl.fly(ctx, f, p, &r)
	return
}

func (cl *Client) Tag(ctx context.Context, p c.TagParams) (r c.TagReply, err error) {
	err = cl.call(ctx, c.MethodTag, p.Model, p, &r)
	return
}

func (cl *Client) Detect(ctx context.Context, p c.DetectParams) (r c.DetectReply, err error) {
	err = cl.call(ctx, c.MethodDetect, p.Model, p, &r)
	return
}

// CloseGrace is how long Close lets the worker end what it holds once its
// input closed, before it is killed.
const CloseGrace = 5 * time.Second

// Close shuts the worker down by closing its stdin, and kills it if it has
// not exited after CloseGrace.
func (cl *Client) Close() error { return cl.CloseWithin(CloseGrace) }

// CloseWithin shuts the worker down by closing its stdin, and kills it if
// it has not exited after grace; a grace of 0 or less kills it at once.
// It returns once the process has gone.
func (cl *Client) CloseWithin(grace time.Duration) error {
	_ = cl.stdin.Close()
	if exited(cl.done, grace) {
		return nil
	}
	_ = cl.cmd.Process.Kill()
	<-cl.done
	return errors.New("worker: did not exit after its input was closed; killed")
}

// exited waits at most grace for done; true when it closed.
func exited(done <-chan struct{}, grace time.Duration) bool {
	if grace <= 0 {
		select {
		case <-done:
			return true
		default:
			return false
		}
	}
	timer := time.NewTimer(grace)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}
