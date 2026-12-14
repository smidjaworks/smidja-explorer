package extensions

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/canvas"
	"reflib/internal/extensions/exttest"

	c "reflib/internal/contracts"
)

// asFailure is errors.As for a bridge failure.
func asFailure(err error, f **BridgeFailure) bool { return errors.As(err, f) }

// refArgs are a file operation's arguments.
func refArgs(ref int64) json.RawMessage {
	return json.RawMessage(`{"ref":` + itoa(int(ref)) + `,"size":512}`)
}

// bridged makes a bridge call from the place shown.
func bridged(t *testing.T, r *findRig, shown, op string, args json.RawMessage) api.ExtensionBridgeReply {
	t.Helper()
	out, err := r.x.Bridge(tctx, api.ExtensionBridge{Shown: shown, Op: op, Args: args})
	must(t, err)
	return out
}

// A picture is handed under its own permission, checked at the moment of
// the call, as the tool would be given it: recorded in Sent, logged as a
// call; a file held back or outside what the window shows is not found;
// an operation the bridge lacks is invalid; each refusal is logged.
func TestTheBridgeChecksEachCall(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermThumbnail, "ui.viewer")
	shown, _ := canvasPart(t, r, inlineView)
	got := bridged(t, r, shown.Shown, canvas.OpThumbnail, refArgs(int64(r.files[0])))
	var pic struct {
		MIME string `json:"mime"`
		Data []byte `json:"data"`
	}
	must(t, json.Unmarshal(got.Value, &pic))
	if got.Error != "" || pic.MIME != "image/webp" || len(pic.Data) != 1 {
		t.Fatalf("the thumbnail: %+v", got)
	}
	sent, err := r.lib.SentFor(tctx, r.files[0])
	must(t, err)
	if !slices.ContainsFunc(sent, func(s c.SentRecord) bool { return s.Host == r.id && s.What == "facts,thumbnail" }) {
		t.Errorf("the picture handed is not in Sent: %+v", sent)
	}
	cases := []struct {
		op         string
		args       json.RawMessage
		code, perm string
	}{
		{canvas.OpPreview, refArgs(int64(r.files[0])), canvas.CodeDenied, extensions.PermPreview},
		{canvas.OpSearch, json.RawMessage(`{"query":"cat"}`), canvas.CodeDenied, canvas.LibraryRead},
		{canvas.OpTagsAdd, json.RawMessage(`{"refs":[1],"names":["cat"]}`), canvas.CodeDenied, extensions.PermTagsAdd},
		{canvas.OpThumbnail, refArgs(int64(r.files[1])), canvas.CodeNotFound, ""},
		{canvas.OpThumbnail, refArgs(999999), canvas.CodeNotFound, ""},
		{canvas.OpThumbnail, json.RawMessage(`{"ref":"x"}`), canvas.CodeInvalid, ""},
		{canvas.OpThumbnail, json.RawMessage(`{"ref":1.5}`), canvas.CodeInvalid, ""},
		{"ls", nil, canvas.CodeInvalid, ""},
		{"file.bytes", refArgs(int64(r.files[0])), canvas.CodeInvalid, ""},
	}
	for _, k := range cases {
		got := bridged(t, r, shown.Shown, k.op, k.args)
		if got.Error != k.code || got.Permission != k.perm || got.Value != nil {
			t.Errorf("%s %s: %+v, want %s %s", k.op, k.args, got, k.code, k.perm)
		}
	}
	if held, _ := r.lib.SentFor(tctx, r.files[1]); len(held) != 0 {
		t.Errorf("a file held back went into Sent: %+v", held)
	}
	want := []string{"bridge.file.thumbnail=ok", "bridge.file.preview=denied", "bridge.search=denied", "bridge.tags.add=denied"}
	if hooks := loggedHooks(r); len(hooks) != 1+len(cases) || !slices.Equal(hooks[:4], want) {
		t.Errorf("the call log: %v", hooks)
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermCommand, "ui.viewer"}))
	if got := bridged(t, r, shown.Shown, canvas.OpThumbnail, refArgs(int64(r.files[0]))); got.Error != canvas.CodeDenied {
		t.Errorf("after the permission was taken back: %+v", got)
	}
}

