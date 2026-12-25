package call

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
)

func TestACallSendsTheEnvelopeTheHeadersAndReadsTheReply(t *testing.T) {
	t.Parallel()
	var body []byte
	var hdr http.Header
	var path string
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		hdr, path = r.Header, r.URL.Path
		answer(w, found)
	}, Options{})
	in := findCall()
	in.ID, in.Language = "6f1c2a4e-8b0d-4c39-9e57-2d1f0a6b7c11", "cs"
	got, err := find(c, in)
	if err != nil || len(got.Claims) != 1 || got.Claims[0].Site != "example" {
		t.Fatalf("%+v, %v", got, err)
	}
	if ps := extensions.Validate("request", body); len(ps) > 0 {
		t.Fatalf("the request fails the schema: %v", ps)
	}
	env, _ := extensions.Decode[extensions.Request[json.RawMessage]]("request", body)
	if env.Call.ID != in.ID || env.Call.Hook != "source.find" || env.Call.Attempt != 1 || env.Language != "cs" || env.App.Version != "0.9.0" {
		t.Fatalf("%+v", env)
	}
	want := map[string]string{
		"X-Smidja-Key": testKey, "X-Smidja-Call": in.ID, "Content-Type": "application/json",
		"User-Agent": "smidja-explorer/0.9.0", "X-Smidja-App": "",
	}
	for k, v := range want {
		if hdr.Get(k) != v {
			t.Errorf("%s: %q, want %q", k, hdr.Get(k), v)
		}
	}
	if path != "/prefix/hooks/source.find" {
		t.Errorf("path %s", path)
	}
}

func TestARequestTheSchemaRefusesIsNotSent(t *testing.T) {
	t.Parallel()
	sent := false
	c := server(t, func(http.ResponseWriter, *http.Request) { sent = true }, Options{})
	in := findCall()
	in.Data.Reason = "no such reason"
	_, err := find(c, in)
	if f := wantKind(t, err, KindRequest); len(f.Problems) == 0 || sent {
		t.Fatalf("%v, sent %v", f, sent)
	}
}

func TestARequestPastItsLimitIsNotSent(t *testing.T) {
	t.Parallel()
	sent := false
	c := server(t, func(http.ResponseWriter, *http.Request) { sent = true }, Options{})
	data := map[string]any{"component": "c", "name": "big", "payload": strings.Repeat("x", MaxRequest)}
	_, err := Do[map[string]any, json.RawMessage](context.Background(), c, Call[map[string]any]{Hook: "canvas.call", Data: data})
	if f := wantKind(t, err, KindRequestTooLarge); sent || f.Went {
		t.Fatalf("sent %v, %+v", sent, f)
	}
}

func TestAReplyIsHeldToItsHookPointsLimit(t *testing.T) {
	t.Parallel()
	blocks := make([]any, 60)
	for i := range blocks {
		blocks[i] = map[string]any{"type": "text", "text": strings.Repeat("v", 19000)}
	}
	view := exttest.OK(map[string]any{"id": "big", "blocks": blocks}) // over 1 MiB
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/view") {
			answer(w, view)
			return
		}
		answer(w, exttest.OK(map[string]any{"claims": []any{}, "note": strings.Repeat("n", SmallReply)}))
	}, Options{})
	_, err := find(c, findCall())
	wantKind(t, err, KindTooLarge)
	data := map[string]any{"place": "p", "why": "shown"}
	if _, err := Do[map[string]any, json.RawMessage](context.Background(), c, Call[map[string]any]{Hook: "view", Data: data}); err != nil {
		t.Fatalf("a large view: %v", err)
	}
}

func TestABadReplyIsAFailedCall(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		write func(http.ResponseWriter)
		want  Kind
	}{
		"not JSON":             {func(w http.ResponseWriter) { _, _ = w.Write([]byte("fine, thanks")) }, KindNotJSON},
		"neither ok nor error": {func(w http.ResponseWriter) { answer(w, map[string]any{"protocol": 1}) }, KindInvalid},
		"ok off the schema":    {func(w http.ResponseWriter) { answer(w, exttest.OK(map[string]any{"claims": "none"})) }, KindInvalid},
		"another status":       {func(w http.ResponseWriter) { w.WriteHeader(http.StatusInternalServerError) }, KindInvalid},
		"204 to a hook point":  {func(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }, KindInvalid},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := server(t, func(w http.ResponseWriter, _ *http.Request) { tc.write(w) }, Options{})
			_, err := find(c, findCall())
			wantKind(t, err, tc.want)
		})
	}
}

