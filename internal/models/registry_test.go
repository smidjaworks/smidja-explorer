package models

import (
	"encoding/json"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/models/modeltest"
)

const joyManifest = `{
	"id": "joytag-v1", "name": "JoyTag", "runs_in": "worker",
	"file_kinds": ["image"], "inputs": ["image"], "trust": 0.8,
	"vocabulary": {"floor": 0.3},
	"licence": {"spdx": "Apache-2.0"},
	"when": {"tag": {"type": "medium", "name": "photo"}, "min": 0.5},
	"load": {"family": "danbooru-tagger", "image_file": "model.onnx", "activation": "sigmoid"}
}`

func fakeRunners() Runners {
	return Runners{
		Tagger:   func(e Entry) c.Tagger { return modeltest.NewFakeTagger(e.Info) },
		Embedder: func(e Entry) c.Embedder { return modeltest.NewFakeEmbedder(e.Info) },
	}
}

func TestReadManifestGivesTheEntryAndItsCondition(t *testing.T) {
	m := c.InstalledModel{ID: "joytag-v1", Role: c.RoleTaggerImagePhoto, Manifest: json.RawMessage(joyManifest)}
	in, err := ReadManifest(`C:\models`)(m)
	if err != nil {
		t.Fatal(err)
	}
	info := in.Entry.Info
	if info.Producer != c.ProducerTagger || info.Trust != 0.8 || !info.Accepts(c.KindImage) || !info.Reads(c.ViewImage) {
		t.Errorf("the info: %+v", info)
	}
	load := in.Entry.Load
	if load.Model != "joytag-v1" || load.Dir != filepath.Join(`C:\models`, "joytag-v1") || load.Activation != "sigmoid" ||
		len(load.Inputs) != 1 || load.Inputs[0] != c.InputImage {
		t.Errorf("the load params: %+v", load)
	}
	if in.When == nil || *in.When != (When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}) {
		t.Errorf("the condition: %+v", in.When)
	}
	m.Manifest = json.RawMessage(`{"runs_in": "server"}`)
	if _, err := ReadManifest(`C:\models`)(m); err == nil {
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
