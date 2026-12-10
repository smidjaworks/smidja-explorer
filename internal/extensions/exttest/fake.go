package exttest

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"reflib/internal/extensions"
)

// Script is how the fake answers one hook point, or the handshake
// (extensions.Handshake), instead of its default.
type Script struct {
	// Status is the answer's status instead of 200 (204 for an event).
	Status int
	// Reply is the body as it is, instead of the default reply.
	Reply []byte
	// Progress are lines streamed before the reply (application/x-ndjson),
	// Every apart.
	Progress []extensions.ProgressState
	Every    time.Duration
	// Delay is waited before answering, or until the caller gives up.
	Delay time.Duration
	// Crash closes the connection with no answer.
	Crash bool
	// Endless answers a body that never ends.
	Endless bool
	// Varies answers every call differently (a note counting the calls):
	// a retry with the same call ID does not get the same answer.
	Varies bool
	// Lenient answers a request the schema refuses as if it were right.
	Lenient bool
}

// Request is a request the fake got.
type Request struct {
	Method string
	Path   string
	Header http.Header
	Body   []byte
}

// Fake is a fake extension. Its zero value is not ready; New makes one.
type Fake struct {
	mu       sync.Mutex
	manifest []byte
	hooks    []string
	key      string
	unknown  int
	scripts  map[string]Script
	calls    int
	requests []Request
}

// New is a fake serving Manifest, refusing a key other than DefaultKey.
func New() *Fake {
	f := &Fake{key: DefaultKey, scripts: map[string]Script{}}
	f.SetManifest(Manifest())
	return f
}

// SetManifest serves m from now on.
func (f *Fake) SetManifest(m extensions.Manifest) {
	b, err := json.Marshal(m)
	if err != nil {
		panic(err) // a Manifest always marshals
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.manifest, f.hooks = b, m.Hooks
}

// SetKey refuses (401) a request without key; "" takes any.
func (f *Fake) SetKey(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.key = key
}

// SetUnknown answers a hook point it does not serve with status instead
// of the error unsupported; 0 is the error again.
func (f *Fake) SetUnknown(status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unknown = status
}

// Script answers hook, or the handshake, as s says.
func (f *Fake) Script(hook string, s Script) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scripts[hook] = s
}

// Requests are the requests the fake got, in order.
func (f *Fake) Requests() []Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

// Serve serves the fake on loopback until the test ends: its address.
func (f *Fake) Serve(tb testing.TB) string {
	tb.Helper()
	hs := httptest.NewUnstartedServer(f)
	hs.Config.ConnState = connLog(tb)
	hs.Start()
	tb.Cleanup(hs.Close)
	return hs.URL
}

// connLog logs each connection's states to tb, shown when a test fails
// (a call that hangs tells whether its connection was new or pooled);
// nothing once the test's cleanup closed the server.
func connLog(tb testing.TB) func(net.Conn, http.ConnState) {
	var mu sync.Mutex
	done := false
	tb.Cleanup(func() { // registered before the server's close, so run after it
		mu.Lock()
		defer mu.Unlock()
		done = true
	})
	return func(conn net.Conn, state http.ConnState) {
		mu.Lock()
		defer mu.Unlock()
		if !done {
			tb.Logf("fake extension: connection %s %s", conn.RemoteAddr(), state)
		}
	}
}

// state is what one request is answered from, read under the lock.
type state struct {
	manifest []byte
	served   bool
	key      string
	unknown  int
	script   Script
	call     int
}

// record keeps r with body and reads the state it is answered from.
func (f *Fake) record(r *http.Request, body []byte, hook string) state {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, Request{Method: r.Method, Path: r.URL.Path, Header: r.Header.Clone(), Body: body})
	f.calls++
	return state{
		manifest: f.manifest, served: slices.Contains(f.hooks, hook), key: f.key,
		unknown: f.unknown, script: f.scripts[hook], call: f.calls,
	}
}
