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
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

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

// brokenLib fails to list the tags, or to write the sent list.
type brokenLib struct {
	*fakeLib
	tags, sent error
}

func (b *brokenLib) Tags(ctx context.Context, a ListTagsArgs) (TagPage, error) {
	if b.tags != nil {
		return TagPage{}, b.tags
	}
	return b.fakeLib.Tags(ctx, a)
}

func (b *brokenLib) RecordSent(context.Context, string, []int64, []string) error { return b.sent }

// A failure inside the app is told to the client as internal, and its cause
// is in the app's log, where the answer sends the owner.
func TestAnInternalFailureIsInTheLog(t *testing.T) {
	out := logged(t)
	srv, lib, _ := newTestServer(AccessRead)
	srv.lib = &brokenLib{fakeLib: lib, tags: errors.New("the disk is malformed"), sent: errors.New("the list is locked")}
	cs, _ := dial(t, srv, "test")
	for tool, want := range map[string]struct {
		args  map[string]any
		told  string
		cause string
	}{
		"list_tags": {map[string]any{}, "see the app's log", "the disk is malformed"},
		"get_file":  {map[string]any{"file": "Refs/a.png"}, "nothing was sent", "the list is locked"},
	} {
		res := call(t, cs, tool, want.args)
		text, _ := res.Content[0].(*sdk.TextContent)
		if !res.IsError || text == nil || !strings.Contains(text.Text, want.told) || strings.Contains(text.Text, want.cause) {
			t.Errorf("%s answers %#v", tool, res.Content[0])
		}
		if log := out.String(); !strings.Contains(log, want.cause) || !strings.Contains(log, tool) {
			t.Errorf("%s: the log has %q", tool, log)
		}
	}
}
