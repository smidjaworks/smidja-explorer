package extensions

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/datafiles"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"
	"reflib/internal/extensions/pack"

	c "reflib/internal/contracts"
)

// A tool added by its address is kept off, with only the permissions
// always given, a key of its own, and its handshake logged; a second add
// of the same id is refused.
func TestAToolIsAddedByItsAddress(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	_, address := r.served(t, manifest())
	e, err := r.x.AddAddress(tctx, address)
	must(t, err)
	if e.Form != c.ExtensionAddress || e.On || e.Address != address || len(e.CallKey) != 64 || e.Name != "Fake" {
		t.Errorf("added %+v", e)
	}
	if g := grantOf(e.Granted); !slices.Equal(g, extensions.Grant{extensions.PermFacts}) {
		t.Errorf("granted %v, want only file.facts", g)
	}
	if v := r.x.View(tctx, e); v.Reach != api.ExtensionReachable || v.SeenMs == 0 || v.LastCall.AtMs != 0 {
		t.Errorf("reach %q, seen %d, last call %+v (a handshake is not one)", v.Reach, v.SeenMs, v.LastCall)
	}
	if calls := r.x.Calls(e.ID); len(calls) != 1 || calls[0].Hook != extensions.Handshake || calls[0].Result != resultOK {
		t.Errorf("calls %+v", calls)
	}
	if _, err := r.x.AddAddress(tctx, address); reason(err) != api.ReasonExtensionExists {
		t.Errorf("added twice: %v", err)
	}
	if _, err := r.x.AddAddress(tctx, "http://example.org:80"); reason(err) != api.ReasonExtensionAddress {
		t.Errorf("an address elsewhere: %v", err)
	}
}

// A folder's manifest is read, its texts resolved from its locales; a
// change of the file turns it off until Agree agrees again.
func TestAFolderChangedIsOffUntilAgreed(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	dir := t.TempDir()
	m := manifest()
	m.Name = extensions.Localised{Key: "name"}
	writeJSON(t, filepath.Join(dir, "extension.json"), m)
	writeJSON(t, filepath.Join(dir, "locales", "en.json"), map[string]string{"name": "Folder fake"})
	must(t, os.MkdirAll(filepath.Join(dir, "dial"), 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "dial", "index.html"), []byte("<p>dial</p>"), 0o644))
	e, err := r.x.AddFolder(tctx, dir)
	must(t, err)
	if v := r.x.View(tctx, e); v.Name["en"] != "Folder fake" || e.Form != c.ExtensionFolder || e.ManifestSHA256 == "" {
		t.Errorf("added %+v, name %v", e, v.Name)
	}
	must(t, r.x.Switch(tctx, e.ID, true))
	m.Version = "1.1.0"
	writeJSON(t, filepath.Join(dir, "extension.json"), m)
	if err := r.x.Switch(tctx, e.ID, true); reason(err) != api.ReasonExtensionChanged {
		t.Fatalf("switched on after a change: %v", err)
	}
	e, _ = r.lib.Extension(tctx, e.ID)
	if v := r.x.View(tctx, e); e.On || v.Off != api.ExtensionOffChanged {
		t.Errorf("on %v, off %q", e.On, v.Off)
	}
	must(t, r.x.Agree(tctx, e.ID, nil))
	must(t, r.x.Switch(tctx, e.ID, true))
	if e, _ = r.lib.Extension(tctx, e.ID); !e.On || e.Version != "1.1.0" {
		t.Errorf("after agreeing: on %v, version %q", e.On, e.Version)
	}
}

// Grant from the page agrees to nothing: a changed manifest stays changed
// and its new version unagreed, and more asked stays asked, until Agree.
func TestGrantDoesNotAgreeToAChange(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	dir := t.TempDir()
	m := manifest()
	writeJSON(t, filepath.Join(dir, "extension.json"), m)
	must(t, os.MkdirAll(filepath.Join(dir, "dial"), 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "dial", "index.html"), []byte("<p>dial</p>"), 0o644))
	e, err := r.x.AddFolder(tctx, dir)
	must(t, err)
	must(t, r.x.Agree(tctx, e.ID, nil))
	m.Version = "1.1.0"
	m.Permissions = append(m.Permissions, extensions.PermMD5)
	writeJSON(t, filepath.Join(dir, "extension.json"), m)
	if err := r.x.Switch(tctx, e.ID, true); reason(err) != api.ReasonExtensionChanged {
		t.Fatalf("switched on after a change: %v", err)
	}
	must(t, r.x.Grant(tctx, e.ID, []string{extensions.PermMD5}))
	e, _ = r.lib.Extension(tctx, e.ID)
	if v := r.x.View(tctx, e); v.Off != api.ExtensionOffChanged || e.Version == "1.1.0" || slices.Contains(v.Granted, extensions.PermMD5) {
		t.Errorf("after Grant: off %q, version %q, granted %v", v.Off, e.Version, v.Granted)
	}
	if err := r.x.Switch(tctx, e.ID, true); reason(err) != api.ReasonExtensionChanged {
		t.Errorf("switched on after Grant alone: %v", err)
	}
}

