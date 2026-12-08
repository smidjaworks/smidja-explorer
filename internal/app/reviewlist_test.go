package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
)

// The review list keeps the kinds of tag in the kind order and sorts
// within each; the find matches a tag's name, the kind keeps one kind.
func TestReviewGroupsFollowTheQuery(t *testing.T) {
	t.Parallel()
	r := newMergeRig(t)
	r.run(t)
	names := func(q api.ReviewQuery) []string {
		t.Helper()
		page, err := r.review.Groups(tctx, "suggested", q, 0, 100)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, g := range page.Groups {
			for name, id := range r.tags {
				if slices.Equal(g.Tags, []int64{int64(id)}) {
					out = append(out, name)
				}
			}
		}
		return out
	}
	byName := []string{"Hatsune Miku", "alpha", "beta", "gamma", "portrait", "rim light"}
	if got := names(api.ReviewQuery{Sort: api.ReviewSortName}); !slices.Equal(got, byName) {
		t.Errorf("by name within each kind: %v, want %v", got, byName)
	}
	mostFiles := []string{"Hatsune Miku", "alpha", "beta", "gamma", "portrait", "rim light"}
	if got := names(api.ReviewQuery{Sort: api.ReviewSortFiles, Desc: true}); !slices.Equal(got, mostFiles) {
		t.Errorf("the most files first, ties by name: %v, want %v", got, mostFiles)
	}
	if got := names(api.ReviewQuery{Sort: api.ReviewSortName, Desc: true, Type: "artist"}); !slices.Equal(got, []string{"gamma", "beta", "alpha"}) {
		t.Errorf("artists, Z to A: %v", got)
	}
	if got := names(api.ReviewQuery{Find: "RIM"}); !slices.Equal(got, []string{"rim light"}) {
		t.Errorf("found: %v", got)
	}
	page, err := r.review.Groups(tctx, "unresolved", api.ReviewQuery{Find: "neko"}, 0, 100)
	if err != nil || page.Total != 1 || page.Groups[0].Key != "neko mimi" {
		t.Errorf("a new name found: %+v, %v", page, err)
	}
}
