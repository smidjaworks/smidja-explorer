package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// saves has the dialog of "Save the list" answer path, and says how often
// it was asked.
func (r *importRig) saves(path string) *int {
	asked := 0
	r.core.PickFile = func(d base.FileDialog) (string, error) {
		if d.Save {
			asked++
		}
		return path, nil
	}
	return &asked
}

// imported runs an import of the rig's folder into sub to its end: ixy/1.png
// is skipped, as the library folder has it as a.png.
func (r *importRig) imported(t *testing.T) {
	t.Helper()
	must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: filepath.Join(r.root, "sub")}))
	plan := r.phase(t, api.FolderImportReady).Plan
	id, err := r.svc.Start(plan.ID, false, false, nil, "")
	must(t, err)
	r.wait(id, "done")
	r.phase(t, api.FolderImportDone)
}

// "Save the list" of the files skipped as already there writes a line a
// file: where it is, where the library folder has it, and its size. It is
// written through Files.CreateNew by the action that asked (ADR 0050).
func TestTheListOfTheSkippedFilesIsSaved(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	list := filepath.Join(t.TempDir(), "skipped.txt")
	asked := r.saves(list)
	if _, err := r.svc.SaveSkipped("Save", "skipped.txt"); reason(err) != api.ReasonPlanGone || *asked != 0 {
		t.Errorf("before any import: %v, the dialog asked %d times", err, *asked)
	}
	r.imported(t)
	got, err := r.svc.SaveSkipped("Save", "skipped.txt")
	must(t, err)
	want := fmt.Sprintf("%s\t%s\t%d\r\n", filepath.Join(r.from, "ixy", "1.png"), filepath.Join(r.root, "a.png"), len("png-bytes"))
	if body, err := os.ReadFile(list); err != nil || got != list || string(body) != want {
		t.Errorf("saved at %q, %v:\n%q\nwant\n%q", got, err, body, want)
	}
	made := slices.IndexFunc(r.plat.Calls, func(call platformtest.FakeCall) bool { return call.Op == "create" && call.Path == list })
	if made < 0 || r.plat.Calls[made].Actor.By != c.BySaveList {
		t.Error("the list was not made through Files as the owner's saving of a list")
	}
}

// A dialog cancelled writes nothing, and a file of the owner's with the
// name chosen is never written over.
func TestTheListOfTheSkippedFilesNeverReplacesAFile(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	r.imported(t)
	r.saves("")
	if got, err := r.svc.SaveSkipped("Save", "skipped.txt"); got != "" || err != nil {
		t.Errorf("cancelled: %q, %v", got, err)
	}
	dir := t.TempDir()
	taken := filepath.Join(dir, "skipped.txt")
	must(t, os.WriteFile(taken, []byte("mine"), 0o644))
	r.saves(taken)
	if got, err := r.svc.SaveSkipped("Save", "skipped.txt"); got != "" || reason(err) != api.ReasonNameTaken {
		t.Errorf("a taken name: %q, %v", got, err)
	}
	if body, _ := os.ReadFile(taken); string(body) != "mine" || fileNames(t, dir) != "skipped.txt" {
		t.Errorf("the owner's file holds %q, the folder %s", body, fileNames(t, dir))
	}
}

// brokenWrites are files whose new ones fail as they are written.
type brokenWrites struct{ c.Files }

type brokenFile struct{ c.NewFile }

func (f brokenWrites) CreateNew(ctx context.Context, path string) (c.NewFile, error) {
	n, err := f.Files.CreateNew(ctx, path)
	return brokenFile{n}, err
}

func (brokenFile) Write([]byte) (int, error) { return 0, errors.New("disk gone") }

// A list that cannot be written is an error, and leaves nothing behind.
func TestAListOfSkippedFilesThatFailsLeavesNothing(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	r.imported(t)
	dir := t.TempDir()
	r.saves(filepath.Join(dir, "skipped.txt"))
	r.core.Files = brokenWrites{r.plat}
	got, err := r.svc.SaveSkipped("Save", "skipped.txt")
	if got != "" || reason(err) != api.ReasonListUnwritten {
		t.Errorf("saved: %q, %v", got, err)
	}
	if path, why := apptest.Value(err, api.ValuePath), apptest.Value(err, api.ValueDetail); path != filepath.Join(dir, "skipped.txt") || why != "disk gone" {
		t.Errorf("said of the list: path %q, detail %q", path, why)
	}
	if left := fileNames(t, dir); left != "" {
		t.Errorf("left behind: %s", left)
	}
}

