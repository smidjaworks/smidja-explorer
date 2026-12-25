package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// What follows a file or a folder the app renamed or moved, and its undo.

// newFollowRig is a transfer rig whose root is a library folder, with the
// empty folders other and outer/deep beside sub, and outer/deep/d.png.
func newFollowRig(t *testing.T) (*transferRig, func(id int64, phase string) api.Transfer) {
	t.Helper()
	r, wait := newTransferRig(t)
	must(t, os.MkdirAll(r.at("outer/deep"), 0o755))
	must(t, os.MkdirAll(r.at("other"), 0o755))
	must(t, os.WriteFile(r.at("outer/deep/d.png"), []byte("d"), 0o600))
	must(t, r.core.Lib.SetLibrary(tctx, c.DirID(r.o.loc.Dir.ID), true))
	for _, d := range []string{"", "sub", "outer", "outer/deep"} {
		_, err := r.core.Scan.ScanDir(tctx, r.at(d))
		must(t, err)
	}
	return r, wait
}

func (r *transferRig) at(rel string) string { return filepath.Join(r.root, filepath.FromSlash(rel)) }

// follows is one way a folder goes elsewhere in the app.
type follows struct {
	name   string
	rule   string // the folder with a rule
	after  string // where it is after
	goes   func(t *testing.T, r *transferRig, wait func(int64, string) api.Transfer)
	source bool // the undo of a move file by file leaves the emptied folder there, and its rule
}

// allFollows are a rename, one of a folder above, and a move on one drive
// and to another.
func allFollows() []follows {
	move := func(t *testing.T, r *transferRig, wait func(int64, string) api.Transfer) {
		t.Helper()
		id, err := r.ops.Move(nil, []int64{r.dir(t, r.at("sub")).ID}, r.dir(t, r.at("other")).ID)
		must(t, err)
		if tr := wait(id, "done"); len(tr.Failed) != 0 {
			t.Fatalf("the move: %+v", tr)
		}
	}
	rename := func(dir, name string) func(*testing.T, *transferRig, func(int64, string) api.Transfer) {
		return func(t *testing.T, r *transferRig, _ func(int64, string) api.Transfer) {
			t.Helper()
			_, err := r.ops.RenameDir(r.dir(t, r.at(dir)).ID, name)
			must(t, err)
		}
	}
	return []follows{
		{name: "renamed", rule: "sub", after: "kept", goes: rename("sub", "kept")},
		{name: "a folder above renamed", rule: "outer/deep", after: "outside/deep", goes: rename("outer", "outside")},
		{name: "moved on one drive", rule: "sub", after: "other/sub", goes: move},
		{
			name: "moved to another drive", rule: "sub", after: "other/sub", source: true,
			goes: func(t *testing.T, r *transferRig, wait func(int64, string) api.Transfer) {
				t.Helper()
				r.plat.FailCopy = map[string]error{"sub": c.ErrOtherDrive}
				move(t, r, wait)
			},
		},
	}
}

// followsAndBack makes each move and its undo, and checks the list the rule
// is in after both.
func followsAndBack(t *testing.T, set func(t *testing.T, r *transferRig, path string), list func(t *testing.T, r *transferRig) []string) {
	t.Helper()
	for _, tc := range allFollows() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r, wait := newFollowRig(t)
			set(t, r, r.at(tc.rule))
			tc.goes(t, r, wait)
			if got := list(t, r); !slices.Equal(got, []string{r.at(tc.after)}) {
				t.Fatalf("after it the list is %v, want %s", got, r.at(tc.after))
			}
			res := mustTurn(t, newUndo(r.core).Undo, api.StepUndone)
			if res.Transfer != 0 {
				wait(res.Transfer, "done")
			}
			want := []string{r.at(tc.rule)}
			if tc.source {
				want = []string{r.at(tc.after), r.at(tc.rule)}
			}
			if got := list(t, r); !slices.Equal(got, want) {
				t.Errorf("undone, the list is %v, want %v", got, want)
			}
		})
	}
}

// A never-send rule holds for its folder wherever the app takes it: no file
// in it is ever sent for having been moved.
func TestNeverSendFollowsItsFolder(t *testing.T) {
	t.Parallel()
	followsAndBack(t, func(t *testing.T, r *transferRig, path string) {
		t.Helper()
		must(t, NewPrivacyService(r.core).AddNeverSendFolder(path))
	}, func(t *testing.T, r *transferRig) []string {
		t.Helper()
		rules, err := r.core.neverSendRules(tctx)
		must(t, err)
		return rules.Folders
	})
}

