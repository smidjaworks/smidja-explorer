package libtest

import (
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// punctuation is text typed with marks that the index's query syntax or
// SQL give a meaning to: each is searched as text, never an error.
var punctuation = []string{
	"!", "a!", "!a", "fox!", "-!", `"!"`, "!*", "?", "'", "a'b", `"`, "(", ")", "*", "a*", "-", ":", "a:b",
	"^", "$1", "?1", ":a", "@a", `\`, ";", "{", "}", "!=", `"fox"!`, "NEAR(fox", "#!", "%", "_", "a.b",
	"a/b", "a+b", "fox, wolf!", "fox AND", "OR", "NOT fox", "caption:fox", "fox -wolf!", "fox\x00", "a\x00b", "\x00",
}

func testPunctuationIsSearchedAsText(t *testing.T, l Store) {
	describedLibrary(t, l)
	indexAll(t, l)
	best := []c.SortBy{{Key: c.SortMatch}}
	medium, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagMedium, Name: "photo"})
	testkit.Must(t, err)
	for _, text := range punctuation {
		for _, q := range []c.Query{
			{Words: words(text), WholeLibrary: true, Order: best},
			{Words: words(text), Order: []c.SortBy{{Key: c.SortCreated}}},
			{Words: words(text), WholeLibrary: true, Media: []c.TagID{medium}},
		} {
			searchedAsText(t, l, text, q, medium)
		}
		for _, state := range []c.DescribedState{c.DescribedNow, c.DescribedEarlier, c.DescribedFailed, c.DescribedNone} {
			for _, order := range []c.DescribedOrder{c.OrderBest, c.OrderName, c.OrderNewest} {
				s := c.DescriptionScan{Words: words(text), State: state, Model: capNow, Order: order, Limit: 5}
				if _, err := l.Descriptions(ctx, s); err != nil {
					t.Errorf("descriptions %q, %s, %q: %v", text, state, order, err)
				}
			}
		}
	}
}

// searchedAsText runs q through every read that takes a query.
func searchedAsText(t *testing.T, l Store, text string, q c.Query, medium c.TagID) {
	t.Helper()
	if _, err := l.QueryIDs(ctx, q); err != nil {
		t.Errorf("search %q: %v", text, err)
	}
	if _, err := l.QueryDated(ctx, q); err != nil {
		t.Errorf("dated %q: %v", text, err)
	}
	if _, err := l.CountTagsIn(ctx, q); err != nil {
		t.Errorf("tags in %q: %v", text, err)
	}
	if _, err := l.CountTagUsesIn(ctx, q); err != nil {
		t.Errorf("tag uses in %q: %v", text, err)
	}
	if _, err := l.CountMediaIn(ctx, q, [][]c.TagID{{medium}}); err != nil {
		t.Errorf("media in %q: %v", text, err)
	}
}
