package models

import (
	"encoding/json"
	"math"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/models/modeltest"
)

func fakeRunners() Runners {
	return Runners{
		Tagger:   func(e Entry) c.Tagger { return modeltest.NewFakeTagger(e.Info) },
		Embedder: func(e Entry) c.Embedder { return modeltest.NewFakeEmbedder(e.Info) },
	}
}

func TestTheManagersReaderGivesTheEntryItsConditionAndItsScale(t *testing.T) {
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
	if in.When == nil || *in.When != (When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}) {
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

// fixed reads every model as the infos say.
func fixed(infos map[string]c.ModelInfo) Reader {
	return func(m c.InstalledModel) (Installed, error) {
		return Installed{Entry: Entry{Info: infos[m.ID]}}, nil
	}
}

func info(id, producer string) c.ModelInfo {
	return c.ModelInfo{ID: id, Producer: producer, FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage}, Trust: 0.9}
}

func TestTheRegistryFillsTheRolesInOrder(t *testing.T) {
	infos := map[string]c.ModelInfo{
		"siglip": info("siglip", c.ProducerEmbedder), "pixai": info("pixai", c.ProducerTagger),
		"joy": info("joy", c.ProducerTagger), "wd": info("wd", c.ProducerTagger), "broken": info("broken", c.ProducerTagger),
	}
	installed := []c.InstalledModel{
		{ID: "siglip", State: c.ModelReady},
		{ID: "pixai", State: c.ModelReady},
		{ID: "joy", State: c.ModelReady},
		{ID: "wd", State: c.ModelReady},
		{ID: "broken", State: c.ModelDisabled},
	}
	roles := []c.RoleSlot{
		{Role: c.RoleTaggerImagePhoto, Active: "joy"},
		{Role: c.RoleTaggerImage, Active: "pixai", Pending: "wd"},
		{Role: c.RoleEmbedderImage, Active: "siglip"},
		{Role: "tagger:image:extra", Active: "broken"},
	}
	r := NewRegistry(installed, roles, fixed(infos), fakeRunners())
	var got []string
	for _, role := range r.Running(c.KindImage) {
		got = append(got, role.Info().ID)
	}
	if want := []string{"siglip", "pixai", "joy", "wd"}; !equal(got, want) {
		t.Errorf("running: %v, want %v", got, want)
	}
	if taggers := r.Taggers(c.KindImage); len(taggers) != 2 || taggers[0].Rank != 1 || taggers[1].Rank != 2 {
		t.Errorf("the active taggers: %+v", taggers)
	}
	if e, ok := r.Embedder(c.KindImage); !ok || e.Info().ID != "siglip" {
		t.Errorf("the embedder: %v", ok)
	}
	if !r.Counted(c.ProducerTagger, "wd") || !r.Counted(c.ProducerTagger, "broken") || r.Counted(c.ProducerEmbedder, "pixai") {
		t.Errorf("counted: the pending and a disabled model in a role count, another producer does not")
	}
	if _, ok := r.Embedder(c.KindVideo); ok {
		t.Errorf("an embedder for video")
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func faceRunners() Runners {
	run := fakeRunners()
	run.FaceDetector = func(e Entry) c.FaceDetector { return modeltest.NewFakeFaceDetector(e.Info) }
	run.FaceRecogniser = func(e Entry) c.FaceRecogniser { return modeltest.NewFakeFaceRecogniser(e.Info) }
	return run
}

// The face models hold roles of their own (ADR 0065 §2): the scheduler of
// the describing models never sees them, and a recogniser is never the
// embedder of pictures.
func TestTheRegistryKeepsTheFaceModelsApart(t *testing.T) {
	infos := map[string]c.ModelInfo{
		"siglip": info("siglip", c.ProducerEmbedder), "yunet": info("yunet", c.ProducerFaceDetector),
		"sface": info("sface", c.ProducerFaceRecogniser), "aura": info("aura", c.ProducerFaceRecogniser),
	}
	var installed []c.InstalledModel
	for id := range infos {
		installed = append(installed, c.InstalledModel{ID: id, State: c.ModelReady})
	}
	faces := []c.RoleSlot{
		{Role: c.RoleRecogniserFace, Active: "sface", Pending: "aura"},
		{Role: c.RoleDetectorFace, Active: "yunet"},
	}
	r := NewRegistry(installed, append([]c.RoleSlot{{Role: c.RoleEmbedderImage, Active: "siglip"}}, faces...), fixed(infos), faceRunners())
	if d, ok := r.FaceDetector(); !ok || d.Info().ID != "yunet" || d.Detector == nil || d.Name != c.RoleDetectorFace {
		t.Errorf("the detector: %+v %v", d, ok)
	}
	if rec, ok := r.FaceRecogniser(); !ok || rec.Info().ID != "sface" || rec.Recogniser == nil || rec.Pending {
		t.Errorf("the recogniser: %+v %v", rec, ok)
	}
	var got []string
	for _, role := range r.FaceRoles() {
		got = append(got, role.Info().ID)
	}
	if want := []string{"yunet", "sface", "aura"}; !equal(got, want) || !r.FaceRoles()[2].Pending {
		t.Errorf("the face roles: %v, want %v with the last pending", got, want)
	}
	if roles, running := r.Roles(), r.Running(c.KindImage); len(roles) != 1 || len(running) != 1 || roles[0].Info().ID != "siglip" {
		t.Errorf("the describing roles: %d, running %d", len(roles), len(running))
	}
	if e, ok := r.Embedder(c.KindImage); !ok || e.Info().ID != "siglip" {
		t.Errorf("the embedder of pictures: %v", ok)
	}
	if !r.Counted(c.ProducerFaceRecogniser, "aura") || r.Counted(c.ProducerEmbedder, "sface") {
		t.Error("counted: a recogniser counts as its own producer only")
	}
	alone := NewRegistry(installed, faces, fixed(infos), faceRunners())
	if _, ok := alone.Embedder(c.KindImage); ok {
		t.Error("a face recogniser was given as the embedder of pictures")
	}
	if none := NewRegistry(installed, faces, fixed(infos), fakeRunners()); len(none.FaceRoles()) != 0 {
		t.Error("a face role filled without a runner")
	}
}

// The detector's condition and both models' parts reach the registry
// through the manager's reader, as JoyTag's condition does.
func TestTheReaderGivesTheFaceModelsTheirParts(t *testing.T) {
	m, _, _ := newTestManager(t)
	read := func(id string, role c.ModelRole) Installed {
		e, _ := m.Catalogue().Entry(id)
		manifest, _ := json.Marshal(e)
		in, err := m.Reader()(c.InstalledModel{ID: id, Role: role, Manifest: manifest})
		if err != nil {
			t.Fatal(id, err)
		}
		return in
	}
	yunet := read("yunet-2023mar", c.RoleDetectorFace)
	if yunet.When == nil || *yunet.When != (When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}) {
		t.Errorf("the detector's condition: %+v", yunet.When)
	}
	if yunet.Entry.Info.Producer != c.ProducerFaceDetector || !yunet.Entry.Faces.detects() || len(yunet.Entry.Load.Outputs) != 12 {
		t.Errorf("the detector: %+v, outputs %v", yunet.Entry.Info, yunet.Entry.Load.Outputs)
	}
	sface := read("sface-2021dec", c.RoleRecogniserFace)
	if sface.When != nil || sface.Entry.Info.Producer != c.ProducerFaceRecogniser || sface.Entry.Info.Dim != 128 ||
		sface.Entry.Info.Trust != 0.85 || !sface.Entry.Faces.recognises() {
		t.Errorf("the recogniser: %+v", sface.Entry.Info)
	}
	rows := []c.InstalledModel{{ID: "yunet-2023mar", State: c.ModelReady}}
	r := NewRegistry(rows, []c.RoleSlot{{Role: c.RoleDetectorFace, Active: "yunet-2023mar"}},
		func(c.InstalledModel) (Installed, error) { return yunet, nil }, faceRunners())
	if d, ok := r.FaceDetector(); !ok || d.When == nil || len(r.Conditions()) != 1 {
		t.Errorf("the detector's role: %+v, conditions %v", d, r.Conditions())
	}
}

// A second recogniser waits as pending until its vectors are made, as a
// second image model does; a detector takes its role at once.
func TestARecogniserWaitsAsPendingAndADetectorDoesNot(t *testing.T) {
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

// A recogniser's entry gives the match its calibration (ADR 0065 §7): the
// cosine that is a half and the slope, read by the classifier as a scale.
// An entry without one is not run; one installed before the catalogue had
// it takes the built-in entry's. The same for the cut the groups of
// unnamed faces are made at (ADR 0070 §3), without which a recogniser
// still runs.
func TestARecognisersEntryCalibratesTheMatch(t *testing.T) {
	cat, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	for id, half := range map[string]float64{"sface-2021dec": 0.5, "auraface-v1": 0.47} {
		e, ok := cat.Entry(id)
		if !ok || !e.Supported() {
			t.Fatalf("%s is not offered", id)
		}
		if s := e.Scale(); s.Logit != 8 || math.Abs(s.Logit*half+s.Bias) > 1e-9 {
			t.Errorf("%s: the scale %+v is not a half at %v", id, s, half)
		}
		bare, spec := e, *e.Faces
		spec.Match, bare.Faces = nil, &spec
		if bare.Supported() {
			t.Errorf("%s without a match is offered", id)
		}
		manifest, _ := json.Marshal(bare)
		in, err := readInstalled(c.InstalledModel{ID: id, Role: c.RoleRecogniserFace, Manifest: manifest}, t.TempDir())
		if err != nil || in.Scale != e.Scale() {
			t.Errorf("%s installed before it had a match: %+v, %v", id, in.Scale, err)
		}
		cut, grouped := e.GroupCut()
		spec = *e.Faces
		spec.Group, bare.Faces = nil, &spec
		if !grouped || !bare.Supported() {
			t.Errorf("%s: a cut for the groups %v, and without one offered %v", id, grouped, bare.Supported())
		}
		manifest, _ = json.Marshal(bare)
		in, err = readInstalled(c.InstalledModel{ID: id, Role: c.RoleRecogniserFace, Manifest: manifest}, t.TempDir())
		if want := map[string]float32{"sface-2021dec": 0.5, "auraface-v1": 0.55}[id]; err != nil || in.GroupCut != cut || cut != want {
			t.Errorf("%s installed before it had a cut for the groups: %v, the entry's %v, want %v, %v", id, in.GroupCut, cut, want, err)
		}
		spec.Match = e.Faces.Match
		for _, wrong := range []FaceMatch{{Half: 0, Slope: 8}, {Half: 1.2, Slope: 8}, {Half: 0.5}} {
			spec.Match = &wrong
			if bare.Supported() {
				t.Errorf("%s with the match %+v is offered", id, wrong)
			}
		}
	}
}
