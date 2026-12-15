package extensions

import (
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/canvas"

	c "reflib/internal/contracts"
)

// startPart shows the rig's viewer part with a view of a text to patch and
// a button, and gives its place.
func startPart(t *testing.T, r *findRig) string {
	t.Helper()
	scriptView(r.fake, `{"id":"start","blocks":[{"type":"text","id":"note","text":"Nothing yet"},`+
		`{"type":"actions","items":[{"id":"find","label":"Find"}]}]}`)
	shown, err := r.x.ShowPlace(tctx, api.ExtensionShowPlace{Extension: r.id, Place: manifest().Places[0].ID, File: int64(r.files[0])})
	must(t, err)
	if shown.Shown == "" {
		t.Fatalf("not shown: %+v", shown)
	}
	return shown.Shown
}

// A run the app does not take leaves the rest of the reply: its view, its
// patch and its data.
func TestARunNotTakenLeavesTheReply(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, "ui.viewer")
	shown := startPart(t, r)
	e, err := r.lib.Extension(tctx, r.id)
	must(t, err)
	serves := func(m extensions.Manifest) { r.x.with(r.id, func(h *held) { h.served = &m }) }
	whole := r.x.manifestOf(e)
	none := whole
	none.Hooks = slices.DeleteFunc(slices.Clone(whole.Hooks), func(h string) bool { return h == extensions.HookSourceFind })
	serves(none)
	press := func(view string) api.ExtensionActReply {
		t.Helper()
		out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: view, Action: "find"})
		must(t, err)
		return out
	}
	act(r.fake, `{"run":"source.find","data":{"n":1},"patch":[{"id":"note","block":{"type":"text","text":"patched"}}]}`)
	if out := press("start"); len(out.Patch) != 1 || !strings.Contains(string(out.Data), `"n"`) {
		t.Errorf("a patch beside a run not taken: %+v", out)
	}
	act(r.fake, `{"run":"source.find","view":{"id":"next","blocks":[{"type":"text","text":"next"}]}}`)
	if out := press("start"); !strings.Contains(string(out.View), `"next"`) {
		t.Errorf("a view beside a run not taken: %+v", out)
	}
	if n := len(findRequests(r)); n != 0 {
		t.Errorf("%d asked of source.find", n)
	}
	serves(whole)
	act(r.fake, `{"run":"source.find","data":{"n":2}}`)
	if out := press("next"); !strings.Contains(string(out.Data), `"n"`) || len(findRequests(r)) != 1 {
		t.Errorf("the data beside a run taken: %+v", out)
	}
}

// A run whose permission is not granted is one more thing refused; the
// rest of the reply is taken.
func TestARunNotGrantedIsRefusedAlone(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	shown := startPart(t, r)
	act(r.fake, `{"run":"source.find","patch":[{"id":"note","block":{"type":"text","text":"patched"}}]}`)
	out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "start", Action: "find"})
	must(t, err)
	denied := func(f api.ExtensionRefusal) bool {
		return f.Why == api.RefusedDenied && f.Permission == extensions.PermClaim
	}
	if len(out.Patch) != 1 || !slices.ContainsFunc(out.Refused, denied) || len(findRequests(r)) != 0 {
		t.Errorf("the reply: %+v", out)
	}
}

// An action's claims are kept as the action's: a command's claims of the
// file stay beside them.
func TestAnActionsClaimsAreItsOwn(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, "ui.viewer")
	file := r.files[0]
	must(t, r.lib.PutExtensionResult(tctx, c.ExtensionResult{
		File: file, Extension: r.id, Hook: extensions.HookFilesCommand, Version: manifest().Version,
		Payload: []byte(`{"claims":[{"postURL":"https://example.org/post/1","confidence":0.5}]}`), At: r.x.now(),
	}))
	shown := startPart(t, r)
	act(r.fake, `{"claims":{"ref":`+itoa(int(file))+`,"claims":[{"postURL":"https://example.org/post/2","confidence":0.9}]}}`)
	out, err := r.x.Act(tctx, api.ExtensionAct{Dialog: shown, View: "start", Action: "find"})
	must(t, err)
	if out.Written.Claims != 1 {
		t.Fatalf("written %+v", out)
	}
	results, err := r.lib.ExtensionResultsFor(tctx, []c.FileID{file})
	must(t, err)
	hooks := []string{}
	for _, res := range results[file] {
		hooks = append(hooks, res.Hook)
	}
	slices.Sort(hooks)
	if !slices.Equal(hooks, []string{extensions.HookAction, extensions.HookFilesCommand}) {
		t.Errorf("results of %v", hooks)
	}
	extra, err := r.x.Extra(tctx, []c.FileID{file})
	must(t, err)
	if len(extra[file]) != 2 {
		t.Errorf("the sources read %+v", extra[file])
	}
}

// A write refused is in the call log under the ID of the call that asked
// for it.
func TestARefusedWriteIsLoggedByItsCall(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	reply(f, `{"tags":{"remove":[{"refs":`+refsJSON(files[:1])+`,"names":["dead link"]}]}}`)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{int64(files[0])}})
	must(t, err)
	r.ranOf(t, run)
	made, refused := "", ""
	for _, l := range r.log.Latest() {
		switch {
		case l.Hook != extensions.HookFilesCommand:
		case l.Result == resultOK:
			made = l.ID
		case l.Result == string(extensions.CodeDenied):
			refused = l.ID
		}
	}
	if made == "" || refused != made {
		t.Errorf("the call is %q, its refusal %q", made, refused)
	}
}

