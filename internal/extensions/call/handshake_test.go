package call

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/extensions"
)

func TestTheHandshakeReadsTheManifestWithItsHeaders(t *testing.T) {
	t.Parallel()
	manifest := testdata(t, "manifest.json")
	var got *http.Request
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		_, _ = w.Write(manifest)
	}, Options{})
	h, err := c.Handshake(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if h.Manifest.ID != "source-lookup" || h.Protocol != 1 || h.Profile != 1 || string(h.Raw) != string(manifest) {
		t.Fatalf("%+v", h)
	}
	want := map[string]string{
		"X-Smidja-App": "explorer; profile=1; version=0.9.0", "X-Smidja-Key": testKey,
		"User-Agent": "smidja-explorer/0.9.0", "X-Smidja-Call": "",
	}
	for k, v := range want {
		if got.Header.Get(k) != v {
			t.Errorf("%s: %q, want %q", k, got.Header.Get(k), v)
		}
	}
	if got.Method != http.MethodGet || got.URL.Path != "/prefix/extension" {
		t.Errorf("%s %s", got.Method, got.URL.Path)
	}
}

// manifestWith is the example manifest with a field changed.
func manifestWith(t *testing.T, key string, v any) []byte {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(testdata(t, "manifest.json"), &m); err != nil {
		t.Fatal(err)
	}
	m[key] = v
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestTheHandshakeRefusesWhatItCannotUse(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		body []byte
		want Kind
	}{
		"another app":      {manifestWith(t, "app", "other"), KindOtherApp},
		"a newer protocol": {manifestWith(t, "protocol", []int{2, 3}), KindNeedsNewerApp},
		"a newer profile":  {manifestWith(t, "profile", []int{2}), KindNeedsNewerApp},
		"no hooks":         {manifestWith(t, "hooks", nil), KindInvalid},
		"not JSON":         {[]byte("<html>"), KindNotJSON},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := server(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(tc.body) }, Options{})
			_, err := c.Handshake(context.Background())
			wantKind(t, err, tc.want)
		})
	}
}

func TestAnOlderToolIsTooOld(t *testing.T) {
	t.Parallel()
	if _, f := shared(2, []int{1}); f == nil || f.Kind != KindTooOld {
		t.Fatalf("%v", f)
	}
	if v, f := shared(2, []int{1, 2, 3}); f != nil || v != 2 {
		t.Fatalf("%d, %v", v, f)
	}
}

func TestAToolThatCannotWorkSaysWhatItNeeds(t *testing.T) {
	t.Parallel()
	c := server(t, func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"protocol": 1, "error": map[string]any{
			"code": "unavailable", "message": "missing", "needs": []any{map[string]any{"what": "pillow>=10", "how": `pip install "pillow>=10"`}},
		}})
	}, Options{})
	_, err := c.Handshake(context.Background())
	f := wantKind(t, err, KindError)
	if f.Code != extensions.CodeUnavailable || len(f.Needs) != 1 || f.Needs[0].What != "pillow>=10" {
		t.Fatalf("%+v", f)
	}
}

func TestAHeldHandshakeIsTriedAgainOnANewConnection(t *testing.T) {
	t.Parallel()
	manifest := testdata(t, "manifest.json")
	var tries atomic.Int32
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		if tries.Add(1) < handshakeTries {
			<-r.Context().Done() // held: the try's own time ends it
			return
		}
		_, _ = w.Write(manifest)
	}, Options{Timeouts: map[string]time.Duration{extensions.Handshake: 1500 * time.Millisecond}}) // a third for each try: enough for the last on a busy machine
	if _, err := c.Handshake(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := tries.Load(); n != handshakeTries {
		t.Fatalf("%d tries, want %d", n, handshakeTries)
	}
}

func TestADroppedHandshakeIsTriedAgain(t *testing.T) {
	t.Parallel()
	manifest := testdata(t, "manifest.json")
	var tries atomic.Int32
	c := server(t, func(w http.ResponseWriter, _ *http.Request) {
		if tries.Add(1) == 1 {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
			return
		}
		_, _ = w.Write(manifest)
	}, Options{})
	if _, err := c.Handshake(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := tries.Load(); n != 2 {
		t.Fatalf("%d tries, want 2", n)
	}
}

func TestARefusedHandshakeIsNotTriedAgain(t *testing.T) {
	t.Parallel()
	var tries atomic.Int32
	c := server(t, func(w http.ResponseWriter, _ *http.Request) {
		tries.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}, Options{})
	_, err := c.Handshake(context.Background())
	wantKind(t, err, KindInvalid)
	if n := tries.Load(); n != 1 {
		t.Fatalf("%d tries, want 1", n)
	}
}
