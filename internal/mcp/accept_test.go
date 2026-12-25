package mcp

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/applog"
	"reflib/internal/contracts"
	"reflib/internal/instance"
)

// failing is a local channel whose Accept fails while broken is set, and
// otherwise hands over what conns holds.
type failing struct {
	broken atomic.Bool
	tries  atomic.Int64
	conns  chan io.ReadWriteCloser
}

func newFailing() *failing {
	f := &failing{conns: make(chan io.ReadWriteCloser)}
	f.broken.Store(true)
	return f
}

func (f *failing) Accept() (io.ReadWriteCloser, error) {
	if f.broken.Load() {
		f.tries.Add(1)
		return nil, errors.New("no instance to spare")
	}
	conn, ok := <-f.conns
	if !ok {
		return nil, contracts.ErrListenerClosed
	}
	return conn, nil
}

func (f *failing) Close() error { close(f.conns); return nil }

// logged gives the app's log to the test, until it ends. A test that uses it
// is serial.
func logged(t *testing.T) *bytes.Buffer {
	t.Helper()
	var out bytes.Buffer
	applog.Setup(&out, io.Discard, slog.LevelInfo)
	t.Cleanup(func() { applog.Reset(os.Stderr) })
	return &out
}

// An Accept that fails ends nothing: the channel is tried again, seldom, the
// failure is logged once, and the next client is served.
func TestAFailedAcceptIsTriedAgain(t *testing.T) {
	log := logged(t)
	synctest.Test(t, func(t *testing.T) {
		srv, _, _ := newTestServer(AccessOff)
		srv.Quit = func() {}
		l := newFailing()
		done := make(chan struct{})
		go func() { defer close(done); srv.Serve(t.Context(), l) }()
		time.Sleep(time.Minute)
		if n := l.tries.Load(); n < 10 || n > 60 {
			t.Errorf("%d tries in a minute, want a pause that grows to %v", n, acceptMost)
		}
		l.broken.Store(false)
		client, server := net.Pipe()
		l.conns <- server
		if err := instance.WriteLine(client, instance.Hello{Mode: instance.ModeQuit}); err != nil {
			t.Fatal(err)
		}
		var ans instance.Answer
		if err := instance.ReadLine(bufio.NewReader(client), &ans); err != nil || !ans.OK {
			t.Errorf("the client after the failures: %+v, %v", ans, err)
		}
		_ = client.Close()
		_ = l.Close()
		<-done
		srv.Close()
	})
	if n := bytes.Count(log.Bytes(), []byte("no instance to spare")); n != 1 {
		t.Errorf("the failure is logged %d times, want once:\n%s", n, log)
	}
}

// The pause after a failed Accept holds up neither the end of ctx nor Close.
func TestStoppingCutsThePauseShort(t *testing.T) {
	t.Parallel()
	for name, stop := range map[string]func(*Server, context.CancelFunc){
		"ctx ends":          func(_ *Server, cancel context.CancelFunc) { cancel() },
		"the server closes": func(s *Server, _ context.CancelFunc) { s.Close() },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				srv, _, _ := newTestServer(AccessOff)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				done := make(chan struct{})
				go func() { defer close(done); srv.Serve(ctx, newFailing()) }()
				time.Sleep(time.Minute) // the pause is at its longest
				synctest.Wait()
				began := time.Now()
				stop(srv, cancel)
				<-done
				if took := time.Since(began); took != 0 {
					t.Errorf("Serve ended %v later", took)
				}
			})
		})
	}
}
