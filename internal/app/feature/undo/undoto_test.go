package undo

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// lineRig is the undo over a library with one file in it, whose steps a
// test makes one after the other: notes on the file, and new folders.
type lineRig struct {
	*Undoing
	svc  *UndoService
	root string
	file c.FileID
}

func newLineRig(t *testing.T) *lineRig {
	t.Helper()
	u, _, root := newUndoing(t)
	_, err := u.Scan.ScanDir(tctx, root)
	must(t, err)
	at, err := u.Lib.FilesAt(tctx, []string{filepath.Join(root, "a.png")})
	must(t, err)
	if len(at) != 1 {
		t.Fatalf("a.png is not listed: %+v", at)
	}
	return &lineRig{Undoing: u, svc: NewUndoService(u), root: root, file: at[0].ID}
}

// noted writes the file's note as a step of its own.
func (r *lineRig) noted(t *testing.T, note string) c.StepID {
	t.Helper()
	step, err := r.Lib.NewStep(tctx, c.StepInfo{Action: "file.note", Files: 1})
	must(t, err)
	must(t, r.Lib.SetNote(tctx, step, r.file, note))
	return step
}

// folder makes a new folder below the root as a step of its own.
func (r *lineRig) folder(t *testing.T, name string) c.StepID {
	t.Helper()
	path := filepath.Join(r.root, name)
	must(t, os.Mkdir(path, 0o755))
	step, err := r.Lib.NewStep(tctx, c.StepInfo{Action: "file.newFolder"})
	must(t, err)
	must(t, r.Lib.AddPaths(tctx, step, []c.PathChange{{Kind: c.PathDir, After: path}}))
	return step
}

// note is the file's note now.
func (r *lineRig) note(t *testing.T) string {
	t.Helper()
	files, err := r.Lib.Files(tctx, []c.FileID{r.file})
	must(t, err)
	return files[0].Note
}

// states are the states of the steps, newest first.
func (r *lineRig) states(t *testing.T) []c.StepState {
	t.Helper()
	steps, err := r.Lib.Steps(tctx, c.UndoKeep)
	must(t, err)
	return conv.Map(steps, func(st c.Step) c.StepState { return st.State })
}

// turned are the steps the results are of, in their order.
func turned(results []api.UndoResult) []c.StepID {
	return conv.Map(results, func(r api.UndoResult) c.StepID { return c.StepID(r.Step.ID) })
}

// "Undo to here" (ADR 0046 §3) undoes every step after the one asked for,
// newest first, and that step itself; one that cannot be undone is passed
// over, and the steps before stay done. Redo goes forward from there.
func TestUndoToHereUndoesEveryStepDownToItNewestFirst(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	r.noted(t, "first")
	here := r.noted(t, "second")
	made := r.folder(t, "fresh")
	_, err := r.Lib.NewStep(tctx, c.StepInfo{Action: "library.removeMissing", NotUndoable: api.UndoRemoved})
	must(t, err)
	last := r.noted(t, "third")

	got, err := r.svc.UndoTo(int64(here))
	must(t, err)
	if want := []c.StepID{last, made, here}; !slices.Equal(turned(got), want) {
		t.Fatalf("undone %v, want %v", turned(got), want)
	}
	for _, res := range got {
		if res.State != api.StepUndone || res.Reason != "" || res.Left == nil {
			t.Errorf("step %d: %+v", res.Step.ID, res)
		}
	}
	if note := r.note(t); note != "first" || !apptest.Free(filepath.Join(r.root, "fresh")) {
		t.Errorf("the note is %q, the folder gone: %v", note, apptest.Free(filepath.Join(r.root, "fresh")))
	}
	want := []c.StepState{c.StepUndone, c.StepDone, c.StepUndone, c.StepUndone, c.StepDone}
	if states := r.states(t); !slices.Equal(states, want) {
		t.Errorf("the steps are %v, want %v", states, want)
	}
	if res, err := r.svc.Redo(); err != nil || c.StepID(res.Step.ID) != here || r.note(t) != "second" {
		t.Errorf("redo took step %d, %v; want %d, the oldest undone", res.Step.ID, err, here)
	}
}

// It stops at the first step refused, whose result says why: the steps
// newer than it stay undone, it and the older ones are as they were.
func TestUndoToHereStopsAtTheFirstStepRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		middle func(t *testing.T, r *lineRig) c.StepID
		reason string
		state  c.StepState
	}{
		{"a folder no longer empty", func(t *testing.T, r *lineRig) c.StepID {
			step := r.folder(t, "fresh")
			must(t, os.WriteFile(filepath.Join(r.root, "fresh", "theirs.txt"), []byte("x"), 0o644))
			return step
		}, api.UndoFilesLeft, c.StepDone},
		{"a row changed outside the log", func(t *testing.T, r *lineRig) c.StepID {
			step, err := r.Lib.NewStep(tctx, c.StepInfo{Action: "collection.new"})
			must(t, err)
			made, err := r.Lib.CreateCollection(tctx, step, "Armor")
			must(t, err)
			must(t, r.Lib.RenameCollection(tctx, 0, made.ID, "Armour"))
			return step
		}, api.UndoChanged, c.StepBlocked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newLineRig(t)
			here := r.noted(t, "first")
			middle := tc.middle(t, r)
			last := r.noted(t, "second")

			got, err := r.svc.UndoTo(int64(here))
			must(t, err)
			if !slices.Equal(turned(got), []c.StepID{last, middle}) || got[0].Reason != "" || got[1].Reason != tc.reason {
				t.Fatalf("results %+v; want step %d undone and %d refused as %s", got, last, middle, tc.reason)
			}
			if states := r.states(t); !slices.Equal(states, []c.StepState{c.StepUndone, tc.state, c.StepDone}) {
				t.Errorf("the steps are %v", states)
			}
			if note := r.note(t); note != "first" {
				t.Errorf("the note is %q: the step asked for was undone past a refused one", note)
			}
		})
	}
}

// Nothing is undone out of order: a step undone already, and one the log
// no longer has, are refused with every step as it was.
func TestUndoToAStepThatIsNotDoneChangesNothing(t *testing.T) {
	t.Parallel()
	r := newLineRig(t)
	r.noted(t, "first")
	undone := r.noted(t, "second")
	if _, err := r.svc.Undo(); err != nil {
		t.Fatal(err)
	}
	got, err := r.svc.UndoTo(int64(undone))
	must(t, err)
	if len(got) != 1 || got[0].Reason != api.UndoNotInOrder || got[0].State != api.StepUndone || c.StepID(got[0].Step.ID) != undone || got[0].Left == nil {
		t.Errorf("a step undone already: %+v", got)
	}
	if got, err := r.svc.UndoTo(9999); apptest.Reason(err) != api.ReasonStepUnknown || len(got) != 0 {
		t.Errorf("a step the log has not: %+v, %v", got, err)
	}
	if note, states := r.note(t), r.states(t); note != "first" || !slices.Equal(states, []c.StepState{c.StepUndone, c.StepDone}) {
		t.Errorf("the note is %q and the steps %v", note, states)
	}
}
