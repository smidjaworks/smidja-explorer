package extensions

import (
	"encoding/json"
	"testing"

	"reflib/internal/extensions/call"
)

// A handshake writes its version and manifest only: a switch-off and a
// scope set meanwhile stay.
func TestAHandshakeWritesOnlyWhatItChanged(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	_, id := r.added(t)
	stale, err := r.lib.Extension(tctx, id)
	must(t, err)
	must(t, r.lib.SetExtensionOn(tctx, id, false))
	must(t, r.lib.SetExtensionScope(tctx, id, json.RawMessage(`{"folders":[1]}`)))
	m := manifest()
	m.Version = "2.0.0"
	raw, err := json.Marshal(m)
	must(t, err)
	must(t, r.x.keepServed(tctx, stale, call.Hello{Manifest: m, Raw: raw}, false))
	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	if e.On || string(e.Scope) != `{"folders":[1]}` || e.Version != "2.0.0" || string(e.Manifest) != string(raw) {
		t.Errorf("on %v, scope %s, version %s", e.On, e.Scope, e.Version)
	}
}

// What Agree agreed to is written onto the row as it is then; and an
// address's manifest is kept as served, so the next handshake finds it
// the same.
func TestAgreeKeepsWhatChangedMeanwhile(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	_, id := r.added(t)
	stale, err := r.lib.Extension(tctx, id)
	must(t, err)
	must(t, r.lib.SetExtensionOn(tctx, id, !stale.On))
	stale.Command = "agreed"
	must(t, r.x.putAgreed(tctx, stale))
	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	if e.On == stale.On || e.Command != "agreed" {
		t.Errorf("on %v, command %q", e.On, e.Command)
	}
	must(t, r.x.handshake(tctx, id))
	must(t, r.x.Agree(tctx, id, nil))
	var served []byte
	r.x.with(id, func(h *held) { served = h.servedRaw })
	e, err = r.lib.Extension(tctx, id)
	must(t, err)
	if len(served) == 0 || string(e.Manifest) != string(served) {
		t.Errorf("agreed to %s, served %s", e.Manifest, served)
	}
}

func TestSameJSONIgnoresSpacingAndKeyOrder(t *testing.T) {
	t.Parallel()
	if !sameJSON([]byte(`{"a":1,"b":[1,2]}`), []byte(`{ "b": [1, 2], "a": 1 }`)) || sameJSON([]byte(`{"a":1}`), []byte(`{"a":2}`)) {
		t.Error("sameJSON")
	}
}
