package modelmanager

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"

	"reflib/internal/models/fetch"
	"reflib/internal/platform/platformtest"
)

// The tests' servers answer over pipes in memory, never the system's
// sockets: on a loaded machine (the whole suite at once) a loopback bind,
// connect or close waited for tens of seconds in the kernel, and a
// download through them did not end within its wait. A server is dialed
// by its host, "s7.test"; the manager's client is the app's own
// (fetch.ExternalClient: the proxy, the user agent's path) with only its
// dial replaced.

// memServer is one test server; URL is its address, "http://s7.test".
type memServer struct {
	URL   string
	close func()
}

// Close stops the server and drops the connections it holds.
func (s *memServer) Close() { s.close() }

// pipeListener hands the server each connection a client dials.
type pipeListener struct {
	host  string
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.conns:
		return conn, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *pipeListener) Addr() net.Addr { return pipeAddr(l.host) }

type pipeAddr string

func (a pipeAddr) Network() string { return "pipe" }
func (a pipeAddr) String() string  { return string(a) }

var (
	pipesMu sync.Mutex
	pipes   = map[string]*pipeListener{} // by "host:port", as a client dials
	pipeN   atomic.Int64
)

// errNoServer is a dial of a host no test server has, or one closed.
var errNoServer = errors.New("no test server at this address")

// newMemServer runs h on a host of its own until the test ends.
func newMemServer(t *testing.T, h http.Handler) *memServer {
	t.Helper()
	host := fmt.Sprintf("s%d.test", pipeN.Add(1))
	l := &pipeListener{host: host, conns: make(chan net.Conn), done: make(chan struct{})}
	pipesMu.Lock()
	pipes[host+":80"] = l
	pipesMu.Unlock()
	srv := &http.Server{Handler: h}
	go func() { _ = srv.Serve(l) }()
	s := &memServer{URL: "http://" + host, close: sync.OnceFunc(func() {
		pipesMu.Lock()
		delete(pipes, host+":80")
		pipesMu.Unlock()
		_ = srv.Close()
	})}
	t.Cleanup(s.Close)
	return s
}

// dialPipe connects to the test server at addr.
func dialPipe(ctx context.Context, _, addr string) (net.Conn, error) {
	pipesMu.Lock()
	l := pipes[addr]
	pipesMu.Unlock()
	if l == nil {
		return nil, &net.OpError{Op: "dial", Net: "pipe", Addr: pipeAddr(addr), Err: errNoServer}
	}
	client, server := net.Pipe()
	var err error
	select {
	case l.conns <- server:
		return client, nil
	case <-l.done:
		err = &net.OpError{Op: "dial", Net: "pipe", Addr: pipeAddr(addr), Err: errNoServer}
	case <-ctx.Done():
		err = ctx.Err()
	}
	_ = client.Close()
	_ = server.Close()
	return nil, err
}

// memClient is the app's client of the internet, through plat's proxy,
// dialing the test servers in memory.
func memClient(plat *platformtest.Fake) *http.Client {
	client := fetch.ExternalClient(plat)
	tr, ok := client.Transport.(*http.Transport)
	if !ok {
		panic("the client of the internet is not an *http.Transport")
	}
	tr.DialContext = dialPipe
	return client
}
