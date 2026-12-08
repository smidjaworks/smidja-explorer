package models

import (
	"slices"
	"testing"
)

func TestTheBuiltInCatalogueIsWhole(t *testing.T) {
	t.Parallel()
	cat, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"siglip2-so400m-16-384-v1", "siglip2-base-16-384-v1", "pixai-tagger-v0.9",
		"wd-eva02-large-tagger-v3", "joytag-v1", "qwen3.5-2b-q8-v1", "minicpm-v-4.6-q8-v1",
		"qwen3-embedding-0.6b-q8-v1", "yunet-2023mar", "sface-2021dec", "auraface-v1",
		"gpu-pack-1.32.0", "llama-server-b12774",
	}
	var got []string
	for _, e := range cat.Entries {
		got = append(got, e.ID)
		if err := e.Valid(); err != nil || !e.Supported() {
			t.Errorf("%s: %v, supported %v", e.ID, err, e.Supported())
		}
		if e.Verified != "downloaded" && e.Unverified == "" {
			t.Errorf("%s: published only, without saying what was not checked", e.ID)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("entries %v, want %v", got, want)
	}
	for id, want := range map[string]float64{"siglip2-so400m-16-384-v1": -15.932409286499023, "siglip2-base-16-384-v1": -16.77224349975586} {
		e, _ := cat.Entry(id)
		if s := e.Scale(); s.Bias != want || s.Logit < 100 || s.Logit > 120 {
			t.Errorf("%s: scale %+v", id, s)
		}
	}
	for id, want := range map[string]string{
		"siglip2-so400m-16-384-v1": "SigLIP 2", "siglip2-base-16-384-v1": "SigLIP 2 base", "pixai-tagger-v0.9": "PixAI v0.9",
		"wd-eva02-large-tagger-v3": "WD EVA02", "joytag-v1": "JoyTag", "gpu-pack-1.32.0": "GPU runtime pack: ONNX Runtime 1.32.0, cuBLAS 13.1, cuDNN 9.28",
	} {
		if e, _ := cat.Entry(id); e.Short() != want {
			t.Errorf("%s: short name %q, want %q (board 60)", id, e.Short(), want)
		}
	}
	pack, ok := cat.Pack()
	if !ok || len(pack.Licences) != 3 || pack.LicenceKey() == pack.Licences[0].SHA256 {
		t.Fatalf("the pack's licences: %+v", pack.Licences)
	}
}

// An entry's ID names its folder in the models folder: a fetched catalogue
// cannot have it lead outside.
func TestAnIDThatIsNotOneFoldersNameIsRefused(t *testing.T) {
	t.Parallel()
	cat, _ := BuiltIn()
	for _, id := range []string{"..", `..\..\x`, "../x", "a/b", "C:x", `\\server\share`} {
		e := cat.Entries[4]
		e.ID = id
		if e.Valid() == nil {
			t.Errorf("the ID %q passed", id)
		}
	}
}

func TestAnEntryOffAnAllowedHostIsDropped(t *testing.T) {
	t.Parallel()
	cat, _ := BuiltIn()
	e := cat.Entries[4]
	e.Files = slices.Clone(e.Files)
	e.Files[0].URL = "https://example.com/model.onnx"
	if e.Valid() == nil {
		t.Fatal("an address off the allowed hosts passed")
	}
}
