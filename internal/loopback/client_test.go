package loopback

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// counter is a server that counts the requests it gets.
func counter(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(hs.Close)
	return hs, &n
}

// get asks u with c and closes the body.
func get(c *http.Client, u string) error {
	resp, err := c.Get(u)
	if err == nil {
		resp.Body.Close()
	}
	return err
}

// as is hs's address with its host replaced by host.
func as(t *testing.T, hs *httptest.Server, host string) string {
	t.Helper()
	u, err := url.Parse(hs.URL)
	if err != nil {
		t.Fatal(err)
	}
	return "http://" + net.JoinHostPort(host, u.Port()) + "/"
}

func TestTheClientReachesANameResolvingToLoopback(t *testing.T) {
	t.Parallel()
	hs, n := counter(t)
	if err := get(Client(5*time.Second, names), as(t, hs, "ext.test")); err != nil || n.Load() != 1 {
		t.Fatalf("%v, %d requests", err, n.Load())
	}
}

func TestTheClientRefusesNamesResolvingElsewhere(t *testing.T) {
	t.Parallel()
	hs, n := counter(t)
	c := Client(5*time.Second, names)
	for _, h := range []string{"far.test", "mixed.test", "any.test", "0.0.0.0"} {
		if err := get(c, as(t, hs, h)); !errors.Is(err, ErrNotLoopback) {
			t.Errorf("%s: %v, want ErrNotLoopback", h, err)
		}
	}
	if n.Load() != 0 {
		t.Fatalf("%d requests reached the server", n.Load())
	}
}

func TestTheClientReachesIPv6Loopback(t *testing.T) {
	t.Parallel()
	l, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skip("no IPv6 loopback here:", err)
	}
	hs := httptest.NewUnstartedServer(http.NotFoundHandler())
	hs.Listener.Close()
	hs.Listener = l
	hs.Start()
	defer hs.Close()
	if !strings.HasPrefix(hs.URL, "http://[::1]:") {
		t.Fatalf("server at %s", hs.URL)
	}
	if err := get(Client(5*time.Second, names), hs.URL+"/"); err != nil {
		t.Fatal(err)
	}
}

func TestTheClientFollowsNoRedirect(t *testing.T) {
	t.Parallel()
	var reached atomic.Bool
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/next" {
			reached.Store(true)
			return
		}
		http.Redirect(w, r, "/next", http.StatusTemporaryRedirect)
	}))
	defer hs.Close()
	if err := get(Client(5*time.Second, names), hs.URL+"/first"); !errors.Is(err, ErrRedirect) {
		t.Fatalf("%v, want ErrRedirect", err)
	}
	if reached.Load() {
		t.Fatal("the redirect was followed")
	}
}

// Even with HTTP_PROXY set, a request goes straight to the server; a
// name stands for it, as the environment's proxy skips a loopback address.
func TestTheClientUsesNoProxy(t *testing.T) {
	proxy, proxied := counter(t)
	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("http_proxy", proxy.URL)
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	hs, n := counter(t)
	c := Client(5*time.Second, names)
	if tr, ok := c.Transport.(*http.Transport); !ok || tr.Proxy != nil {
		t.Fatal("the client has a proxy")
	}
	if err := get(c, as(t, hs, "ext.test")); err != nil {
		t.Fatal(err)
	}
	if proxied.Load() != 0 || n.Load() != 1 {
		t.Fatalf("%d requests through the proxy, %d to the server", proxied.Load(), n.Load())
	}
}

func TestSameHostFollowsOnlyToTheHostFirstAsked(t *testing.T) {
	t.Parallel()
	first, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:1/a", nil)
	here, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:1/b", nil)
	away, _ := http.NewRequest(http.MethodGet, "http://localhost:1/b", nil)
	if err := SameHost(here, []*http.Request{first}); err != nil {
		t.Errorf("same host: %v", err)
	}
	if err := SameHost(away, []*http.Request{first}); !errors.Is(err, ErrRedirect) {
		t.Errorf("another host: %v, want ErrRedirect", err)
	}
	if err := SameHost(here, make([]*http.Request, maxRedirects)); !errors.Is(err, ErrRedirect) {
		t.Errorf("past %d redirects: %v", maxRedirects, err)
	}
}