// Only a place whose view holds a canvas may ask, while it is kept and its
// extension may be called.
func TestTheBridgeIsOnlyACanvass(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermThumbnail, "ui.viewer")
	plain := shownPart(t, r)
	ask := api.ExtensionBridge{Shown: plain, Op: canvas.OpThumbnail, Args: refArgs(int64(r.files[0]))}
	if _, err := r.x.Bridge(tctx, ask); reason(err) != api.ReasonExtensionDialogGone {
		t.Fatalf("a view without a canvas: %v", err)
	}
	if ok, err := r.x.CanvasOpens(tctx, plain, int64(r.files[0])); ok || reason(err) != api.ReasonExtensionDialogGone {
		t.Fatalf("open from a view without a canvas: %v %v", ok, err)
	}
	shown, _ := canvasPart(t, r, inlineView)
	ask.Shown = shown.Shown
	for ref, want := range map[int64]bool{int64(r.files[0]): true, 999999: false, 0: false, -4: false} {
		if ok, err := r.x.CanvasOpens(tctx, shown.Shown, ref); err != nil || ok != want {
			t.Errorf("open %d: %v %v", ref, ok, err)
		}
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermCommand, extensions.PermThumbnail}))
	if _, err := r.x.Bridge(tctx, ask); reason(err) != api.ReasonExtensionDenied || apptest.Value(err, "permission") != "ui.viewer" {
		t.Fatalf("without its place granted: %v", err)
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermCommand, extensions.PermThumbnail, "ui.viewer"}))
	r.x.CloseDialog(shown.Shown)
	if _, err := r.x.Bridge(tctx, ask); reason(err) != api.ReasonExtensionDialogGone {
		t.Fatalf("a place hidden: %v", err)
	}
	if _, err := r.x.CanvasCall(tctx, api.ExtensionCanvasCall{Shown: shown.Shown, Name: "x"}); reason(err) != api.ReasonExtensionDialogGone {
		t.Fatalf("a tool call from a place hidden: %v", err)
	}
}

// At most eight calls of a place run at once; one more is answered limit.
func TestTheBridgesCallsInFlight(t *testing.T) {
	t.Parallel()
	d := &dialog{}
	var land []func()
	for i := range canvas.MaxInFlight {
		give, ok := d.fly()
		if !ok {
			t.Fatalf("call %d of %d was not let fly", i+1, canvas.MaxInFlight)
		}
		land = append(land, give)
	}
	if _, ok := d.fly(); ok {
		t.Fatal("a ninth call flies")
	}
	land[0]()
	if _, ok := d.fly(); !ok {
		t.Fatal("no call flies after one landed")
	}
}

// A write's arguments are an action's reply's: a pair of refs and names,
// or a file's claims; anything else is invalid, more than 100 files limit.
func TestWriteArgs(t *testing.T) {
	t.Parallel()
	add, _ := canvas.OpOf(canvas.OpTagsAdd)
	remove, _ := canvas.OpOf(canvas.OpTagsRemove)
	claim, _ := canvas.OpOf(canvas.OpClaim)
	rep, err := writeArgs(add, json.RawMessage(`{"refs":[3,4],"names":["cat"]}`))
	if err != nil || rep.Tags == nil || len(rep.Tags.Add) != 1 || len(rep.Tags.Remove) != 0 || rep.Claims != nil {
		t.Fatalf("tags.add: %+v %v", rep, err)
	}
	rep, err = writeArgs(remove, json.RawMessage(`{"refs":[3],"names":["cat"]}`))
	if err != nil || len(rep.Tags.Remove) != 1 || len(rep.Tags.Add) != 0 {
		t.Fatalf("tags.remove: %+v %v", rep, err)
	}
	rep, err = writeArgs(claim, json.RawMessage(`{"ref":3,"claims":[{"postURL":"https://example.org/post/2","confidence":0.9}]}`))
	if err != nil || rep.Claims == nil || rep.Claims.Ref != 3 || rep.Tags != nil {
		t.Fatalf("sources.claim: %+v %v", rep, err)
	}
	many := `{"refs":[` + strings.TrimSuffix(strings.Repeat("1,", canvas.MaxRefs+1), ",") + `],"names":["cat"]}`
	bad := map[string]struct {
		op   canvas.Op
		args string
	}{
		canvas.CodeInvalid + " no names":  {add, `{"refs":[1]}`},
		canvas.CodeInvalid + " no refs":   {remove, `{"names":["cat"]}`},
		canvas.CodeInvalid + " not json":  {add, `[`},
		canvas.CodeInvalid + " no claims": {claim, `{"ref":3}`},
		canvas.CodeInvalid + " no ref":    {claim, `{"claims":[{"confidence":1}]}`},
		canvas.CodeLimit + " many":        {add, many},
	}
	for want, k := range bad {
		_, err := writeArgs(k.op, json.RawMessage(k.args))
		var f *BridgeFailure
		if !asFailure(err, &f) || !strings.HasPrefix(want, f.Code+" ") {
			t.Errorf("%s: %v", want, err)
		}
	}
}

