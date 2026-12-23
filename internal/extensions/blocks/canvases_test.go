package blocks

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// A tool never says where a frame loads from: a src in its block is
// emptied by the check, whatever it names.
func TestACanvasSrcIsNeverTheTools(t *testing.T) {
	raw := view(
		`{"type":"canvas","component":"timer","src":"https://example.com/evil.html","height":300}`,
		`{"type":"canvas","html":"<p>hi</p>","src":"/file/1"}`,
	)
	v, _, err := Check(raw, Env{Place: PlaceTab, Components: []string{"timer"}, InlineHTML: true})
	if err != nil {
		t.Fatal(err)
	}
	found := Canvases(v.Blocks)
	if len(found) != 2 {
		t.Fatalf("%d canvases, want 2", len(found))
	}
	for _, c := range found {
		if c.Src != "" {
			t.Errorf("the tool's src was kept: %q", c.Src)
		}
	}
}

// Canvases finds those inside a section and a card too, in order.
func TestCanvasesInsideGroups(t *testing.T) {
	raw := view(
		`{"type":"canvas","id":"a","component":"timer"}`,
		`{"type":"section","id":"s","title":"More","blocks":[{"type":"canvas","id":"b","component":"timer"}]}`,
		`{"type":"card","id":"k","title":"Card","blocks":[{"type":"text","text":"x"},{"type":"canvas","id":"c","component":"timer"}]}`,
	)
	v, problems, err := Check(raw, Env{Place: PlaceTab, Components: []string{"timer"}})
	if err != nil {
		t.Fatal(err, problems)
	}
	var ids []string
	for _, c := range Canvases(v.Blocks) {
		ids = append(ids, c.ID)
	}
	if len(ids) != 3 || ids[0] != "a" || ids[1] != "b" || ids[2] != "c" {
		t.Fatalf("the canvases found: %v (%v)", ids, problems)
	}
}

// inlined is a canvas of n bytes of inline html, written as a tool may:
// its < as an escape.
func inlined(t *testing.T, n int) string {
	t.Helper()
	html, err := json.Marshal("<p>" + strings.Repeat("x", n-3))
	if err != nil {
		t.Fatal(err)
	}
	return `{"type":"canvas","id":"c","html":` + string(html) + `}`
}

// An inline html has its own limit of 1 MiB and does not count in the
// view's; past it the canvas alone is left out.
func TestInlineHTMLIsCountedApart(t *testing.T) {
	env := Env{Place: PlaceTab, InlineHTML: true}
	v, problems, err := Check(view(inlined(t, maxCanvas), `{"type":"text","id":"t","text":"x"}`), env)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(Canvases(v.Blocks)); n != 1 || len(problems) != 0 {
		t.Fatalf("%d canvases of 1 MiB kept, problems %v", n, problems)
	}
	if _, err := Patch(v, patch("t", `{"type":"text","text":"y"}`), env); err != nil {
		t.Errorf("a patch beside it: %v", err)
	}
	v, problems, err = Check(view(inlined(t, maxCanvas+1), `{"type":"text","text":"x"}`), env)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Blocks) != 1 || len(problems) != 1 {
		t.Errorf("past 1 MiB: %d blocks, problems %v", len(v.Blocks), problems)
	}
}

// Patches do not bring more inline html than a whole view may weigh, also
// once the app took the html out of the blocks it keeps.
func TestPatchedInlineHTMLStaysWithinAView(t *testing.T) {
	env := Env{Place: PlaceTab, InlineHTML: true}
	v, _, err := Check(view(`{"type":"text","id":"t","text":"x"}`, inlined(t, 1000)), env)
	if err != nil {
		t.Fatal(err)
	}
	Canvases(v.Blocks)[0].HTML = "" // as the place that shows it does
	html := MaxWireBytes - v.wire.all - 500
	v.wire = v.wire.swapped(wireSize{}, wireSize{all: html, apart: html}) // as canvases patched in before
	more := strings.Replace(inlined(t, 1000), `"id":"c"`, `"id":"t"`, 1)
	if _, err := Patch(v, patch("t", more), env); !errors.Is(err, ErrRefused) {
		t.Errorf("past a whole view's size: %v", err)
	}
	if _, err := Patch(v, patch("c", inlined(t, 1000)), env); err != nil {
		t.Errorf("a canvas in place of one as large: %v", err)
	}
}

// A canvas of a component the manifest lacks, or inline html from a tool
// that was not added by address, is left out.
func TestACanvasNeedsItsComponent(t *testing.T) {
	raw := view(`{"type":"canvas","component":"other"}`, `{"type":"canvas","html":"<p>hi</p>"}`)
	v, problems, err := Check(raw, Env{Place: PlaceTab, Components: []string{"timer"}})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(Canvases(v.Blocks)); n != 0 || len(problems) != 2 {
		t.Fatalf("%d canvases kept, %d problems", n, len(problems))
	}
}
