package conform

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
)

// opts are the options a check of the fake runs with: short times, so a
// call that stalls fails fast instead of waiting out a hook point's whole
// time (source.find's minute, files.command's ten).
var opts = Options{Key: exttest.DefaultKey, AppVersion: "0.9.0", Timeouts: quickTimeouts()}

// quickTimeouts are the same short time for the handshake and every hook
// point and event: longer than the 10 to 20 s this machine's loopback
// filter was seen to hold a new test binary's first flows (its I/O not even
// cancelled meanwhile), which a call then waits out.
func quickTimeouts() map[string]time.Duration {
	const quick = 30 * time.Second
	out := map[string]time.Duration{extensions.Handshake: quick}
	for _, h := range append([]string{
		extensions.HookSourceFind, extensions.HookFilePreview, extensions.HookFilesCommand, extensions.HookView,
		extensions.HookAction, extensions.HookCanvasCall,
	}, extensions.Events()...) {
		out[h] = quick
	}
	return out
}

// failing names the checks of res that failed: check, or check:hook.
func failing(res []Result) map[string]bool {
	out := map[string]bool{}
	for _, r := range res {
		if r.Status == Fail {
			name := string(r.Check)
			if r.Hook != "" && (r.Check == CheckHook || r.Check == CheckEvents) {
				name += ":" + r.Hook
			}
			out[name] = true
		}
	}
	return out
}

func TestTheFakePassesEveryCheck(t *testing.T) {
	t.Parallel()
	f := exttest.New()
	res := Check(context.Background(), f.Serve(t), opts)
	if len(res) != 17 {
		t.Errorf("%d results, want 17", len(res))
	}
	for _, r := range res {
		if r.Status != Pass {
			t.Errorf("%+v", r)
		}
	}
}

func TestAMakerOfPicturesIsChecked(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		ok   any
		want map[string]bool
	}{
		"a picture":       {exttest.Preview(2, 1), map[string]bool{}},
		"none":            {extensions.FilePreviewReply{None: extensions.NoPreview}, map[string]bool{}},
		"one too large":   {exttest.Preview(extensions.PreviewSide+1, 1), map[string]bool{"hook:file.preview": true}},
		"neither of them": {extensions.FilePreviewReply{}, map[string]bool{"hook:file.preview": true}},
	} {
		t.Run(name, func(t *testing.T) {
			f := exttest.New()
			f.SetManifest(exttest.Previewer())
			b, err := json.Marshal(exttest.OK(c.ok))
			if err != nil {
				t.Fatal(err)
			}
			f.Script(extensions.HookFilePreview, exttest.Script{Reply: b})
			if got := failing(Check(context.Background(), f.Serve(t), opts)); !maps.Equal(got, c.want) {
				t.Errorf("failing %v, want %v", got, c.want)
			}
		})
	}
}

