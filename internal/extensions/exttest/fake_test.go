package exttest

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
)

// client is a client of f, sending key.
func client(t *testing.T, f *Fake, key string, o call.Options) *call.Client {
	t.Helper()
	o.Address, o.Key, o.AppVersion = f.Serve(t), key, "0.9.0"
	c, err := call.New(o)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// find calls source.find on a generated file.
func find(c *call.Client) (extensions.SourceFindReply, error) {
	in := call.Call[extensions.SourceFindRequest]{Hook: "source.find", Data: extensions.SourceFindRequest{
		File: extensions.GivenFile{Ref: 1, Kind: "image"}, Reason: "asked",
	}}
	return call.Do[extensions.SourceFindRequest, extensions.SourceFindReply](context.Background(), c, in)
}

// wantKind fails unless err is a failure of kind k.
func wantKind(t *testing.T, err error, k call.Kind) *call.Failure {
	t.Helper()
	f := call.AsFailure(err)
	if f == nil || f.Kind != k {
		t.Fatalf("got %v, want %s", err, k)
	}
	return f
}

func TestTheManifestAndTheRepliesPassTheSchema(t *testing.T) {
	t.Parallel()
	b, _ := json.Marshal(Manifest())
	if ps := extensions.Validate("manifest", b); len(ps) > 0 {
		t.Fatalf("the manifest: %v", ps)
	}
	defs := map[string]string{"source.find": "sourceFindReply", "files.command": "filesCommandReply", "view": "view", "action": "actionReply"}
	for hook, ok := range replies {
		def := defs[hook]
		if def == "" {
			continue
		}
		for _, varies := range []bool{false, true} {
			if _, ps := extensions.DecodeReply[json.RawMessage](def, defaultReply(hook, varies, 3)); len(ps) > 0 {
				t.Errorf("%s (varies %v): %v; %v", hook, varies, ps, ok)
			}
		}
	}
}

func TestTheFakeAnswersAndRecords(t *testing.T) {
	t.Parallel()
	f := New()
	c := client(t, f, DefaultKey, call.Options{})
	if h, err := c.Handshake(context.Background()); err != nil || h.Manifest.ID != "fake" {
		t.Fatalf("%+v, %v", h, err)
	}
	got, err := find(c)
	if err != nil || len(got.Claims) != 1 {
		t.Fatalf("%+v, %v", got, err)
	}
	reqs := f.Requests()
	if len(reqs) != 2 || reqs[1].Path != "/hooks/source.find" || reqs[1].Header.Get("X-Smidja-Key") != DefaultKey {
		t.Fatalf("%+v", reqs)
	}
}

func TestTheFakeRefusesAWrongKeyAndAHookPointItDoesNotServe(t *testing.T) {
	t.Parallel()
	f := New()
	_, err := find(client(t, f, "wrong", call.Options{}))
	if wantKind(t, err, call.KindInvalid).Status != 401 {
		t.Fatalf("%v", err)
	}
	m := Manifest()
	m.Hooks = []string{"view"}
	f.SetManifest(m)
	_, err = find(client(t, f, DefaultKey, call.Options{}))
	if wantKind(t, err, call.KindError).Code != extensions.CodeUnsupported {
		t.Fatalf("%v", err)
	}
}

func TestTheFakeIsScriptedPerHookPoint(t *testing.T) {
	t.Parallel()
	f := New()
	f.Script("source.find", Script{Delay: 300 * time.Millisecond})
	f.Script("files.command", Script{Progress: []extensions.ProgressState{{Done: 1, Total: 2}, {Done: 2, Total: 2}}})
	f.Script("view", Script{Endless: true})
	f.Script("action", Script{Crash: true})
	c := client(t, f, DefaultKey, call.Options{ProgressEvery: -1, Timeouts: map[string]time.Duration{"source.find": 50 * time.Millisecond}})
	_, err := find(c)
	wantKind(t, err, call.KindTimedOut)
	var seen []extensions.ProgressState
	cmd := call.Call[any]{Hook: "files.command", Data: map[string]any{"command": "count", "scope": "app"}, Progress: func(p extensions.ProgressState) { seen = append(seen, p) }}
	if _, err := call.Do[any, json.RawMessage](context.Background(), c, cmd); err != nil || len(seen) != 2 {
		t.Fatalf("%v, %+v", err, seen)
	}
	_, err = call.Do[any, json.RawMessage](context.Background(), c, call.Call[any]{Hook: "view", Data: map[string]any{"place": "panel", "why": "shown"}})
	wantKind(t, err, call.KindTooLarge)
	_, err = call.Do[any, json.RawMessage](context.Background(), c, call.Call[any]{Hook: "action", Data: map[string]any{"place": "panel", "view": "v", "action": "a"}})
	wantKind(t, err, call.KindDropped)
}

// A view set for a place answers that place alone; a script's reply wins.
func TestTheFakeAnswersAViewPerPlace(t *testing.T) {
	t.Parallel()
	f := New()
	f.SetView("map", []byte(`{"id":"map","blocks":[{"type":"text","text":"The map."}]}`))
	c := client(t, f, DefaultKey, call.Options{})
	view := func(place string) string {
		t.Helper()
		got, err := call.Do[any, json.RawMessage](context.Background(), c, call.Call[any]{Hook: "view", Data: map[string]any{"place": place, "why": "shown"}})
		if err != nil {
			t.Fatalf("%s: %v", place, err)
		}
		return string(got)
	}
	if got := view("map"); !strings.Contains(got, "The map.") {
		t.Errorf("the place's view: %s", got)
	}
	if got := view("panel"); !strings.Contains(got, "A fake view.") {
		t.Errorf("another place's view: %s", got)
	}
	f.Script("view", Script{Reply: okOf(t, map[string]any{"id": "scripted", "blocks": []any{}})})
	if got := view("map"); !strings.Contains(got, "scripted") {
		t.Errorf("a scripted view: %s", got)
	}
}

// okOf is ok as a reply's body.
func okOf(t *testing.T, ok any) []byte {
	t.Helper()
	b, err := json.Marshal(OK(ok))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
