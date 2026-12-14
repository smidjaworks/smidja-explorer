package app

import (
	"slices"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// A group chosen keeps only its files in the Descriptions tab's list
// (board 241); a group no longer there is refused.
func TestAGroupKeepsItsFilesInTheList(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, false)
	desc := NewDescriptionsService(r.core)
	page, err := desc.Groups(tctx, api.LookalikesLargest, 0, 100)
	must(t, err)
	if page.Page.Total == 0 || len(page.Texts) != len(page.Page.Groups) {
		t.Fatalf("groups %+v; want some, each with its text", page)
	}
	g := page.Page.Groups[0]
	members, ok, err := r.core.DescriptionGroups.Members(tctx, c.FileID(g.ID))
	must(t, err)
	if !ok {
		t.Fatalf("group %d has no members", g.ID)
	}
	q := api.DescriptionQuery{Sort: api.SortName, State: api.ShowEarlier, Group: g.ID}
	files, err := desc.Files(tctx, q)
	must(t, err)
	all, err := desc.Files(tctx, api.DescriptionQuery{Sort: api.SortName, State: api.ShowEarlier})
	must(t, err)
	for _, f := range files {
		if !slices.Contains(members, c.FileID(f)) {
			t.Errorf("file %d listed, not in group %d %v", f, g.ID, members)
		}
	}
	if len(files) >= len(all) {
		t.Errorf("the group lists %d of %d; want fewer", len(files), len(all))
	}
	q.Group = 424242
	if _, err := desc.List(tctx, q, 0, 10); reason(err) != api.ReasonLookalikeGroup {
		t.Errorf("an unknown group: %v", err)
	}
}

func TestCutTextStopsAtAWord(t *testing.T) {
	t.Parallel()
	if got := cutText("a horse stands in a courtyard", 20); got != "a horse stands in a…" {
		t.Errorf("cut: %q", got)
	}
	if got := cutText("short", 20); got != "short" {
		t.Errorf("short: %q", got)
	}
}