// A package is checked and unpacked into the data folder, with its
// signer; removing it removes the folder. A bad package is refused with
// its reason.
func TestAPackageIsUnpackedAndRemoved(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	vectors := filepath.Join("..", "..", "..", "extensions", "testdata", "packages")
	e, err := r.x.AddPackage(tctx, filepath.Join(vectors, "good-signed.smidja-extension"))
	must(t, err)
	want := filepath.Join(r.x.b.DataDir, datafiles.ExtensionDir(e.ID))
	if e.Form != c.ExtensionArchive || filepath.Dir(e.Path) != want || filepath.Base(e.Path) != e.Version || e.Signer == "" {
		t.Errorf("added %+v", e)
	}
	if _, err := os.Stat(filepath.Join(e.Path, "META", "files.sha256")); err != nil {
		t.Error(err)
	}
	must(t, r.x.Remove(tctx, e.ID, true))
	if _, err := os.Stat(want); !os.IsNotExist(err) {
		t.Errorf("the unpacked folder stays: %v", err)
	}
	_, err = r.x.AddPackage(tctx, filepath.Join(vectors, "path-dotdot.smidja-extension"))
	if reason(err) != api.ReasonExtensionRefused || apiValue(err, "code") != string(pack.ReasonPath) {
		t.Errorf("a bad package: %v", err)
	}
}

// An address that answers as another extension is refused at the
// handshake.
func TestAHandshakeAsAnotherExtensionIsRefused(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, id := r.added(t)
	m := manifest()
	m.ID = "other"
	f.SetManifest(m)
	if err := r.x.Reach(tctx, id); reason(err) != api.ReasonExtensionRefused || apiValue(err, "code") != extensions.CodeServedDiffers {
		t.Fatalf("reached: %v", err)
	}
	e, _ := r.lib.Extension(tctx, id)
	if v := r.x.View(tctx, e); v.Reach != api.ExtensionOtherExtension || v.ID != id {
		t.Errorf("reach %q", v.Reach)
	}
}

// A new version served is kept, by the handshake of the job too.
func TestANewVersionIsKept(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, id := r.added(t)
	must(t, r.x.Switch(tctx, id, true))
	m := manifest()
	m.Version = "2.0.0"
	f.SetManifest(m)
	r.x.lookAll(tctx)
	e, _ := r.lib.Extension(tctx, id)
	if v := r.x.View(tctx, e); e.Version != "2.0.0" || v.Version != "2.0.0" || !e.On || v.Reach != api.ExtensionReachable {
		t.Errorf("version %q, on %v, reach %q", e.Version, e.On, v.Reach)
	}
}

// A hook point and the place on it gone from what the tool serves are
// dropped at once, and stay dropped.
func TestAHookGoneIsDropped(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, id := r.added(t)
	m := manifest()
	m.Hooks = slices.DeleteFunc(m.Hooks, func(h string) bool { return h == extensions.HookView || h == extensions.HookAction })
	m.Places = nil
	f.SetManifest(m)
	must(t, r.x.Reach(tctx, id))
	e, _ := r.lib.Extension(tctx, id)
	v := r.x.View(tctx, e)
	if slices.Contains(v.Hooks, extensions.HookView) || len(v.Places) != 0 {
		t.Errorf("hooks %v, places %v", v.Hooks, v.Places)
	}
	var kept extensions.Manifest
	must(t, json.Unmarshal(e.Manifest, &kept))
	if slices.Contains(kept.Hooks, extensions.HookView) {
		t.Errorf("the stored manifest keeps view: %v", kept.Hooks)
	}
}

