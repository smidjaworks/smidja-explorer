package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// No copy goes to the recycle bin unless the one kept is on disk as its row
// says: the row may be behind the disk, and the copies may be the last good
// ones.
func TestNoCopyGoesWhenTheKeptOneIsGoneOrChanged(t *testing.T) {
	t.Parallel()
	spoils := map[string]func(path string) error{
		"gone":    func(path string) error { return os.Rename(path, path+".away") },
		"changed": func(path string) error { return os.WriteFile(path, []byte("cut sh"), 0o644) },
	}
	for how, spoil := range spoils {
		d := newDupLib(t)
		d.plat.BinDir = t.TempDir()
		allowDelete(t, d.core, true)
		must(t, d.lib.SetNote(int64(d.id["keep.png"]), "the one"))
		must(t, spoil(filepath.Join(d.root, "keep.png")))
		keep := int64(d.id["keep.png"])
		if _, err := d.lib.RemoveDuplicates(keep, d.ids("copy.png", "refused.png")); reason(err) != api.ReasonKeptChanged {
			t.Errorf("%s, copies removed: %v", how, err)
		}
		if _, err := d.lib.KeepOnlyCopies(keep, []int64{keep}); reason(err) != api.ReasonKeptChanged {
			t.Errorf("%s, keep only this: %v", how, err)
		}
		if cp, ok := copyIn(t, d, "keep.png"); !ok || cp.Kept {
			t.Errorf("%s: the refused calls answered for the copy: %+v, %v", how, cp, ok)
		}
		res, err := d.lib.KeepSuggestedInExact(api.DuplicateQuery{})
		if err != nil || res.Recycled != 0 || res.Groups != 0 {
			t.Errorf("%s, every group: %+v, %v", how, res, err)
		}
		if len(d.plat.Trashed) != 0 {
			t.Errorf("%s: the bin got %v", how, d.plat.Trashed)
		}
	}
}

// duringRemoval calls after once each copy's row is marked deleted, before
// the row is folded.
type duringRemoval struct {
	c.Library
	folding func(step c.StepID) error
}

func (l duringRemoval) MergeDuplicate(ctx context.Context, step c.StepID, removed, kept c.FileID) error {
	if err := l.folding(step); err != nil {
		return err
	}
	return l.Library.MergeDuplicate(ctx, step, removed, kept)
}

// The copy kept is looked at again before each copy that goes.
func TestARemovalStopsWhenTheKeptCopyChanges(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	d.plat.BinDir = t.TempDir()
	allowDelete(t, d.core, true)
	d.core.Lib = duringRemoval{d.core.Lib, func(c.StepID) error {
		return os.WriteFile(filepath.Join(d.root, "keep.png"), []byte("cut sh"), 0o644)
	}}
	res, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png", "refused.png"))
	must(t, err)
	if len(res.Files) != 2 || !res.Files[0].Recycled || res.Files[1].Recycled || res.Files[1].Reason != api.ReasonKeptChanged {
		t.Errorf("results %+v", res.Files)
	}
	if free(filepath.Join(d.root, "refused.png")) {
		t.Error("a copy went after the kept one changed")
	}
}

// The path of each copy is in the step before its row is folded, so a
// removal that ends there, as when the app is stopped, can be undone.
func TestEachCopysPathIsKeptForUndoAtOnce(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	d.plat.BinDir = t.TempDir()
	allowDelete(t, d.core, true)
	stored := d.core.Lib
	var kept []int
	d.core.Lib = duringRemoval{stored, func(step c.StepID) error {
		paths, err := stored.StepPaths(tctx, step)
		kept = append(kept, len(paths))
		return errors.Join(err, errors.New("the app ends here"))
	}}
	res, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png", "refused.png"))
	must(t, err)
	if len(res.Files) != 2 || res.Files[0].Reason != api.ReasonFoldFailed {
		t.Fatalf("results %+v", res.Files)
	}
	if len(kept) != 2 || kept[0] != 1 || kept[1] != 2 {
		t.Errorf("paths in the step at each copy: %v", kept)
	}
	d.core.Lib = stored
	mustTurn(t, newUndo(d.core).Undo, api.StepUndone)
	if free(filepath.Join(d.root, "copy.png")) || free(filepath.Join(d.root, "refused.png")) {
		t.Error("the copies are not back after the undo")
	}
}

// A removal ends between two copies once the app closes, and the app's
// end waits for the copy under way.
func TestARemovalEndsWhenTheAppCloses(t *testing.T) {
	t.Parallel()
	d := newDupLib(t)
	d.plat.BinDir = t.TempDir()
	allowDelete(t, d.core, true)
	d.core.Lib = duringRemoval{d.core.Lib, func(c.StepID) error {
		d.core.Life.Halt()
		return nil
	}}
	res, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png", "refused.png", "changed.png"))
	must(t, err)
	if len(res.Files) != 3 || !res.Files[0].Recycled || res.Files[1].Recycled || res.Files[2].Recycled {
		t.Errorf("results %+v", res.Files)
	}
	if len(d.plat.Trashed) != 1 {
		t.Errorf("the bin got %v", d.plat.Trashed)
	}
}
