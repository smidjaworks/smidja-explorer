package exttest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"reflib/internal/extensions"
)

// maxBody is the most of a request the fake reads.
const maxBody = 32 << 20

// ServeHTTP answers GET /extension and POST /hooks/<hook>.
func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, maxBody))
	switch hook, isHook := strings.CutPrefix(r.URL.Path, "/hooks/"); {
	case r.Method == http.MethodGet && r.URL.Path == "/extension":
		f.handshake(w, r, body)
	case r.Method == http.MethodPost && isHook:
		f.hook(w, r, body, hook)
	default:
		http.NotFound(w, r)
	}
}

// handshake answers the manifest.
func (f *Fake) handshake(w http.ResponseWriter, r *http.Request, body []byte) {
	st := f.record(r, body, extensions.Handshake)
	if !st.keyOK(r) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	respond(w, r, st.script, st.manifest)
}

// hook answers a hook call: refused, unsupported, invalid, or the script's
// answer over the view set for the place (SetView) or the default one.
func (f *Fake) hook(w http.ResponseWriter, r *http.Request, body []byte, hook string) {
	st := f.record(r, body, hook)
	switch {
	case !st.keyOK(r):
		w.WriteHeader(http.StatusUnauthorized)
	case !st.served && st.unknown != 0:
		w.WriteHeader(st.unknown)
	case !st.served:
		writeJSON(w, http.StatusOK, errorBody(extensions.CodeUnsupported, "Not served: "+hook))
	case !st.script.Lenient && !requestOK(hook, body):
		writeJSON(w, http.StatusOK, errorBody(extensions.CodeInvalid, "The request was not understood."))
	case st.view != nil && !st.script.Varies:
		respond(w, r, st.script, st.view)
	default:
		respond(w, r, st.script, defaultReply(hook, st.script.Varies, st.call))
	}
}

// keyOK says whether r carries the key the fake takes.
func (st state) keyOK(r *http.Request) bool {
	return st.key == "" || r.Header.Get("X-Smidja-Key") == st.key
}

// requestOK says whether body is a request for hook the schema takes.
func requestOK(hook string, body []byte) bool {
	var env struct {
		Call struct {
			Hook string `json:"hook"`
		} `json:"call"`
	}
	return json.Unmarshal(body, &env) == nil && env.Call.Hook == hook && len(extensions.Validate("request", body)) == 0
}

// defaultReply is hook's answer: its example's ok, or nil (204) for an
// event; with varies, one that names the call.
func defaultReply(hook string, varies bool, n int) []byte {
	switch {
	case varies && hook == extensions.HookSourceFind:
		return okBody(map[string]any{"claims": []any{}, "note": fmt.Sprintf("Call %d.", n)})
	case varies && hook == extensions.HookView:
		return okBody(map[string]any{"id": place, "title": fmt.Sprintf("Call %d", n), "blocks": []any{}})
	case varies && (hook == extensions.HookFilesCommand || hook == extensions.HookAction):
		return okBody(toast(fmt.Sprintf("Call %d.", n)))
	case varies:
		return okBody(map[string]any{"call": n})
	case extensions.IsEvent(hook):
		return nil
	}
	return okBody(replies[hook])
}

// respond answers body, or nil for 204, as s says.
func respond(w http.ResponseWriter, r *http.Request, s Script, body []byte) {
	if s.Delay > 0 && !pause(r, s.Delay) {
		return
	}
	if s.Reply != nil {
		body = s.Reply
	}
	switch {
	case s.Crash:
		crash(w)
	case s.Endless:
		endless(w, r)
	case len(s.Progress) > 0:
		streamed(w, r, s, body)
	case body == nil:
		w.WriteHeader(or(s.Status, http.StatusNoContent))
	default:
		writeJSON(w, or(s.Status, http.StatusOK), body)
	}
}

// or is v, or else when v is 0.
func or(v, otherwise int) int {
	if v == 0 {
		return otherwise
	}
	return v
}

// pause waits d; false when the caller gave up first.
func pause(r *http.Request, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-r.Context().Done():
		return false
	}
}

// writeJSON writes a JSON body with status.
func writeJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// crash closes the connection with no answer.
func crash(w http.ResponseWriter) {
	if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
		_ = conn.Close()
	}
}

// endless writes a body that never ends, until the caller gives up.
func endless(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, `{"protocol":1,"ok":{"note":"`)
	chunk := []byte(strings.Repeat("a", 64<<10))
	rc := http.NewResponseController(w)
	for r.Context().Err() == nil {
		if _, err := w.Write(chunk); err != nil {
			return
		}
		_ = rc.Flush()
		time.Sleep(time.Millisecond)
	}
}

// streamed writes s's progress lines, then body, as ndjson.
func streamed(w http.ResponseWriter, r *http.Request, s Script, body []byte) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.WriteHeader(or(s.Status, http.StatusOK))
	rc := http.NewResponseController(w)
	for _, p := range s.Progress {
		line, _ := json.Marshal(extensions.Progress{Progress: p})
		_, _ = w.Write(append(line, '\n'))
		_ = rc.Flush()
		if s.Every > 0 && !pause(r, s.Every) {
			return
		}
	}
	_, _ = w.Write(append(body, '\n'))
}