// More permissions asked by the tool are not granted until the owner
// agrees with Agree.
func TestMorePermissionsAskedAreNotGranted(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, id := r.added(t)
	m := manifest()
	m.Permissions = append(m.Permissions, extensions.PermMD5)
	f.SetManifest(m)
	must(t, r.x.Reach(tctx, id))
	e, _ := r.lib.Extension(tctx, id)
	v := r.x.View(tctx, e)
	if !slices.Equal(v.AsksMore, []string{extensions.PermMD5}) || slices.Contains(v.Granted, extensions.PermMD5) {
		t.Fatalf("asks more %v, granted %v", v.AsksMore, v.Granted)
	}
	must(t, r.x.Agree(tctx, id, []string{extensions.PermMD5}))
	e, _ = r.lib.Extension(tctx, id)
	if v = r.x.View(tctx, e); len(v.AsksMore) != 0 || !slices.Contains(v.Granted, extensions.PermMD5) {
		t.Errorf("after Agree: asks more %v, granted %v", v.AsksMore, v.Granted)
	}
}

// Three failures within a minute switch the extension off, with the
// notice; a refusal before the call does not count.
func TestThreeFailuresSwitchItOff(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, id := r.added(t)
	f.Script(extensions.HookAction, exttest.Script{Status: 500})
	in := call.Call[map[string]any]{Hook: extensions.HookAction, Data: map[string]any{"place": "panel", "view": "v1", "action": "a1", "refs": []int64{1}}}
	if _, err := Do[map[string]any, json.RawMessage](tctx, r.x, id, in, 1); reason(err) != api.ReasonExtensionOff {
		t.Fatalf("called while off: %v", err)
	}
	must(t, r.x.Switch(tctx, id, true))
	for i := range 3 {
		_, err := Do[map[string]any, json.RawMessage](tctx, r.x, id, in, 1)
		if call.AsFailure(err) == nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	e, _ := r.lib.Extension(tctx, id)
	if v := r.x.View(tctx, e); e.On || v.Off != api.ExtensionOffFailures || v.Failure != string(call.KindInvalid) {
		t.Errorf("on %v, off %q, failure %q", e.On, v.Off, v.Failure)
	}
	last, _ := r.events.Last(api.EvExtensionsChanged).(api.ExtensionsChanged)
	if last.Notice == nil || last.Notice.Code != api.ExtensionNoticeSwitchedOff || last.Notice.Extension != id {
		t.Errorf("the last event %+v", last)
	}
	if calls := r.x.Calls(id); len(calls) != 4 || calls[0].Hook != extensions.HookAction || calls[0].Result != string(call.KindInvalid) {
		t.Errorf("calls %+v", calls)
	}
	if v := r.x.View(tctx, e); v.LastCall.Hook != extensions.HookAction || v.LastCall.AtMs == 0 {
		t.Errorf("last call %+v, want the last action", v.LastCall)
	}
}

// writeJSON writes v as JSON at path, making its folder.
func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	must(t, err)
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, b, 0o644))
}

// apiValue is a value of the UI's error err.
func apiValue(err error, key string) string {
	var e *api.APIError
	if !errors.As(err, &e) {
		return ""
	}
	return e.Values[key]
}

// A failing extension that answers again is told to the UI as recovered;
// a call that changes nothing it shows tells nothing.
func TestARecoveryIsTold(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, id := r.added(t)
	must(t, r.x.Switch(tctx, id, true))
	in := call.Call[map[string]any]{Hook: extensions.HookAction, Data: map[string]any{"place": "panel", "view": "v1", "action": "a1", "refs": []int64{1}}}
	f.Script(extensions.HookAction, exttest.Script{Status: 500})
	if _, err := Do[map[string]any, json.RawMessage](tctx, r.x, id, in, 1); call.AsFailure(err) == nil {
		t.Fatalf("the failing call: %v", err)
	}
	f.Script(extensions.HookAction, exttest.Script{})
	before := r.events.Count(api.EvExtensionsChanged)
	_, err := Do[map[string]any, json.RawMessage](tctx, r.x, id, in, 1)
	must(t, err)
	if n := r.events.Count(api.EvExtensionsChanged); n != before+1 {
		t.Errorf("%d changes told for the recovery", n-before)
	}
	_, err = Do[map[string]any, json.RawMessage](tctx, r.x, id, in, 1)
	must(t, err)
	if n := r.events.Count(api.EvExtensionsChanged); n != before+1 {
		t.Errorf("%d changes told for a call that changed nothing", n-before-1)
	}
}
