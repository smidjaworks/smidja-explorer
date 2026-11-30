package models

import (
	"encoding/json"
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