// A folder left out of the library stays left out where the app takes it,
// for the scanner as in the settings.
func TestALeftOutFolderStaysLeftOut(t *testing.T) {
	t.Parallel()
	followsAndBack(t, func(t *testing.T, r *transferRig, path string) {
		t.Helper()
		must(t, r.core.StoreRules(tctx, index.Rules{Dirs: []string{path}}))
		d := r.dir(t, path)
		must(t, r.core.Lib.SetExcluded(tctx, c.DirID(d.ID), c.ExcludedBySetting))
	}, func(t *testing.T, r *transferRig) []string {
		t.Helper()
		rules, err := r.core.Rules(tctx)
		must(t, err)
		if held := r.core.Scan.Rules().Dirs; !slices.Equal(held, rules.Dirs) {
			t.Errorf("the scanner has %v, the settings %v", held, rules.Dirs)
		}
		return rules.Dirs
	})
}

// Merged into a folder that was there, the never-send rule holds for that
// one; it is not left out of the library for it.
func TestRulesOfAMergedFolder(t *testing.T) {
	t.Parallel()
	r, wait := newFollowRig(t)
	must(t, os.MkdirAll(r.at("other/sub"), 0o755))
	must(t, NewPrivacyService(r.core).AddNeverSendFolder(r.at("sub")))
	must(t, r.core.StoreRules(tctx, index.Rules{Dirs: []string{r.at("sub")}}))
	id, err := r.ops.Move(nil, []int64{r.dir(t, r.at("sub")).ID}, r.dir(t, r.at("other")).ID)
	must(t, err)
	wait(id, "done")
	never, err := r.core.neverSendRules(tctx)
	must(t, err)
	if !slices.Equal(never.Folders, []string{r.at("other/sub")}) {
		t.Errorf("never sent: %v", never.Folders)
	}
	rules, err := r.core.Rules(tctx)
	must(t, err)
	if slices.Contains(rules.Dirs, r.at("other/sub")) {
		t.Errorf("left out: %v; the folder that was there is in the library", rules.Dirs)
	}
}

// A folder renamed outside the app is said to be missing.
func TestANeverSendFolderRenamedOutsideIsMissing(t *testing.T) {
	t.Parallel()
	r, _ := newFollowRig(t)
	privacy := NewPrivacyService(r.core)
	must(t, privacy.AddNeverSendFolder(r.at("sub")))
	missing := func() bool {
		t.Helper()
		got, err := privacy.NeverSend()
		must(t, err)
		if len(got.Folders) != 1 {
			t.Fatalf("the folders: %+v", got.Folders)
		}
		return got.Folders[0].Missing
	}
	if missing() {
		t.Error("a folder that is there is said to be missing")
	}
	must(t, os.Rename(r.at("sub"), r.at("elsewhere")))
	if !missing() {
		t.Error("a folder that is gone is not said to be missing")
	}
}

// marked says whether the file at path is marked NSFW itself.
func (r *transferRig) marked(t *testing.T, rel string) bool {
	t.Helper()
	rows, err := r.core.Lib.FilesAt(tctx, []string{r.at(rel)})
	must(t, err)
	if len(rows) != 1 {
		t.Fatalf("%s has %d rows", rel, len(rows))
	}
	marks, err := r.core.Lib.NsfwOf(tctx, []c.FileID{rows[0].ID})
	must(t, err)
	return marks[rows[0].ID].Own
}

// A marked folder moved to another drive keeps its mark, its order and its
// kind filter, and so it does when it is moved back.
func TestAFolderKeepsItsMarkAndSettingsOnAnotherDrive(t *testing.T) {
	t.Parallel()
	r, wait := newFollowRig(t)
	sub := c.DirID(r.dir(t, r.at("sub")).ID)
	order := []c.SortBy{{Key: c.SortSize, Ascending: true}}
	must(t, r.core.Lib.SetDirsNsfw(tctx, 0, []c.DirID{sub}, true))
	must(t, r.core.Lib.SetDirOrder(tctx, sub, order))
	must(t, r.core.Lib.SetDirShows(tctx, sub, c.ShowsImage))
	r.plat.FailCopy = map[string]error{"sub": c.ErrOtherDrive}
	id, err := r.ops.Move(nil, []int64{int64(sub)}, r.dir(t, r.at("other")).ID)
	must(t, err)
	wait(id, "done")
	kept := func(rel string) {
		t.Helper()
		d, err := r.core.Lib.DirByPath(tctx, r.at(rel))
		if err != nil || !d.Nsfw || !slices.Equal(d.Order, order) || d.Shows != c.ShowsImage {
			t.Errorf("%s has the mark %v, order %v, filter %q; %v", rel, d.Nsfw, d.Order, d.Shows, err)
		}
	}
	kept("other/sub")
	if r.marked(t, "other/sub/c.jpg") {
		t.Error("the file took a mark of its own, though its folder kept its")
	}
	wait(mustTurn(t, newUndo(r.core).Undo, api.StepUndone).Transfer, "done")
	kept("sub")
}

