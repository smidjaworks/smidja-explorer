package app

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/api"
	"reflib/internal/app/feature/folderimport"

	c "reflib/internal/contracts"
)

// importRig is a library folder with its MD5s read, the engine running,
// and a folder to import from outside it.
type importRig struct {
	*transferRig
	svc  *folderimport.FolderImportService
	from string
	wait func(id int64, phase string) api.Transfer
}

func newImportRig(t *testing.T) *importRig {
	t.Helper()
	r, wait := newTransferRig(t)
	must(t, NewSettingsService(r.core).AddLibraryDir(r.root))
	r.core.Scans.Wait()
	readMD5s(t, r.core)
	from := filepath.Join(t.TempDir(), "gallery")
	putFiles(t, from, map[string]string{
		"ixy/1.png": "png-bytes",                                        // a.png of the library has it
		"ixy/2.png": "new2", "mori/3.png": "new3", "mori/4.png": "new2", // 4.png is a twin of 2.png
		"top.png": "top",
	})
	return &importRig{transferRig: r, svc: folderimport.NewFolderImportService(r.core.Importing), from: from, wait: wait}
}

// readMD5s stores the MD5 of every file without one; unlike hashAll it can
// be called again in one app.
func readMD5s(t *testing.T, core *Core) {
	t.Helper()
	files, err := core.Lib.Unhashed(tctx, nil, 0, c.HashCursor{}, -1)
	must(t, err)
	for _, f := range files {
		path, err := core.FilePath(tctx, int64(f.ID))
		must(t, err)
		body, err := os.ReadFile(path)
		must(t, err)
		sum := md5.Sum(body)
		if _, err := core.Lib.SetMD5(tctx, f, hex.EncodeToString(sum[:])); err != nil {
			t.Fatal(err)
		}
	}
}

// phase waits until the import is in phase.
func (r *importRig) phase(t *testing.T, phase string) api.FolderImport {
	t.Helper()
	for end := time.Now().Add(testkit.Patience); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		now, _ := r.svc.State()
		if now.Phase == phase {
			return now
		}
		if now.Phase == api.FolderImportFailed {
			t.Fatalf("failed: %+v", now.Failure)
		}
	}
	now, _ := r.svc.State()
	t.Fatalf("never %s: %+v", phase, now)
	return now
}

func TestImportFromAFolderCopiesTagsAndSkips(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	ixy, err := NewTagService(r.core).Create("artist", "ixy")
	must(t, err)
	into := filepath.Join(r.root, "sub")
	must(t, r.svc.Plan(api.FolderImportOptions{
		From: r.from, Into: into, Tags: []string{"series:Genshin Impact", "reference"},
		ByNames: true, Kinds: []string{"artist"},
	}))
	plan := r.phase(t, api.FolderImportReady).Plan
	if plan.Files != 5 || len(plan.Same) != 1 || plan.Same[0].There != "a.png" || plan.Twins != 1 || plan.NewFolders != 3 {
		t.Fatalf("plan: %+v", plan)
	}
	if len(plan.Names) != 2 || plan.Names[0].Becomes != api.BecomesTag || plan.Names[0].Tag != ixy.ID || plan.Names[1].Becomes != api.BecomesNew {
		t.Fatalf("names: %+v", plan.Names)
	}
	if len(plan.Tags) != 2 || plan.Tags[0].Kind != "series" || plan.Tags[0].Tag != 0 {
		t.Errorf("tags: %+v", plan.Tags)
	}
	id, err := r.svc.Start(plan.ID, false, false, nil, "Imported from gallery")
	must(t, err)
	tr := r.wait(id, "done")
	if tr.Done != 3 || tr.Kind != "import" {
		t.Errorf("the copy: %+v", tr)
	}
	res := r.phase(t, api.FolderImportDone).Result
	if res.Copied != 3 || res.Skipped != 2 || len(res.NewTags) != 3 || res.Tags != 4 || res.ForAll != 2 {
		t.Errorf("result: %+v", res)
	}
	dest := filepath.Join(into, "gallery")
	if got := fileNames(t, filepath.Join(dest, "ixy")) + "|" + fileNames(t, filepath.Join(dest, "mori")) + "|" + fileNames(t, dest); got != "2.png|3.png|top.png" {
		t.Errorf("copied: %s", got)
	}
	if got := fileNames(t, filepath.Join(r.from, "mori")); got != "3.png,4.png" {
		t.Errorf("From changed: %s", got)
	}
	rows, err := r.core.EnsureRowsIn(tctx, filepath.Join(dest, "ixy"))
	must(t, err)
	tags, err := r.core.Lib.TagsOf(tctx, []c.FileID{rows["2.png"]})
	must(t, err)
	if got := tags[rows["2.png"]]; len(got) != 3 {
		t.Errorf("2.png's tags: %v", got)
	}
	if left, err := r.core.Lib.ImportTaggings(tctx); err != nil || len(left) != 0 {
		t.Errorf("copies still listed to tag: %+v, %v", left, err)
	}
	steps, err := r.core.Lib.Steps(tctx, 5)
	if err != nil || len(steps) == 0 || steps[0].Action != "file.import" || steps[0].Args["from"] != "gallery" {
		t.Errorf("the step: %+v, %v", steps, err)
	}
	must(t, r.svc.TagSkipped())
	a := r.o.rows[0] // a.png
	if tags, _ := r.core.Lib.TagsOf(tctx, []c.FileID{c.FileID(a.ID)}); len(tags[c.FileID(a.ID)]) != 3 {
		t.Errorf("the skipped file's tags: %v", tags)
	}
	keptWithItsStep(t, r, steps[0].ID)
}

