package blocks

import "testing"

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