// Merged into a folder that was there, the files moved are marked, listed
// before or not, and what was there is as it was.
func TestAMergedMarkedFolderMarksItsFiles(t *testing.T) {
	t.Parallel()
	for _, listed := range []bool{true, false} {
		r, wait := newFollowRig(t)
		must(t, os.MkdirAll(r.at("other/sub"), 0o755))
		must(t, os.WriteFile(r.at("other/sub/there.png"), []byte("there"), 0o600))
		must(t, os.MkdirAll(r.at("sub/new"), 0o755))
		must(t, os.WriteFile(r.at("sub/new/e.png"), []byte("e"), 0o600))
		must(t, os.WriteFile(r.at("sub/late.png"), []byte("late"), 0o600)) // after sub was listed
		if listed {
			for _, d := range []string{"sub", "sub/new", "other/sub"} {
				_, err := r.core.Scan.ScanDir(tctx, r.at(d))
				must(t, err)
			}
		}
		sub := r.dir(t, r.at("sub"))
		must(t, r.core.Lib.SetDirsNsfw(tctx, 0, []c.DirID{c.DirID(sub.ID)}, true))
		id, err := r.ops.Move(nil, []int64{sub.ID}, r.dir(t, r.at("other")).ID)
		must(t, err)
		wait(id, "done")
		if !r.marked(t, "other/sub/c.jpg") || r.marked(t, "other/sub/there.png") {
			t.Errorf("listed %v: moved marked %v, there marked %v", listed, r.marked(t, "other/sub/c.jpg"), r.marked(t, "other/sub/there.png"))
		}
		if !r.marked(t, "other/sub/late.png") {
			t.Errorf("listed %v: a file that came since is not marked", listed)
		}
		if d, err := r.core.Lib.DirByPath(tctx, r.at("other/sub")); err != nil || d.Nsfw {
			t.Errorf("listed %v: the folder that was there is marked %v, %v", listed, d.Nsfw, err)
		}
		if d, err := r.core.Lib.DirByPath(tctx, r.at("other/sub/new")); err != nil || !d.Nsfw {
			t.Errorf("listed %v: the folder made below is marked %v, %v", listed, d.Nsfw, err)
		}
	}
}

// A move back that moves nothing leaves the move done, the next to undo, and
// trying it again is no step of its own.
func TestAMoveBackThatMovesNothingLeavesTheMoveDone(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	sub := r.dir(t, r.at("sub"))
	id, err := r.ops.Move([]int64{r.o.rows[0].ID}, nil, sub.ID)
	must(t, err)
	wait(id, "done")
	u := newUndo(r.core)
	r.plat.FailCopy = map[string]error{"a.png": c.ErrDiskFull}
	res, err := u.Undo()
	must(t, err)
	if tr := wait(res.Transfer, "done"); len(tr.Failed) != 1 {
		t.Fatalf("the move back: %+v", tr)
	}
	hist, err := u.History(5)
	must(t, err)
	if hist.Undo.ID != res.Step.ID || hist.Redo.ID != 0 || hist.Steps[0].State != api.StepDone {
		t.Fatalf("after a move back of nothing: %+v", hist)
	}
	r.plat.FailCopy = nil
	again, err := r.ops.RetryTransfer(res.Transfer)
	must(t, err)
	wait(again, "done")
	hist, err = u.History(5)
	must(t, err)
	if len(hist.Steps) != 1 || hist.Redo.ID != res.Step.ID || free(r.at("a.png")) {
		t.Errorf("tried again: %+v, the file is back %v", hist, !free(r.at("a.png")))
	}
}

// "Undo to here" across a move that could not be undone stops there: the
// older rename stays, and the result of the move says why.
func TestUndoToHereStopsAtAMoveThatStayed(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	_, err := r.ops.Rename(r.o.rows[0].ID, "z.png")
	must(t, err)
	id, err := r.ops.Move([]int64{r.o.rows[0].ID}, nil, r.dir(t, r.at("sub")).ID)
	must(t, err)
	wait(id, "done")
	u := newUndo(r.core)
	hist, err := u.History(5)
	must(t, err)
	r.plat.FailCopy = map[string]error{"z.png": c.ErrDiskFull}
	got, err := u.UndoTo(hist.Steps[1].ID)
	must(t, err)
	if len(got) != 1 || got[0].Reason != api.UndoFilesLeft || got[0].State != api.StepDone {
		t.Errorf("undone %+v", got)
	}
	if hist, err = u.History(5); err != nil || hist.Undo.Action != "file.move" || free(r.at("sub/z.png")) {
		t.Errorf("the next to undo is %+v, %v", hist.Undo, err)
	}
}

// A rename the disk made and the library refused has a reason of its own: the
// file has its new name.
func TestARenameTheLibraryCannotRecordSaysSo(t *testing.T) {
	t.Parallel()
	r, _ := newTransferRig(t)
	must(t, os.Rename(r.at("b.tif"), r.at("gone.away"))) // outside the app: its row still holds the name
	_, err := r.ops.Rename(r.o.rows[0].ID, "b.tif")
	if reason(err) != api.ReasonRenameUnrecorded {
		t.Errorf("the reason: %v", err)
	}
	if free(r.at("b.tif")) || !free(r.at("a.png")) {
		t.Error("the disk did not rename it")
	}
}
