package app

import (
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"

	c "reflib/internal/contracts"
)

// The owner's words stand in place of the model's, which stay under
// Earlier; editing again replaces them, and taking them away brings the
// model's back (board 96, ADR 0059 §6).
func TestTheOwnersDescriptionStandsOverTheModels(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	svc, file := NewDescriptionsService(r.core), r.files[0]
	read := func() api.Description {
		t.Helper()
		d, err := r.core.description(tctx, file)
		must(t, err)
		return d
	}
	model := read()
	if model.Text == "" || model.Edited {
		t.Fatalf("before any edit: %+v; want the model's words", model)
	}
	apptest.WantReason(t, "only spaces", svc.Edit(int64(file), " \n "), api.ReasonNameEmpty)
	for _, text := range []string{"A first try", "  A lamp by the window  "} {
		must(t, svc.Edit(int64(file), text))
	}
	if d := read(); d.Text != "A lamp by the window" || !d.Edited || d.Earlier.Text != model.Text || d.Earlier.Model != model.Model {
		t.Errorf("edited: %+v; want the owner's last words, the model's under Earlier", d)
	}
	must(t, svc.Remove(int64(file)))
	if d := read(); d.Text != model.Text || d.Edited || d.Earlier.Text != "" {
		t.Errorf("taken away: %+v; want the model's words again", d)
	}
}
