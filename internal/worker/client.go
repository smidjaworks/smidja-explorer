// Package worker is the app's side of the worker protocol (ADR 0005, 0006):
// it starts rlworker.exe, writes one JSON request per line to its stdin and
// matches the replies on its stdout by ID.
//
// Every request has a deadline of its own, kept even when its caller stops
// waiting: one that passes it means a hung decoder, and the worker is
// killed. At most MaxInFlight requests are with the worker at once.
// Supervisor restarts a worker that went away.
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
	"sync"
	"time"

	c "reflib/internal/contracts"
)

// ExeName is the worker's file name.
const ExeName = "rlworker.exe"

// ErrStopped is returned for a request that was waiting when the worker
// exited, and for every request after that.
var ErrStopped = errors.New("worker: the worker process has stopped")

// ErrHung is returned for a request that passed its deadline. The worker
// was killed for it, so it is also ErrStopped.
var ErrHung = fmt.Errorf("%w: a request passed its deadline", ErrStopped)

// MaxInFlight is how many requests the worker holds at once. A request over
// it waits for one to end. The worker decodes on as many threads as the
// cores; eight keep it busy without a long queue in it.
const MaxInFlight = 8

// deadlines is how long each method may take. A file the decoder takes
// longer over is treated as one that crashed it.
var deadlines = map[string]time.Duration{
	c.MethodHello:       10 * time.Second,
	c.MethodThumbnail:   60 * time.Second,
	c.MethodLoadRuntime: 2 * time.Minute,
	c.MethodLoadModel:   5 * time.Minute,
	c.MethodUnloadModel: 30 * time.Second,
	c.MethodEmbedImage:  60 * time.Second,
	c.MethodEmbedText:   30 * time.Second,
	c.MethodTag:         60 * time.Second,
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

	deadlines map[string]time.Duration // a copy, for tests to shorten
	slots     chan struct{}             // one per request with the worker

	mu      sync.Mutex
	nextID  int64
	pending map[int64]flight
	stopped bool
	hung    int64 // the request the worker was killed for

	done chan struct{} // closed when the process has exited
}

// flight is a request with the worker: where its reply goes, and the timer
// that kills the worker if the reply does not come.
type flight struct {
	reply chan c.Response // buffered: a reply nobody waits for is dropped
	timer *time.Timer
}

var _ c.Worker = (*Client)(nil)

// Start launches the worker. Its stderr, which carries only log lines, is
// copied to logs a line at a time, with the time and the process ID.
// prepare, when not nil, is given the command before it starts: the
// platform's HideConsole. Extra arguments are passed to the worker as they
// are.
func Start(exe string, logs io.Writer, prepare func(*exec.Cmd), args ...string) (*Client, error) {
	cmd := exec.Command(exe, args...)
	if prepare != nil {
		prepare(cmd)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr := newStderrLog(logs)
	cmd.Stderr = stderr
	stderr.mu.Lock() // its first lines wait for the process ID
	err = cmd.Start()
	if err == nil {
		stderr.pid = cmd.Process.Pid
	}
	stderr.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("worker: cannot start %s: %w", exe, err)
	}
	cl := &Client{
		cmd: cmd, stdin: stdin, stderr: stderr, deadlines: maps.Clone(deadlines), slots: make(chan struct{}, MaxInFlight),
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
		if len(line) > 1 && json.Unmarshal(line, &resp) == nil {
			if f, ok := cl.land(resp.ID); ok {
				f.reply <- resp
			}
		}
		if err != nil {
			break
		}
	}
	cl.mu.Lock()
	cl.stopped = true
	for id, f := range cl.pending {
		f.timer.Stop()
		close(f.reply)
		delete(cl.pending, id)
		<-cl.slots
	}
	cl.mu.Unlock()
	_ = cl.cmd.Wait()
	cl.stderr.flush()
	close(cl.done)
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
		<-cl.slots
	}
	return f, ok
}