// broken are fakes each breaking a rule, and the checks that must fail.
var broken = map[string]struct {
	setup func(*exttest.Fake)
	opts  func(*Options)
	want  []string
}{
	"a manifest off the schema": {
		setup: func(f *exttest.Fake) {
			f.Script(extensions.Handshake, exttest.Script{Reply: []byte(`{"protocol":[1],"app":"explorer","profile":[1],"id":"x"}`)})
		},
		want: []string{"handshake"},
	},
	"a text not resolved": {
		setup: func(f *exttest.Fake) {
			m := exttest.Manifest()
			m.Name = extensions.Localised{Key: "name"}
			f.SetManifest(m)
		},
		want: []string{"handshake"},
	},
	"a slow view": {
		setup: func(f *exttest.Fake) { f.Script("view", exttest.Script{Delay: 2 * time.Second}) },
		opts:  func(o *Options) { o.Timeouts = map[string]time.Duration{"view": 50 * time.Millisecond} },
		want:  []string{"hook:view"},
	},
	"a view with a block of no type known": {
		setup: func(f *exttest.Fake) {
			f.Script("view", exttest.Script{Reply: []byte(`{"protocol":1,"ok":{"id":"v","blocks":[{"type":"globe"}]}}`)})
		},
		want: []string{"hook:view"},
	},
	"a view with a block left out": {
		setup: func(f *exttest.Fake) {
			f.Script("view", exttest.Script{Reply: []byte(`{"protocol":1,"ok":{"id":"v","blocks":[{"type":"canvas","component":"nobody"}]}}`)})
		},
		want: []string{"views"},
	},
	"a command's view with a block left out": {
		setup: func(f *exttest.Fake) {
			f.Script("files.command", exttest.Script{Reply: []byte(`{"protocol":1,"ok":{"view":{"id":"v","blocks":[{"type":"canvas","component":"nobody"}]}}}`)})
		},
		want: []string{"views"},
	},
	"a reply off the schema": {
		setup: func(f *exttest.Fake) {
			f.Script("files.command", exttest.Script{Reply: []byte(`{"protocol":1,"ok":{"toast":"Done."}}`)})
		},
		want: []string{"hook:files.command"},
	},
	"a crash": {
		setup: func(f *exttest.Fake) { f.Script("action", exttest.Script{Crash: true}) },
		want:  []string{"hook:action"},
	},
	"a tool failing": {
		setup: func(f *exttest.Fake) {
			f.Script("canvas.call", exttest.Script{Reply: []byte(`{"protocol":1,"error":{"code":"internal","message":"boom"}}`)})
		},
		want: []string{"hook:canvas.call"},
	},
	"a served hook point without a command": {
		setup: func(f *exttest.Fake) {
			m := exttest.Manifest()
			m.Commands = nil
			f.SetManifest(m)
		},
		want: []string{"hook:files.command"},
	},
	"a bad request answered": {
		setup: func(f *exttest.Fake) { f.Script("source.find", exttest.Script{Lenient: true}) },
		want:  []string{"bad_request"},
	},
	"an unknown hook point answered 404": {
		setup: func(f *exttest.Fake) { f.SetUnknown(404) },
		want:  []string{"unknown_hook"},
	},
	"a wrong key taken": {
		setup: func(f *exttest.Fake) { f.SetKey("") },
		want:  []string{"key"},
	},
	"a retry answered differently": {
		setup: func(f *exttest.Fake) { f.Script("source.find", exttest.Script{Varies: true}) },
		want:  []string{"retry"},
	},
	"an event failing": {
		setup: func(f *exttest.Fake) { f.Script("tags.changed", exttest.Script{Status: 500}) },
		want:  []string{"events:tags.changed"},
	},
	"an event answered with an empty 200": {
		setup: func(f *exttest.Fake) { f.Script("files.moved", exttest.Script{Status: 200}) },
		want:  []string{"events:files.moved"},
	},
}

