package app

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/modelmanager"
	c "reflib/internal/contracts"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/platform/platformtest"
)

// The classifier takes its scale from the catalogue entry as installed,
// through the model manager's reader and the registry, exponentiated once:
// SigLIP 2's logit_scale is 4.699 in the model's file and 109.855 here.
func TestTheClassifiersScaleIsTheCatalogues(t *testing.T) {
	t.Parallel()
	ctx := tctx
	lib := memlib.New()
	mgr, err := modelmanager.NewManager(lib, platformtest.NewFake(), platformtest.NewFake(), t.TempDir(), aRun())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mgr.Stop)
	e, _ := mgr.Catalogue().Entry("siglip2-so400m-16-384-v1")
	manifest, _ := json.Marshal(e)
	must(t, lib.PutModel(ctx, c.InstalledModel{ID: e.ID, Role: c.RoleEmbedderImage, Manifest: manifest, State: c.ModelReady}))
	must(t, lib.SetActive(ctx, c.RoleEmbedderImage, e.ID))
	core := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	t.Cleanup(core.TagsChanged.Close)
	roles := NewModelRoles(lib, mgr.Reader(), models.Runners{
		Embedder: func(e models.Entry) c.Embedder { return modeltest.NewFakeEmbedder(e.Info) },
	})
	core.UseModels(roles, nil, nil)
	cl := NewClassifier(lib, nil, nil)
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
	t.Parallel()
	ctx := tctx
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

// The clean-up keeps what the face models made, as it keeps an embedder's
// vectors (ADR 0065 §5): the recogniser's, active and pending, and the
// detector's; a tagger's model has nothing in vectors.db. And the merge
// puts no classifier rules on a recogniser: it is not the image model. The
// recogniser in its role has the match by face's two rule kinds, at its
// trust (ADR 0065 §7); one pending has none.
func TestTheFaceModelsDataIsKeptAndTheyGetNoRules(t *testing.T) {
	t.Parallel()
	ctx := tctx
	lib := memlib.New()
	infos := map[string]c.ModelInfo{}
	for id, m := range map[string]struct {
		role     c.ModelRole
		producer string
	}{
		"siglip": {c.RoleEmbedderImage, c.ProducerEmbedder}, "pixai": {c.RoleTaggerImage, c.ProducerTagger},
		"yunet": {c.RoleDetectorFace, c.ProducerFaceDetector}, "sface": {c.RoleRecogniserFace, c.ProducerFaceRecogniser},
		"aura": {c.RoleRecogniserFace, c.ProducerFaceRecogniser},
	} {
		must(t, lib.PutModel(ctx, c.InstalledModel{ID: id, Role: m.role, State: c.ModelReady}))
		infos[id] = c.ModelInfo{ID: id, Producer: m.producer, FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage}, Trust: 0.85}
		if id != "aura" {
			must(t, lib.SetActive(ctx, m.role, id))
		}
	}
	must(t, lib.SetPending(ctx, c.RoleRecogniserFace, "aura"))
	roles := NewModelRoles(lib, func(m c.InstalledModel) (models.Installed, error) {
		return models.Installed{Entry: models.Entry{Info: infos[m.ID]}}, nil
	}, models.Runners{
		Embedder:       func(e models.Entry) c.Embedder { return modeltest.NewFakeEmbedder(e.Info) },
		FaceRecogniser: func(e models.Entry) c.FaceRecogniser { return modeltest.NewFakeFaceRecogniser(e.Info) },
	})
	must(t, roles.Rebuild(ctx))
	kept, err := roles.KeepModels(ctx)
	must(t, err)
	if want := []string{"aura", "sface", "siglip", "yunet"}; !slices.Equal(kept, want) {
		t.Errorf("kept %v, want %v", kept, want)
	}
	reg := roles.Registry()
	if e, ok := reg.Embedder(c.KindImage); !ok || e.Info().ID != "siglip" {
		t.Errorf("the image model: %v", ok)
	}
	lines := map[string]int{}
	for _, m := range MergeModels(reg) {
		_, id, ruled := strings.Cut(m.Model, ":")
		if !ruled {
			id = m.Model
		}
		lines[id]++
		if id != "siglip" && m.Producer == c.ProducerClassifier {
			t.Errorf("a classifier rule on the face model %s", id)
		}
		if m.Producer == c.ProducerFaceMatch && (id != "sface" || m.Trust != 0.85) {
			t.Errorf("the match by face counted for %s at %v", id, m.Trust)
		}
	}
	if lines["siglip"] < 2 || lines["sface"] != 3 || lines["aura"] != 1 || lines["yunet"] != 1 {
		t.Errorf("the merge's models: %v; the recogniser in its role has its line and the match's two", lines)
	}
}