// call sends one request and waits for its reply. A cancelled context stops
// the waiting; the request stays with the worker, keeps its slot and its
// deadline, and its reply is dropped.
func (cl *Client) call(ctx context.Context, method string, params, result any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	select {
	case cl.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	case <-cl.done:
		return ErrStopped
	}
	id, reply, err := cl.send(method, raw)
	if err != nil {
		return err
	}
	select {
	case resp, ok := <-reply:
		if !ok {
			return cl.lost(id)
		}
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

// send puts a request in flight, with the slot already taken, and writes it.
func (cl *Client) send(method string, params json.RawMessage) (int64, chan c.Response, error) {
	cl.mu.Lock()
	if cl.stopped {
		cl.mu.Unlock()
		<-cl.slots
		return 0, nil, ErrStopped
	}
	cl.nextID++
	id := cl.nextID
	f := flight{reply: make(chan c.Response, 1), timer: time.AfterFunc(cl.deadline(method), func() { cl.overdue(id) })}
	cl.pending[id] = f
	cl.mu.Unlock()

	line, err := json.Marshal(c.Request{ID: id, Method: method, Params: params})
	if err == nil {
		cl.writeMu.Lock()
		_, err = cl.stdin.Write(append(line, '\n'))
		cl.writeMu.Unlock()
	}
	if err != nil {
		cl.land(id)
		return 0, nil, ErrStopped
	}
	return id, f.reply, nil
}

func (cl *Client) deadline(method string) time.Duration {
	if d, ok := cl.deadlines[method]; ok {
		return d
	}
	return time.Minute
}

// overdue kills the worker for a request that passed its deadline.
func (cl *Client) overdue(id int64) {
	cl.mu.Lock()
	_, waiting := cl.pending[id]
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

// lost is the error for a request whose worker went away: ErrHung for the
// one it was killed for.
func (cl *Client) lost(id int64) error {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	if cl.hung == id {
		return ErrHung
	}
	return ErrStopped
}

func (cl *Client) Hello(ctx context.Context, p c.HelloParams) (r c.HelloResult, err error) {
	err = cl.call(ctx, c.MethodHello, p, &r)
	return
}

func (cl *Client) Thumbnail(ctx context.Context, p c.ThumbnailParams) (r c.ThumbnailResult, err error) {
	err = cl.call(ctx, c.MethodThumbnail, p, &r)
	return
}

func (cl *Client) LoadRuntime(ctx context.Context, p c.LoadRuntimeParams) (r c.LoadRuntimeResult, err error) {
	err = cl.call(ctx, c.MethodLoadRuntime, p, &r)
	return
}

func (cl *Client) LoadModel(ctx context.Context, p c.LoadModelParams) error {
	return cl.call(ctx, c.MethodLoadModel, p, nil)
}

func (cl *Client) UnloadModel(ctx context.Context, model string) error {
	return cl.call(ctx, c.MethodUnloadModel, map[string]string{"model": model}, nil)
}

func (cl *Client) EmbedImage(ctx context.Context, p c.EmbedImageParams) (r c.EmbedResult, err error) {
	err = cl.call(ctx, c.MethodEmbedImage, p, &r)
	return
}

func (cl *Client) EmbedText(ctx context.Context, p c.EmbedTextParams) (r c.EmbedResult, err error) {
	err = cl.call(ctx, c.MethodEmbedText, p, &r)
	return
}

func (cl *Client) Tag(ctx context.Context, p c.TagParams) (r c.TagResult, err error) {
	err = cl.call(ctx, c.MethodTag, p, &r)
	return
}

// Close shuts the worker down by closing its stdin, and kills it if it has
// not exited after a few seconds.
func (cl *Client) Close() error {
	_ = cl.stdin.Close()
	select {
	case <-cl.done:
		return nil
	case <-time.After(5 * time.Second):
		_ = cl.cmd.Process.Kill()
		<-cl.done
		return errors.New("worker: did not exit after its input was closed; killed")
	}
}