// An import whose every file is already in the library folder copies
// nothing, names its places and the tags it made in the result, and its
// skipped files can still be given its tags.
func TestAnImportOfFilesAllThereCanTagThem(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	from := filepath.Join(t.TempDir(), "again")
	putFiles(t, from, map[string]string{"1.png": "png-bytes"}) // a.png of the library has it
	must(t, r.svc.Plan(api.FolderImportOptions{From: from, Into: r.root, Tags: []string{"reference"}}))
	plan := r.phase(t, api.FolderImportReady).Plan
	if plan.Files != 1 || len(plan.Same) != 1 {
		t.Fatalf("plan: %+v", plan)
	}
	id, err := r.svc.Start(plan.ID, false, false, nil, "")
	must(t, err)
	if id != 0 {
		t.Errorf("a copy started: %d", id)
	}
	res := r.phase(t, api.FolderImportDone).Result
	if res.Copied != 0 || res.Skipped != 1 || len(res.NewTags) != 1 || res.From != from || res.DestPath == "" || res.Library == "" {
		t.Errorf("result: %+v", res)
	}
	must(t, r.svc.TagSkipped())
	a := r.o.rows[0] // a.png
	if tags, _ := r.core.Lib.TagsOf(tctx, []c.FileID{c.FileID(a.ID)}); len(tags[c.FileID(a.ID)]) != 1 {
		t.Errorf("the skipped file's tags: %v", tags)
	}
	if now, _ := r.svc.State(); now.Result == nil || !now.Result.TaggedSkipped {
		t.Errorf("not shown as tagged: %+v", now.Result)
	}
}

// keptWithItsStep checks the import's result is kept with its step, with
// "Add the tags to these too" in it, and that a step of no import has none.
func keptWithItsStep(t *testing.T, r *importRig, step c.StepID) {
	t.Helper()
	hist, err := newUndo(r.core).History(10)
	must(t, err)
	var withResult []int64
	for _, st := range hist.Steps {
		if st.HasResult {
			withResult = append(withResult, st.ID)
		}
	}
	if len(withResult) != 1 || withResult[0] != int64(step) {
		t.Errorf("the steps with a result: %v, want %d", withResult, step)
	}
	kept, err := r.svc.Result(int64(step))
	must(t, err)
	if kept.Copied != 3 || kept.Skipped != 2 || len(kept.NewTags) != 3 || !kept.TaggedSkipped || kept.DestPath == "" ||
		kept.From != r.from || kept.Library == "" {
		t.Errorf("the result kept: %+v", kept)
	}
	if _, err := r.svc.Result(int64(step) + 100); reason(err) != api.ReasonStepUnknown {
		t.Errorf("a step with no result: %v", err)
	}
}

