package modelmanager

import (
	"testing"

	"reflib/internal/api"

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
	if err := m.featuresFor(served); reasonOf(err) != api.ReasonModelFeaturesOff {
		t.Errorf("a served model without a card and no own server: %v", err)
	}
	own := false
	m.OwnServer = func() bool { return own }
	if err := m.featuresFor(served); reasonOf(err) != api.ReasonModelFeaturesOff {
		t.Errorf("with the app's server: %v", err)
	}
	own = true
	if err := m.featuresFor(served); err != nil {
		t.Errorf("a served model on the owner's server: %v", err)
	}
	if err := m.featuresFor(worker); reasonOf(err) != api.ReasonModelFeaturesOff {
		t.Errorf("a model the worker runs, with the owner's server: %v", err)
	}
}
