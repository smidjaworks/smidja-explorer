package extensions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// later are the profile 2 names a use case marked later may use; its
// problems naming one are left out, as smidja-extensions' tools/check.py
// leaves them out.
var later = []string{"tag.view", "faces.view", "tags.suggest", "files.create"}

// exampleDefs maps an example's name to the definition its document (a
// reply's ok) passes, as check.py maps them; any other is a request.
var exampleDefs = map[string]string{
	"manifest":           "manifest",
	"view-source":        "view",
	"action-reply":       "actionReply",
	"source-find-reply":  "sourceFindReply",
	"file-preview-reply": "filePreviewReply",
}

func TestEveryExamplePassesItsDefinition(t *testing.T) {
	names, err := filepath.Glob(filepath.Join("testdata", "*.json"))
	if err != nil || len(names) == 0 {
		t.Fatalf("no examples in testdata: %v", err)
	}
	for _, name := range names {
		stem := strings.TrimSuffix(filepath.Base(name), ".json")
		def, ok := exampleDefs[stem]
		if !ok {
			def = "request"
		}
		t.Run(stem, func(t *testing.T) {
			b := readTestdata(t, filepath.Base(name))
			var ps []Problem
			if strings.HasSuffix(stem, "-reply") {
				_, ps = DecodeReply[json.RawMessage](def, b)
			} else {
				ps = Validate(def, b)
			}
			for _, p := range ps {
				t.Errorf("as %s: %s", def, p)
			}
		})
	}
}

// useCase is a row of testdata/use-cases/index.json.
type useCase struct {
	ID    string `json:"id"`
	Later bool   `json:"later"`
}

func TestEveryUseCasePassesTheSchema(t *testing.T) {
	cases := decodeTestdata[[]useCase](t, "use-cases/index.json")
	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			b := readTestdata(t, "use-cases/"+c.ID+".manifest.json")
			for _, p := range Validate("manifest", b) {
				if !c.Later || !namesLater(b, p.Path) {
					t.Errorf("manifest: %s", p)
				}
			}
			view, err := os.ReadFile(filepath.Join("testdata", "use-cases", c.ID+".view.json"))
			if err != nil {
				return // a use case without a view
			}
			for _, p := range Validate("view", view) {
				t.Errorf("view: %s", p)
			}
		})
	}
}

// namesLater says whether the value at path in the document b is one of
// the later names.
func namesLater(b []byte, path string) bool {
	var doc any
	if err := json.Unmarshal(b, &doc); err != nil {
		return false
	}
	for _, tok := range regexp.MustCompile(`[^.\[\]]+`).FindAllString(path, -1) {
		switch d := doc.(type) {
		case map[string]any:
			doc = d[tok]
		case []any:
			i, err := strconv.Atoi(tok)
			if err != nil || i >= len(d) {
				return false
			}
			doc = d[i]
		default:
			return false
		}
	}
	s, ok := doc.(string)
	return ok && slices.Contains(later, s)
}

// readTestdata reads a file of testdata.
func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// decodeTestdata reads a file of testdata as T, without the schema.
func decodeTestdata[T any](t *testing.T, name string) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(readTestdata(t, name), &out); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return out
}