// The copies an import made before the app stopped, kept in library.db
// with their tags, are tagged at the next start; one gone since is
// forgotten, and one whose folder cannot be listed is kept.
func TestCopiesLeftByAStoppedImportAreTaggedAtTheNextStart(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	ref, err := NewTagService(r.core).Create("general", "reference")
	must(t, err)
	tag := []c.TagID{c.TagID(ref.ID)}
	into := filepath.Join(r.root, "sub", "gallery")
	putFiles(t, into, map[string]string{"x.png": "x"})
	copied, gone := filepath.Join(into, "x.png"), filepath.Join(into, "gone.png")
	away := filepath.Join(r.root, "away", "y.png")
	must(t, r.core.Lib.PutImportTaggings(tctx, []c.ImportTagging{{Path: copied, Tags: tag}, {Path: gone, Tags: tag}, {Path: away, Tags: tag}}))
	r.core.Importing.TagLeft(tctx)
	rows, err := r.core.EnsureRowsIn(tctx, into)
	must(t, err)
	tags, err := r.core.Lib.TagsOf(tctx, []c.FileID{rows["x.png"]})
	must(t, err)
	if got := tags[rows["x.png"]]; rows["x.png"] == 0 || len(got) != 1 || got[0] != tag[0] {
		t.Errorf("the copy's tags: %+v", got)
	}
	left, err := r.core.Lib.ImportTaggings(tctx)
	must(t, err)
	if len(left) != 1 || left[0].Path != away {
		t.Errorf("still listed to tag: %+v", left)
	}
}

func TestImportPlacesAreChecked(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	outside := t.TempDir()
	if err := r.svc.Plan(api.FolderImportOptions{From: r.from, Into: outside}); reason(err) != api.ReasonImportIntoOutside {
		t.Errorf("into outside: %v", err)
	}
	if err := r.svc.Plan(api.FolderImportOptions{From: filepath.Join(r.root, "sub"), Into: r.root}); reason(err) != api.ReasonImportFromInto {
		t.Errorf("from inside into: %v", err)
	}
}

func TestANameOfAnotherKindWaitsForAnAnswer(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	_, err := NewTagService(r.core).Create("series", "mori")
	must(t, err)
	must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: r.root, ByNames: true, Kinds: []string{"artist"}}))
	plan := r.phase(t, api.FolderImportReady).Plan
	if plan.Names[1].Becomes != api.BecomesOther || plan.Names[1].TagKind != "series" {
		t.Fatalf("names: %+v", plan.Names)
	}
	if _, err := r.svc.Start(plan.ID, false, false, nil, ""); reason(err) != api.ReasonImportUnanswered {
		t.Fatalf("unanswered: %v", err)
	}
	answers := []api.FolderNameAnswer{{Level: 1, Name: "mori", Answer: api.AnswerNone}}
	id, err := r.svc.Start(plan.ID, true, false, answers, "")
	must(t, err)
	if tr := r.wait(id, "done"); tr.Done != 4 {
		t.Errorf("with the same file too: %+v", tr)
	}
	levels, err := r.svc.Levels(tctx, r.from)
	must(t, err)
	if len(levels.Levels) != 1 || len(levels.Levels[0].Names) != 2 || levels.Levels[0].Kind != "artist" || !levels.ByNames {
		t.Errorf("levels remembered: %+v", levels)
	}
}

func TestRedoOfAnImportPutsItsTagsBack(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	r.plat.BinDir = t.TempDir()
	allowDelete(t, r.core, true)
	into := filepath.Join(r.root, "sub")
	must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: into, Tags: []string{"reference"}, ByNames: true, Kinds: []string{"artist"}}))
	plan := r.phase(t, api.FolderImportReady).Plan
	id, err := r.svc.Start(plan.ID, false, false, nil, "")
	must(t, err)
	r.wait(id, "done")
	r.phase(t, api.FolderImportDone)
	dest := filepath.Join(into, "gallery")
	want := map[string]int{"ixy/2.png": 2, "mori/3.png": 2, "top.png": 1}
	tagsAt := func(rel string) int {
		path := filepath.Join(dest, filepath.FromSlash(rel))
		rows, err := r.core.EnsureRowsIn(tctx, filepath.Dir(path))
		must(t, err)
		id := rows[filepath.Base(path)]
		tags, err := r.core.Lib.TagsOf(tctx, []c.FileID{id})
		must(t, err)
		return len(tags[id])
	}
	for rel, n := range want {
		if got := tagsAt(rel); got != n {
			t.Fatalf("%s has %d tags after the import, want %d", rel, got, n)
		}
	}
	undo := newUndo(r.core)
	mustTurn(t, undo.Undo, api.StepUndone)
	if !free(dest) {
		t.Fatal("the undo left the copies")
	}
	res := mustTurn(t, undo.Redo, api.StepDone)
	r.wait(res.Transfer, "done")
	for rel, n := range want {
		if got := tagsAt(rel); got != n {
			t.Errorf("%s has %d tags after the redo, want %d", rel, got, n)
		}
	}
}