// Stop ends a look, leaving nothing: there is no plan to start, From and
// the library are as they were, and another look can run.
func TestStopEndsALookLeavingNothing(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	must(t, r.svc.Stop()) // nothing runs
	if now, _ := r.svc.State(); now.Phase != "" {
		t.Errorf("a stop with nothing running: %+v", now)
	}
	var held atomic.Bool
	held.Store(true)
	r.core.Importing.WorkHeld = held.Load // the look waits for its turn
	opts := api.FolderImportOptions{From: r.from, Into: r.root, Tags: []string{"reference"}}
	must(t, r.svc.Plan(opts))
	must(t, r.svc.Stop())
	now := r.phase(t, api.FolderImportStopped)
	if now.Plan != nil || now.Result != nil || now.Failure != nil {
		t.Errorf("stopped: %+v", now)
	}
	if _, err := r.svc.Start(now.ID, false, false, nil, ""); reason(err) != api.ReasonPlanGone {
		t.Errorf("started after the stop: %v", err)
	}
	if !free(filepath.Join(r.root, "gallery")) {
		t.Error("the stopped look made the folder")
	}
	held.Store(false)
	eventually(t, "another look runs", func() bool { return r.svc.Plan(opts) == nil })
	r.phase(t, api.FolderImportReady)
}

// Stop ends a copy under way: what was copied stays, tagged, as one step
// of undo; the rest is not copied.
func TestStopOfACopyKeepsWhatWasCopied(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	dest := filepath.Join(r.root, "gallery")
	putFiles(t, dest, map[string]string{"mori/3.png": "mine"}) // the copy asks about this one
	must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: r.root, Tags: []string{"reference"}}))
	plan := r.phase(t, api.FolderImportReady).Plan
	id, err := r.svc.Start(plan.ID, false, false, nil, "")
	must(t, err)
	r.wait(id, "asking")
	must(t, r.svc.Stop())
	r.wait(id, "cancelled")
	res := r.phase(t, api.FolderImportDone).Result

	copied := filepath.Join(dest, "ixy", "2.png")
	if !exists(copied) || res.Copied < 1 || res.Copied > 2 {
		t.Errorf("copied before the stop: %v, %+v", exists(copied), res)
	}
	if body, _ := os.ReadFile(filepath.Join(dest, "mori", "3.png")); string(body) != "mine" {
		t.Errorf("the file there holds %q", body)
	}
	at, err := r.core.Lib.FilesAt(tctx, []string{copied})
	must(t, err)
	if len(at) != 1 {
		t.Fatalf("the copy has no row: %+v", at)
	}
	if tags, _ := r.core.Lib.TagsOf(tctx, []c.FileID{at[0].ID}); len(tags[at[0].ID]) != 1 {
		t.Errorf("the copy's tags: %v", tags)
	}
	if steps, err := r.core.Lib.Steps(tctx, 5); err != nil || len(steps) != 1 || steps[0].Action != "file.import" {
		t.Errorf("the steps: %+v, %v", steps, err)
	}
}

// startAnswered starts an import whose folder mori waits for an answer,
// answered with the tag typed.
func (r *importRig) startAnswered(t *testing.T, typed string) (int64, error) {
	t.Helper()
	plan := r.phase(t, api.FolderImportReady).Plan
	answers := []api.FolderNameAnswer{{Level: 1, Name: "mori", Answer: api.AnswerText, Text: typed}}
	return r.svc.Start(plan.ID, false, false, answers, "")
}

// A tag typed as the answer for a subfolder's name is read as the tag field
// reads it: a tag that is there by its name or another name of it, or a new
// one of the kind typed. Only the folder's files get it.
func TestATagTypedForASubfolderIsReadAsTheTagField(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		typed string
		want  string // the tag's kind and name
		made  int    // the tags the import made
	}{
		{"series:Mori Saga", "series/Mori Saga", 1},
		{"forest", "general/forest", 0},
		{"woods", "general/forest", 0}, // its other name
	} {
		t.Run(tc.typed, func(t *testing.T) {
			t.Parallel()
			r := newImportRig(t)
			forest, err := NewTagService(r.core).Create("general", "forest")
			must(t, err)
			must(t, r.core.Lib.PutAlias(tctx, 0, c.Alias{Text: "woods", Tag: c.TagID(forest.ID)}))
			must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: filepath.Join(r.root, "sub")}))
			id, err := r.startAnswered(t, tc.typed)
			must(t, err)
			r.wait(id, "done")
			if res := r.phase(t, api.FolderImportDone).Result; len(res.NewTags) != tc.made || res.FromNames != 1 {
				t.Errorf("the result: %+v", res)
			}
			gallery := filepath.Join(r.root, "sub", "gallery")
			if got := r.tagNames(t, filepath.Join(gallery, "mori", "3.png")); got != tc.want {
				t.Errorf("mori's file has %q, want %q", got, tc.want)
			}
			if got := r.tagNames(t, filepath.Join(gallery, "ixy", "2.png")); got != "" {
				t.Errorf("ixy's file has %q", got)
			}
		})
	}
}