func TestEachBrokenRuleIsNamed(t *testing.T) {
	t.Parallel()
	for name, tc := range broken {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := exttest.New()
			tc.setup(f)
			o := opts
			if tc.opts != nil {
				tc.opts(&o)
			}
			got := failing(Check(context.Background(), f.Serve(t), o))
			if len(got) != len(tc.want) {
				t.Errorf("failed %v, want %v", got, tc.want)
			}
			for _, w := range tc.want {
				if !got[w] {
					t.Errorf("failed %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestAToolNotCheckingTheKeySkipsThatCheck(t *testing.T) {
	t.Parallel()
	f := exttest.New()
	m := exttest.Manifest()
	m.ChecksKey = false
	f.SetManifest(m)
	f.SetKey("")
	for _, r := range Check(context.Background(), f.Serve(t), opts) {
		if r.Check == CheckKey && r.Status != Skip || r.Status == Fail {
			t.Errorf("%+v", r)
		}
	}
}

// resultOf is the one result of check in res.
func resultOf(t *testing.T, res []Result, check Name) Result {
	t.Helper()
	i := slices.IndexFunc(res, func(r Result) bool { return r.Check == check })
	if i < 0 {
		t.Fatalf("no %s in %+v", check, res)
	}
	return res[i]
}

// An error the right key gets too says nothing of the key; one only a
// wrong key gets refuses it, as 401 does.
func TestTheSameErrorToBothKeysDoesNotTell(t *testing.T) {
	t.Parallel()
	notFound := `{"protocol":1,"error":{"code":"not_found","message":"No such file."}}`
	f := exttest.New()
	f.SetKey("")
	f.Script(extensions.HookSourceFind, exttest.Script{Reply: []byte(notFound)})
	if r := resultOf(t, Check(context.Background(), f.Serve(t), opts), CheckKey); r.Status != Skip || r.Detail == "" {
		t.Errorf("the key ignored behind an error: %+v", r)
	}
	told := exttest.New()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Smidja-Key") != exttest.DefaultKey {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(notFound))
			return
		}
		told.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	if r := resultOf(t, Check(context.Background(), srv.URL, opts), CheckKey); r.Status != Pass {
		t.Errorf("an error a wrong key alone gets: %+v", r)
	}
}

// A canvas with its html draws whole only for a tool added by address, as
// in the app.
func TestInlineHTMLIsForAnAddressOnly(t *testing.T) {
	t.Parallel()
	for _, byAddress := range []bool{true, false} {
		f := exttest.New()
		f.Script(extensions.HookView, exttest.Script{Reply: []byte(`{"protocol":1,"ok":{"id":"v","blocks":[{"type":"canvas","html":"<p>hi</p>"}]}}`)})
		o := opts
		o.InlineHTML = byAddress
		if r := resultOf(t, Check(context.Background(), f.Serve(t), o), CheckViews); (r.Status == Pass) != byAddress {
			t.Errorf("by address %v: %+v", byAddress, r)
		}
	}
}

// A place that fairly answers an error returned no view: no fault of the
// views, and those of its commands are judged still.
func TestAPlaceAnsweringAnErrorDoesNotFailTheViews(t *testing.T) {
	t.Parallel()
	f := exttest.New()
	f.Script(extensions.HookView, exttest.Script{Reply: []byte(`{"protocol":1,"error":{"code":"not_found","message":"No such file."}}`)})
	res := Check(context.Background(), f.Serve(t), opts)
	if got := failing(res); len(got) > 0 {
		t.Errorf("failed %v", got)
	}
}

func TestAnAddressElsewhereFailsTheHandshake(t *testing.T) {
	t.Parallel()
	res := Check(context.Background(), "http://10.0.0.1:80", opts)
	if len(res) != 1 || res[0].Check != CheckHandshake || res[0].Status != Fail {
		t.Fatalf("%+v", res)
	}
}

// requestsTo are the data of the fake's requests to hook.
func requestsTo(t *testing.T, f *exttest.Fake, hook string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, r := range f.Requests() {
		if r.Path != "/hooks/"+hook {
			continue
		}
		var env struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(r.Body, &env); err != nil {
			t.Fatal(err)
		}
		out = append(out, env.Data)
	}
	return out
}

func TestEachCommandScopeIsCalledAsTheAppCallsIt(t *testing.T) {
	t.Parallel()
	f := exttest.New()
	m := exttest.Manifest()
	en := extensions.Localised{Text: map[string]string{"en": "Run"}}
	m.Commands = []extensions.Command{
		{ID: "on-files", Scope: extensions.ScopeFiles, Label: en},
		{ID: "on-folder", Scope: extensions.ScopeFolder, Label: en},
		{ID: "on-app", Scope: extensions.ScopeApp, Label: en},
	}
	f.SetManifest(m)
	if got := failing(Check(context.Background(), f.Serve(t), opts)); len(got) > 0 {
		t.Fatalf("failed %v", got)
	}
	seen := map[string]map[string]any{}
	for _, d := range requestsTo(t, f, extensions.HookFilesCommand) {
		seen[d["scope"].(string)] = d
	}
	if d := seen[extensions.ScopeFolder]; d == nil || d["folder"] == nil || d["batch"] == nil || d["files"] == nil {
		t.Errorf("folder request %v, want its folder, batch and files", d)
	}
	if d := seen[extensions.ScopeApp]; d == nil || d["files"] != nil {
		t.Errorf("app request %v, want no files", d)
	}
}

func TestAnActionIsPressedInTheViewACommandReturned(t *testing.T) {
	t.Parallel()
	f := exttest.New()
	m := exttest.Manifest()
	m.Places = nil
	m.Hooks = slices.DeleteFunc(m.Hooks, func(h string) bool { return h == extensions.HookView })
	m.Commands[0].Scope = extensions.ScopeFolder
	f.SetManifest(m)
	f.Script(extensions.HookFilesCommand, exttest.Script{Reply: []byte(`{"protocol":1,"ok":{"view":{"id":"report","state":"s1","blocks":[
		{"type":"text","text":"Checked."},
		{"type":"actions","items":[{"id":"close","label":"Close"}]}]}}}`)})
	res := Check(context.Background(), f.Serve(t), opts)
	if got := failing(res); len(got) > 0 {
		t.Fatalf("failed %v", got)
	}
	acts := requestsTo(t, f, extensions.HookAction)
	if len(acts) == 0 {
		t.Fatal("no action pressed")
	}
	a := acts[0]
	if a["place"] != extensions.PlaceDialog || a["view"] != "report" || a["action"] != "close" || a["state"] != "s1" || a["refs"] == nil {
		t.Errorf("action %v, want close pressed in the dialog report with its state and refs", a)
	}
}

func TestAnActionWithNothingToPressIsSkipped(t *testing.T) {
	t.Parallel()
	f := exttest.New()
	m := exttest.Manifest()
	m.Places = nil
	m.Hooks = slices.DeleteFunc(m.Hooks, func(h string) bool { return h == extensions.HookView })
	f.SetManifest(m)
	for _, r := range Check(context.Background(), f.Serve(t), opts) {
		if r.Check == CheckHook && r.Hook == extensions.HookAction && r.Status != Skip || r.Status == Fail {
			t.Errorf("%+v", r)
		}
	}
}
