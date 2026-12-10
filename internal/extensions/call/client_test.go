package call

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
	"reflib/internal/loopback"
)

func TestNewTakesOnlyALoopbackHTTPAddressWithAPort(t *testing.T) {
	t.Parallel()
	for _, a := range []string{"http://127.0.0.1:8080", "http://[::1]:1/", "http://localhost:9/base/", "http://127.0.0.2:80/x"} {
		if _, err := New(Options{Address: a}); err != nil {
			t.Errorf("%s: %v", a, err)
		}
	}
	for _, a := range []string{
		"https://127.0.0.1:8080", "http://127.0.0.1", "http://10.0.0.1:80", "http://0.0.0.0:80",
		"http://[::]:80", "http://example.org:80", "http://u:p@127.0.0.1:80", "http://127.0.0.1:80/?q=1",
		"http://127.0.0.1:80/#f", "127.0.0.1:80", "",
	} {
		if _, err := New(Options{Address: a}); !errors.Is(err, ErrAddress) {
			t.Errorf("%s: %v, want ErrAddress", a, err)
		}
	}
}

func TestAnAddressElsewhereIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := New(Options{Address: "http://10.1.2.3:80"}); !errors.Is(err, loopback.ErrNotLoopback) {
		t.Fatalf("got %v, want ErrNotLoopback", err)
	}
}

func TestANameResolvingElsewhereIsRefusedAtTheCall(t *testing.T) {
	t.Parallel()
	hits := 0
	hs := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits++ }))
	t.Cleanup(hs.Close)
	u, _ := url.Parse(hs.URL)
	c, err := New(Options{Address: "http://localhost:" + u.Port(), Key: testKey, Resolver: fakeResolver{ip: []byte{10, 0, 0, 1}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = find(c, findCall())
	f := wantKind(t, err, KindRefused)
	if !errors.Is(f, loopback.ErrNotLoopback) || hits != 0 {
		t.Fatalf("%v, %d requests", f, hits)
	}
}

func TestAToolNotListeningIsRefused(t *testing.T) {
	t.Parallel()
	hs := httptest.NewServer(http.NotFoundHandler())
	addr := hs.URL
	hs.Close()
	c, err := New(Options{Address: addr, Key: testKey})
	if err != nil {
		t.Fatal(err)
	}
	_, err = find(c, findCall())
	wantKind(t, err, KindRefused)
}

func TestARedirectIsNotFollowed(t *testing.T) {
	t.Parallel()
	followed := false
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { followed = true }))
	t.Cleanup(target.Close)
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/hooks/source.find", http.StatusTemporaryRedirect)
	}, Options{})
	_, err := find(c, findCall())
	f := wantKind(t, err, KindInvalid)
	if !errors.Is(f, loopback.ErrRedirect) || followed {
		t.Fatalf("%v, followed %v", f, followed)
	}
}

func TestNewIDIsAUUIDVersion4(t *testing.T) {
	t.Parallel()
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	a, b := NewID(), NewID()
	if !re.MatchString(a) || a == b {
		t.Fatalf("%s, %s", a, b)
	}
}

func TestTheFailureSaysWhatTheToolSaid(t *testing.T) {
	t.Parallel()
	c := server(t, func(w http.ResponseWriter, _ *http.Request) {
		answer(w, exttest.Failure(extensions.CodeNotFound, 0))
	}, Options{})
	_, err := find(c, findCall())
	f := wantKind(t, err, KindError)
	if f.Code != extensions.CodeNotFound || f.Message != exttest.FailureMessage {
		t.Fatalf("%+v", f)
	}
}

// The client keeps its own copy of the times: a caller changing its map
// later changes nothing of a client made.
func TestNewCopiesTheTimeouts(t *testing.T) {
	t.Parallel()
	times := map[string]time.Duration{extensions.HookAction: time.Second}
	c, err := New(Options{Address: "http://127.0.0.1:9", Timeouts: times})
	if err != nil {
		t.Fatal(err)
	}
	times[extensions.HookAction] = time.Hour
	if got := c.timeouts[extensions.HookAction]; got != time.Second {
		t.Fatalf("timeout %v, want 1s", got)
	}
}

// A literal loopback address keeps its connections; a name is dialled,
// resolved and checked, at each call.
func TestOnlyALiteralLoopbackAddressKeepsItsConnections(t *testing.T) {
	t.Parallel()
	for address, keeps := range map[string]bool{"http://127.0.0.1:9": true, "http://[::1]:9": true, "http://localhost:9": false} {
		c, err := New(Options{Address: address})
		if err != nil {
			t.Fatal(err)
		}
		if got := !c.hc.Transport.(*http.Transport).DisableKeepAlives; got != keeps {
			t.Errorf("%s keeps its connections: %v, want %v", address, got, keeps)
		}
	}
}
