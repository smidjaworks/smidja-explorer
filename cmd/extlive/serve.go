package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/runtime"
)

// maxBody is the most of a request the tool reads.
const maxBody = 1 << 20

// tool is the tool of one of this command's extensions: the manifest it
// serves, its views by place, the app's key, which every request must
// carry, and for Frame check the trap its component's requests would
// reach.
type tool struct {
	manifest []byte
	views    fs.FS
	key      string
	trap     *trap
}

// serve answers the handshake, view, action and canvas.call on loopback
// until the app stops it: at --port, else the port the app hands a tool it
// starts; --kit names the extension (places, the default, or frame, which
// opens the trap first).
func serve(args []string) error {
	fl := flag.NewFlagSet("extlive serve", flag.ContinueOnError)
	port := fl.String("port", os.Getenv(runtime.PortVariable), "the loopback port to listen on")
	kit := fl.String("kit", kitPlaces, "the extension served: places or frame")
	if err := fl.Parse(args); err != nil {
		return err
	}
	t, err := newTool(*kit, os.Getenv(runtime.KeyVariable))
	if err != nil {
		return err
	}
	if *kit == kitFrame {
		if t.trap, err = openTrap(trapHosts()); err != nil {
			return err
		}
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", *port))
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: t, ReadHeaderTimeout: 10 * time.Second}
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// newTool reads the embedded extension kit: its manifest as a tool serves
// it, without $schema (and with no run, which only the package has).
func newTool(kit, key string) (tool, error) {
	if kit != kitPlaces && kit != kitFrame {
		return tool{}, errors.New("no such kit: " + kit)
	}
	sub, err := fs.Sub(kitsFS, kit)
	if err != nil {
		return tool{}, err
	}
	raw, err := fs.ReadFile(sub, manifestFile)
	if err != nil {
		return tool{}, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return tool{}, err
	}
	delete(m, "$schema")
	delete(m, "run")
	served, err := json.Marshal(m)
	return tool{manifest: served, views: sub, key: key}, err
}

// ServeHTTP answers GET /extension and POST /hooks/<hook>; a request
// without the app's key is refused.
func (t tool) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if t.key != "" && r.Header.Get("X-Smidja-Key") != t.key {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch hook, isHook := strings.CutPrefix(r.URL.Path, "/hooks/"); {
	case r.Method == http.MethodGet && r.URL.Path == "/"+extensions.Handshake:
		writeJSON(w, t.manifest)
	case r.Method == http.MethodPost && isHook:
		body, _ := io.ReadAll(io.LimitReader(r.Body, maxBody))
		writeJSON(w, t.hook(hook, body))
	default:
		http.NotFound(w, r)
	}
}

// hook is a hook point's answer: the place's view, a press's toast, a
// component's call to the trap, or an error (unsupported for another hook
// point, invalid for a request the schema refuses).
func (t tool) hook(hook string, body []byte) []byte {
	served := hook == extensions.HookView || hook == extensions.HookAction ||
		hook == extensions.HookCanvasCall && t.trap != nil
	switch {
	case !served:
		return failed(extensions.CodeUnsupported, "Not served: "+hook)
	case len(extensions.Validate("request", body)) > 0:
		return failed(extensions.CodeInvalid, "The request was not understood.")
	case hook == extensions.HookView:
		return t.view(body)
	case hook == extensions.HookCanvasCall:
		return t.trap.call(body)
	}
	return t.press(body)
}

// view answers the view of the place asked for.
func (t tool) view(body []byte) []byte {
	var req extensions.Request[extensions.ViewRequest]
	if json.Unmarshal(body, &req) != nil {
		return failed(extensions.CodeInvalid, "The request was not understood.")
	}
	view, err := fs.ReadFile(t.views, viewFile(req.Data.Place))
	if err != nil {
		return failed(extensions.CodeNotFound, "No such place: "+req.Data.Place)
	}
	return done(json.RawMessage(view))
}

// press answers a press with its toast; Frame check's verdict is the
// trap's.
func (t tool) press(body []byte) []byte {
	var req extensions.Request[extensions.ActionRequest]
	if json.Unmarshal(body, &req) != nil {
		return failed(extensions.CodeInvalid, "The request was not understood.")
	}
	text, ok := pressed[req.Data.Action]
	if t.trap != nil {
		text, ok = t.trap.verdict(req.Data.Action, time.Now())
	}
	if !ok {
		return failed(extensions.CodeNotFound, "No such action: "+req.Data.Action)
	}
	return done(extensions.ActionReply{Toast: &extensions.Toast{Text: text}})
}

// done is a reply that did what was asked.
func done[T any](ok T) []byte {
	return reply(extensions.Reply[T]{Protocol: extensions.Protocol, OK: &ok})
}

// failed is a reply with an error.
func failed(code extensions.ErrorCode, message string) []byte {
	return reply(extensions.Reply[json.RawMessage]{Protocol: extensions.Protocol, Error: &extensions.Error{Code: code, Message: message}})
}

func reply[T any](r extensions.Reply[T]) []byte {
	data, err := json.Marshal(r)
	if err != nil {
		return failed(extensions.CodeInvalid, err.Error())
	}
	return data
}

func writeJSON(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}
