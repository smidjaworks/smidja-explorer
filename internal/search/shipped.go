package search

import c "reflib/internal/contracts"

// The names the app shipped (ADR 0058, board 119 D5): the medium tags the
// library was seeded with are shown in the app's language while each keeps
// its seeded name, and search finds them by either name. The stored name
// and the classifier's phrase stay English; a tag the owner renamed is the
// owner's and has no other name here. The UI's catalogue holds the same
// words (medium.shipped.* in frontend/src/i18n/cs.ts); a test keeps them
// in step.

// ShippedNames are the other names of each seeded medium, by its seeded
// name; a name that reads the same in Czech (3D render, pixel art) has none.
var ShippedNames = map[string][]string{
	seededPhoto:      {"fotografie"},
	"illustration":   {"ilustrace"},
	"sketch":         {"skica"},
	seededScreenshot: {"snímek obrazovky"},
	"AI-generated":   {"vytvořeno AI"},
}

// OtherNames are a tag's names in the app's other languages: those of a
// seeded medium that still has its seeded name, none for any other tag.
func OtherNames(t c.Tag) []string {
	if t.Type != c.TagMedium {
		return nil
	}
	return ShippedNames[t.Name]
}