// tagNames are the kinds and names of the tags of the file at path.
func (r *importRig) tagNames(t *testing.T, path string) string {
	t.Helper()
	at, err := r.core.Lib.FilesAt(tctx, []string{path})
	must(t, err)
	if len(at) != 1 {
		t.Fatalf("%s is not listed", path)
	}
	tags, err := r.core.Lib.TagsOf(tctx, []c.FileID{at[0].ID})
	must(t, err)
	vocab, err := r.core.Vocabulary(tctx)
	must(t, err)
	out := ""
	for _, id := range tags[at[0].ID] {
		out += string(vocab[id].Type) + "/" + vocab[id].Name
	}
	return out
}

// A typed answer that names no tag, or the other name of a tag of another
// kind, is refused before anything is copied, and the plan stays for
// another answer.
func TestATypedAnswerThatNamesNoTagIsRefused(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	forest, err := NewTagService(r.core).Create("general", "forest")
	must(t, err)
	must(t, r.core.Lib.PutAlias(tctx, 0, c.Alias{Text: "woods", Tag: c.TagID(forest.ID)}))
	must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: filepath.Join(r.root, "sub")}))
	for typed, want := range map[string]string{
		"  ": api.ReasonTagNameEmpty, "series:": api.ReasonTagNameEmpty, "series:woods": api.ReasonTagNameIsAlias,
	} {
		id, err := r.startAnswered(t, typed)
		apptest.WantReason(t, fmt.Sprintf("%q", typed), err, want)
		if id != 0 {
			t.Errorf("%q started the copy %d", typed, id)
		}
	}
	if !free(filepath.Join(r.root, "sub", "gallery")) {
		t.Error("a refused answer copied")
	}
	id, err := r.startAnswered(t, "series:Mori")
	must(t, err)
	if tr := r.wait(id, "done"); tr.Done != 3 {
		t.Errorf("answered again: %+v", tr)
	}
}

// A copy that failed, tried again after another import ran, gets the tags
// of its own import, and the result shown stays the other's.
func TestACopyTriedAgainKeepsItsImportsTags(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	r.plat.FailCopy = map[string]error{"3.png": c.ErrInUse}
	run := func(from, tag string) api.Transfer {
		t.Helper()
		must(t, r.svc.Plan(api.FolderImportOptions{From: from, Into: filepath.Join(r.root, "sub"), Tags: []string{tag}}))
		id, err := r.svc.Start(r.phase(t, api.FolderImportReady).Plan.ID, false, false, nil, "")
		must(t, err)
		tr := r.wait(id, "done")
		r.phase(t, api.FolderImportDone)
		return tr
	}
	first := run(r.from, "reference")
	if len(first.Failed) != 1 {
		t.Fatalf("the first import: %+v", first)
	}
	readMD5s(t, r.core) // the copies of the first import
	other := filepath.Join(t.TempDir(), "other")
	putFiles(t, other, map[string]string{"z.png": "zz"})
	run(other, "sketch")

	r.plat.FailCopy = nil
	again, err := r.ops.RetryTransfer(first.ID)
	must(t, err)
	if tr := r.wait(again, "done"); tr.Done != 1 {
		t.Fatalf("tried again: %+v", tr)
	}
	if got := r.tagNames(t, filepath.Join(r.root, "sub", "gallery", "mori", "3.png")); got != "general/reference" {
		t.Errorf("the file tried again has the tags %q, want its own import's", got)
	}
	if now, _ := r.svc.State(); now.Result == nil || now.Result.From != other {
		t.Errorf("the result shown is not the other import's: %+v", now.Result)
	}
}
