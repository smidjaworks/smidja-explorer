package app

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/platform"
)

// The classifier takes its scale from the catalogue entry as installed,
// through the model manager's reader and the registry, exponentiated once:
// SigLIP 2's logit_scale is 4.699 in the model's file and 109.855 here.
func TestTheClassifiersScaleIsTheCatalogues(t *testing.T) {
	ctx := context.Background()
	lib := memlib.New()
	mgr, err := models.NewManager(lib, platform.NewFake(), platform.NewFake(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mgr.Stop)
	e, _ := mgr.Catalogue().Entry("siglip2-so400m-16-384-v1")
	manifest, _ := json.Marshal(e)
	must(t, lib.PutModel(ctx, c.InstalledModel{ID: e.ID, Role: c.RoleEmbedderImage, Manifest: manifest, State: c.ModelReady}))
	must(t, lib.SetActive(ctx, c.RoleEmbedderImage, e.ID))
	core := NewCore(lib, platform.NewFake(), platform.NewFake())
	t.Cleanup(core.TagsChanged.Close)
	roles := NewModelRoles(lib, mgr.Reader(), models.Runners{
		Embedder: func(e models.Entry) c.Embedder { return modeltest.NewFakeEmbedder(e.Info) },
	})
	core.UseModels(roles, nil, nil)
	cl := NewClassifier(lib, nil, nil, nil)
	core.UseClassifier(cl)
	m, ok := cl.Model()
	if !ok {
		t.Fatal("no model for the classifier")
	}
	if math.Abs(m.Scale.Logit-math.Exp(4.699161529541016)) > 1e-3 || m.Scale.Bias != -15.932409286499023 {
		t.Fatalf("the scale: %+v", m.Scale)
	}
}

// A pending model enters its role only once the manager has it as ready.
func TestOnlyAReadyModelIsPromoted(t *testing.T) {
	ctx := context.Background()
	lib := memlib.New()
	for _, id := range []string{"old", "new"} {
		must(t, lib.PutModel(ctx, c.InstalledModel{ID: id, Role: c.RoleEmbedderImage, State: c.ModelReady}))
	}
	must(t, lib.SetActive(ctx, c.RoleEmbedderImage, "old"))
	must(t, lib.SetPending(ctx, c.RoleEmbedderImage, "new"))
	must(t, lib.SetModelState(ctx, "new", c.ModelChecking, ""))
	roles := NewModelRoles(lib, func(c.InstalledModel) (models.Installed, error) { return models.Installed{}, nil }, models.Runners{})
	var apiErr *api.APIError
	if err := roles.Promote(ctx, c.RoleEmbedderImage); !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonModelState {
		t.Fatalf("a model still checking was promoted: %v", err)
	}
	must(t, lib.SetModelState(ctx, "new", c.ModelReady, ""))
	must(t, roles.Promote(ctx, c.RoleEmbedderImage))
	slots, err := lib.Roles(ctx)
	must(t, err)
	if len(slots) != 1 || slots[0].Active != "new" || slots[0].Pending != "" {
		t.Fatalf("the role: %+v", slots)
	}
}
