package call

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
)

// script answers each request in turn with the next of its replies, the
// last one again after them; it records the envelopes.
type script struct {
	mu      sync.Mutex
	replies []func(http.ResponseWriter)
	got     []extensions.Request[json.RawMessage]
}

func (s *script) serve(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	var env extensions.Request[json.RawMessage]
	_ = json.Unmarshal(b, &env)
	s.mu.Lock()
	n := len(s.got)
	s.got = append(s.got, env)
	s.mu.Unlock()
	s.replies[min(n, len(s.replies)-1)](w)
}

// status answers a bare status.
func status(code int) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) { w.WriteHeader(code) }
}

// says answers v.
func says(v any) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) { answer(w, v) }
}

// drop closes the connection with no answer.
func drop(w http.ResponseWriter) {
	conn, _, err := http.NewResponseController(w).Hijack()
	if err == nil {
		_ = conn.Close()
	}
}

func TestABackgroundCallIsRetriedWithOneCallID(t *testing.T) {
	t.Parallel()
	s := &script{replies: []func(http.ResponseWriter){
		says(exttest.Failure(extensions.CodeUnavailable, 0)), status(http.StatusBadGateway), drop, says(found),
	}}
	var w waits
	c := server(t, s.serve, Options{Wait: w.wait})
	in := findCall()
	in.Background = true
	if _, err := find(c, in); err != nil {
		t.Fatal(err)
	}
	if want := []time.Duration{2 * time.Second, 10 * time.Second, 60 * time.Second}; !equal(w.got, want) {
		t.Fatalf("waits %v, want %v", w.got, want)
	}
	if len(s.got) != 4 {
		t.Fatalf("%d attempts", len(s.got))
	}
	for i, env := range s.got {
		if env.Call.ID != s.got[0].Call.ID || env.Call.Attempt != i+1 || !env.Call.At.Equal(s.got[0].Call.At) {
			t.Errorf("attempt %d: %+v", i+1, env.Call)
		}
	}
}

// A retry goes to the client Resolve gives then; once it fails, the
// retries end.
func TestARetryResolvesItsClient(t *testing.T) {
	t.Parallel()
	old := &script{replies: []func(http.ResponseWriter){drop}}
	moved := &script{replies: []func(http.ResponseWriter){says(found)}}
	var w waits
	c := server(t, old.serve, Options{Wait: w.wait})
	next := server(t, moved.serve, Options{Wait: w.wait})
	in := findCall()
	in.Background = true
	in.Resolve = func(context.Context) (*Client, error) { return next, nil }
	if _, err := find(c, in); err != nil || len(old.got) != 1 || len(moved.got) != 1 {
		t.Fatalf("%v; %d attempts at the old address, %d at the new", err, len(old.got), len(moved.got))
	}
	gone := &script{replies: []func(http.ResponseWriter){drop}}
	c = server(t, gone.serve, Options{Wait: w.wait})
	in.Resolve = func(context.Context) (*Client, error) { return nil, errors.New("off") }
	if _, err := find(c, in); wantKind(t, err, KindDropped) != nil && len(gone.got) != 1 {
		t.Errorf("%d attempts after the tool was gone", len(gone.got))
	}
}

func TestRetryAfterIsHonoured(t *testing.T) {
	t.Parallel()
	s := &script{replies: []func(http.ResponseWriter){says(exttest.Failure(extensions.CodeRateLimited, 3600)), says(found)}}
	var w waits
	c := server(t, s.serve, Options{Wait: w.wait})
	in := findCall()
	in.Background = true
	if _, err := find(c, in); err != nil {
		t.Fatal(err)
	}
	if !equal(w.got, []time.Duration{time.Hour}) {
		t.Fatalf("waits %v", w.got)
	}
}

func TestABackgroundCallIsGivenUpAfterThreeRetries(t *testing.T) {
	t.Parallel()
	s := &script{replies: []func(http.ResponseWriter){says(exttest.Failure(extensions.CodeInternal, 0))}}
	var w waits
	c := server(t, s.serve, Options{Wait: w.wait})
	in := findCall()
	in.Background = true
	_, err := find(c, in)
	if wantKind(t, err, KindError); len(s.got) != 4 || len(w.got) != 3 {
		t.Fatalf("%d attempts, %d waits", len(s.got), len(w.got))
	}
}

func TestOnlyAFailureThatMayPassIsRetried(t *testing.T) {
	t.Parallel()
	for _, code := range []extensions.ErrorCode{extensions.CodeInvalid, extensions.CodeNotFound, extensions.CodeUnsupported} {
		s := &script{replies: []func(http.ResponseWriter){says(exttest.Failure(code, 0))}}
		c := server(t, s.serve, Options{Wait: (&waits{}).wait})
		in := findCall()
		in.Background = true
		if _, err := find(c, in); err == nil || len(s.got) != 1 {
			t.Errorf("%s: %v, %d attempts", code, err, len(s.got))
		}
	}
}

func TestACallTheOwnerMadeIsNeverRetried(t *testing.T) {
	t.Parallel()
	s := &script{replies: []func(http.ResponseWriter){says(exttest.Failure(extensions.CodeUnavailable, 0)), says(found)}}
	c := server(t, s.serve, Options{Wait: (&waits{}).wait})
	_, err := find(c, findCall())
	if wantKind(t, err, KindError); len(s.got) != 1 {
		t.Fatalf("%d attempts", len(s.got))
	}
}

// equal says whether two lists of waits are the same.
func equal(a, b []time.Duration) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
