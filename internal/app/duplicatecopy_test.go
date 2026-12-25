package app

import (
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// copyIn is a copy's card in the group that holds the file, and whether
// there is such a group.
func copyIn(t *testing.T, d *dupLib, name string) (api.DuplicateCopy, bool) {
	t.Helper()
	page, err := d.lib.DuplicateGroups(tctx, api.DuplicateQuery{}, 0, 100)
	must(t, err)
	for _, g := range page.Groups {
		for _, cp := range g.Copies {
			if cp.ID == int64(d.id[name]) {
				return cp, true
			}
		}
	}
	return api.DuplicateCopy{}, false
}

// Keep on one copy keeps it in its group, kept; pressed again it is open;
// when every copy left but one is kept, the group closes (board 51).
func TestKeepOneCopyStaysInItsGroupUntilAllAreKept(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	must(t, d.lib.KeepCopy(int64(d.id["copy.png"])))
	cp, ok := copyIn(t, d, "copy.png")
	if !ok || !cp.Kept || cp.AllPairs || len(cp.Pairs) != 0 {
		t.Fatalf("kept: %+v, %v", cp, ok)
	}
	if keep, _ := copyIn(t, d, "keep.png"); keep.Kept || keep.AllPairs || len(keep.Pairs) != 2 || slices.Contains(keep.Pairs, int64(d.id["copy.png"])) {
		t.Errorf("the others are open, without the kept copy as a pair: %+v", keep)
	}
	must(t, d.lib.UnkeepCopy(int64(d.id["copy.png"])))
	if cp, _ := copyIn(t, d, "copy.png"); cp.Kept || !cp.AllPairs {
		t.Errorf("taken back: %+v", cp)
	}
	for _, name := range []string{"copy.png", "refused.png", "changed.png"} {
		must(t, d.lib.KeepCopy(int64(d.id[name])))
	}
	if _, ok := copyIn(t, d, "keep.png"); ok {
		t.Error("every copy is kept, and the group is still offered")
	}
}

// Not a duplicate takes a near copy out for good; it is refused for the
// same file and for a copy in no group.
func TestNotADuplicateTakesACopyOutForGood(t *testing.T) {
	t.Parallel()
	d := newDupLibWith(t, chainFiles, chainHashes)
	must(t, d.lib.NotADuplicate(int64(d.id["chain-c.jpg"])))
	if _, ok := copyIn(t, d, "chain-c.jpg"); ok {
		t.Error("the copy is still offered")
	}
	if b, _ := copyIn(t, d, "chain-b.jpg"); !b.AllPairs {
		t.Errorf("the rest of the chain: %+v", b)
	}
	if err := d.lib.NotADuplicate(int64(d.id["copy.png"])); reason(err) != api.ReasonExactCopy {
		t.Errorf("the same file: %v", err)
	}
	if err := d.lib.NotADuplicate(int64(d.id["alone.png"])); reason(err) != api.ReasonNotInGroup {
		t.Errorf("a file of its own: %v", err)
	}
}

// One copy moved to the bin is a step: undone, the file comes back with
// its note, and the note leaves the copy kept; done again, it goes again.
func TestUndoAMovedCopyBringsBackItsNote(t *testing.T) {
	t.Parallel()
	ctx := tctx
	d := newDupLib(t)
	d.plat.BinDir = t.TempDir()
	allowDelete(t, d.core, true)
	must(t, d.lib.SetNote(int64(d.id["copy.png"]), "a note"))
	res, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png"))
	if err != nil || !res.Files[0].Recycled || res.Files[0].Reason != "" {
		t.Fatalf("moved: %+v, %v", res, err)
	}
	notes := func() (string, string) {
		rows, err := d.core.Lib.Files(ctx, []c.FileID{d.id["keep.png"], d.id["copy.png"]})
		must(t, err)
		return rows[0].Note, rows[1].Note
	}
	if kept, gone := notes(); kept != "a note" || gone != "" {
		t.Fatalf("folded: %q, %q", kept, gone)
	}
	undo := newUndo(d.core)
	mustTurn(t, undo.Undo, api.StepUndone)
	if kept, back := notes(); kept != "" || back != "a note" || free(filepath.Join(d.root, "copy.png")) {
		t.Errorf("undone: %q, %q", kept, back)
	}
	mustTurn(t, undo.Redo, api.StepDone)
	if kept, gone := notes(); kept != "a note" || gone != "" || !free(filepath.Join(d.root, "copy.png")) {
		t.Errorf("done again: %q, %q", kept, gone)
	}
}

// The query keeps a kind, the groups with a copy whose name holds the find
// text, and those with a copy in a folder; it sorts within each kind.
func TestDuplicateGroupsFollowTheQuery(t *testing.T) {
	t.Parallel()
	d := newDupLibWith(t, chainFiles, chainHashes)
	list := func(q api.DuplicateQuery) [][]int64 {
		page, err := d.lib.DuplicateGroups(tctx, q, 0, 100)
		must(t, err)
		return conv.Map(page.Groups, groupIDs)
	}
	exact := d.ids("keep.png", "copy.png", "refused.png", "changed.png")
	slices.Sort(exact)
	if got := list(api.DuplicateQuery{Kind: api.DuplicatesExact}); len(got) != 1 || !slices.Equal(got[0], exact) {
		t.Errorf("the same file: %v", got)
	}
	if got := list(api.DuplicateQuery{Find: "CHAIN-B"}); len(got) != 1 || len(got[0]) != 3 {
		t.Errorf("found by a copy's name: %v", got)
	}
	if got := list(api.DuplicateQuery{Folder: filepath.Join(d.root, "elsewhere")}); len(got) != 0 {
		t.Errorf("another folder: %v", got)
	}
	if got := list(api.DuplicateQuery{Folder: d.root}); len(got) != 3 {
		t.Errorf("the library folder: %v", got)
	}
	near := list(api.DuplicateQuery{Kind: api.DuplicatesNear, Sort: api.DuplicateSortCopies, Desc: true})
	if len(near) != 2 || len(near[0]) != 3 || len(near[1]) != 2 {
		t.Errorf("the most copies first: %v", near)
	}
	byName := list(api.DuplicateQuery{Sort: api.DuplicateSortName})
	if len(byName) != 3 || !slices.Equal(byName[0], exact) || !slices.Contains(byName[1], int64(d.id["chain-a.jpg"])) {
		t.Errorf("the same file first, then by name: %v", byName)
	}
}

// Keep these on several copies keeps each of them in one step: one undo
// opens them all again (board 107, D7).
func TestKeepSeveralCopiesIsOneStep(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	must(t, d.lib.KeepCopies(d.ids("copy.png", "refused.png")))
	for _, name := range []string{"copy.png", "refused.png"} {
		if cp, ok := copyIn(t, d, name); !ok || !cp.Kept {
			t.Errorf("%s kept: %+v, %v", name, cp, ok)
		}
	}
	mustTurn(t, newUndo(d.core).Undo, api.StepUndone)
	for _, name := range []string{"copy.png", "refused.png"} {
		if cp, _ := copyIn(t, d, name); cp.Kept {
			t.Errorf("%s still kept after one undo", name)
		}
	}
	if err := d.lib.KeepCopies(d.ids("copy.png", "near-a.jpg")); reason(err) != api.ReasonNotInGroup {
		t.Errorf("copies of two groups: %v", err)
	}
}

// Not duplicates on several copies takes them out in one step; refused
// for the same file and for every copy of a group.
func TestNotDuplicatesOnSeveralCopies(t *testing.T) {
	t.Parallel()
	d := newDupLibWith(t, chainFiles, chainHashes)
	if err := d.lib.NotDuplicates(d.ids("chain-a.jpg", "chain-b.jpg", "chain-c.jpg")); reason(err) != api.ReasonEveryCopy {
		t.Errorf("every copy: %v", err)
	}
	if err := d.lib.NotDuplicates(d.ids("copy.png", "refused.png")); reason(err) != api.ReasonExactCopy {
		t.Errorf("the same file: %v", err)
	}
	must(t, d.lib.NotDuplicates(d.ids("chain-a.jpg", "chain-c.jpg")))
	if _, ok := copyIn(t, d, "chain-b.jpg"); ok {
		t.Error("the group is still offered")
	}
	mustTurn(t, newUndo(d.core).Undo, api.StepUndone)
	if b, _ := copyIn(t, d, "chain-b.jpg"); !b.AllPairs {
		t.Errorf("after one undo: %+v", b)
	}
}

// Keep only these keeps the picked, moves the open pairs of the mark that
// were not picked, leaves a copy kept before, and is one step of undo.
func TestKeepOnlyThesePicked(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	d.plat.BinDir = t.TempDir()
	if _, err := d.lib.KeepOnlyCopies(int64(d.id["keep.png"]), d.ids("keep.png", "copy.png")); reason(err) != api.ReasonDeleteOff {
		t.Fatalf("deleting off: %v", err)
	}
	allowDelete(t, d.core, true)
	must(t, d.lib.KeepCopy(int64(d.id["refused.png"])))
	res, err := d.lib.KeepOnlyCopies(int64(d.id["copy.png"]), d.ids("keep.png", "copy.png"))
	if err != nil || len(res.Files) != 1 || res.Files[0].ID != int64(d.id["changed.png"]) || !res.Files[0].Recycled {
		t.Fatalf("moved: %+v, %v", res, err)
	}
	if !free(filepath.Join(d.root, "changed.png")) || free(filepath.Join(d.root, "refused.png")) {
		t.Error("only the copy not picked nor kept goes")
	}
	mustTurn(t, newUndo(d.core).Undo, api.StepUndone)
	if free(filepath.Join(d.root, "changed.png")) {
		t.Error("the copy is not back after one undo")
	}
	if cp, _ := copyIn(t, d, "copy.png"); cp.Kept || !slices.Contains(cp.Pairs, int64(d.id["keep.png"])) {
		t.Errorf("the picked are open again: %+v", cp)
	}
}

// Keep the suggested copy in all exact groups (board 173): the totals
// first, refused while deleting is off, the copies marked Keep and the near
// groups left, a find narrowing it, and one undo bringing every copy back.
func TestKeepSuggestedInAllExactGroups(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	d.plat.BinDir = t.TempDir()
	must(t, d.lib.SetNote(int64(d.id["keep.png"]), "the one"))
	must(t, d.lib.KeepCopy(int64(d.id["refused.png"])))
	plan, err := d.lib.ExactBulk(tctx, api.DuplicateQuery{Kind: api.DuplicatesNear})
	if err != nil || plan != (api.DuplicateBulk{Groups: 1, Copies: 2, Bytes: 8, Left: 1}) {
		t.Fatalf("plan: %+v, %v", plan, err)
	}
	if none, _ := d.lib.ExactBulk(tctx, api.DuplicateQuery{Find: "near"}); none.Groups != 0 {
		t.Errorf("a find that keeps no exact group: %+v", none)
	}
	if _, err := d.lib.KeepSuggestedInExact(api.DuplicateQuery{}); reason(err) != api.ReasonDeleteOff {
		t.Fatalf("deleting off: %v", err)
	}
	allowDelete(t, d.core, true)
	res, err := d.lib.KeepSuggestedInExact(api.DuplicateQuery{})
	if err != nil || res != (api.DuplicateBulkResult{Groups: 1, Recycled: 2, Bytes: 8}) {
		t.Fatalf("done: %+v, %v", res, err)
	}
	for name, gone := range map[string]bool{
		"copy.png": true, "changed.png": true, "keep.png": false, "refused.png": false, "near-a.jpg": false, "near-b.jpg": false,
	} {
		if free(filepath.Join(d.root, name)) != gone {
			t.Errorf("%s gone: %v", name, !gone)
		}
	}
	mustTurn(t, newUndo(d.core).Undo, api.StepUndone)
	if free(filepath.Join(d.root, "copy.png")) || free(filepath.Join(d.root, "changed.png")) {
		t.Error("the copies are not back after one undo")
	}
}
