package search

import (
	"os"
	"regexp"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

// The other names are the words the Czech catalogue shows the seeded
// media by; a name that reads the same has none.
func TestTheShippedNamesAreTheCzechCatalogues(t *testing.T) {
	text, err := os.ReadFile("../../frontend/src/i18n/cs.ts")
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]string{
		"photo": "photo", "illustration": "illustration", "sketch": "sketch", "3D render": "render3d",
		"screenshot": "screenshot", "pixel art": "pixelArt", "AI-generated": "aiGenerated",
	}
	for seeded, key := range keys {
		m := regexp.MustCompile(`"medium\.shipped\.` + key + `": "([^"]*)"`).FindSubmatch(text)
		if m == nil {
			t.Fatalf("cs.ts has no medium.shipped.%s", key)
		}
		var want []string
		if czech := string(m[1]); czech != seeded {
			want = []string{czech}
		}
		if got := ShippedNames[seeded]; !slices.Equal(got, want) {
			t.Errorf("%s: %q, the catalogue %q", seeded, got, want)
		}
	}
}

func TestOnlyASeededMediumThatKeepsItsNameHasOtherNames(t *testing.T) {
	if got := OtherNames(c.Tag{Type: c.TagMedium, Name: "sketch"}); !slices.Equal(got, []string{"skica"}) {
		t.Errorf("sketch: %q", got)
	}
	for _, tag := range []c.Tag{{Type: c.TagMedium, Name: "pencil sketch"}, {Type: c.TagGeneral, Name: "sketch"}} {
		if got := OtherNames(tag); got != nil {
			t.Errorf("%+v: %q", tag, got)
		}
	}
	doc := Build(Input{Tags: []c.Tag{{Type: c.TagMedium, Name: "photo"}}})
	if got := doc.Doc(1).Tags; got != "photo fotografie" && got != "photo\nfotografie" {
		t.Errorf("the document's tags: %q", got)
	}
}
