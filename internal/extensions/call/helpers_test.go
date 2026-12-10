package call

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/extensions"
)

// testKey is the caller's key the tests send; no error may show it.
const testKey = "k3y-never-shown-0123456789"

// server serves h on loopback and is a client of it, with o's waits and
// times; Address and Key are set here.
func server(t *testing.T, h http.HandlerFunc, o Options) *Client {
	t.Helper()
	hs := httptest.NewServer(h)
	t.Cleanup(hs.Close)
	o.Address, o.Key, o.AppVersion = hs.URL+"/prefix", testKey, "0.9.0"
	c, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// waits records the waits of a client's retries without waiting.
type waits struct {
	mu  sync.Mutex
	got []time.Duration
}

func (w *waits) wait(_ context.Context, d time.Duration) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.got = append(w.got, d)
	return nil
}

// answer writes v as a JSON reply.
func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// okReply is a reply carrying ok.
func okReply(ok any) map[string]any {
	return map[string]any{"protocol": 1, "ok": ok}
}

// errReply is a reply carrying the tool's error.
func errReply(code extensions.ErrorCode, retryAfter int) map[string]any {
	e := map[string]any{"code": code, "message": "said by the tool"}
	if retryAfter > 0 {
		e["retryAfter"] = retryAfter
	}
	return map[string]any{"protocol": 1, "error": e}
}

// found is a source.find reply with one claim.
var found = okReply(map[string]any{"claims": []any{map[string]any{"site": "example", "confidence": 0.5}}})

// findCall is a source.find call on a generated file.
func findCall() Call[extensions.SourceFindRequest] {
	return Call[extensions.SourceFindRequest]{
		Hook: "source.find",
		Data: extensions.SourceFindRequest{File: extensions.GivenFile{Ref: 7, Kind: "image", Size: 10}, Reason: "asked"},
	}
}

// find makes findCall on c.
func find(c *Client, in Call[extensions.SourceFindRequest]) (extensions.SourceFindReply, error) {
	return Do[extensions.SourceFindRequest, extensions.SourceFindReply](context.Background(), c, in)
}

// wantKind fails unless err is a Failure of kind k, and checks it does not
// show the key.
func wantKind(t *testing.T, err error, k Kind) *Failure {
	t.Helper()
	f := AsFailure(err)
	if f == nil || f.Kind != k {
		t.Fatalf("got %v, want a failure %s", err, k)
	}
	if strings.Contains(err.Error(), testKey) {
		t.Fatalf("the error shows the key: %v", err)
	}
	return f
}

// testdata is an example of the shared design.
func testdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// fakeResolver answers every name with one address.
type fakeResolver struct{ ip net.IP }

func (r fakeResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	if r.ip == nil {
		return nil, errors.New("no such name")
	}
	return []net.IPAddr{{IP: r.ip}}, nil
}