// A claim of the place's file through the bridge is kept as Use this
// source's is; a claim of another file is refused, and nothing is kept.
func TestABridgeWriteIsAnActionsWrite(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, "ui.viewer")
	shown, _ := canvasPart(t, r, inlineView)
	claims := func(ref int64) json.RawMessage {
		return json.RawMessage(`{"ref":` + itoa(int(ref)) + `,"claims":[{"postURL":"https://example.org/post/7","confidence":0.9}]}`)
	}
	got := bridged(t, r, shown.Shown, canvas.OpClaim, claims(int64(r.files[0])))
	if got.Error != "" || got.Written.Claims != 1 || string(got.Value) != `{"files":1}` {
		t.Fatalf("the claim: %+v", got)
	}
	results, err := r.lib.ExtensionResultsFor(tctx, r.files[:1])
	must(t, err)
	if len(results[r.files[0]]) == 0 || !strings.Contains(string(results[r.files[0]][0].Payload), "post/7") {
		t.Errorf("the claim is not kept: %+v", results)
	}
	other := bridged(t, r, shown.Shown, canvas.OpClaim, claims(int64(r.files[2])))
	if other.Error == "" || other.Written.Claims != 0 {
		t.Fatalf("a claim of a file the place was not given: %+v", other)
	}
	if kept, _ := r.lib.ExtensionResultsFor(tctx, r.files[2:3]); len(kept[r.files[2]]) != 0 {
		t.Errorf("a claim of another file was kept: %+v", kept)
	}
}

// lastBody is the body of the last request the fake got at a hook point.
func lastBody(f *exttest.Fake, hook string) string {
	body := ""
	for _, req := range f.Requests() {
		if req.Path == "/hooks/"+hook {
			body = string(req.Body)
		}
	}
	return body
}

// canvasCalls are the canvas.call requests the fake got.
func canvasCalls(t *testing.T, f *exttest.Fake) []extensions.CanvasCallRequest {
	t.Helper()
	var out []extensions.CanvasCallRequest
	for _, req := range f.Requests() {
		if req.Path == "/hooks/"+extensions.HookCanvasCall {
			var got extensions.Request[extensions.CanvasCallRequest]
			must(t, json.Unmarshal(req.Body, &got))
			out = append(out, got.Data)
		}
	}
	return out
}