// tagsOfA is how many confirmed tags a.png of the library has.
func tagsOfA(t *testing.T, r *importRig) int {
	t.Helper()
	a := c.FileID(r.o.rows[0].ID) // a.png
	tags, err := r.core.Lib.TagsOf(tctx, []c.FileID{a})
	must(t, err)
	return len(tags[a])
}

// The plan counts what the files already there would get (board 219); an
// import whose every file is there, started to tag them, tags them as a
// step of its own, which one undo takes back; the next plan counts them
// as tagged.
func TestAnImportOfFilesAllThereTagsThemWhenAsked(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	from := filepath.Join(t.TempDir(), "again")
	putFiles(t, from, map[string]string{"sub/1.png": "png-bytes"}) // a.png of the library has it
	opts := api.FolderImportOptions{From: from, Into: r.root, Tags: []string{"reference"}, ByNames: true, Kinds: []string{"artist"}}
	must(t, r.svc.Plan(opts))
	plan := r.phase(t, api.FolderImportReady).Plan
	if len(plan.Same) != 1 || plan.Same[0].Gets != 2 || plan.SameTagged != 0 || plan.Tags[0].SameGets != 1 || plan.Names[0].SameGets != 1 {
		t.Fatalf("plan: %+v", plan)
	}
	if id, err := r.svc.Start(plan.ID, false, true, nil, ""); err != nil || id != 0 {
		t.Fatalf("start: %d, %v", id, err)
	}
	res := r.phase(t, api.FolderImportDone).Result
	if !res.TaggedSkipped || res.Copied != 0 {
		t.Errorf("result: %+v", res)
	}
	if got := tagsOfA(t, r); got != 2 {
		t.Fatalf("a.png has %d tags, want 2", got)
	}
	steps, err := r.core.Lib.Steps(tctx, 5)
	if err != nil || len(steps) == 0 || steps[0].Action != "import.tagSkipped" {
		t.Fatalf("the step: %+v, %v", steps, err)
	}
	mustTurn(t, newUndo(r.core).Undo, api.StepUndone)
	if got := tagsOfA(t, r); got != 0 {
		t.Errorf("a.png has %d tags after the undo", got)
	}
	mustTurn(t, newUndo(r.core).Redo, api.StepDone)
	must(t, r.svc.Plan(opts))
	again := r.phase(t, api.FolderImportReady).Plan
	if again.SameTagged != 1 || again.Same[0].Gets != 0 || again.Tags[0].SameGets != 0 {
		t.Errorf("the plan again: %+v", again)
	}
}

// A mixed import asked to tag the files already there tags them in the
// copy's own step: one undo takes back the copies and those tags, and a
// redo puts both back (board 219, D2).
func TestAMixedImportTagsTheFilesThereInItsStep(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	r.plat.BinDir = t.TempDir()
	allowDelete(t, r.core, true)
	into := filepath.Join(r.root, "sub")
	must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: into, Tags: []string{"reference"}}))
	plan := r.phase(t, api.FolderImportReady).Plan
	id, err := r.svc.Start(plan.ID, false, true, nil, "")
	must(t, err)
	r.wait(id, "done")
	r.phase(t, api.FolderImportDone)
	eventually(t, "the files there tagged", func() bool { now, _ := r.svc.State(); return now.Result != nil && now.Result.TaggedSkipped })
	if got := tagsOfA(t, r); got != 1 {
		t.Fatalf("a.png has %d tags, want 1", got)
	}
	undo := newUndo(r.core)
	mustTurn(t, undo.Undo, api.StepUndone)
	if got := tagsOfA(t, r); got != 0 {
		t.Errorf("a.png has %d tags after the undo", got)
	}
	if !free(filepath.Join(into, "gallery")) {
		t.Error("the undo left the copies")
	}
	res := mustTurn(t, undo.Redo, api.StepDone)
	r.wait(res.Transfer, "done")
	if got := tagsOfA(t, r); got != 1 {
		t.Errorf("a.png has %d tags after the redo", got)
	}
}

