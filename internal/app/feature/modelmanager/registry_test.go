package modelmanager

import (
	"encoding/json"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
)

func TestTheManagersReaderGivesTheEntryItsConditionAndItsScale(t *testing.T) {
	t.Parallel()
	m, _, _ := newTestManager(t)
	joy, _ := m.Catalogue().Entry("joytag-v1")
	manifest, _ := json.Marshal(joy)
	row := c.InstalledModel{ID: joy.ID, Role: c.RoleTaggerImagePhoto, Manifest: manifest}
	in, err := m.Reader()(row)
	if err != nil {
		t.Fatal(err)
	}
	info := in.Entry.Info
	if info.Producer != c.ProducerTagger || info.Trust != 0.8 || !info.Accepts(c.KindImage) || !info.Reads(c.ViewImage) {
		t.Errorf("the info: %+v", info)
	}
	load := in.Entry.Load
	dir := filepath.Join(m.ProgramDir, "models", "models", "joytag-v1")
	if load.Model != "joytag-v1" || load.Dir != dir || load.Activation != "sigmoid" || len(load.Inputs) != 1 || load.Inputs[0] != c.InputImage {
		t.Errorf("the load params: %+v", load)
	}
	if in.When == nil || *in.When != (models.When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}) {
		t.Errorf("the condition: %+v", in.When)
	}
	so, _ := m.Catalogue().Entry("siglip2-so400m-16-384-v1")
	manifest, _ = json.Marshal(so)
	in, err = m.Reader()(c.InstalledModel{ID: so.ID, Role: c.RoleEmbedderImage, Manifest: manifest})
	if err != nil || in.Scale.Logit != so.LogitScale || in.Scale.Logit < 109.85 || in.Scale.Logit > 109.86 || in.Scale.Bias != so.LogitBias {
		t.Errorf("the scale, exponentiated once: %+v %v", in.Scale, err)
	}
	other := joy
	other.RunsIn = "server"
	manifest, _ = json.Marshal(other)
	if _, err := m.Reader()(c.InstalledModel{ID: joy.ID, Role: c.RoleTaggerImagePhoto, Manifest: manifest}); err == nil {
		t.Errorf("an entry that runs elsewhere was read")
	}
}

// The detector's condition and both models' parts reach the registry
// through the manager's reader, as JoyTag's condition does.
func TestTheReaderGivesTheFaceModelsTheirParts(t *testing.T) {
	t.Parallel()
	m, _, _ := newTestManager(t)
	read := func(id string, role c.ModelRole) models.Installed {
		e, _ := m.Catalogue().Entry(id)
		manifest, _ := json.Marshal(e)
		in, err := m.Reader()(c.InstalledModel{ID: id, Role: role, Manifest: manifest})
		if err != nil {
			t.Fatal(id, err)
		}
		return in
	}
	yunet := read("yunet-2023mar", c.RoleDetectorFace)
	if yunet.When == nil || *yunet.When != (models.When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}) {
		t.Errorf("the detector's condition: %+v", yunet.When)
	}
	if yunet.Entry.Info.Producer != c.ProducerFaceDetector || !yunet.Entry.Faces.Detects() || len(yunet.Entry.Load.Outputs) != 12 {
		t.Errorf("the detector: %+v, outputs %v", yunet.Entry.Info, yunet.Entry.Load.Outputs)
	}
	sface := read("sface-2021dec", c.RoleRecogniserFace)
	if sface.When != nil || sface.Entry.Info.Producer != c.ProducerFaceRecogniser || sface.Entry.Info.Dim != 128 ||
		sface.Entry.Info.Trust != 0.85 || !sface.Entry.Faces.Recognises() {
		t.Errorf("the recogniser: %+v", sface.Entry.Info)
	}
	rows := []c.InstalledModel{{ID: "yunet-2023mar", State: c.ModelReady}}
	r := models.NewRegistry(rows, []c.RoleSlot{{Role: c.RoleDetectorFace, Active: "yunet-2023mar"}},
		func(c.InstalledModel) (models.Installed, error) { return yunet, nil }, faceRunners())
	if d, ok := r.FaceDetector(); !ok || d.When == nil || len(r.Conditions()) != 1 {
		t.Errorf("the detector's role: %+v, conditions %v", d, r.Conditions())
	}
}

// A second recogniser waits as pending until its vectors are made, as a
// second image model does; a detector takes its role at once.
func TestARecogniserWaitsAsPendingAndADetectorDoesNot(t *testing.T) {
	t.Parallel()
	m, _, lib := newTestManager(t)
	ctx := t.Context()
	for id, role := range map[string]c.ModelRole{
		"yunet-2023mar": c.RoleDetectorFace, "sface-2021dec": c.RoleRecogniserFace, "auraface-v1": c.RoleRecogniserFace,
	} {
		e, _ := m.Catalogue().Entry(id)
		manifest, _ := json.Marshal(e)
		if err := lib.PutModel(ctx, c.InstalledModel{ID: id, Role: role, Manifest: manifest, State: c.ModelReady}); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []struct {
		role c.ModelRole
		id   string
	}{{c.RoleRecogniserFace, "sface-2021dec"}, {c.RoleRecogniserFace, "auraface-v1"}, {c.RoleDetectorFace, "yunet-2023mar"}} {
		if err := m.Select(ctx, s.role, s.id); err != nil {
			t.Fatal(s.id, err)
		}
	}
	if err := m.Select(ctx, c.RoleEmbedderImage, "sface-2021dec"); err == nil {
		t.Error("a recogniser was put in the image model's role")
	}
	slots, err := lib.Roles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[c.ModelRole][2]string{}
	for _, s := range slots {
		got[s.Role] = [2]string{s.Active, s.Pending}
	}
	if got[c.RoleRecogniserFace] != [2]string{"sface-2021dec", "auraface-v1"} || got[c.RoleDetectorFace] != [2]string{"yunet-2023mar", ""} {
		t.Errorf("the roles: %v", got)
	}
}

func fakeRunners() models.Runners {
	return models.Runners{
		Tagger:   func(e models.Entry) c.Tagger { return modeltest.NewFakeTagger(e.Info) },
		Embedder: func(e models.Entry) c.Embedder { return modeltest.NewFakeEmbedder(e.Info) },
	}
}

func faceRunners() models.Runners {
	run := fakeRunners()
	run.FaceDetector = func(e models.Entry) c.FaceDetector { return modeltest.NewFakeFaceDetector(e.Info) }
	run.FaceRecogniser = func(e models.Entry) c.FaceRecogniser { return modeltest.NewFakeFaceRecogniser(e.Info) }
	return run
}