// Every refusal of a canvas's call is in the call log.
func TestACanvasCallRefusedIsLogged(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	shown, _ := canvasPart(t, r, inlineView)
	ask := func(code string) {
		t.Helper()
		out, err := r.x.CanvasCall(tctx, api.ExtensionCanvasCall{Shown: shown.Shown, Name: "x"})
		must(t, err)
		logged := func(l Call) bool { return l.Hook == extensions.HookCanvasCall && l.Result == code }
		if out.Error != code || !slices.ContainsFunc(r.x.Calls(r.id), logged) {
			t.Errorf("%s: %+v, log %+v", code, out, r.x.Calls(r.id))
		}
	}
	d, ok := r.x.dialogs.get(shown.Shown)
	if !ok {
		t.Fatal("not kept")
	}
	var lands []func()
	for {
		land, ok := d.fly()
		if !ok {
			break
		}
		lands = append(lands, land)
	}
	ask(canvas.CodeLimit)
	for _, land := range lands {
		land()
	}
	d.file = r.files[1] // held back
	ask(canvas.CodeNotFound)
}

// A run has left the runs under way when its end is told.
func TestARunToldHasEnded(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	reply(f, `{}`)
	var running atomic.Bool
	emit := r.x.b.Emit
	r.x.b.Emit = func(name string, data any) {
		if name == api.EvExtensionRan {
			running.Store(r.x.runs.running(runKey(id, "count")))
		}
		emit(name, data)
	}
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{int64(files[0])}})
	must(t, err)
	r.ranOf(t, run)
	if running.Load() {
		t.Error("the command still runs when its end is told")
	}
}

// formView is a view of one form "f" of the fields, with its submit.
func formView(t *testing.T, fields string) blocks.View {
	t.Helper()
	v, problems, err := blocks.Check([]byte(`{"id":"v","blocks":[{"type":"form","id":"f","fields":[`+fields+`],"submit":{"id":"send","label":"Send"}}]}`),
		blocks.Env{Place: blocks.PlaceTab})
	must(t, err)
	if len(problems) > 0 {
		t.Fatalf("the form: %v", problems)
	}
	return v
}

// Go checks every limit a field states, and the value's own kind.
func TestGoChecksEveryLimit(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	const number = `{"name":"x","kind":"number","label":"X","min":50,"max":100,"step":5}`
	const small = `{"name":"x","kind":"slider","label":"X","min":0,"max":1,"step":0.1}`
	const text = `{"name":"x","kind":"text","label":"X","maxLength":4}`
	const choice = `{"name":"x","kind":"select","label":"X","options":[{"value":"a","label":"A"},{"value":"b","label":"B"}]}`
	const tags = `{"name":"x","kind":"tag","label":"X","max":2,"create":true}`
	for _, k := range []struct {
		field string
		value any
		want  string
	}{
		{number, 80.0, ""},
		{number, 49.0, "range"},
		{number, 105.0, "range"},
		{number, 81.0, "step"},
		{number, "80", "number"},
		{small, 0.3, ""},
		{small, 0.35, "step"},
		{text, "Žluť", ""},
		{text, "Žlutý", "length"},
		{text, 4.0, "required"},
		{choice, "a", ""},
		{choice, "c", "option"},
		{choice, true, "option"},
		{tags, []any{"a", "b"}, ""},
		{tags, []any{"a", "b", "c"}, "tags"},
		{tags, []any{1.0}, "unknown_tag"},
		{`{"name":"x","kind":"switch","label":"X"}`, true, ""},
		{`{"name":"x","kind":"switch","label":"X"}`, "yes", "required"},
	} {
		checks, _, _ := r.x.checkValues(tctx, &dialog{ext: "a"}, nil, formView(t, k.field),
			api.ExtensionAct{Action: "send", Values: map[string]any{"x": k.value}})
		if checks["f.x"] != k.want {
			t.Errorf("%v in %s: %q, want %q", k.value, k.field, checks["f.x"], k.want)
		}
	}
}

// A step is named by the action pressed, never by a column or a field of
// the same id.
func TestAnActionsLabel(t *testing.T) {
	t.Parallel()
	v, _, err := blocks.Check([]byte(`{"id":"v","blocks":[`+
		`{"type":"table","id":"t","columns":[{"id":"save","label":"Saved on"}],"rows":[{"id":"r","cells":{"save":"x"},"actions":[{"id":"open","label":"Open it"}]}]},`+
		`{"type":"card","title":"C","blocks":[{"type":"form","id":"f","fields":[{"name":"n","kind":"text","label":"N"}],"submit":{"id":"save","label":"Save rule"}}]}]}`),
		blocks.Env{Place: blocks.PlaceTab})
	must(t, err)
	for id, want := range map[string]string{"save": "Save rule", "open": "Open it", "nowhere": "nowhere"} {
		for range 20 { // the walk's order was random
			if got := labelOf(v, id); got != want {
				t.Fatalf("%s is %q, want %q", id, got, want)
			}
		}
	}
}