// A mixed import whose tags on the files there were changed since is
// blocked whole: the undo leaves its copies, and the step is not undone
// (review 2026-12-11).
func TestAMixedImportWithItsTagsChangedLeavesItsCopies(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	r.plat.BinDir = t.TempDir()
	allowDelete(t, r.core, true)
	into := filepath.Join(r.root, "sub")
	must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: into, Tags: []string{"reference"}}))
	plan := r.phase(t, api.FolderImportReady).Plan
	id, err := r.svc.Start(plan.ID, false, true, nil, "")
	must(t, err)
	r.wait(id, "done")
	r.phase(t, api.FolderImportDone)
	eventually(t, "the files there tagged", func() bool { now, _ := r.svc.State(); return now.Result != nil && now.Result.TaggedSkipped })
	a := c.FileID(r.o.rows[0].ID) // a.png
	tags, err := r.core.Lib.TagsOf(tctx, []c.FileID{a})
	must(t, err)
	if len(tags[a]) != 1 {
		t.Fatalf("a.png's tags %v", tags[a])
	}
	must(t, r.core.Lib.TakeOff(tctx, 0, []c.FileID{a}, tags[a][0]))
	res, err := newUndo(r.core).Undo()
	if err != nil || res.State != api.StepBlocked {
		t.Fatalf("the undo: %+v, %v; want blocked", res, err)
	}
	if free(filepath.Join(into, "gallery")) {
		t.Error("a blocked undo recycled the copies")
	}
}

// failingTags is a library that cannot write some tags: each fails with its
// error, as one busy for a moment does.
type failingTags struct {
	c.Library
	fail map[c.TagID]error
}

func (l failingTags) SetState(ctx context.Context, step c.StepID, files []c.FileID, tag c.TagID, s c.TagState) error {
	if err := l.fail[tag]; err != nil {
		return err
	}
	return l.Library.SetState(ctx, step, files, tag, s)
}

// waitingFor checks the copies kept to tag at the next start, by name.
func (r *importRig) waitingFor(t *testing.T, what string, want ...string) {
	t.Helper()
	left, err := r.core.Lib.ImportTaggings(tctx)
	must(t, err)
	got := []string{}
	for _, cp := range left {
		got = append(got, filepath.Base(cp.Path))
	}
	testkit.Same(t, what, got, append([]string{}, want...))
}

// A copy a tag could not be written on is kept to tag at the next start;
// one with all its tags is forgotten.
func TestACopyWhoseTagsCouldNotBeWrittenIsTaggedAtTheNextStart(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	lib := r.core.Lib
	var tags []c.TagID
	for _, name := range []string{"reference", "busy"} {
		made, err := NewTagService(r.core).Create("general", name)
		must(t, err)
		tags = append(tags, c.TagID(made.ID))
	}
	into := filepath.Join(r.root, "sub", "gallery")
	putFiles(t, into, map[string]string{"both.png": "b", "one.png": "o"})
	must(t, lib.PutImportTaggings(tctx, []c.ImportTagging{
		{Path: filepath.Join(into, "both.png"), Tags: tags}, {Path: filepath.Join(into, "one.png"), Tags: tags[:1]},
	}))
	r.core.Lib = failingTags{lib, map[c.TagID]error{tags[1]: errors.New("database is locked")}}
	r.core.Importing.TagLeft(tctx)
	r.waitingFor(t, "after the write failed", "both.png")

	r.core.Lib = lib
	r.core.Importing.TagLeft(tctx)
	r.waitingFor(t, "after the next start")
	rows, err := r.core.EnsureRowsIn(tctx, into)
	must(t, err)
	on, err := lib.TagsOf(tctx, []c.FileID{rows["both.png"]})
	must(t, err)
	if len(on[rows["both.png"]]) != 2 {
		t.Errorf("the tags of both.png: %+v", on)
	}
}

// deletesThenFails deletes a tag as it is written, as the owner may while an
// import runs.
type deletesThenFails struct {
	c.Library
	tag c.TagID
}

func (l deletesThenFails) SetState(ctx context.Context, step c.StepID, files []c.FileID, tag c.TagID, s c.TagState) error {
	if tag == l.tag {
		if err := l.DeleteTag(ctx, 0, tag); err != nil {
			return err
		}
	}
	return l.Library.SetState(ctx, step, files, tag, s)
}

// A tag deleted meanwhile is not waited for: its copy is forgotten.
func TestACopyIsNotKeptForATagThatIsGone(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	lib := r.core.Lib
	var tags []c.TagID
	for _, name := range []string{"reference", "gone"} {
		made, err := NewTagService(r.core).Create("general", name)
		must(t, err)
		tags = append(tags, c.TagID(made.ID))
	}
	into := filepath.Join(r.root, "sub", "gallery")
	putFiles(t, into, map[string]string{"x.png": "x"})
	must(t, lib.PutImportTaggings(tctx, []c.ImportTagging{{Path: filepath.Join(into, "x.png"), Tags: tags}}))
	r.core.Lib = deletesThenFails{lib, tags[1]}
	r.core.Importing.TagLeft(tctx)
	r.waitingFor(t, "with the tag gone")
}
