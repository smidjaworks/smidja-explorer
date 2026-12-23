package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/models"
	"reflib/internal/testkit"
)

// docs/models.md is what the command writes from the catalogue built
// into the app. When this fails, run `wails3 task models:docs` and commit
// docs/models.md.
func TestTheModelsPageIsInStepWithTheCatalogue(t *testing.T) {
	testkit.Windows(t)
	root := filepath.Join("..", "..")
	want, err := build(root)
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile(filepath.Join(root, docsPath))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(have, []byte("\r\n"), []byte("\n")), want) {
		t.Fatal("docs/models.md differs from the catalogue: run wails3 task models:docs")
	}
}

// Every entry of the catalogue is on the page, with every file's address
// and SHA-256 and every licence's page, and every licence has its plain
// line from the English text.
func TestThePageHasEveryEntryWhole(t *testing.T) {
	root := filepath.Join("..", "..")
	text, err := build(root)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := models.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	page := string(text)
	for _, e := range cat.Entries {
		for _, want := range append([]string{"### " + e.Name, e.About, e.Homepage, e.Manual}, entryParts(e)...) {
			if !strings.Contains(page, want) {
				t.Errorf("%s: the page lacks %q", e.ID, want)
			}
		}
		for _, l := range e.Licences {
			if strings.Contains(page, "| "+l.Summary+" ") {
				t.Errorf("%s: %s has no plain line in en.ts", e.ID, l.Summary)
			}
		}
	}
}

// entryParts are the addresses, hashes and places of an entry's files and
// its licences' pages.
func entryParts(e models.CatalogueEntry) []string {
	var out []string
	for _, f := range e.Files {
		out = append(out, f.URL, f.SHA256, "`"+e.Place(f)+"`")
	}
	for _, l := range e.Licences {
		out = append(out, l.LicenceURL, l.CardURL)
	}
	return out
}

func TestSizesAndGroups(t *testing.T) {
	for n, want := range map[int64]string{
		557:        "557 bytes",
		4241003:    "4.2 MB (4,241,003 bytes)",
		1271365854: "1.27 GB (1,271,365,854 bytes)",
	} {
		if got := size(n); got != want {
			t.Errorf("%d: %s, want %s", n, got, want)
		}
	}
}
