package extensions

import (
	"encoding/json"
	"maps"
	"strconv"
	"strings"
	"testing"
)

// negative is a document that must fail its definition, at path: the
// negative cases of smidja-extensions' tools/check.py, each at the path
// Python's jsonschema reports there.
type negative struct {
	name, def, path string
	doc             any
}

func TestTheNegativeCasesFailAtTheirPath(t *testing.T) {
	for _, n := range negatives(t) {
		t.Run(n.name, func(t *testing.T) {
			b, err := json.Marshal(n.doc)
			if err != nil {
				t.Fatal(err)
			}
			ps := Validate(n.def, b)
			if len(ps) == 0 {
				t.Fatalf("passes as %s but must not", n.def)
			}
			if !failsAt(ps, n.path) {
				t.Errorf("fails at %v, want %q and under it only", ps, n.path)
			}
		})
	}
}

// negatives are check.py's cases. Its "a profile block in a core-only
// view" needs the core's schema, which the app does not hold; its envelope
// of a core app with no profile is checked against the profile's schema,
// which refuses it too.
func negatives(t *testing.T) []negative {
	base := decodeTestdata[map[string]any](t, "manifest.json")
	dead := decodeTestdata[map[string]any](t, "use-cases/dead-links.manifest.json")
	req := decodeTestdata[map[string]any](t, "source-find-request.json")
	noReason := with(req, "data", without(req["data"].(map[string]any), "reason"))
	card := map[string]any{"id": "v", "blocks": []any{map[string]any{"type": "card", "blocks": []any{
		map[string]any{"type": "swatches", "colours": []any{map[string]any{"hex": "red"}}},
	}}}}
	coreApp := map[string]any{"id": "explorer", "name": "x", "version": "1"}
	return []negative{
		{"a manifest for another app", "manifest", "app", with(base, "app", "notes")},
		{"a permission the profile lacks", "manifest", "permissions[0]", with(base, "permissions", []any{"file.everything"})},
		{"a place kind the profile lacks", "manifest", "places[0].in", with(base, "places", []any{map[string]any{"id": "x", "in": "sidebar", "title": map[string]any{"en": "X"}}})},
		{"a manifest without its profile", "manifest", "", without(base, "profile")},
		{"a bad profile block inside a card", "view", "blocks[0].blocks[0].colours[0].hex", card},
		{"a source.find request without its reason", "request", "data", noReason},
		{"an envelope from a core app with no profile", "request", "app", with(req, "app", coreApp)},
		{"an icon file climbing out", "manifest", "icon", with(dead, "icon", map[string]any{"file": "../icon.svg"})},
		{"an icon file that is not SVG or PNG", "manifest", "icon", with(dead, "icon", map[string]any{"file": "icon.gif"})},
		{"an icon with an unknown field", "manifest", "icon", with(dead, "icon", map[string]any{"file": "icon.svg", "url": "https://example.com/i.svg"})},
		{"a declared tag with an empty name", "manifest", "tags[0].name", with(dead, "tags", []any{map[string]any{"name": ""}})},
		{"a declared tag with a space at its end", "manifest", "tags[0].name", with(dead, "tags", []any{map[string]any{"name": "dead link "}})},
		{"a declared tag of a kind the library lacks", "manifest", "tags[0].kind", with(dead, "tags", []any{map[string]any{"name": "dead link", "kind": "status"}})},
		{"a declared tag with an unknown field", "manifest", "tags[0]", with(dead, "tags", []any{map[string]any{"name": "dead link", "colour": "red"}})},
		{"more than 20 declared tags", "manifest", "tags", with(dead, "tags", manyTags(21))},
		{"declaresSourceHosts that is not a boolean", "manifest", "declaresSourceHosts", with(dead, "declaresSourceHosts", "yes")},
	}
}

// failsAt says whether a problem is at path and every one at it or under it.
func failsAt(ps []Problem, path string) bool {
	at := false
	for _, p := range ps {
		at = at || p.Path == path
		if !under(p.Path, path) {
			return false
		}
	}
	return at
}

// under says whether p is path or below it.
func under(p, path string) bool {
	if path == "" || p == path {
		return true
	}
	rest, ok := strings.CutPrefix(p, path)
	return ok && (strings.HasPrefix(rest, ".") || strings.HasPrefix(rest, "["))
}

// with is a copy of m with key set to v.
func with(m map[string]any, key string, v any) map[string]any {
	out := maps.Clone(m)
	out[key] = v
	return out
}

// without is a copy of m without key.
func without(m map[string]any, key string) map[string]any {
	out := maps.Clone(m)
	delete(out, key)
	return out
}

// manyTags are n declared tags.
func manyTags(n int) []any {
	out := make([]any, n)
	for i := range out {
		out[i] = map[string]any{"name": "t" + strconv.Itoa(i)}
	}
	return out
}