// event is a files.added batch.
func event() Call[map[string]any] {
	return Call[map[string]any]{Hook: "files.added", Data: map[string]any{
		"event": "files.added", "seq": 1, "reset": false, "by": "owner",
		"changes": []any{map[string]any{"ref": 1, "path": "a/b.png"}},
	}}
}

func TestAnEventIsAnswered204OrOK(t *testing.T) {
	t.Parallel()
	for _, write := range []func(http.ResponseWriter){
		func(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) },
		func(w http.ResponseWriter) { answer(w, exttest.OK(map[string]any{})) },
	} {
		c := server(t, func(w http.ResponseWriter, _ *http.Request) { write(w) }, Options{})
		if _, err := Do[map[string]any, json.RawMessage](context.Background(), c, event()); err != nil {
			t.Fatal(err)
		}
	}
}

// stall reads the request, then waits until the caller gives up: the
// server sees the connection close only once the body is read.
func stall(_ http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	<-r.Context().Done()
}

func TestASlowToolTimesOut(t *testing.T) {
	t.Parallel()
	c := server(t, stall, Options{Timeouts: map[string]time.Duration{"source.find": 50 * time.Millisecond}})
	start := time.Now()
	_, err := find(c, findCall())
	if wantKind(t, err, KindTimedOut); time.Since(start) > 5*time.Second {
		t.Fatalf("took %s", time.Since(start))
	}
}

func TestTheHandshakeHasItsOwnTime(t *testing.T) {
	t.Parallel()
	c := server(t, stall, Options{Timeouts: map[string]time.Duration{extensions.Handshake: 50 * time.Millisecond}})
	_, err := c.Handshake(context.Background())
	wantKind(t, err, KindTimedOut)
}

func TestACallerGivingUpIsCancelled(t *testing.T) {
	t.Parallel()
	c := server(t, stall, Options{})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := Do[extensions.SourceFindRequest, extensions.SourceFindReply](ctx, c, findCall())
	wantKind(t, err, KindCancelled)
}

// endless writes a body that never ends, a chunk every pause.
func endless(pause time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"protocol":1,"ok":{"note":"`))
		chunk := []byte(strings.Repeat("a", 4096))
		for r.Context().Err() == nil {
			if _, err := w.Write(chunk); err != nil {
				return
			}
			http.NewResponseController(w).Flush()
			time.Sleep(pause)
		}
	}
}

func TestABodyThatNeverEndsFails(t *testing.T) {
	t.Parallel()
	c := server(t, endless(0), Options{})
	_, err := find(c, findCall())
	wantKind(t, err, KindTooLarge)
	slow := server(t, endless(20*time.Millisecond), Options{Timeouts: map[string]time.Duration{"source.find": 100 * time.Millisecond}})
	_, err = find(slow, findCall())
	wantKind(t, err, KindTimedOut)
}

// A view with a block the schema lacks is a reply of the app's client, whose
// caller checks its blocks; the conformance check's client refuses it.
func TestAViewsBlocksAreForTheCallerUnlessStrict(t *testing.T) {
	t.Parallel()
	view := exttest.OK(map[string]any{"id": "v", "blocks": []any{map[string]any{"type": "globe"}}})
	in := Call[map[string]any]{Hook: "view", Data: map[string]any{"place": "p", "why": "shown"}}
	for _, strict := range []bool{false, true} {
		c := server(t, func(w http.ResponseWriter, _ *http.Request) { answer(w, view) }, Options{Strict: strict})
		_, err := Do[map[string]any, json.RawMessage](context.Background(), c, in)
		if strict {
			wantKind(t, err, KindInvalid)
		} else if err != nil {
			t.Errorf("the app's client: %v", err)
		}
	}
}
