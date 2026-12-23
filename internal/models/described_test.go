package models

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/testkit"
)

// Every entry says what it is, where its card and its licences' pages
// are, and how to get its files by hand; one that does not is left out,
// built in or fetched.
func TestAnEntryWithoutWhatItTellsAPersonIsLeftOut(t *testing.T) {
	t.Parallel()
	cat := mustBuiltIn(t)
	for _, e := range cat.Entries {
		if err := e.Valid(); err != nil {
			t.Errorf("%s: %v", e.ID, err)
		}
	}
	joy, _ := cat.Entry("joytag-v1")
	for name, spoil := range map[string]func(e *CatalogueEntry){
		"no about":         func(e *CatalogueEntry) { e.About = "" },
		"about on lines":   func(e *CatalogueEntry) { e.About = "One line.\nAnother." },
		"about too long":   func(e *CatalogueEntry) { e.About = strings.Repeat("Words. ", 80) + "End." },
		"no homepage":      func(e *CatalogueEntry) { e.Homepage = "" },
		"plain homepage":   func(e *CatalogueEntry) { e.Homepage = "http://example.com/card" },
		"no manual":        func(e *CatalogueEntry) { e.Manual = "" },
		"no licence page":  func(e *CatalogueEntry) { e.Licences[0].LicenceURL = "" },
		"bad licence page": func(e *CatalogueEntry) { e.Licences[0].LicenceURL = "licences/Apache-2.0.txt" },
	} {
		e := joy
		e.Licences = append([]LicencePart(nil), joy.Licences...)
		spoil(&e)
		if e.Valid() == nil {
			t.Errorf("%s: valid", name)
		}
	}
}

func TestAFetchedEntryWithoutItsDescriptionIsRefused(t *testing.T) {
	t.Parallel()
	data := fetchedJSON(t, func(entries []map[string]any) []map[string]any {
		bare := copyOf(t, entries, "joytag-v1", "bare")
		delete(bare, "about")
		return append(entries, bare)
	})
	cat, refused, err := ParseFetched(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cat.Entry("bare"); ok || !strings.Contains(strings.Join(refused, ";"), "bare") {
		t.Fatalf("an entry without its description was kept: %v", refused)
	}
}

// A fetched catalogue of the first format, from before entries described
// themselves, is not read: the built-in one stays.
func TestAFetchedCatalogueOfTheOldFormatIsNotRead(t *testing.T) {
	t.Parallel()
	var raw map[string]any
	if err := json.Unmarshal(builtIn, &raw); err != nil {
		t.Fatal(err)
	}
	raw["format"] = 1
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := ParseFetched(data); err == nil {
		t.Fatal("a catalogue of format 1 was read")
	}
}

func TestPlaceIsWhereTheDownloadFindsAFile(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	cat := mustBuiltIn(t)
	so, _ := cat.Entry("siglip2-so400m-16-384-v1")
	if got := so.Place(so.Files[0]); got != "models/siglip2-so400m-16-384-v1/onnx/vision_model_fp16.onnx" {
		t.Errorf("a model's file: %s", got)
	}
	pack, _ := cat.Pack()
	if got := pack.Place(pack.Files[0]); got != "runtime/1.32.0/download/"+pack.Files[0].Name {
		t.Errorf("an archive of the pack: %s", got)
	}
	if got := EntryDir("root", so); got != filepath.Join("root", "models", so.ID) {
		t.Errorf("the entry's folder: %s", got)
	}
}

// The three helpers below are the model manager's updates_test.go's,
// copied: that package is above this one (ADR 0071 §3).

// fetchedJSON is the built-in catalogue with a higher version, edited by
// change, as a catalogue the server sends.
func fetchedJSON(t *testing.T, change func(entries []map[string]any) []map[string]any) []byte {
	t.Helper()
	var cat struct {
		Format  int              `json:"format"`
		Version int              `json:"version"`
		Entries []map[string]any `json:"entries"`
	}
	if err := json.Unmarshal(builtIn, &cat); err != nil {
		t.Fatal(err)
	}
	cat.Version += 10
	cat.Entries = change(cat.Entries)
	data, err := json.Marshal(cat)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// copyOf is a deep copy of the built-in entry id with a new ID.
func copyOf(t *testing.T, entries []map[string]any, id, newID string) map[string]any {
	t.Helper()
	for _, e := range entries {
		if e["id"] == id {
			data, _ := json.Marshal(e)
			var out map[string]any
			_ = json.Unmarshal(data, &out)
			out["id"] = newID
			return out
		}
	}
	t.Fatalf("no entry %s", id)
	return nil
}

func mustBuiltIn(t *testing.T) Catalogue {
	t.Helper()
	cat, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	return cat
}
