package app

import (
	"context"
	"encoding/json"
	"testing"

	c "reflib/internal/contracts"
)

// A switch of the tagger runs to its end with the fake taggers: the
// pending model describes the library beside the active one, and only
// once it has described every file is it promoted and the UI told.

func TestASwitchEndsWhenThePendingModelHasDescribedTheLibrary(t *testing.T) {
	r := newModelRig(t, 40)
	ctx := context.Background()
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.drain(t)
	told := 0
	r.roles.Announce = func() { told++ }
	r.infos[wdID] = taggerInfo(wdID, 0.9)
	must(t, r.lib.PutModel(ctx, c.InstalledModel{ID: wdID, Role: c.RoleTaggerImage, Manifest: json.RawMessage(`{}`), Labels: testLabels, State: c.ModelReady}))
	must(t, r.lib.SetPending(ctx, c.RoleTaggerImage, wdID))
	must(t, r.roles.Rebuild(ctx))

	running := r.roles.Registry().Running(c.KindImage)
	must(t, r.describe.fill(ctx, running))
	_, err := r.describe.turn(ctx, running) // one turn: some of the new tagger's jobs are left
	must(t, err)
	r.describe.endSwitches(ctx, running)
	if active, pending := r.slot(t, c.RoleTaggerImage); active != pixaiID || pending != wdID || told != 0 {
		t.Fatalf("the switch ended before the library was described: active %q, pending %q, told %d", active, pending, told)
	}

	r.drain(t)
	r.describe.endSwitches(ctx, r.roles.Registry().Running(c.KindImage))
	if active, pending := r.slot(t, c.RoleTaggerImage); active != wdID || pending != "" {
		t.Fatalf("the switch did not end: active %q, pending %q", active, pending)
	}
	if told != 1 {
		t.Errorf("the UI was told %d times, want once", told)
	}
	for _, f := range r.files {
		if len(r.evidenceOf(t, f, wdID)) != 1 {
			t.Errorf("file %d has no evidence of the new tagger", f)
		}
	}
	if _, ok := r.merge.Rules().Trust(c.ProducerTagger, pixaiID); ok {
		t.Errorf("the old tagger is still counted after the switch")
	}
}

// slot is a role's active and pending model.
func (r *modelRig) slot(t *testing.T, role c.ModelRole) (active, pending string) {
	t.Helper()
	slots, err := r.lib.Roles(context.Background())
	must(t, err)
	for _, s := range slots {
		if s.Role == role {
			return s.Active, s.Pending
		}
	}
	return "", ""
}
