package exchanges

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// ended waits until the export or import that runs is over, and is how it
// ended; its slot is free then.
func (r *exportRig) ended(t *testing.T) api.Exchange {
	t.Helper()
	return testkit.WaitFor(t, testkit.Patience, "the end of the export or import", func() (api.Exchange, bool) {
		now := r.core.Now()
		return now, !r.core.Running() && now.State != ""
	})
}

// An export goes where the owner picked: a full path, never in a library
// folder and never over a file that is there (ADR 0046 §4). A refusal
// comes before anything runs.
func TestAnExportIsRefusedWhereItCannotGo(t *testing.T) {
	t.Parallel()
	r, files, out := exportedRig(t)
	svc := NewExportService(r.core)
	putFile(t, files, filepath.Join(out, "taken.jsonl"), "mine")
	for _, tc := range []struct{ folder, name, want string }{
		{"exports", "a.jsonl", api.ReasonPathNotFull},
		{"", "a.jsonl", api.ReasonPathNotFull},
		{out, "", api.ReasonPathNotFull},
		{out, filepath.FromSlash("sub/.."), api.ReasonPathNotFull},
		{r.root, "a.jsonl", api.ReasonExportInLibrary},
		{filepath.Join(r.root, "sub1"), "a.jsonl", api.ReasonExportInLibrary},
		{out, "taken.jsonl", api.ReasonNameTaken},
	} {
		err := svc.Export(0, tc.folder, tc.name)
		apptest.WantReason(t, tc.folder+" + "+tc.name, err, tc.want)
	}
	if got := svc.Export(987, out, "a.jsonl"); apptest.Reason(got) != api.ReasonCollectionUnknown {
		t.Errorf("a collection that is gone: %v", got)
	}
	if now := r.core.Now(); now.ID != 0 {
		t.Errorf("a refused export ran: %+v", now)
	}
	if got := fakeNames(t, files, out); len(got) != 1 || readFake(t, files, filepath.Join(out, "taken.jsonl")) != "mine" {
		t.Errorf("the folder holds %v", got)
	}
}

// Export writes in the background and ends as done, with what it wrote, in
// the folder picked: a name that is a path is only its last part.
func TestAnExportRunsToItsEnd(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	rels := writeFiles(t, filepath.Join(base, "Refs"), 30)
	r := newExportRig(t, filepath.Join(base, "Refs"))
	r.work(t, rels)
	svc := NewExportService(r.core)
	must(t, svc.Export(0, base, filepath.FromSlash("../elsewhere/all.jsonl")))
	now := r.ended(t)
	path := filepath.Join(base, "all.jsonl")
	if now.State != api.ExchangeDone || now.Kind != api.ExchangeExport || now.Path != path || now.Failure != nil || now.Export == nil || now.Export.Path != path {
		t.Fatalf("ended %+v", now)
	}
	if body, err := os.ReadFile(path); err != nil || int64(len(body)) != now.Export.Bytes || now.Export.Files == 0 {
		t.Errorf("%d bytes written, %v, told %+v", len(body), err, now.Export)
	}
	if last, err := svc.LastExport(); err != nil || last.Path != path {
		t.Errorf("the last export: %+v, %v", last, err)
	}
}

// The plan and the export of one collection are of that one: its name, and
// its files alone.
func TestAnExportOfACollectionIsOfItAlone(t *testing.T) {
	t.Parallel()
	r, _, out := exportedRig(t)
	svc := NewExportService(r.core)
	all, err := r.core.Lib.Collections(tctx, c.NsfwAll)
	must(t, err)
	armor := all[slices.IndexFunc(all, func(col c.Collection) bool { return col.Name == "Armor" })]
	plan, err := svc.ExportPlan(int64(armor.ID))
	must(t, err)
	if plan.Collection != "Armor" || plan.Builtin != "" || plan.Files != 4 || plan.AllFiles != 30 {
		t.Errorf("the plan: %+v", plan)
	}
	if _, err := svc.ExportPlan(987); apptest.Reason(err) != api.ReasonCollectionUnknown {
		t.Errorf("the plan of a collection that is gone: %v", err)
	}
	must(t, svc.Export(int64(armor.ID), out, "armor.jsonl"))
	if now := r.ended(t); now.State != api.ExchangeDone || now.Export.Files != plan.Files {
		t.Errorf("ended %+v, %+v", now, now.Export)
	}
}

// One export or import runs at a time. Stopped, also while it is held, it
// ends as stopped with no reason to wait left and no file, and the next
// one can run.
func TestOneExchangeRunsAtATimeUntilItIsStopped(t *testing.T) {
	t.Parallel()
	r, files, out := exportedRig(t)
	svc := NewExportService(r.core)
	r.core.Hold = func() string { return api.ReasonUserPause }
	must(t, svc.Export(0, out, "one.jsonl"))
	testkit.Eventually(t, "the export waits", func() bool { return r.core.Now().Held == api.ReasonUserPause })
	apptest.WantReason(t, "a second one", svc.Export(0, out, "two.jsonl"), api.ReasonExchangeBusy)
	if now := r.core.Now(); now.ID != 1 || filepath.Base(now.Path) != "one.jsonl" {
		t.Errorf("the one that runs: %+v", now)
	}
	must(t, svc.StopExchange())
	if now := r.ended(t); now.State != api.ExchangeStopped || now.Held != "" || now.Failure != nil || now.Export != nil {
		t.Errorf("stopped: %+v", now)
	}
	if got := fakeNames(t, files, out); len(got) != 0 {
		t.Errorf("a stopped export left %v", got)
	}
}

