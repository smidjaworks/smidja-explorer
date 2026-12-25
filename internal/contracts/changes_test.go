package contracts_test

import (
	"testing"

	c "reflib/internal/contracts"
)

func TestInViewAreasAreWhatTheQuerysTagsAreReadFrom(t *testing.T) {
	base := c.AreaFiles | c.AreaTags | c.AreaSuggestions | c.AreaReview
	cases := []struct {
		name string
		q    c.Query
		want c.Area
	}{
		{"a folder", c.Query{Dirs: []c.DirID{1}}, base},
		{"a site", c.Query{Site: "pixiv"}, base | c.AreaSites},
		{"a batch", c.Query{Batch: 4}, base | c.AreaBatches},
		{"a site and a batch", c.Query{Site: "pixiv", Batch: 4}, base | c.AreaSites | c.AreaBatches},
		{"a folder with its sequences folded", c.Query{Dirs: []c.DirID{1}, FoldSequences: true}, base | c.AreaSequences},
	}
	for _, tc := range cases {
		if got := c.InViewAreas(tc.q); got != tc.want {
			t.Errorf("%s: InViewAreas = %b, want %b", tc.name, got, tc.want)
		}
	}
}
