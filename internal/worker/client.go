// Package worker is the app's side of the worker protocol (ADR 0005, 0006):
// it starts rlworker.exe, writes one JSON request per line to its stdin and
// matches the replies on its stdout by ID.
//
// This is the base. Still to come: a deadline on every request, restart
// after a crash with the queue told about it, and replay of load_runtime and
// load_model after a restart.
package worker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	cmd   *exec.Cmd
	stdin io.WriteCloser

	writeMu sync.Mutex // one request line at a time

	mu      sync.Mutex
	nextID  int64
	pending map[int64]chan c.Response
	stopped bool

	done chan struct{} // closed when the process has exited
}

var _ c.Worker = (*Client)(nil)

// Start launches the worker. Its stderr, which carries only log lines, is
// copied to logs. Extra arguments are passed to the worker as they are.
func Start(exe string, logs io.Writer, args ...string) (*Client, error) {
	cmd := exec.Command(exe, args...)
	hideWindow(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = logs
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("worker: cannot start %s: %w", exe, err)
	}
	cl := &Client{cmd: cmd, stdin: stdin, pending: map[int64]chan c.Response{}, done: make(chan struct{})}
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
		if len(line) > 1 {
			var resp c.Response
			if json.Unmarshal(line, &resp) == nil {
				cl.mu.Lock()
				ch := cl.pending[resp.ID]
				delete(cl.pending, resp.ID)
				cl.mu.Unlock()
				if ch != nil {
					ch <- resp
				}
			}
		}
		if err != nil {
			break
		}
	}
	cl.mu.Lock()
	cl.stopped = true
	for id, ch := range cl.pending {
		close(ch)
		delete(cl.pending, id)
	}
	cl.mu.Unlock()
	_ = cl.cmd.Wait()
	close(cl.done)
}

// call sends one request and waits for its reply. A cancelled context stops
// the waiting; the worker still finishes the request and its reply is dropped.
func (cl *Client) call(ctx context.Context, method string, params, result any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	ch := make(chan c.Response, 1)
	cl.mu.Lock()
	if cl.stopped {
		cl.mu.Unlock()
		return ErrStopped
	}
	cl.nextID++
	id := cl.nextID
	cl.pending[id] = ch
	cl.mu.Unlock()

	line, err := json.Marshal(c.Request{ID: id, Method: method, Params: raw})
	if err != nil {
		return err
	}
	cl.writeMu.Lock()
	_, err = cl.stdin.Write(append(line, '\n'))
	cl.writeMu.Unlock()
	if err != nil {
		cl.forget(id)
		return ErrStopped
	}

	select {
	case resp, ok := <-ch:
		if !ok {
			return ErrStopped
		}
		if resp.Error != nil {
			return resp.Error
		}
		if result == nil {
			return nil
		}
		return json.Unmarshal(resp.Result, result)
	case <-ctx.Done():
		cl.forget(id)
		return ctx.Err()
	}
}

func (cl *Client) forget(id int64) {
	cl.mu.Lock()
	delete(cl.pending, id)
	cl.mu.Unlock()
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
