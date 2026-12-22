package productsite

import (
	"encoding/json"
	"os"
	"testing"
)

// TestDemoSamples holds site/demo.json's samples to the demo: each finds some of its pictures and not all.
func TestDemoSamples(t *testing.T) {
	data, err := os.ReadFile("../../site/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	var d Demo
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Tiles) != 24 {
		t.Errorf("tiles: %d, want 24 (boards 185, 187)", len(d.Tiles))
	}
	for _, s := range d.Samples {
		got := d.WordMatches(s.Query)
		if s.Swatch != "" {
			got = d.ColourMatches(s.Swatch)
		}
		t.Logf("%s: %v", s.Query, got)
		if len(got) == 0 || len(got) == len(d.Tiles) {
			t.Errorf("%s finds %d of %d", s.Query, len(got), len(d.Tiles))
		}
	}
}

func TestDemoFinds(t *testing.T) {
	own := []string{"horse", "painting", "stable"}
	for q, want := range map[string]bool{
		"horse": true, "tag:horse": true, "hor": true, "horse -stable": false, "horse -race": true,
		"ho": true, "cat": false, "tag:ho": true, "-pa": false,
	} {
		if got := demoFinds(own, q); got != want {
			t.Errorf("%q: %v, want %v", q, got, want)
		}
	}
}
