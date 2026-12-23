package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/undo"
	"reflib/internal/conv"
	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// The "done when" of phase 3b's undo (ADR 0046 §3): a tagging of 500 files
// (the merge rig's, 200 under -short) through the review is one step, and
// undoing it and doing it again gives back every row of the tags as it
// was, value for value, on SQLite.
func TestUndoOfATaggingOf500FilesDoneWhen(t *testing.T) {
	t.Parallel()
	r := newMergeRig(t)
	r.run(t)
	var all []int64
	for g := range 10 {
		all = append(all, conv.Plain(r.files[g])...)
	}
	before := tableRows(t, r.path, "file_tags")
	if _, err := r.review.Confirm(all, int64(r.tags["portrait"])); err != nil {
		t.Fatal(err)
	}
	after := tableRows(t, r.path, "file_tags")
	if reflect.DeepEqual(before, after) {
		t.Fatal("the confirm changed no row")
	}
	undo := newUndo(r.core)
	hist, err := undo.History(10)
	if err != nil || len(hist.Steps) != 1 || hist.Undo.Action != "review.confirm" || hist.Undo.Files != doneFiles() ||
		hist.Undo.Args["tag"] != "portrait" || hist.Redo.ID != 0 {
		t.Fatalf("the history after a confirm of %d files: %+v, %v", len(all), hist, err)
	}
	res, err := undo.Undo()
	if err != nil || res.State != api.StepUndone || res.Reason != "" || res.Done != doneFiles() {
		t.Fatalf("undo: %+v, %v", res, err)
	}
	if got := tableRows(t, r.path, "file_tags"); !reflect.DeepEqual(got, before) {
		t.Errorf("undone, %d rows differ from before the confirm", differing(got, before))
	}
	res, err = undo.Redo()
	if err != nil || res.State != api.StepDone || res.Done != doneFiles() {
		t.Fatalf("redo: %+v, %v", res, err)
	}
	if got := tableRows(t, r.path, "file_tags"); !reflect.DeepEqual(got, after) {
		t.Errorf("done again, %d rows differ from after the confirm", differing(got, after))
	}
}

