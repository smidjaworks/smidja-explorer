package contracts_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	c "reflib/internal/contracts"
)

// kindByExt is a stand-in for the format registry: .jpg and .png are
// pictures, .mp4 a video, anything else other.
func kindByExt(name string) c.MediaKind {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".png":
		return c.KindImage
	case ".mp4":
		return c.KindVideo
	}
	return c.KindOther
}

func TestTravellers(t *testing.T) {
	cases := []struct {
		path string
		kind c.MediaKind
		want []string
	}{
		{"sea.jpg", c.KindImage, []string{"sea.jpg.reflib.json", "sea.jpg.xmp", "sea.jpg.json", "sea.jpg.txt", "sea.jpg.yaml", "sea.jpg.yml"}},
		{"film.mp4", c.KindVideo, []string{"film.mp4.reflib.json", "film.mp4.xmp", "film.mp4.json", "film.mp4.txt", "film.mp4.yaml", "film.mp4.yml"}},
		{"notes.pdf", c.KindDocument, []string{"notes.pdf.reflib.json", "notes.pdf.xmp"}},
		{"sea.jpg.xmp", c.KindOther, nil},
		{"sea.jpg.reflib.json", c.KindImage, nil},
	}
	for _, tc := range cases {
		if got := c.Travellers(tc.path, tc.kind); !slices.Equal(got, tc.want) {
			t.Errorf("Travellers(%q, %s) = %v, want %v", tc.path, tc.kind, got, tc.want)
		}
	}
}

func TestTravellerOf(t *testing.T) {
	cases := []struct {
		path, lead, suffix string
		ok                 bool
	}{
		{"sea.jpg.json", "sea.jpg", ".json", true},
		{"SEA.JPG.JSON", "SEA.JPG", ".JSON", true},
		{"film.mp4.yml", "film.mp4", ".yml", true},
		{"sea.jpg.xmp", "sea.jpg", ".xmp", true},
		{"sea.jpg.reflib.json", "sea.jpg", ".reflib.json", true},
		{"notes.txt", "", "", false},
		{"notes.pdf.json", "", "", false},   // not a picture's
		{"sea.jpg.xmp.json", "", "", false}, // a companion's own name leads nothing
		{"knight.sequence.reflib.json", "", "", false},
		{".json", "", "", false},
	}
	for _, tc := range cases {
		lead, suffix, ok := c.TravellerOf(tc.path, kindByExt)
		if lead != tc.lead || suffix != tc.suffix || ok != tc.ok {
			t.Errorf("TravellerOf(%q) = %q, %q, %v; want %q, %q, %v", tc.path, lead, suffix, ok, tc.lead, tc.suffix, tc.ok)
		}
	}
}
