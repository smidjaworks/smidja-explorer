package modelmanager

import (
	"context"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/models"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Without an NVIDIA card a model llama-server runs may still be added
// while the owner's own server is set: it runs there, and needs nothing
// of this computer's card (board 175). A model the worker runs may not.
func TestTheOwnersServerTakesAServedModelWithoutACard(t *testing.T) {
	t.Parallel()
	m, plat, _ := newTestManager(t)
	plat.Card = c.GPUInfo{Name: "Other card"}
	served := serverTestEntry(t, "test-captioner-v1")
	worker, ok := m.Catalogue().Entry("joytag-v1")
	if !ok {
		t.Fatal("no joytag-v1 in the catalogue")
	}
	if err := m.featuresFor(served); apptest.Reason(err) != api.ReasonModelFeaturesOff {
		t.Errorf("a served model without a card and no own server: %v", err)
	}
	own := false
	m.OwnServer = func() bool { return own }
	if err := m.featuresFor(served); apptest.Reason(err) != api.ReasonModelFeaturesOff {
		t.Errorf("with the app's server: %v", err)
	}
	own = true
	if err := m.featuresFor(served); err != nil {
		t.Errorf("a served model on the owner's server: %v", err)
	}
	if err := m.featuresFor(worker); apptest.Reason(err) != api.ReasonModelFeaturesOff {
		t.Errorf("a model the worker runs, with the owner's server: %v", err)
	}
}

// A model the owner's own server runs is installed without its files: it
// is checked there and is ready (board 175). With that server unset it
// waits for its files; set again, it is checked there and ready again.
func TestAModelOnTheOwnersServerNeedsNoFiles(t *testing.T) {
	t.Parallel()
	m, _, lib := newTestManager(t)
	ctx := context.Background()
	e := serverTestEntry(t, "test-text-embedder-v1")
	for i := range e.Licences {
		e.Licences[i].Embedded = "" // the test entry's hash is not the app's text's
	}
	servedRow(t, lib, e)
	testkit.Must(t, lib.SetModelState(ctx, e.ID, c.ModelQueued, ""))
	_, own := fakeServer(t)
	on := true
	m.OwnServer = func() bool { return on }
	m.ServerFor = func(models.CatalogueEntry, string) (c.ModelServer, string) {
		return stoppedAfter{own, &stopCount{}}, ""
	}
	testkit.Must(t, m.install(ctx, e.ID))
	dir := models.EntryDir(m.rootPath(ctx), e)
	if row, _ := lib.Model(ctx, e.ID); row.State != c.ModelReady || remaining(e, dir) == 0 {
		t.Fatalf("on the owner's server: %s %s, %d bytes still to come", row.State, row.StateDetail, remaining(e, dir))
	}
	on = false
	m.ServerChanged(ctx)
	if row, _ := lib.Model(ctx, e.ID); row.State != c.ModelPaused || row.StateDetail != models.DetailNeedsFiles {
		t.Fatalf("with the owner's server unset: %s %s", row.State, row.StateDetail)
	}
	on = true
	m.ServerChanged(ctx)
	waitFor(t, m, func() bool { row, _ := lib.Model(ctx, e.ID); return row.State == c.ModelReady })
}