// tableRows is every row of a table of the library at path, each value as
// SQLite gives it, in the order of its key.
func tableRows(t *testing.T, path, table string) [][]any {
	t.Helper()
	db, err := sqlitedb.ConnectReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.Query("SELECT * FROM " + table + " ORDER BY 1, 2") // a constant table name of the test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out [][]any
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		out = append(out, vals)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// differing counts the rows two dumps do not share by position.
func differing(a, b [][]any) int {
	n := max(len(a), len(b)) - min(len(a), len(b))
	for i := range min(len(a), len(b)) {
		if !reflect.DeepEqual(a[i], b[i]) {
			n++
		}
	}
	return n
}

// TestUndoRefusesAStepChangedSince: a tag taken off by hand after a
// confirm makes the confirm's undo blocked, and nothing changes.
func TestUndoRefusesAStepChangedSince(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	made, err := tags.AddNew([]int64{o.rows[0].ID}, "sky")
	if err != nil {
		t.Fatal(err)
	}
	// Outside the log: no step, as the scan or the merge would write.
	if err := core.Lib.TakeOff(tctx, 0, []c.FileID{c.FileID(o.rows[0].ID)}, c.TagID(made.ID)); err != nil {
		t.Fatal(err)
	}
	undo := newUndo(core)
	res, err := undo.Undo()
	if err != nil || res.State != api.StepBlocked || res.Reason != api.UndoChanged {
		t.Fatalf("the undo of a changed step: %+v, %v", res, err)
	}
	if res, err := undo.Undo(); err != nil || res.Reason != api.UndoNothing {
		t.Errorf("a blocked step is passed over: %+v, %v", res, err)
	}
	if hist, _ := undo.History(5); len(hist.Steps) != 1 || hist.Steps[0].Reason != api.UndoChanged {
		t.Errorf("the history: %+v", hist.Steps)
	}
}

func TestUndoARenameAndANewFolder(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	ops, undo := browse.NewFileOpsService(core.Browser), newUndo(core)
	a := o.rows[0]
	if _, err := ops.Rename(a.ID, "z.png"); err != nil {
		t.Fatal(err)
	}
	if _, err := ops.NewFolder(o.loc.Dir.ID, "fresh"); err != nil {
		t.Fatal(err)
	}
	mustTurn(t, undo.Undo, api.StepUndone)
	if !free(filepath.Join(root, "fresh")) {
		t.Error("the new folder is still there")
	}
	mustTurn(t, undo.Undo, api.StepUndone)
	if _, path, err := fileAndPath(core, c.FileID(a.ID)); err != nil || path != filepath.Join(root, "a.png") {
		t.Errorf("after the undo of the rename the row is at %s, %v", path, err)
	}
	mustTurn(t, undo.Redo, api.StepDone)
	if free(filepath.Join(root, "z.png")) {
		t.Error("the rename was not done again")
	}
	mustTurn(t, undo.Redo, api.StepDone)
	if free(filepath.Join(root, "fresh")) {
		t.Error("the new folder was not made again")
	}
}

func TestUndoLeavesAFileWhoseNameWasTaken(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	if _, err := browse.NewFileOpsService(core.Browser).Rename(o.rows[0].ID, "z.png"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.png"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := newUndo(core).Undo()
	if err != nil || res.Reason != api.UndoFilesLeft || len(res.Left) != 1 || res.Left[0].Reason != api.UndoFileTaken ||
		res.State != api.StepDone {
		t.Errorf("undo onto a taken name: %+v, %v", res, err)
	}
}

func TestUndoADeleteTakesTheFileOutOfTheBin(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, plat, root := newCore(t)
	plat.BinDir = t.TempDir()
	o := openRoot(t, core, root)
	allowDelete(t, core, true)
	b := o.rows[1] // b.tif
	if res, err := o.lib.Delete([]int64{b.ID}); err != nil || len(res.Recycled) != 1 {
		t.Fatalf("delete: %+v, %v", res, err)
	}
	path := filepath.Join(root, "b.tif")
	if !free(path) {
		t.Fatal("the fake bin left the file")
	}
	undo := newUndo(core)
	mustTurn(t, undo.Undo, api.StepUndone)
	rows, err := core.Lib.Files(ctx, []c.FileID{c.FileID(b.ID)})
	if free(path) || err != nil || len(rows) != 1 || !rows[0].DeletedAt.IsZero() {
		t.Errorf("restored: on disk %v, the row %+v, %v", !free(path), rows, err)
	}
	mustTurn(t, undo.Redo, api.StepDone)
	if !free(path) {
		t.Error("deleted again, the file is still there")
	}
	allowDelete(t, core, false)
	mustTurn(t, undo.Undo, api.StepUndone)
	if res, err := undo.Redo(); err != nil || res.Reason != api.UndoDeleteOff {
		t.Errorf("deleting again with the switch off: %+v, %v", res, err)
	}
}

func TestUndoACopyAndAMove(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	r.plat.BinDir = t.TempDir()
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	undo := newUndo(r.core)
	id, err := r.ops.Copy([]int64{r.o.rows[0].ID}, nil, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	wait(id, "done")
	copied := filepath.Join(r.root, "sub", "a.png")
	if res, err := undo.Undo(); err != nil || res.Reason != api.UndoDeleteOff {
		t.Fatalf("undoing a copy with deleting off: %+v, %v", res, err)
	}
	allowDelete(t, r.core, true)
	mustTurn(t, undo.Undo, api.StepUndone)
	if !free(copied) || len(r.plat.Trashed) != 1 {
		t.Errorf("the copy went to the bin: %v, bin %v", free(copied), r.plat.Trashed)
	}
	if id, err = r.ops.Move([]int64{r.o.rows[1].ID}, nil, sub.ID); err != nil {
		t.Fatal(err)
	}
	wait(id, "done")
	res := mustTurn(t, undo.Undo, api.StepUndone)
	wait(res.Transfer, "done")
	if free(filepath.Join(r.root, "b.tif")) {
		t.Error("the move was not undone")
	}
	if hist, _ := undo.History(5); hist.Redo.Action != "file.move" {
		t.Errorf("redo offers %+v; a new step ended the copy's redo", hist.Redo)
	}
}

// mustTurn undoes or does again and checks the step's state after.
func mustTurn(t *testing.T, turn func() (api.UndoResult, error), want string) api.UndoResult {
	t.Helper()
	res, err := turn()
	if err != nil || res.State != want || res.Reason != "" {
		t.Fatalf("got %+v, %v; want %s", res, err, want)
	}
	return res
}

func TestAViewAndACollectionAreSteps(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	ev := &events{}
	core.UseEvents(ev.Add)
	t.Cleanup(core.TagsChanged.Close)
	cols, views, undo := browse.NewCollectionService(core.Browser), browse.NewViewService(core.Browser), newUndo(core)
	in, err := cols.ToggleFavourites([]int64{o.rows[0].ID})
	if err != nil || !in {
		t.Fatalf("favourite: %v, %v", in, err)
	}
	below := api.ViewInput{Name: "Sky", Query: api.SavedQuery{Text: "tag:sky", Scope: api.ScopeBelow}, Dir: o.loc.Dir.ID}
	if _, err := views.Save(below); reason(err) != api.ReasonViewNotLibrary {
		t.Errorf("a folder outside the library: %v", err)
	}
	if _, err := views.Save(api.ViewInput{Name: "Sky", Query: api.SavedQuery{Text: "tag:sky", Scope: api.ScopeLibrary}}); err != nil {
		t.Fatal(err)
	}
	if _, err := views.Save(api.ViewInput{Name: "sky", Query: api.SavedQuery{Scope: api.ScopeLibrary}}); reason(err) != api.ReasonViewTaken {
		t.Errorf("a name taken in another case: %v", err)
	}
	mustTurn(t, undo.Undo, api.StepUndone)
	if got, _ := views.Views(); len(got) != 0 {
		t.Errorf("the view stayed: %+v", got)
	}
	mustTurn(t, undo.Undo, api.StepUndone)
	if got, _ := cols.Collections(); got[0].Builtin != api.BuiltinFavourites || got[0].Files != 0 {
		t.Errorf("favourites after the undo: %+v", got)
	}
	if ev.Count(api.EvUndoChanged) == 0 || ev.Count(api.EvViewsChanged) == 0 || ev.Count(api.EvCollectionsChanged) == 0 {
		t.Errorf("events: %v", ev.Names())
	}
}

// A step of files waits for the transfer of the one undone before it, so
// "Undo to here" across a move finds the file back where the older step
// left it, and so does a second Ctrl+Z pressed at once.
func TestUndoAcrossAMoveWaitsForTheFileToBeBack(t *testing.T) {
	t.Parallel()
	for name, turn := range map[string]func(u *undo.UndoService, here int64) error{
		"to here": func(u *undo.UndoService, here int64) error {
			got, err := u.UndoTo(here)
			if err == nil && (len(got) != 2 || got[1].Reason != "") {
				err = fmt.Errorf("undone %+v", got)
			}
			return err
		},
		"twice at once": func(u *undo.UndoService, _ int64) error {
			_, first := u.Undo()
			res, err := u.Undo()
			if err == nil && res.Reason != "" {
				err = fmt.Errorf("the second: %+v", res)
			}
			return errors.Join(first, err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, wait := newTransferRig(t)
			sub := r.dir(t, filepath.Join(r.root, "sub"))
			a := r.o.rows[0] // a.png
			_, err := r.ops.Rename(a.ID, "z.png")
			must(t, err)
			id, err := r.ops.Move([]int64{a.ID}, nil, sub.ID)
			must(t, err)
			wait(id, "done")
			u := newUndo(r.core)
			hist, err := u.History(5)
			must(t, err)
			must(t, turn(u, hist.Steps[1].ID))
			if free(filepath.Join(r.root, "a.png")) || !free(filepath.Join(r.root, "z.png")) || !free(filepath.Join(sub.Path, "z.png")) {
				t.Error("the file is not back at its first name")
			}
		})
	}
}