// A canvas's tool call goes to canvas.call with its component (none for
// an inline canvas, of an extension added by address), its name, its
// payload and the place's file, and the reply comes back; a component the
// view does not show (an inline call too, once the view holds none), no
// name, a name past 60 characters or a payload past the limit never
// leaves, and is in the call log.
func TestACanvasCallsItsTool(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	shown, _ := canvasPart(t, r, inlineView)
	inline, err := r.x.CanvasCall(tctx, api.ExtensionCanvasCall{Shown: shown.Shown, Name: "match-preview"})
	must(t, err)
	sent := canvasCalls(t, r.fake)
	if inline.Error != "" || !strings.Contains(string(inline.Value), `"echo"`) || len(sent) != 1 {
		t.Fatalf("an inline canvas's call: %+v, %d sent", inline, len(sent))
	}
	if k := sent[0]; k.Component != "" || k.Name != "match-preview" || !slices.Equal(k.Refs, []int64{int64(r.files[0])}) {
		t.Fatalf("the inline call's request: %+v", k)
	}
	if body := lastBody(r.fake, extensions.HookCanvasCall); strings.Contains(body, `"component"`) {
		t.Fatalf("an inline call names a component: %s", body)
	}
	if _, err := r.x.CanvasCall(tctx, api.ExtensionCanvasCall{Shown: shown.Shown, Component: "compare", Name: "x"}); err != nil {
		t.Fatal(err)
	}
	refused := func(l Call) bool { return l.Hook == extensions.HookCanvasCall && l.Result == canvas.CodeInvalid }
	if log := r.x.Calls(r.id); !slices.ContainsFunc(log, refused) {
		t.Fatalf("the refusal is not in the call log: %+v", log)
	}
	// The place's view with a component of the manifest, as an extension with a folder shows it.
	d, kept := r.x.dialogs.get(shown.Shown)
	if !kept {
		t.Fatal("the place's view is not kept")
	}
	d.showWhole(blocks.View{ID: "cmp", Blocks: []blocks.Block{&blocks.Canvas{Component: "compare", Src: canvas.URL(r.id, "compare")}}}, nil)
	got, err := r.x.CanvasCall(tctx, api.ExtensionCanvasCall{Shown: shown.Shown, Component: "compare", Name: "match-preview", Payload: json.RawMessage(`{"item":"m1"}`)})
	must(t, err)
	calls := canvasCalls(t, r.fake)
	if got.Error != "" || !strings.Contains(string(got.Value), `"echo"`) || len(calls) != 2 {
		t.Fatalf("the call: %+v, %d sent", got, len(calls))
	}
	if k := calls[1]; k.Name != "match-preview" || string(k.Payload) != `{"item":"m1"}` || k.Component != "compare" || !slices.Equal(k.Refs, []int64{int64(r.files[0])}) {
		t.Fatalf("the request: %+v", k)
	}
	big := json.RawMessage(`"` + strings.Repeat("a", canvas.MaxPayload) + `"`)
	bad := map[string]api.ExtensionCanvasCall{
		canvas.CodeInvalid + " component": {Shown: shown.Shown, Component: "dial", Name: "x"},
		canvas.CodeInvalid + " inline":    {Shown: shown.Shown, Name: "x"},
		canvas.CodeInvalid + " name":      {Shown: shown.Shown, Component: "compare"},
		canvas.CodeInvalid + " long name": {Shown: shown.Shown, Component: "compare", Name: strings.Repeat("n", canvas.MaxName+1)},
		canvas.CodeLimit + " payload":     {Shown: shown.Shown, Component: "compare", Name: "x", Payload: big},
	}
	for want, ask := range bad {
		got, err := r.x.CanvasCall(tctx, ask)
		if err != nil || !strings.HasPrefix(want, got.Error+" ") || got.Error == "" {
			t.Errorf("%s: %+v %v", want, got, err)
		}
	}
	if n := len(canvasCalls(t, r.fake)); n != 2 {
		t.Errorf("%d calls left, want 2", n)
	}
	r.fake.Script(extensions.HookCanvasCall, exttest.Script{Reply: []byte(`{"protocol":1,"error":{"code":"unavailable","message":"That match is gone"}}`)})
	failed, err := r.x.CanvasCall(tctx, api.ExtensionCanvasCall{Shown: shown.Shown, Component: "compare", Name: "match-preview"})
	must(t, err)
	if failed.Error != canvas.CodeFailed || !strings.Contains(failed.Message, "That match is gone") || failed.Value != nil {
		t.Fatalf("the tool's error: %+v", failed)
	}
}

// A component grown past its place's limit is logged once for a view; a
// view shown whole starts anew.
func TestACanvasGrownIsLoggedOnce(t *testing.T) {
	t.Parallel()
	d := &dialog{}
	if !d.grown() || d.grown() {
		t.Fatal("not once")
	}
	d.showWhole(blocks.View{}, nil)
	if !d.grown() {
		t.Fatal("a view shown whole does not start anew")
	}
}