// An export that cannot be written ends as failed and says why; the owner
// can try it again.
func TestAnExportThatFailsSaysWhyAndCanRunAgain(t *testing.T) {
	t.Parallel()
	r, files, out := exportedRig(t)
	svc := NewExportService(r.core)
	r.core.Files = failingFiles{files}
	must(t, svc.Export(0, out, "all.jsonl"))
	if now := r.ended(t); now.State != api.ExchangeFailed || now.Failure == nil || now.Failure.Reason != api.ReasonExportUnwritten || now.Export != nil {
		t.Fatalf("failed: %+v", now)
	}
	r.core.Files = files
	must(t, svc.Export(0, out, "all.jsonl"))
	if now := r.ended(t); now.State != api.ExchangeDone || now.ID != 2 || now.Failure != nil {
		t.Errorf("again: %+v", now)
	}
}

// movedRig is a library of the files of an export with one left behind,
// and the export; the root the export was made of is gone.
type movedRig struct {
	*exportRig
	svc    *ExportService
	export string
	rels   []string // rels[0] is the one left behind
	parked string   // where the files of the export are now
}

func newMovedRig(t *testing.T) *movedRig {
	t.Helper()
	base := t.TempDir()
	rootA, rootB, parked := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "Refs"), filepath.Join(base, "parked")
	rels := writeFiles(t, rootA, 30)
	a := newExportRig(t, rootA)
	a.work(t, rels)
	export := filepath.Join(base, "export.jsonl")
	must(t, a.core.runExport(tctx, exportJob{path: export}))
	copyTree(t, rootA, rootB, rels, map[string]bool{rels[0]: true})
	must(t, os.Rename(rootA, parked))
	b := newExportRig(t, rootB)
	return &movedRig{exportRig: b, svc: NewExportService(b.core), export: export, rels: rels, parked: parked}
}

// The import's dialog shows what the export holds and each of its folders,
// with the same one here only when it is there; a file that is no export
// is refused.
func TestTheHeaderOfAnExportSaysWhichFoldersAreHere(t *testing.T) {
	t.Parallel()
	r := newMovedRig(t)
	h, err := r.svc.ReadHeader(r.export)
	must(t, err)
	if h.Path != r.export || h.App != "0.3.0" || h.Files == 0 || h.Tags == 0 || h.Aliases != 1 || h.Views != 2 || h.ExportedMs == 0 {
		t.Errorf("the header: %+v", h)
	}
	if len(h.Roots) != 1 || !h.Roots[0].Library || h.Roots[0].Files != h.Files || h.Roots[0].Here != "" {
		t.Fatalf("its folder, gone: %+v", h.Roots)
	}
	must(t, os.MkdirAll(h.Roots[0].Path, 0o755))
	if h, err = r.svc.ReadHeader(r.export); err != nil || h.Roots[0].Here != h.Roots[0].Path {
		t.Errorf("its folder, here: %+v, %v", h.Roots, err)
	}
	foreign := filepath.Join(filepath.Dir(r.export), "notes.txt")
	must(t, os.WriteFile(foreign, []byte("hello\n"), 0o644))
	if _, err := r.svc.ReadHeader(foreign); apptest.Reason(err) != api.ReasonNotExport {
		t.Errorf("not an export: %v", err)
	}
	if now := r.core.Now(); now.ID != 0 {
		t.Errorf("reading a header ran %+v", now)
	}
}

// Look again imports the files the last import did not find once they have
// arrived, into the folders chosen then, with the work they carried (ADR
// 0046 §5). With none missing there is nothing to look for.
func TestLookAgainImportsTheFilesThatArrivedSince(t *testing.T) {
	t.Parallel()
	r := newMovedRig(t)
	apptest.WantReason(t, "before any import", r.svc.LookAgain(), api.ReasonNoUnmatched)
	must(t, r.svc.Import(r.export, []api.RootChoice{{ID: 1, Path: r.root}}))
	if now := r.ended(t); now.State != api.ExchangeDone || now.Import.NotFound != 1 {
		t.Fatalf("the import: %+v, %+v", now, now.Import)
	}

	copyTree(t, r.parked, r.root, r.rels[:1], nil)
	_, err := r.core.Scan.ScanTree(tctx, r.root, nil)
	must(t, err)
	hashAll(t, r.core.Lib)
	must(t, r.svc.LookAgain())
	now := r.ended(t)
	if now.State != api.ExchangeDone || now.ID != 2 || !strings.HasPrefix(now.Path, r.core.DataDir) || now.Import.Matched != 1 || now.Import.NotFound != 0 {
		t.Fatalf("looked again: %+v, %+v", now, now.Import)
	}
	id := r.ids(t)[r.rels[0]]
	work := r.fileWork(t, id, r.tagsByID(t))
	if work.Note != "note 0" || work.Tags["general/coat"] != c.TagConfirmed {
		t.Errorf("the file that arrived has %+v", work)
	}

	again := NewExchanges(r.core.Base) // the app started again on the same data folder
	for when, k := range map[string]*Exchanges{"in this run": r.core, "after a restart": again} {
		left, err := k.unmatched(0)
		if err != nil || len(left) != 0 {
			t.Errorf("%s: %d files still listed as not found, %v", when, len(left), err)
		}
		apptest.WantReason(t, when, k.lookAgain(), api.ReasonNoUnmatched)
	}
}

// tagsByID is the library's tags by their ID.
func (r *exportRig) tagsByID(t *testing.T) map[c.TagID]c.Tag {
	t.Helper()
	tags, err := r.core.Lib.Tags(tctx, "")
	must(t, err)
	out := make(map[c.TagID]c.Tag, len(tags))
	for _, tag := range tags {
		out[tag.ID] = tag
	}
	return out
}
