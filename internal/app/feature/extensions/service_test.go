package extensions

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions"
)

// The service gives plain DTOs: texts by language, every list a list
// (never null), times in Unix milliseconds, the switch for all, and the
// calls of one extension.
func TestTheServiceGivesPlainDTOs(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	s := NewExtensionService(r.x)
	_, address := r.served(t, manifest())
	added, err := s.AddAddress(tctx, address)
	must(t, err)
	list, err := s.List(tctx)
	must(t, err)
	if !list.On || len(list.Extensions) != 1 {
		t.Fatalf("list %+v", list)
	}
	if len(list.Profile) != len(extensions.Permissions()) || !slices.Contains(list.Profile,
		api.ExtensionPermission{Name: "file.facts", Group: "give", Offered: "always"}) ||
		!slices.Contains(list.Profile, api.ExtensionPermission{Name: "file.bytes", Group: "give", Offered: "unticked"}) || // a later app's
		!slices.Contains(list.Profile, api.ExtensionPermission{Name: "tags.suggest", Group: "write", Offered: "unticked"}) ||
		!slices.Contains(list.Profile, api.ExtensionPermission{Name: "events.tags", Group: "event", Offered: "ticked"}) {
		t.Errorf("profile %+v", list.Profile)
	}
	e := list.Extensions[0]
	if e.ID != added.ID || e.Name["en"] != "Fake" || e.Form != api.ExtensionAddress || e.Off != api.ExtensionOffByOwner || e.AddedMs == 0 || e.Key == "" {
		t.Errorf("extension %+v", e)
	}
	if len(e.Commands) != 1 || e.Commands[0].Label["en"] != "Count" || len(e.Places) != 1 {
		t.Errorf("commands %+v, places %+v", e.Commands, e.Places)
	}
	b, err := json.Marshal(e)
	must(t, err)
	if strings.Contains(string(b), "null") {
		t.Errorf("a null in %s", b)
	}
	calls, err := s.Calls(e.ID)
	must(t, err)
	if len(calls) != 1 || calls[0].Hook != extensions.Handshake || calls[0].AtMs == 0 {
		t.Errorf("calls %+v", calls)
	}
	must(t, s.SwitchAll(false))
	if list, _ = s.List(tctx); list.On {
		t.Error("the switch for all stays on")
	}
	if _, err := s.Reach(tctx, e.ID); reason(err) != api.ReasonExtensionsOff {
		t.Errorf("reached with all off: %v", err)
	}
	must(t, s.SwitchAll(true))
	if err := s.Scope(e.ID, []int64{99}); reason(err) != api.ReasonExtensionScope {
		t.Errorf("a scope outside the library: %v", err)
	}
	must(t, s.Remove(tctx, e.ID, false))
	if list, _ = s.List(tctx); len(list.Extensions) != 0 {
		t.Errorf("removed, still %+v", list.Extensions)
	}
}

// Test runs the conformance checks against the tool; with the switch for
// all off it is refused.
func TestTestRunsTheConformanceChecks(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	_, id := r.added(t)
	checks, err := NewExtensionService(r.x).Test(tctx, id)
	must(t, err)
	if len(checks) < 2 || checks[0].Check != "handshake" || checks[0].Status != "pass" {
		t.Errorf("checks %+v", checks)
	}
	if r.x.calls.under(id) {
		t.Error("the checks are still counted as a call")
	}
	must(t, r.x.SwitchAll(tctx, false))
	if _, err := NewExtensionService(r.x).Test(tctx, id); reason(err) != api.ReasonExtensionsOff {
		t.Errorf("with all off: %v", err)
	}
}
