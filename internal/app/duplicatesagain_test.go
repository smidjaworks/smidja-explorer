package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// twoExact is a dupLib with a second exact group, two-keep.png and
// two-copy.png, where the suggested copies are the two named keep and only
// copy.png of the first group is open; deleting is on.
func twoExact(t *testing.T) *dupLib {
	t.Helper()
	d := newDupLibWith(t, map[string]string{"two-keep.png": "a pair", "two-copy.png": "a pair"}, nil)
	d.plat.BinDir = t.TempDir()
	allowDelete(t, d.core, true)
	must(t, d.lib.SetNote(int64(d.id["keep.png"]), "the one"))
	must(t, d.lib.SetNote(int64(d.id["two-keep.png"]), "the one"))
	must(t, d.lib.KeepCopies(d.ids("refused.png", "changed.png")))
	return d
}

// leftKept checks the one file a redo left, for its kept copy.
func leftKept(t *testing.T, d *dupLib, res api.UndoResult, name string) {
	t.Helper()
	path := filepath.Join(d.root, name)
	if len(res.Left) != 1 || res.Left[0] != (api.UndoLeft{Path: path, Reason: api.UndoKeptChanged}) || free(path) {
		t.Errorf("left %+v, %s gone: %v", res.Left, name, free(path))
	}
}

// A copy undone does not go again when the one kept is gone, changed, or
// listed again with other bytes: it may be the last good one (ADR 0043).
func TestRedoLeavesACopyWhoseKeptOneIsNotThere(t *testing.T) {
	t.Parallel()
	change := func(path string) error { return os.WriteFile(path, []byte("cut sh"), 0o644) }
	for how, spoil := range map[string]func(d *dupLib, path string) error{
		"gone":    func(_ *dupLib, path string) error { return os.Rename(path, path+".away") },
		"changed": func(_ *dupLib, path string) error { return change(path) },
		"listed again": func(d *dupLib, path string) error {
			if err := change(path); err != nil {
				return err
			}
			_, err := d.core.Scan.ScanDir(tctx, d.root)
			return err
		},
	} {
		d := twoExact(t)
		_, err := d.lib.RemoveDuplicates(int64(d.id["keep.png"]), d.ids("copy.png"))
		must(t, err)
		undo := newUndo(d.core)
		mustTurn(t, undo.Undo, api.StepUndone)
		must(t, spoil(d, filepath.Join(d.root, "keep.png")))
		res, err := undo.Redo()
		if err != nil || res.Done != 0 || res.Reason != api.UndoFilesLeft || res.State != api.StepUndone {
			t.Errorf("%s: %+v, %v", how, res, err)
		}
		leftKept(t, d, res, "copy.png")
	}
}

// In every group at once each copy is held to its own kept one.
func TestRedoOfEveryGroupLooksAtEachKeptCopy(t *testing.T) {
	t.Parallel()
	d := twoExact(t)
	done, err := d.lib.KeepSuggestedInExact(api.DuplicateQuery{})
	if err != nil || done.Recycled != 2 {
		t.Fatalf("done: %+v, %v", done, err)
	}
	undo := newUndo(d.core)
	mustTurn(t, undo.Undo, api.StepUndone)
	must(t, os.Rename(filepath.Join(d.root, "keep.png"), filepath.Join(d.root, "keep.away")))
	res := mustTurn(t, undo.Redo, api.StepDone)
	leftKept(t, d, res, "copy.png")
	if res.Done != 1 || !free(filepath.Join(d.root, "two-copy.png")) {
		t.Errorf("the group with its kept copy: %+v", res)
	}
}

// withoutKept records paths as before each named its kept copy.
type withoutKept struct{ c.Library }

func (l withoutKept) AddPaths(ctx context.Context, step c.StepID, changes []c.PathChange) error {
	return l.Library.AddPaths(ctx, step, conv.Map(changes, func(p c.PathChange) c.PathChange {
		p.Kept = 0
		return p
	}))
}

// A step recorded before each path named its kept copy: one kept copy for
// all is in its arguments; that of every group at once is not known, so no
// copy of it goes again.
func TestRedoOfAnOlderRemovalGoesOnlyWithAKnownKeptCopy(t *testing.T) {
	t.Parallel()
	d := twoExact(t)
	d.core.Lib = withoutKept{d.core.Lib}
	undo := newUndo(d.core)
	_, err := d.lib.RemoveDuplicates(int64(d.id["two-keep.png"]), d.ids("two-copy.png"))
	must(t, err)
	mustTurn(t, undo.Undo, api.StepUndone)
	if res := mustTurn(t, undo.Redo, api.StepDone); res.Done != 1 || !free(filepath.Join(d.root, "two-copy.png")) {
		t.Errorf("one kept copy: %+v", res)
	}
	_, err = d.lib.KeepSuggestedInExact(api.DuplicateQuery{})
	must(t, err)
	mustTurn(t, undo.Undo, api.StepUndone)
	res, err := undo.Redo()
	must(t, err)
	leftKept(t, d, res, "copy.png")
}

// "Not a duplicate" on a copy that has a twin of the same bytes answers for
// its other pairs alone; one with twins only is refused.
func TestNotADuplicateLeavesTheSameBytesAPair(t *testing.T) {
	t.Parallel()
	d := newDupLibWith(t, map[string]string{"near-a2.jpg": "near one"}, map[string]uint64{"near-a2.jpg": nearA})
	must(t, d.lib.NotADuplicate(int64(d.id["near-a.jpg"])))
	answers, err := d.core.Lib.DuplicateAnswers(tctx)
	must(t, err)
	if len(answers) != 1 || answers[c.PairOf(d.id["near-a.jpg"], d.id["near-b.jpg"])] != c.AnswerNotSame {
		t.Errorf("the answers: %v", answers)
	}
	must(t, d.lib.NotADuplicate(int64(d.id["near-b.jpg"])))
	if _, ok := copyIn(t, d, "near-b.jpg"); ok {
		t.Error("the near one is still offered")
	}
	if err := d.lib.NotADuplicate(int64(d.id["near-a.jpg"])); reason(err) != api.ReasonExactCopy {
		t.Errorf("the same bytes: %v", err)
	}
}
